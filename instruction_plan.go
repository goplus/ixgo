//go:build instruction

package ixgo

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"reflect"
	"sync"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/ixgo/reg"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// planInstructionLayout reserves frame slots directly from SSA. It does not
// build stack instructions or depend on their elision decisions.
func planInstructionLayout(pfn *compileFunction, visit *visitor) {
	var buf [32]*ssa.Value
	for _, block := range pfn.Fn.Blocks {
		for _, instr := range block.Instrs {
			if value, ok := instr.(ssa.Value); ok {
				if closure, ok := value.(*ssa.MakeClosure); !ok || !skipCallOnlyClosure(closure) {
					pfn.regIndex(value)
				}
			}
			for _, operand := range instr.Operands(buf[:0]) {
				if operand != nil && *operand != nil {
					if _, builtin := (*operand).(*ssa.Builtin); builtin {
						continue
					}
					if closure, ok := (*operand).(*ssa.MakeClosure); ok && skipCallOnlyClosure(closure) {
						// The missing closure target is never read; known-body calls
						// and defers still require all captured binding registers.
						for _, binding := range closure.Bindings {
							pfn.regIndex(binding)
						}
						continue
					}
					if fn, ok := (*operand).(*ssa.Function); ok && fn.Blocks == nil {
						// Resolve declarations before their static slots read the binding.
						visit.function(fn)
					}
					pfn.regIndex(*operand)
				}
			}
			switch v := instr.(type) {
			case *ssa.RunDefers:
				pfn.hasRunDefers = true
			case *ssa.FieldAddr:
				if pfn.fn.Interp.config.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0 && pfn.fn.Interp.config.Mode&EnableCachedReg != 0 {
					if pfn.fieldAddrCache == nil {
						pfn.fieldAddrCache = make(map[*ssa.FieldAddr]register)
					}
					pfn.fieldAddrCache[v] = pfn.fn.newCacheReg()
				}
			case *ssa.Defer:
				if v.DeferStack != nil {
					owner := deferStackOwner(pfn.Fn)
					if owner == nil {
						panic("range-over-func defer has no enclosing source function")
					}
					if body := visit.compiler.funcs[owner]; body != nil {
						body.needInject = true
					}
				}
			}
		}
	}
	// Destination registers must exist before call descriptions inspect referrers.
	for _, block := range pfn.Fn.Blocks {
		for _, instr := range block.Instrs {
			call, ok := instr.(*ssa.Call)
			if !ok || describeCallResults(pfn, call) == nil {
				continue
			}
			if pfn.elidedExtract == nil {
				pfn.elidedExtract = make(map[*ssa.Extract]struct{})
			}
			if refs := call.Referrers(); refs != nil {
				for _, ref := range *refs {
					if extract, ok := ref.(*ssa.Extract); ok {
						pfn.elidedExtract[extract] = struct{}{}
					}
				}
			}
			pfn.elidedTuples = append(pfn.elidedTuples, pfn.regIndex(call))
		}
	}
}

func compileInstruction(pfn *compileFunction, instr ssa.Instruction) (typedInstruction, func(*frame)) {
	if closure, ok := instr.(*ssa.MakeClosure); ok && skipCallOnlyClosure(closure) {
		return typedInstruction{}, nil
	}
	if extract, ok := instr.(*ssa.Extract); ok {
		if _, elided := pfn.elidedExtract[extract]; elided {
			return typedInstruction{}, nil
		}
	}
	if load, ok := instr.(*ssa.UnOp); ok && skipArrayRangeDeref(load) {
		return typedInstruction{}, nil
	}
	if phi, ok := instr.(*ssa.Phi); ok && skipNonleadingPhi(phi) {
		return typedInstruction{}, nil
	}
	if store, ok := instr.(*ssa.Store); ok {
		if skipBlankFieldStore(store) {
			return typedInstruction{}, nil
		}
		recordPackageInitStore(pfn, store)
	}
	if call, ok := instr.(*ssa.Call); ok {
		if fn, ok := call.Call.Value.(*ssa.Function); ok && skipMissingInit(pfn.fn.Interp, fn, pfn.functions.source) {
			return typedInstruction{}, nil
		}
	}
	var buf [32]*ssa.Value
	operands := instr.Operands(buf[:0])
	if _, slice := instr.(*ssa.Slice); slice {
		compact := operands[:0]
		for _, operand := range operands {
			if operand != nil && *operand != nil {
				compact = append(compact, operand)
			}
		}
		operands = compact
	}
	var dests []register
	if call, ok := instr.(*ssa.Call); ok {
		dests = describeCallResults(pfn, call)
	}
	d := describeInstruction(pfn, instr, operands, dests)
	bindRuntimeRegisters(&d)
	execute := bindInstruction(pfn.fn.Interp, d, pfn.functions.source.debugFunc)
	if execute == nil {
		panic(fmt.Errorf("instruction backend: unsupported %T: %s", instr, instr))
	}
	return d, execute
}

func descriptionRegister(pfn *compileFunction, v ssa.Value) register {
	if v == nil {
		return -1
	}
	if _, allocated := pfn.index[v]; !allocated {
		return -1
	}
	if pfn.descriptionIndex == nil {
		pfn.descriptionIndex = make(map[ssa.Value]register, len(pfn.index))
	}
	if encoded, ok := pfn.descriptionIndex[v]; ok {
		return encoded
	}
	encoded := pfn.index[v]
	reg := register(encoded & 0xffffff)
	pfn.descriptionIndex[v] = reg
	return reg
}

// descriptionOperand reads metadata without changing the register map or the
// stack template. Static operands are resolved from SSA values directly.
func descriptionOperand(pfn *compileFunction, v ssa.Value) (kind, value) {
	encoded, ok := pfn.index[v]
	if !ok {
		return kindInvalid, nil
	}
	k := kind(encoded >> 30)
	if k == kindConst || k == kindGlobal {
		value, ok := staticToValue(pfn.fn.Interp, pfn.functions.source.Loader, v)
		if !ok {
			return kindInvalid, nil
		}
		return k, value
	}
	r := register(encoded & 0xffffff)
	if int(r) >= len(pfn.fn.stack) {
		return kindInvalid, nil
	}
	return k, pfn.fn.stack[r]
}

// describeCallResults independently plans tuple-result destinations for bytecode.
// It reads SSA referrers and the description register plan without changing stack lowering state.
func describeCallResults(pfn *compileFunction, instr ssa.Value) []register {
	call, ok := instr.(*ssa.Call)
	if !ok {
		return nil
	}
	// Direct adapters write one complete result value through DirectCallContext.
	// Keep their tuple register even when all Extract values have destinations.
	if fn, ok := call.Call.Value.(*ssa.Function); ok {
		if _, ok := staticDirectAdapter(fn, pfn.functions.source); ok {
			return nil
		}
	}
	nres := callResultCount(&call.Call)
	if nres <= 1 {
		return nil
	}
	refs := instr.Referrers()
	dests := make([]register, nres)
	for i := range dests {
		dests[i] = -1
	}
	if refs != nil {
		for _, ref := range *refs {
			ex, ok := ref.(*ssa.Extract)
			if !ok {
				if _, debug := ref.(*ssa.DebugRef); debug {
					continue
				}
				return nil
			}
			if ex.Referrers() != nil && len(*ex.Referrers()) > 0 {
				dests[ex.Index] = descriptionRegister(pfn, ex)
			}
		}
	}
	for _, dest := range dests {
		if dest >= 0 {
			return dests
		}
	}
	return nil
}

func bindRuntimeRegisters(d *typedInstruction) {
	// Keep runtime tables independent so logical register rewrites cannot
	// change already-bound executors or diagnostic metadata.
	d.RuntimeResult = d.Result
	d.RuntimeArgs = append([]register(nil), d.Args...)
	d.RuntimeBound = true
	if phi, ok := d.Aux.(phiAux); ok {
		phi.RuntimeResults = append([]register(nil), phi.Results...)
		phi.RuntimeEdges = make([][]register, len(phi.Edges))
		for i := range phi.Edges {
			phi.RuntimeEdges[i] = append([]register(nil), phi.Edges[i]...)
		}
		d.Aux = phi
	}
	if ret, ok := d.Aux.(returnAux); ok {
		ret.RuntimeResults = append([]register(nil), d.Args...)
		d.Aux = ret
	}
	if panicAux, ok := d.Aux.(panicAux); ok && len(d.Args) > 0 {
		panicAux.RuntimeValue = d.Args[0]
		d.Aux = panicAux
	}
	if send, ok := d.Aux.(sendAux); ok && len(d.Args) >= 2 {
		send.RuntimeChan, send.RuntimeValue = d.Args[0], d.Args[1]
		d.Aux = send
	}
	if store, ok := d.Aux.(storeAux); ok && len(d.Args) >= 2 {
		store.RuntimeAddress, store.RuntimeValue = d.Args[0], d.Args[1]
		d.Aux = store
	}
	if field, ok := d.Aux.(fieldAux); ok && len(d.Args) > 0 {
		field.RuntimeSource = d.Args[0]
		d.Aux = field
	}
	if lookup, ok := d.Aux.(lookupAux); ok && len(d.Args) >= 2 {
		lookup.RuntimeSource, lookup.RuntimeKey = d.Args[0], d.Args[1]
		d.Aux = lookup
	}
	if index, ok := d.Aux.(indexAux); ok && len(d.Args) >= 2 {
		index.RuntimeSource, index.RuntimeIndex = d.Args[0], d.Args[1]
		d.Aux = index
	}
	if slice, ok := d.Aux.(sliceAux); ok {
		slice.RuntimeSource = -1
		slice.RuntimeLow, slice.RuntimeHigh, slice.RuntimeMax = -1, -1, -1
		if len(d.Args) > 0 {
			slice.RuntimeSource = d.Args[0]
		}
		pos := 1
		if slice.Low && pos < len(d.Args) {
			slice.RuntimeLow = d.Args[pos]
			pos++
		}
		if slice.High && pos < len(d.Args) {
			slice.RuntimeHigh = d.Args[pos]
			pos++
		}
		if slice.Max && pos < len(d.Args) {
			slice.RuntimeMax = d.Args[pos]
		}
		d.Aux = slice
	}
	if assert, ok := d.Aux.(typeAssertAux); ok && len(d.Args) > 0 {
		assert.RuntimeSource = d.Args[0]
		d.Aux = assert
	}
	if conversion, ok := d.Aux.(conversionAux); ok && len(d.Args) > 0 {
		conversion.RuntimeSource = d.Args[0]
		d.Aux = conversion
	}
	bind := func(aux callAux) callAux {
		aux.runtime = callRuntimeRegisters{
			DeferStack:     aux.DeferStack,
			Target:         aux.Target,
			Arguments:      append([]register(nil), aux.Arguments...),
			ExtractResults: append([]register(nil), aux.ExtractResults...),
		}
		return aux
	}
	switch aux := d.Aux.(type) {
	case callAux:
		d.Aux = bind(aux)
	case directCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	case externalCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	case dynamicCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	case closureCallAux:
		aux.callAux = bind(aux.callAux)
		aux.runtime.Arguments = append(aux.runtime.Arguments, aux.Bindings...)
		d.Aux = aux
	case invokeCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	case builtinCallAux:
		aux.Runtime = builtinRuntimeRegisters{
			Arguments: append([]register(nil), aux.Arguments...),
			Result:    d.Result,
			Bound:     true,
		}
		d.Aux = aux
	case bodyCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	}
}

func describeInstruction(pfn *compileFunction, instr ssa.Instruction, operands []*ssa.Value, elidedResults []register) typedInstruction {
	d := typedInstruction{Result: -1, RuntimeResult: -1}
	if instr != nil && instr.Block() != nil && pfn.Fn != nil {
		if pfn.fn != nil {
			d.Source.Function = pfn.fn.metadata.name
		}
		if d.Source.Function == "" {
			d.Source.Function = pfn.Fn.String()
		}
		if ref, ok := instr.(*ssa.DebugRef); ok {
			if ref.Expr != nil {
				d.Source.Position = ref.Expr.Pos()
			}
		} else {
			d.Source.Position = instr.Pos()
		}
	}
	for _, operand := range operands {
		if operand != nil {
			r := descriptionRegister(pfn, *operand)
			kind := obj.OperandRegister
			switch (*operand).(type) {
			case nil:
				kind = obj.OperandAbsent
			case *ssa.Function:
				kind = obj.OperandFunction
			case *ssa.Builtin:
				kind = obj.OperandBuiltin
			default:
				if r < 0 {
					kind = obj.OperandUnallocated
				}
			}
			d.Args = append(d.Args, r)
			d.ArgKinds = append(d.ArgKinds, kind)
		}
	}
	if v, ok := instr.(ssa.Value); ok {
		d.Result = descriptionRegister(pfn, v)
		d.RuntimeResult = d.Result
	}
	switch v := instr.(type) {
	case *ssa.BinOp:
		d.Op = obj.OpBinOp
		aux := binaryOpAux{Op: v.Op, Type: pfn.fn.Interp.preToType(v.X.Type()), RightType: pfn.fn.Interp.preToType(v.Y.Type())}
		for j, operand := range []ssa.Value{v.X, v.Y} {
			k, v := descriptionOperand(pfn, operand)
			if k == kindConst {
				aux.Constant[j] = true
				aux.Values[j] = v
			}
		}
		d.Aux = aux
	case *ssa.UnOp:
		d.Op = obj.OpUnOp
		aux := unaryOpAux{Op: v.Op, CommaOk: v.CommaOk, Type: pfn.fn.Interp.preToType(v.X.Type())}
		k, value := descriptionOperand(pfn, v.X)
		aux.Constant, aux.Global = k == kindConst, k == kindGlobal
		if aux.Constant || aux.Global {
			aux.Value = value
		}
		d.Aux = aux
	case *ssa.Phi:
		d.Op = obj.OpPhi
		aux := phiAux{}
		if block := v.Block(); block != nil {
			aux.Preds = make([]int32, len(block.Preds))
			for i, pred := range block.Preds {
				aux.Preds[i] = int32(pred.Index)
			}
			for _, instr := range block.Instrs {
				phi, ok := instr.(*ssa.Phi)
				if !ok {
					break
				}
				aux.Results = append(aux.Results, descriptionRegister(pfn, phi))
				edges := make([]register, len(phi.Edges))
				for i, edge := range phi.Edges {
					edges[i] = descriptionRegister(pfn, edge)
				}
				aux.Edges = append(aux.Edges, edges)
			}
		}
		d.Aux = aux
	case *ssa.MakeClosure:
		d.Op = obj.OpMakeClosure
		fn := v.Fn.(*ssa.Function)
		signature := pfn.fn.Interp.preToType(fn.Type())
		bindings := make([]register, len(v.Bindings))
		for i, binding := range v.Bindings {
			bindings[i] = descriptionRegister(pfn, binding)
		}
		d.Aux = closureAux{Body: pfn.functions.functionBinding(fn), Signature: signature, Bindings: bindings}
	case *ssa.Call:
		d.Op = obj.OpCall
		if elidedResults != nil {
			d.Result = -1
		}
		d.Aux = describeCall(pfn, &v.Call, elidedResults, nil)
	case *ssa.Go:
		d.Op = obj.OpGo
		d.Aux = describeCall(pfn, &v.Call, nil, nil)
	case *ssa.Defer:
		d.Op = obj.OpDefer
		d.Aux = describeCall(pfn, &v.Call, nil, v.DeferStack)
	case *ssa.ChangeType:
		d.Op = obj.OpChangeType
		d.Aux = describeConversion(pfn, v.X, v.Type())
	case *ssa.Convert:
		d.Op = obj.OpConvert
		d.Aux = describeConversion(pfn, v.X, v.Type())
	case *ssa.ChangeInterface:
		d.Op = obj.OpChangeInterface
		d.Aux = describeConversion(pfn, v.X, v.Type())
	case *ssa.MakeInterface:
		d.Op = obj.OpMakeInterface
		d.Aux = describeConversion(pfn, v.X, v.Type())
	case *ssa.SliceToArrayPointer:
		d.Op = obj.OpSliceToArrayPointer
		d.Aux = describeConversion(pfn, v.X, v.Type())
	case *ssa.Alloc:
		d.Op = obj.OpAlloc
		d.Aux = creationAux{Target: pfn.fn.Interp.preToType(v.Type()), Heap: v.Heap}
	case *ssa.MakeSlice:
		d.Op = obj.OpMakeSlice
		d.Aux = creationAux{Target: pfn.fn.Interp.preToType(v.Type())}
	case *ssa.MakeMap:
		d.Op = obj.OpMakeMap
		d.Aux = creationAux{Target: pfn.fn.Interp.preToType(v.Type())}
	case *ssa.MakeChan:
		d.Op = obj.OpMakeChan
		d.Aux = creationAux{Target: pfn.fn.Interp.preToType(v.Type())}
	case *ssa.Field:
		d.Op = obj.OpField
		d.Aux = describeField(pfn, v.X, v.Field)
	case *ssa.FieldAddr:
		d.Op = obj.OpFieldAddr
		aux := describeField(pfn, v.X, v.Field)
		if pfn.fn.Interp.config.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0 && pfn.fn.Interp.config.Mode&EnableCachedReg != 0 {
			aux.ReceiverCache, aux.Cached = pfn.fieldAddrCache[v]
		}
		d.Aux = aux
	case *ssa.Lookup:
		d.Op = obj.OpLookup
		source := pfn.fn.Interp.preToType(v.X.Type())
		aux := lookupAux{Source: source, CommaOk: v.CommaOk}
		if source.Kind() == reflect.Map {
			aux.Key, aux.Element = source.Key(), source.Elem()
		} else {
			aux.Key, aux.Element = pfn.fn.Interp.preToType(v.Index.Type()), reflect.TypeOf(byte(0))
		}
		d.Aux = aux
	case *ssa.Index:
		d.Op = obj.OpIndex
		d.Aux = indexAux{Source: pfn.fn.Interp.preToType(v.X.Type()), Target: pfn.fn.Interp.preToType(v.Type())}
	case *ssa.IndexAddr:
		d.Op = obj.OpIndexAddr
		d.Aux = indexAux{Source: pfn.fn.Interp.preToType(v.X.Type()), Target: pfn.fn.Interp.preToType(v.Type())}
	case *ssa.Slice:
		d.Op = obj.OpSlice
		_, allocation := v.X.(*ssa.Alloc)
		d.Aux = sliceAux{Source: pfn.fn.Interp.preToType(v.X.Type()), Target: pfn.fn.Interp.preToType(v.Type()), Low: v.Low != nil, High: v.High != nil, Max: v.Max != nil, MakeSliceCheck: allocation}
	case *ssa.Range:
		d.Op = obj.OpRange
		source := pfn.fn.Interp.preToType(v.X.Type())
		aux := rangeAux{Source: source}
		if source.Kind() == reflect.Map {
			aux.Key, aux.Element = source.Key(), source.Elem()
		} else {
			aux.Key, aux.Element = reflect.TypeOf(int(0)), reflect.TypeOf(rune(0))
		}
		d.Aux = aux
	case *ssa.Select:
		d.Op = obj.OpSelect
		aux := selectAux{Blocking: v.Blocking, States: make([]selectStateAux, len(v.States))}
		for i, state := range v.States {
			chanType := pfn.fn.Interp.preToType(state.Chan.Type())
			dir := reflect.SelectRecv
			if state.Dir == types.SendOnly {
				dir = reflect.SelectSend
			}
			var sendType reflect.Type
			if state.Send != nil {
				sendType = pfn.fn.Interp.preToType(state.Send.Type())
			}
			aux.States[i] = selectStateAux{Chan: chanType, Send: sendType, Dir: dir}
		}
		d.Aux = aux
	case *ssa.Send:
		d.Op = obj.OpSend
		d.Aux = sendAux{Chan: pfn.fn.Interp.preToType(v.Chan.Type()), Value: pfn.fn.Interp.preToType(v.X.Type())}
	case *ssa.Store:
		d.Op = obj.OpStore
		d.Aux = storeAux{Address: pfn.fn.Interp.preToType(v.Addr.Type()), Value: pfn.fn.Interp.preToType(v.Val.Type())}
	case *ssa.MapUpdate:
		d.Op = obj.OpMapUpdate
		d.Aux = mapUpdateAux{Map: pfn.fn.Interp.preToType(v.Map.Type()), Key: pfn.fn.Interp.preToType(v.Key.Type()), Value: pfn.fn.Interp.preToType(v.Value.Type())}
	case *ssa.Panic:
		d.Op = obj.OpPanic
		d.Aux = panicAux{Value: pfn.fn.Interp.preToType(v.X.Type())}
	case *ssa.TypeAssert:
		d.Op = obj.OpTypeAssert
		d.Aux = typeAssertAux{
			AssertedType: v.AssertedType,
			Source:       pfn.fn.Interp.preToType(v.X.Type()),
			Target:       pfn.fn.Interp.preToType(v.AssertedType),
			CommaOk:      v.CommaOk,
		}
	case *ssa.Extract:
		d.Op = obj.OpExtract
		d.Aux = extractAux{Index: v.Index}
	case *ssa.Next:
		d.Op = obj.OpNext
		d.Aux = nextAux{IsString: v.IsString}
	case *ssa.Return:
		d.Op = obj.OpReturn
		d.Aux = returnAux{Results: len(v.Results)}
	case *ssa.If:
		d.Op = obj.OpIf
		aux := ifAux{}
		if c, ok := v.Cond.(*ssa.Const); ok {
			aux.Constant, aux.Condition = true, constant.BoolVal(c.Value)
		}
		_, aux.BasicBool = v.Cond.Type().(*types.Basic)
		if block := v.Block(); block != nil && len(block.Succs) >= 2 {
			aux.Targets = [2]int32{int32(block.Succs[0].Index), int32(block.Succs[1].Index)}
		}
		d.Aux = aux
	case *ssa.Jump:
		d.Op = obj.OpJump
		aux := jumpAux{}
		if block := v.Block(); block != nil && len(block.Succs) >= 1 {
			aux.Target = int32(block.Succs[0].Index)
		}
		d.Aux = aux
	case *ssa.RunDefers:
		d.Op = obj.OpRunDefers
	case *ssa.DebugRef:
		d.Op = obj.OpDebugRef
		var pos token.Pos
		if v.Expr != nil {
			pos = v.Expr.Pos()
		}
		d.Aux = instructionDebugRefAux{Pos: pos, Object: v.Object(), Expr: v.Expr, IsAddr: v.IsAddr}
	}
	d.Source.Opcode = uint16(d.Op)
	return d
}

func describeCallSite(pfn *compileFunction, call *ssa.CallCommon) callSiteAux {
	aux := callSiteAux{DeferStack: -1, Kind: callDynamic, Target: descriptionRegister(pfn, call.Value), Arguments: make([]register, len(call.Args))}
	for i, arg := range call.Args {
		aux.Arguments[i] = descriptionRegister(pfn, arg)
	}
	if builtin, ok := call.Value.(*ssa.Builtin); ok {
		aux.Kind, aux.Name = callBuiltin, builtin.Name()
		return aux
	}
	sig := call.Signature()
	if !call.IsInvoke() && sig.Recv() != nil {
		sig = wrapMethodType(sig)
	}
	aux.Signature = pfn.fn.Interp.preToType(sig)
	if call.IsInvoke() {
		aux.Kind, aux.Name = callInvoke, call.Method.Id()
	} else if _, ok := call.Value.(*ssa.Function); ok {
		aux.Kind = callStatic
	}
	return aux
}

// describeCall records runtime targets and dynamic function-value registers.
// Builtin argument layout and unsafe constants are computed independently here.
func describeCall(pfn *compileFunction, call *ssa.CallCommon, dests []register, deferStack ssa.Value) instructionAux {
	base := callAux{callSiteAux: describeCallSite(pfn, call), ExtractResults: dests}
	if deferStack != nil {
		base.DeferStack = descriptionRegister(pfn, deferStack)
		if base.DeferStack < 0 {
			// Preserve incomplete metadata for diagnostics; execution rejects it.
			return base
		}
	}
	if closure, ok := call.Value.(*ssa.MakeClosure); ok {
		body := pfn.functions.functionBinding(closure.Fn.(*ssa.Function))
		bindings := make([]register, len(closure.Bindings))
		for n, value := range closure.Bindings {
			bindings[n] = descriptionRegister(pfn, value)
			if bindings[n] < 0 {
				return base
			}
		}
		if body == nil {
			return base
		}
		return closureCallAux{callAux: base, Body: body, Bindings: bindings}
	}
	if base.Kind == callInvoke && base.Target >= 0 {
		return invokeCallAux{callAux: base, Method: call.Method.Name()}
	}
	if base.Kind == callBuiltin {
		name := call.Value.(*ssa.Builtin).Name()
		aux := builtinCallAux{callAux: base, InterfaceArgs: builtinInterfaceArgs(pfn.fn.Interp, name, call.Args)}
		switch name {
		case "Sizeof", "Alignof":
			typ := call.Args[0].Type()
			if len(call.Args) == 2 {
				// unsaferewrite.Rewrite carries the operand type in a typed pointer.
				typ = typ.Underlying().(*types.Pointer).Elem()
			}
			if name == "Sizeof" {
				aux.Constant = uintptr(pfn.functions.source.sizes.Sizeof(typ))
			} else {
				aux.Constant = uintptr(pfn.functions.source.sizes.Alignof(typ))
			}
		case "Offsetof":
			var offset int64
			if len(call.Args) > 1 {
				// unsaferewrite.Rewrite carries the struct type and field-index path.
				typ := call.Args[0].Type().Underlying().(*types.Pointer).Elem()
				for _, arg := range call.Args[1:] {
					index, _ := constant.Int64Val(arg.(*ssa.Const).Value)
					st := typ.Underlying().(*types.Struct)
					offset += structOffsetsof(pfn.functions.source.sizes, st)[int(index)]
					typ = st.Field(int(index)).Type()
				}
			} else {
				var err error
				offset, err = builtinOffsetof(pfn.functions.source, call.Pos(), call.Args)
				if err != nil {
					aux.Error = err.Error()
				}
			}
			aux.Constant = uintptr(offset)
		}
		return aux
	}
	if base.Kind == callDynamic && base.Target >= 0 {
		return dynamicCallAux{callAux: base}
	}
	if base.Kind != callStatic {
		return base
	}
	fn := call.Value.(*ssa.Function)
	if adapter, ok := staticDirectAdapter(fn, pfn.functions.source); ok {
		return directCallAux{callAux: base, Adapter: adapter}
	}

	if fn.Blocks != nil {
		if body := pfn.functions.functionBinding(fn); body != nil {
			return bodyCallAux{callAux: base, Body: body}
		}
	} else if kind, value := descriptionOperand(pfn, fn); kind == kindFunction && value != nil {
		external := reflect.ValueOf(value)
		if external.Kind() == reflect.Func {
			return externalCallAux{callAux: base, External: external}
		}
	}
	return base
}

func describeField(pfn *compileFunction, source ssa.Value, index int) fieldAux {
	typ := pfn.fn.Interp.preToType(source.Type())
	record := typ
	if record.Kind() == reflect.Pointer {
		record = record.Elem()
	}
	field := record.Field(index)
	return fieldAux{Index: index, Source: typ, Field: field.Type, Offset: field.Offset}
}

func describeConversion(pfn *compileFunction, source ssa.Value, target types.Type) conversionAux {
	return conversionAux{
		Source: pfn.fn.Interp.preToType(source.Type()),
		Target: pfn.fn.Interp.preToType(target),
	}
}

func describeNumericBinding(p *compileFunction) numericBindingInput {
	input := numericBindingInput{
		types:      numericRegisterTypes(p),
		results:    numericResultTypes(p),
		boundaries: make([]numericBoundary, len(p.fn.Code)),
	}
	for pc := range p.fn.Code {
		if numericNeedsHostBoundary(&p.fn.Code[pc]) {
			input.boundaries[pc].reads, input.boundaries[pc].writes = numericHostRegisters(p, pc, &p.fn.Code[pc])
		}
	}
	return input
}

// numericRegisterTypes is the SSA boundary for the raw numeric layout.
func numericRegisterTypes(p *compileFunction) map[register]reflect.Type {
	out := make(map[register]reflect.Type)
	for v, index := range p.index {
		if v == nil {
			continue
		}
		if _, ok := v.Type().Underlying().(*types.Basic); !ok {
			continue
		}
		out[register(index&0xffffff)] = p.fn.Interp.preToType(v.Type())
	}
	for j := 0; j < p.fn.nres; j++ {
		out[register(j)] = p.fn.Interp.preToType(p.Fn.Signature.Results().At(j).Type())
	}
	return out
}

// Skip boundaries only when the numeric binder guarantees native execution.
// RuntimeBound selects register numbering independently of executor support.
func numericNeedsHostBoundary(d *typedInstruction) bool {
	switch d.Op {
	case obj.OpBinOp:
		a, ok := d.Aux.(binaryOpAux)
		return !ok || !numericType(a.Type) || bindNumericOperation(d) == nil
	case obj.OpUnOp:
		a, ok := d.Aux.(unaryOpAux)
		if !ok {
			return true
		}
		if a.Op == token.MUL && a.Type != nil && a.Type.Kind() == reflect.Ptr && numericType(a.Type.Elem()) {
			return false
		}
		return !numericType(a.Type) || bindNumericOperation(d) == nil
	case obj.OpReturn, obj.OpJump, obj.OpIf:
		return false
	default:
		return true
	}
}

// numericHostRegisters resolves host boundaries while SSA operands are available.
func numericHostRegisters(p *compileFunction, pc int, d *typedInstruction) (reads, writes []register) {
	seen := make(map[register]bool)
	var add func(ssa.Value)
	add = func(v ssa.Value) {
		if v == nil {
			return
		}
		if closure, ok := v.(*ssa.MakeClosure); ok {
			for _, binding := range closure.Bindings {
				add(binding)
			}
		}
		if index, ok := p.index[v]; ok {
			r := register(index & 0xffffff)
			if !seen[r] {
				reads = append(reads, r)
				seen[r] = true
			}
		}
	}
	if pc < len(p.ssaInstrs) && p.ssaInstrs[pc] != nil {
		for _, operand := range p.ssaInstrs[pc].Operands(nil) {
			if operand != nil {
				add(*operand)
			}
		}
	}
	result := d.Result
	if d.RuntimeBound {
		result = d.RuntimeResult
	}
	if result >= 0 {
		writes = append(writes, result)
	}
	var call *callAux
	switch aux := d.Aux.(type) {
	case callAux:
		call = &aux
	case bodyCallAux:
		call = &aux.callAux
	case builtinCallAux:
		call = &aux.callAux
	case invokeCallAux:
		call = &aux.callAux
	case closureCallAux:
		call = &aux.callAux
	case dynamicCallAux:
		call = &aux.callAux
	case externalCallAux:
		call = &aux.callAux
	case directCallAux:
		call = &aux.callAux
	}
	if call != nil {
		r := call.ExtractResults
		if d.RuntimeBound {
			r = call.runtime.ExtractResults
		}
		writes = append(writes, r...)
	}
	if phi, ok := d.Aux.(phiAux); ok {
		results, edges := phi.Results, phi.Edges
		if d.RuntimeBound {
			results, edges = phi.RuntimeResults, phi.RuntimeEdges
		}
		writes = append(writes, results...)
		for _, edge := range edges {
			reads = append(reads, edge...)
		}
	}
	return
}

func numericResultTypes(p *compileFunction) []reflect.Type {
	result := make([]reflect.Type, p.fn.nres)
	for j := range result {
		result[j] = p.fn.Interp.preToType(p.Fn.Signature.Results().At(j).Type())
	}
	return result
}

// finishDispatch keeps SSA input capture on the compiler side of the boundary.
func finishDispatch(p *compileFunction) {
	if p.fn.Interp.config.Mode&EnableBytecodeDispatch == 0 {
		return
	}
	bindDispatch(p.fn, p.functions.source.debugFunc)
	if numericBindingEnabled(p.fn) {
		input := describeNumericBinding(p)
		p.fn.export.numeric = &input
		bindNumericPlan(p.fn, input)
	}
}

func bytecodeHostFromLoader(loader Loader) bytecodeHost {
	host := bytecodeHost{
		lookup:    loader,
		installed: func(path string) (hostPackageBindings, bool) { return lookupHostPackage(loader, path) },
	}
	if converter, ok := loader.(interface{ ToType(reflect.Type) types.Type }); ok {
		host.toType = converter.ToType
	}
	return host
}

// BytecodeLoadOptions overrides the Context defaults when linking a program.
type BytecodeLoadOptions struct {
	// Config supplies execution settings. Nil uses the Context defaults.
	Config *InterpConfig
	// Externals maps qualified symbol names to reflect.Value overrides.
	// Nil uses the Context's external registry.
	Externals *sync.Map
}

// LoadBytecode reads and links a program. Call RunInit before running its entry
// points. Set validate to false only for trusted artifacts.
func (ctx *Context) LoadBytecode(r io.Reader, validate bool) (*Interp, error) {
	b, err := ReadBytecode(r, validate)
	if err != nil {
		return nil, err
	}
	return ctx.LinkBytecode(b, nil)
}

// LinkBytecode links a decoded program without running package initialization.
// Source tracing, evaluation and function hooks require source compilation.
// A nil options pointer uses the Context defaults.
func (ctx *Context) LinkBytecode(b *Bytecode, options *BytecodeLoadOptions) (*Interp, error) {
	if ctx == nil {
		return nil, fmt.Errorf("ixgo bytecode: nil context")
	}
	if ctx.evalMode || ctx.evalCallFn != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil {
		return nil, fmt.Errorf("ixgo bytecode: tracing, eval and execution hooks require source compilation")
	}
	var config *InterpConfig
	overrides := &ctx.override
	if options != nil {
		config = options.Config
		if options.Externals != nil {
			overrides = options.Externals
		}
	}
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	loader := ctx.Loader
	opts := bytecodeLinkOptions{
		settings:  ctx.runtimeConfig(config),
		host:      bytecodeHostFromLoader(loader),
		overrides: overrides,
		debug:     ctx.debugFunc,
		importHostPackage: func(path string) error {
			if !reg.HasPackage(path) {
				return nil
			}
			_, err := loader.Import(path)
			return err
		},
	}
	if checker := ctx.MethodChecker; checker != nil {
		opts.methodChecker = func(fset *token.FileSet, packages map[string]*types.Package) func(reflect.Type, reflectx.Method) bool {
			prog := ssa.NewProgram(fset, 0)
			// API shells supply method metadata without building executable SSA blocks.
			for _, pkg := range packages {
				prog.CreatePackage(pkg, nil, nil, true)
			}
			return checker(ctx, prog)
		}
	}
	return linkBytecode(b, opts)
}

func captureBytecodeExport(p *compileFunction, namedResults []register, injectReturns []int) {
	f := p.fn
	if f.Interp.config.Mode&EnableBytecodeDispatch == 0 {
		return
	}
	f.export.namedResults = namedResults
	f.export.injectReturns = injectReturns
	for v, encoded := range p.index {
		r := register(encoded & 0xffffff)
		var sym bytecodeStaticSymbol
		switch v := v.(type) {
		case *ssa.Function:
			if v.Blocks != nil || f.stack[r] == nil {
				continue
			}
			sym.symbol, sym.name = v.String(), v.Name()
			if v.Pkg != nil {
				sym.pkg = v.Pkg.Pkg.Path()
			}
			if recv := v.Signature.Recv(); recv != nil {
				sym.receiver = recv.Type()
			}
		case *ssa.Global:
			sym.symbol, sym.global = v.String(), true
		default:
			continue
		}
		if f.export.statics == nil {
			f.export.statics = make(map[register]bytecodeStaticSymbol)
		}
		f.export.statics[r] = sym
	}
}

func (c *Compiler) captureBytecodeSnapshot(i *Interp) {
	ctx := c.ctx
	i.exportRestricted = i.config.Mode&EnableTracing != 0 || i.config.ExecutionTracker != nil ||
		ctx.evalMode || ctx.evalCallFn != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil
	if i.exportRestricted {
		return
	}
	h := &i.exportHost
	h.scopes = make(map[string]*types.Scope)
	h.globals = make(map[bytecodeGlobalKey]string)
	h.globalTypes = make(map[string]reflect.Type)
	h.globalBindings = make(map[string]string)
	h.funcs = make(map[bytecodeFunctionKey]string)
	for _, pkg := range ctx.Loader.Packages() {
		path := pkg.Path()
		h.scopes[path] = pkg.Scope()
		if host, ok := ctx.Loader.Installed(path); ok {
			for name, v := range host.Vars {
				if v.Kind() == reflect.Ptr {
					symbol := path + "." + name
					key := bytecodeGlobalStorage(v)
					if old := h.globals[key]; old == "" || symbol < old {
						h.globals[key] = symbol
					}
					h.globalTypes[symbol] = v.Type().Elem()
				}
			}
			for name, v := range host.Funcs {
				rememberBytecodeSymbol(h.funcs, path+"."+name, v)
			}
		}
	}
	recordExternal := func(k, v any) bool {
		if value, ok := v.(reflect.Value); ok {
			rememberBytecodeSymbol(h.funcs, k.(string), value)
		}
		return true
	}
	ctx.override.Range(recordExternal)
	rangeRegisteredExternals(func(name string, v reflect.Value) {
		rememberBytecodeSymbol(h.funcs, name, v)
	})
	h.adapters = make(map[bytecodeFunctionKey]string)
	rangeDirectCallBindings(func(name string, adapter DirectCallAdapter) {
		rememberBytecodeSymbol(h.adapters, name, reflect.ValueOf(adapter))
	})
	for name, value := range i.globals {
		if ext, ok := findExternValue(&ctx.override, name); ok && ext.Kind() == reflect.Ptr && bytecodeGlobalStorage(ext) == bytecodeGlobalStorage(reflect.ValueOf(value)) {
			h.globalBindings[name] = ""
		}
	}
	for _, pkg := range ctx.pkgs {
		for _, link := range pkg.Links {
			name := link.PkgPath + "." + link.Name
			target := &link.Linkname
			switch link.Kind {
			case ast.Var:
				if value, ok := i.globals[name]; ok {
					if ext, ok := findExternVar(&ctx.override, ctx.Loader, target.PkgPath, target.Name); ok && ext.Kind() == reflect.Ptr && bytecodeGlobalStorage(ext) == bytecodeGlobalStorage(reflect.ValueOf(value)) {
						h.globalBindings[name] = target.PkgPath + "." + target.Name
					}
				}
			case ast.Fun:
				if bound, ok := findExternValue(&ctx.override, name); ok {
					if ext, ok := findExternLinkFunc(&ctx.override, ctx.Loader, target); ok {
						key, valid := bytecodeFuncKey(ext)
						actual, bound := bytecodeFuncKey(bound)
						if valid && bound && key.pointer == actual.pointer && key.env == actual.env {
							if h.functionLinks == nil {
								h.functionLinks = make(map[string]load.Linkname)
							}
							h.functionLinks[name] = *target
						}
					}
				}
			}
		}
	}
}

func (c *Compiler) bindBytecodeMembers(i *Interp, packages []*ssa.Package) {
	for fn, r := range c.funcs {
		if r != nil && fn.Pkg != nil {
			r.fn.export.pkg = fn.Pkg.Pkg.Path()
			if fn.Pkg.Func(fn.Name()) == fn {
				r.fn.export.member = fn.Name()
			}
		}
	}
	for _, pkg := range packages {
		init := pkg.Func("init")
		host := init == nil || init.Blocks == nil
		path := pkg.Pkg.Path()
		i.exportPackages = append(i.exportPackages, bc.Package{path, pkg.Pkg.Name(), host})
		if host {
			continue
		}
		for name, m := range pkg.Members {
			switch m := m.(type) {
			case *ssa.Global:
				i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberGlobal, deref(m.Type()), ""})
			case *ssa.NamedConst:
				i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberConstant, m.Type(), m.Value.Value.ExactString()})
			case *ssa.Type:
				if !hasTypeParam(m.Type()) && bc.RuntimeType(m.Type()) {
					i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberType, m.Type(), ""})
				}
			}
		}
	}
}

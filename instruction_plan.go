//go:build instruction

package ixgo

import (
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/ssa"
)

// planInstructionLayout reserves frame slots directly from SSA. It does not
// build stack instructions or depend on their elision decisions.
func planInstructionLayout(pfn *function, visit *visitor) {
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
			case *ssa.Call:
				if builtin, ok := v.Call.Value.(*ssa.Builtin); ok && builtin.Name() == "ssa:deferstack" {
					pfn.hasDeferStack = true
				}
			case *ssa.RunDefers:
				pfn.hasRunDefers = true
			case *ssa.FieldAddr:
				if pfn.Interp.ctx.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0 && pfn.Interp.ctx.Mode&EnableCachedReg != 0 {
					if pfn.fieldAddrCache == nil {
						pfn.fieldAddrCache = make(map[*ssa.FieldAddr]obj.Register)
					}
					pfn.fieldAddrCache[v] = pfn.newCacheReg()
				}
			case *ssa.Defer:
				if v.DeferStack != nil {
					pfn.hasDeferStack = true
					owner := deferStackOwner(pfn.Fn)
					if owner == nil {
						panic("range-over-func defer has no enclosing source function")
					}
					if body := pfn.Interp.funcs[owner]; body != nil {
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

func compileInstruction(pfn *function, instr ssa.Instruction) (typedInstruction, func(*frame)) {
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
		if fn, ok := call.Call.Value.(*ssa.Function); ok && skipMissingInit(pfn.Interp, fn) {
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
	var dests []obj.Register
	if call, ok := instr.(*ssa.Call); ok {
		dests = describeCallResults(pfn, call)
	}
	d := describeInstruction(pfn, instr, operands, dests)
	bindRuntimeRegisters(&d)
	execute := bindInstruction(pfn.Interp, d)
	if execute == nil {
		panic(fmt.Errorf("instruction backend: unsupported %T: %s", instr, instr))
	}
	return d, execute
}

func descriptionRegister(pfn *function, v ssa.Value) obj.Register {
	if v == nil {
		return -1
	}
	if _, allocated := pfn.index[v]; !allocated {
		return -1
	}
	if pfn.descriptionIndex == nil {
		pfn.descriptionIndex = make(map[ssa.Value]obj.Register, len(pfn.index))
	}
	if encoded, ok := pfn.descriptionIndex[v]; ok {
		return encoded
	}
	encoded := pfn.index[v]
	reg := obj.Register(encoded & 0xffffff)
	pfn.descriptionIndex[v] = reg
	return reg
}

// descriptionOperand reads metadata without changing the register map or the
// stack template. Static operands are resolved from SSA values directly.
func descriptionOperand(pfn *function, v ssa.Value) (kind, value) {
	encoded, ok := pfn.index[v]
	if !ok {
		return kindInvalid, nil
	}
	k := kind(encoded >> 30)
	if k == kindConst || k == kindGlobal {
		value, ok := staticToValue(pfn.Interp, v)
		if !ok {
			return kindInvalid, nil
		}
		return k, value
	}
	r := obj.Register(encoded & 0xffffff)
	if int(r) >= len(pfn.stack) {
		return kindInvalid, nil
	}
	return k, pfn.stack[r]
}

// describeCallResults independently plans tuple-result destinations for bytecode.
// It reads SSA referrers and the description register plan without changing stack lowering state.
func describeCallResults(pfn *function, instr ssa.Value) []obj.Register {
	call, ok := instr.(*ssa.Call)
	if !ok {
		return nil
	}
	// Direct adapters write one complete result value through DirectCallContext.
	// Keep their tuple register even when all Extract values have destinations.
	if fn, ok := call.Call.Value.(*ssa.Function); ok {
		if _, ok := staticDirectAdapter(pfn.Interp, fn); ok {
			return nil
		}
	}
	nres := callResultCount(&call.Call)
	if nres <= 1 {
		return nil
	}
	refs := instr.Referrers()
	dests := make([]obj.Register, nres)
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
	d.RuntimeArgs = append([]obj.Register(nil), d.Args...)
	d.RuntimeBound = true
	if phi, ok := d.Aux.(phiAux); ok {
		phi.RuntimeResults = append([]obj.Register(nil), phi.Results...)
		phi.RuntimeEdges = make([][]obj.Register, len(phi.Edges))
		for i := range phi.Edges {
			phi.RuntimeEdges[i] = append([]obj.Register(nil), phi.Edges[i]...)
		}
		d.Aux = phi
	}
	if ret, ok := d.Aux.(returnAux); ok {
		ret.RuntimeResults = append([]obj.Register(nil), d.Args...)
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
			Arguments:      append([]obj.Register(nil), aux.Arguments...),
			ExtractResults: append([]obj.Register(nil), aux.ExtractResults...),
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
			Arguments: append([]obj.Register(nil), aux.Arguments...),
			Result:    d.Result,
			Bound:     true,
		}
		d.Aux = aux
	case bodyCallAux:
		aux.callAux = bind(aux.callAux)
		d.Aux = aux
	}
}

func describeInstruction(pfn *function, instr ssa.Instruction, operands []*ssa.Value, elidedResults []obj.Register) typedInstruction {
	d := typedInstruction{Result: -1, RuntimeResult: -1}
	if instr != nil && instr.Block() != nil && pfn.Fn != nil {
		if pfn.funcName == "" {
			pfn.funcName = pfn.Fn.String()
		}
		d.Source.Function = pfn.funcName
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
		aux := binaryOpAux{Op: v.Op, Type: pfn.Interp.preToType(v.X.Type()), RightType: pfn.Interp.preToType(v.Y.Type())}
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
		aux := unaryOpAux{Op: v.Op, CommaOk: v.CommaOk, Type: pfn.Interp.preToType(v.X.Type())}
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
				edges := make([]obj.Register, len(phi.Edges))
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
		signature := pfn.Interp.preToType(fn.Type())
		bindings := make([]obj.Register, len(v.Bindings))
		for i, binding := range v.Bindings {
			bindings[i] = descriptionRegister(pfn, binding)
		}
		d.Aux = closureAux{Body: pfn.Interp.funcs[fn], Signature: signature, Bindings: bindings}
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
		d.Aux = creationAux{Target: pfn.Interp.preToType(v.Type()), Heap: v.Heap}
	case *ssa.MakeSlice:
		d.Op = obj.OpMakeSlice
		d.Aux = creationAux{Target: pfn.Interp.preToType(v.Type())}
	case *ssa.MakeMap:
		d.Op = obj.OpMakeMap
		d.Aux = creationAux{Target: pfn.Interp.preToType(v.Type())}
	case *ssa.MakeChan:
		d.Op = obj.OpMakeChan
		d.Aux = creationAux{Target: pfn.Interp.preToType(v.Type())}
	case *ssa.Field:
		d.Op = obj.OpField
		d.Aux = describeField(pfn, v.X, v.Field)
	case *ssa.FieldAddr:
		d.Op = obj.OpFieldAddr
		aux := describeField(pfn, v.X, v.Field)
		if pfn.Interp.ctx.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0 && pfn.Interp.ctx.Mode&EnableCachedReg != 0 {
			aux.ReceiverCache, aux.Cached = pfn.fieldAddrCache[v]
		}
		d.Aux = aux
	case *ssa.Lookup:
		d.Op = obj.OpLookup
		source := pfn.Interp.preToType(v.X.Type())
		aux := lookupAux{Source: source, CommaOk: v.CommaOk}
		if source.Kind() == reflect.Map {
			aux.Key, aux.Element = source.Key(), source.Elem()
		} else {
			aux.Key, aux.Element = pfn.Interp.preToType(v.Index.Type()), reflect.TypeOf(byte(0))
		}
		d.Aux = aux
	case *ssa.Index:
		d.Op = obj.OpIndex
		d.Aux = indexAux{Source: pfn.Interp.preToType(v.X.Type()), Target: pfn.Interp.preToType(v.Type())}
	case *ssa.IndexAddr:
		d.Op = obj.OpIndexAddr
		d.Aux = indexAux{Source: pfn.Interp.preToType(v.X.Type()), Target: pfn.Interp.preToType(v.Type())}
	case *ssa.Slice:
		d.Op = obj.OpSlice
		_, allocation := v.X.(*ssa.Alloc)
		d.Aux = sliceAux{Source: pfn.Interp.preToType(v.X.Type()), Target: pfn.Interp.preToType(v.Type()), Low: v.Low != nil, High: v.High != nil, Max: v.Max != nil, MakeSliceCheck: allocation}
	case *ssa.Range:
		d.Op = obj.OpRange
		source := pfn.Interp.preToType(v.X.Type())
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
			chanType := pfn.Interp.preToType(state.Chan.Type())
			dir := reflect.SelectRecv
			if state.Dir == types.SendOnly {
				dir = reflect.SelectSend
			}
			var sendType reflect.Type
			if state.Send != nil {
				sendType = pfn.Interp.preToType(state.Send.Type())
			}
			aux.States[i] = selectStateAux{Chan: chanType, Send: sendType, Dir: dir}
		}
		d.Aux = aux
	case *ssa.Send:
		d.Op = obj.OpSend
		d.Aux = sendAux{Chan: pfn.Interp.preToType(v.Chan.Type()), Value: pfn.Interp.preToType(v.X.Type())}
	case *ssa.Store:
		d.Op = obj.OpStore
		d.Aux = storeAux{Address: pfn.Interp.preToType(v.Addr.Type()), Value: pfn.Interp.preToType(v.Val.Type())}
	case *ssa.MapUpdate:
		d.Op = obj.OpMapUpdate
		d.Aux = mapUpdateAux{Map: pfn.Interp.preToType(v.Map.Type()), Key: pfn.Interp.preToType(v.Key.Type()), Value: pfn.Interp.preToType(v.Value.Type())}
	case *ssa.Panic:
		d.Op = obj.OpPanic
		d.Aux = panicAux{Value: pfn.Interp.preToType(v.X.Type())}
	case *ssa.TypeAssert:
		d.Op = obj.OpTypeAssert
		d.Aux = typeAssertAux{
			AssertedType: v.AssertedType,
			Source:       pfn.Interp.preToType(v.X.Type()),
			Target:       pfn.Interp.preToType(v.AssertedType),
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

func describeCallSite(pfn *function, call *ssa.CallCommon) callSiteAux {
	aux := callSiteAux{DeferStack: -1, Kind: callDynamic, Target: descriptionRegister(pfn, call.Value), Arguments: make([]obj.Register, len(call.Args))}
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
	aux.Signature = pfn.Interp.preToType(sig)
	if call.IsInvoke() {
		aux.Kind, aux.Name = callInvoke, call.Method.Id()
	} else if _, ok := call.Value.(*ssa.Function); ok {
		aux.Kind = callStatic
	}
	return aux
}

// describeCall records runtime targets and dynamic function-value registers.
// Builtin argument layout and unsafe constants are computed independently here.
func describeCall(pfn *function, call *ssa.CallCommon, dests []obj.Register, deferStack ssa.Value) instructionAux {
	base := callAux{callSiteAux: describeCallSite(pfn, call), ExtractResults: dests}
	if deferStack != nil {
		base.DeferStack = descriptionRegister(pfn, deferStack)
		if base.DeferStack < 0 {
			// Preserve incomplete metadata for diagnostics; execution rejects it.
			return base
		}
	}
	if closure, ok := call.Value.(*ssa.MakeClosure); ok {
		body := pfn.Interp.funcs[closure.Fn.(*ssa.Function)]
		bindings := make([]obj.Register, len(closure.Bindings))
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
		aux := builtinCallAux{callAux: base, InterfaceArgs: builtinInterfaceArgs(pfn.Interp, name, call.Args)}
		switch name {
		case "Sizeof", "Alignof":
			typ := call.Args[0].Type()
			if len(call.Args) == 2 {
				// unsaferewrite.Rewrite carries the operand type in a typed pointer.
				typ = typ.Underlying().(*types.Pointer).Elem()
			}
			if name == "Sizeof" {
				aux.Constant = uintptr(pfn.Interp.ctx.sizes.Sizeof(typ))
			} else {
				aux.Constant = uintptr(pfn.Interp.ctx.sizes.Alignof(typ))
			}
		case "Offsetof":
			var offset int64
			if len(call.Args) > 1 {
				// unsaferewrite.Rewrite carries the struct type and field-index path.
				typ := call.Args[0].Type().Underlying().(*types.Pointer).Elem()
				for _, arg := range call.Args[1:] {
					index, _ := constant.Int64Val(arg.(*ssa.Const).Value)
					st := typ.Underlying().(*types.Struct)
					offset += structOffsetsof(pfn.Interp.ctx.sizes, st)[int(index)]
					typ = st.Field(int(index)).Type()
				}
			} else {
				var err error
				offset, err = builtinOffsetof(pfn.Interp.ctx, call.Pos(), call.Args)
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
	if adapter, ok := staticDirectAdapter(pfn.Interp, fn); ok {
		return directCallAux{callAux: base, Adapter: adapter}
	}

	if fn.Blocks != nil {
		if body := pfn.Interp.funcs[fn]; body != nil {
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

func describeField(pfn *function, source ssa.Value, index int) fieldAux {
	typ := pfn.Interp.preToType(source.Type())
	record := typ
	if record.Kind() == reflect.Pointer {
		record = record.Elem()
	}
	field := record.Field(index)
	return fieldAux{Index: index, Source: typ, Field: field.Type, Offset: field.Offset}
}

func describeConversion(pfn *function, source ssa.Value, target types.Type) conversionAux {
	return conversionAux{
		Source: pfn.Interp.preToType(source.Type()),
		Target: pfn.Interp.preToType(target),
	}
}

// finishNumericPlan captures SSA inputs before entering the runtime binder.
func finishNumericPlan(p *function) {
	if !numericBindingEnabled(p) {
		return
	}
	bindNumericPlan(p, describeNumericBinding(p))
}

func describeNumericBinding(p *function) numericBindingInput {
	input := numericBindingInput{
		types:      numericRegisterTypes(p),
		results:    numericResultTypes(p),
		boundaries: make([]numericBoundary, len(p.Code)),
	}
	for pc := range p.Code {
		if numericNeedsHostBoundary(&p.Code[pc]) {
			input.boundaries[pc].reads, input.boundaries[pc].writes = numericHostRegisters(p, pc, &p.Code[pc])
		}
	}
	return input
}

// numericRegisterTypes is the SSA boundary for the raw numeric layout.
func numericRegisterTypes(p *function) map[obj.Register]reflect.Type {
	out := make(map[obj.Register]reflect.Type)
	for v, index := range p.index {
		if v == nil {
			continue
		}
		if _, ok := v.Type().Underlying().(*types.Basic); !ok {
			continue
		}
		out[obj.Register(index&0xffffff)] = p.Interp.preToType(v.Type())
	}
	for j := 0; j < p.nres; j++ {
		out[obj.Register(j)] = p.Interp.preToType(p.Fn.Signature.Results().At(j).Type())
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
func numericHostRegisters(p *function, pc int, d *typedInstruction) (reads, writes []obj.Register) {
	seen := make(map[obj.Register]bool)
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
			r := obj.Register(index & 0xffffff)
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

func numericResultTypes(p *function) []reflect.Type {
	result := make([]reflect.Type, p.nres)
	for j := range result {
		result[j] = p.Interp.preToType(p.Fn.Signature.Results().At(j).Type())
	}
	return result
}

// finishDispatch keeps SSA input capture on the compiler side of the boundary.
func finishDispatch(p *function) {
	if p.Interp.ctx.Mode&EnableBytecodeDispatch == 0 {
		return
	}
	bindDispatch(p)
	finishNumericPlan(p)
}

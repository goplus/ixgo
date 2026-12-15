/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ixgo

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/ssa"
)

func lowerFieldAddr(pfn *compileFunction, instr *ssa.FieldAddr) func(fr *frame) {
	ir := pfn.regIndex(instr)
	ix := pfn.regIndex(instr.X)
	structTyp := pfn.fn.Interp.preToType(instr.X.Type().Underlying().(*types.Pointer).Elem())
	field := structTyp.Field(instr.Field)
	fieldTyp := field.Type
	offset := field.Offset
	return bindFieldAddr(ir, ix, offset, fieldTyp, instr)
}

func lowerCachedFieldAddr(pfn *compileFunction, instr *ssa.FieldAddr) func(fr *frame) {
	ir := pfn.regIndex(instr)
	ix := pfn.regIndex(instr.X)
	recvCacheReg := pfn.fn.newCacheReg()
	structTyp := pfn.fn.Interp.preToType(instr.X.Type().Underlying().(*types.Pointer).Elem())
	field := structTyp.Field(instr.Field)
	fieldTyp := field.Type
	offset := field.Offset
	return bindCachedFieldAddr(ir, ix, recvCacheReg, offset, fieldTyp, instr)
}

// lowerStackInstr resolves SSA operands before binding a frame closure.
func lowerStackInstr(interp *Interp, pfn *compileFunction, instr ssa.Instruction) func(fr *frame) {
	if instructionSupported && interp != nil && interp.config.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0 {
		panic("stack lowering called with instruction or bytecode dispatch execution enabled")
	}
	switch instr := instr.(type) {
	case *ssa.Alloc:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		return bindAlloc(ir, typ, instr.Heap)
	case *ssa.Phi:
		block := instr.Block()
		if skipNonleadingPhi(instr) {
			return nil
		}
		var phis []*ssa.Phi
		for _, blockInstr := range block.Instrs {
			phi, ok := blockInstr.(*ssa.Phi)
			if !ok {
				break
			}
			phis = append(phis, phi)
		}
		ir := make([]register, len(phis))
		ie := make([][]register, len(phis))
		for i, phi := range phis {
			ir[i] = pfn.regIndex(phi)
			ie[i] = make([]register, len(phi.Edges))
			for j, edge := range phi.Edges {
				ie[i][j] = pfn.regIndex(edge)
			}
		}
		preds := make([]int32, len(block.Preds))
		for i, pred := range block.Preds {
			preds[i] = int32(pred.Index)
		}
		return bindPhi(ir, ie, preds)
	case *ssa.Call:
		return lowerCall(pfn, interp, instr, &instr.Call)
	case *ssa.BinOp:
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		iy, ky, vy := pfn.regIndex3(instr.Y)
		switch instr.Op {
		case token.ADD:
			return bindBinOpADD(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.SUB:
			return bindBinOpSUB(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.MUL:
			return bindBinOpMUL(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.QUO:
			return bindBinOpQUO(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.REM:
			return bindBinOpREM(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.AND:
			return bindBinOpAND(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.OR:
			return bindBinOpOR(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.XOR:
			return bindBinOpXOR(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.AND_NOT:
			return bindBinOpANDNOT(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.Type()))
		case token.LSS:
			return bindBinOpLSS(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()))
		case token.LEQ:
			return bindBinOpLEQ(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()))
		case token.GTR:
			return bindBinOpGTR(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()))
		case token.GEQ:
			return bindBinOpGEQ(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()))
		case token.EQL:
			return bindBinOpEQL(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()), interp.preToType(instr.Y.Type()))
		case token.NEQ:
			return bindBinOpNEQ(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()), interp.preToType(instr.Y.Type()))
		case token.SHL:
			return bindBinOpSHL(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()), interp.preToType(instr.Y.Type()))
		case token.SHR:
			return bindBinOpSHR(ir, ix, iy, kx, ky, vx, vy, interp.preToType(instr.X.Type()), interp.preToType(instr.Y.Type()))
		default:
			panic("unreachable")
		}
	case *ssa.UnOp:
		// An unused array-range dereference can be elided before reserving registers.
		if instr.Op == token.MUL && skipArrayRangeDeref(instr) {
			return nil
		}
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		switch instr.Op {
		case token.NOT:
			return bindUnOpNOT(ir, ix, kx, vx, interp.preToType(instr.Type()))
		case token.SUB:
			return bindUnOpSUB(ir, ix, kx, vx, interp.preToType(instr.Type()))
		case token.XOR:
			return bindUnOpXOR(ir, ix, kx, vx, interp.preToType(instr.Type()))
		case token.ARROW:
			return bindUnOpARROW(ir, ix, kx, vx, interp.preToType(instr.X.Type()).Elem(), instr.CommaOk)
		case token.MUL:
			return bindUnOpMUL(ir, ix, kx, vx, instr)
		default:
			panic("unreachable")
		}
	case *ssa.ChangeInterface:
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		return bindCopy(ir, ix)
	case *ssa.ChangeType:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		return bindTypeChange(ir, ix, kx, vx, typ)
	case *ssa.Convert:
		typ := interp.preToType(instr.Type())
		xtyp := interp.preToType(instr.X.Type())
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		return bindConvert(ir, ix, kx, vx, typ, xtyp)
	case *ssa.MakeInterface:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		return bindMakeInterface(ir, ix, kx, vx, typ)
	case *ssa.MakeClosure:
		if skipCallOnlyClosure(instr) {
			return nil
		}
		fn := instr.Fn.(*ssa.Function)
		typ := interp.preToType(fn.Type())
		ir := pfn.regIndex(instr)
		ib := make([]register, len(instr.Bindings))
		for i, v := range instr.Bindings {
			ib[i] = pfn.regIndex(v)
		}
		body := pfn.functions.functionRecord(interp, fn).fn
		return bindClosure(ir, ib, body, typ)
	case *ssa.MakeChan:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		is := pfn.regIndex(instr.Size)
		return bindMakeChan(ir, is, typ, instr)
	case *ssa.MakeMap:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		if instr.Reserve == nil {
			return bindMakeMap(ir, typ)
		}
		return bindMakeMapWithSize(ir, pfn.regIndex(instr.Reserve), typ)
	case *ssa.MakeSlice:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		il := pfn.regIndex(instr.Len)
		ic := pfn.regIndex(instr.Cap)
		return bindMakeSlice(ir, il, ic, typ, instr)
	case *ssa.Slice:
		bounds := sliceOperands{low: instr.Low != nil, high: instr.High != nil, max: instr.Max != nil}
		typ := interp.preToType(instr.Type())
		isNamed := typ.Kind() == reflect.Slice && typ != reflect.SliceOf(typ.Elem())
		_, makesliceCheck := instr.X.(*ssa.Alloc)
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		ih := pfn.regIndex(instr.High)
		il := pfn.regIndex(instr.Low)
		im := pfn.regIndex(instr.Max)
		return bindSlice(ir, ix, ih, il, im, typ, isNamed, bounds, makesliceCheck, instr)
	case *ssa.FieldAddr:
		if interp.config.Mode&EnableCachedReg != 0 {
			return lowerCachedFieldAddr(pfn, instr)
		}
		return lowerFieldAddr(pfn, instr)
	case *ssa.Field:
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		return bindField(ir, ix, instr.Field, instr)
	case *ssa.IndexAddr:
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		ii := pfn.regIndex(instr.Index)
		return bindIndexAddr(ir, ix, ii, instr)
	case *ssa.Index:
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		ii := pfn.regIndex(instr.Index)
		return bindIndex(ir, ix, ii, instr)
	case *ssa.Lookup:
		typ := interp.preToType(instr.X.Type())
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		ii := pfn.regIndex(instr.Index)
		return bindLookup(ir, ix, ii, typ, instr.CommaOk)
	case *ssa.Select:
		ir := pfn.regIndex(instr)
		blocking := instr.Blocking
		states := make([]selectOperands, len(instr.States))
		for i, state := range instr.States {
			desc := selectOperands{channel: pfn.regIndex(state.Chan), dir: reflect.SelectRecv}
			if state.Dir == types.SendOnly {
				desc.dir = reflect.SelectSend
			}
			desc.hasSend = state.Send != nil
			if desc.hasSend {
				desc.send = pfn.regIndex(state.Send)
			}
			desc.elem = interp.preToType(state.Chan.Type()).Elem()
			states[i] = desc
		}
		return bindSelect(interp, ir, blocking, states)
	case *ssa.SliceToArrayPointer:
		typ := interp.preToType(instr.Type())
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		return bindSliceToArrayPointer(ir, ix, typ, instr)
	case *ssa.Range:
		typ := interp.preToType(instr.X.Type())
		ir := pfn.regIndex(instr)
		ix := pfn.regIndex(instr.X)
		return bindRange(ir, ix, typ.Kind())
	case *ssa.Next:
		ir := pfn.regIndex(instr)
		ii := pfn.regIndex(instr.Iter)
		return bindNext(ir, ii, instr.IsString)
	case *ssa.TypeAssert:
		typ := interp.preToType(instr.AssertedType)
		xtyp := interp.preToType(instr.X.Type())
		operands := typeAssertOperands{typ: typ, sourceType: xtyp, assertedType: instr.AssertedType, commaOk: instr.CommaOk}
		ir := pfn.regIndex(instr)
		ix, kx, vx := pfn.regIndex3(instr.X)
		return bindTypeAssert(ir, ix, kx, vx, operands, instr)
	case *ssa.Extract:
		if pfn.elidedExtract != nil {
			if _, ok := pfn.elidedExtract[instr]; ok {
				return nil
			}
		}
		if *instr.Referrers() == nil {
			return nil
		}
		ir := pfn.regIndex(instr)
		it := pfn.regIndex(instr.Tuple)
		return bindExtract(ir, it, instr.Index)
	// Instructions executed for effect
	case *ssa.Jump:
		target := int32(instr.Block().Succs[0].Index)
		return bindJump(target)
	case *ssa.If:
		ic, kc, vc := pfn.regIndex3(instr.Cond)
		yes, no := int32(instr.Block().Succs[0].Index), int32(instr.Block().Succs[1].Index)
		_, basic := instr.Cond.Type().(*types.Basic)
		return bindIf(ic, kc, vc, yes, no, basic)
	case *ssa.Return:
		switch n := pfn.fn.nres; n {
		case 0:
			return runReturn0
		case 1:
			ir, ik, iv := pfn.regIndex3(instr.Results[0])
			return bindReturn1(ir, ik, iv)
		case 2:
			r1, k1, v1 := pfn.regIndex3(instr.Results[0])
			r2, k2, v2 := pfn.regIndex3(instr.Results[1])
			return bindReturn2(r1, r2, k1, k2, v1, v2)
		default:
			ir := make([]register, n)
			for i, v := range instr.Results {
				ir[i] = pfn.regIndex(v)
			}
			return bindReturnN(ir)
		}
	case *ssa.RunDefers:
		pfn.hasRunDefers = true
		return runDefersByStack
	case *ssa.Panic:
		ix := pfn.regIndex(instr.X)
		return bindPanic(interp, ix, instr)
	case *ssa.Go:
		iv, ia, ib := getCallIndex(pfn, &instr.Call)
		desc := pfn.functions.describeCall(interp, &instr.Call, iv, ia, ib)
		interfaceArgs := builtinInterfaceArgs(interp, desc.builtinName(), instr.Call.Args)
		return bindGo(interp, desc, interfaceArgs)
	case *ssa.Defer:
		return lowerDefer(interp, pfn, instr)
	case *ssa.Send:
		ic := pfn.regIndex(instr.Chan)
		ix := pfn.regIndex(instr.X)
		return bindSend(interp, ic, ix)
	case *ssa.Store:
		if skipBlankFieldStore(instr) {
			return nil
		}
		recordPackageInitStore(pfn, instr)
		ia := pfn.regIndex(instr.Addr)
		iv, kv, vv := pfn.regIndex3(instr.Val)
		return bindStore(ia, iv, kv, vv, instr)
	case *ssa.MapUpdate:
		im := pfn.regIndex(instr.Map)
		ik := pfn.regIndex(instr.Key)
		iv, kv, vv := pfn.regIndex3(instr.Value)
		if kv.isStatic() {
			v := reflect.ValueOf(vv)
			if vv == nil {
				v = reflect.Zero(interp.preToType(instr.Map.Type()).Elem())
			}
			return bindStaticMapUpdate(im, ik, v)
		}
		return bindMapUpdate(im, ik, iv)
	case *ssa.DebugRef:
		return lowerDebugRef(interp, pfn, instr)
	default:
		panic(fmt.Errorf("unreachable %T", instr))
	}
}

func lowerDebugRef(interp *Interp, pfn *compileFunction, instr *ssa.DebugRef) func(*frame) {
	v, _ := instr.Object().(*types.Var)
	var ix register
	if v != nil {
		// SetDebug can install or replace its callback after compilation.
		ix = pfn.regIndex(instr.X)
	}
	fset := interp.sourceFileSet()
	sourcePos, object, expr, isAddr := instr.Pos(), instr.Object(), instr.Expr, instr.IsAddr
	functionName := pfn.Fn.String()
	pos := fset.Position(sourcePos)
	debugSlot := pfn.functions.source.debugFunc
	tracker := interp.config.ExecutionTracker
	return bindDebugRef(ix, v, functionName, sourcePos, object, expr, isAddr, fset, pos, debugSlot, tracker)
}

func getCallIndex(pfn *compileFunction, call *ssa.CallCommon) (iv register, ia []register, ib []register) {
	iv = -1
	if closure, ok := call.Value.(*ssa.MakeClosure); !ok || !skipCallOnlyClosure(closure) {
		iv = pfn.regIndex(call.Value)
	}
	ia = make([]register, len(call.Args))
	for i, v := range call.Args {
		ia[i] = pfn.regIndex(v)
	}
	if f, ok := call.Value.(*ssa.MakeClosure); ok {
		ib = make([]register, len(f.Bindings))
		for i, binding := range f.Bindings {
			ib[i] = pfn.regIndex(binding)
		}
	}
	return
}

func callResultCount(call *ssa.CallCommon) int {
	sig := call.Signature()
	if sig == nil {
		return 0
	}
	if res := sig.Results(); res != nil {
		return res.Len()
	}
	return 0
}

// elideCallExtracts maps a multi-result Call to Extract destination registers
// so the callee can write results without allocating a tuple. Returns nil when
// there is nothing to elide: a zero/single-result call, a call whose results
// are all discarded, or a call whose result is consumed as a whole tuple.
func elideCallExtracts(pfn *compileFunction, instr ssa.Value, nres int) []register {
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
			switch ex := ref.(type) {
			case *ssa.Extract:
				if ex.Referrers() != nil && len(*ex.Referrers()) > 0 {
					dests[ex.Index] = pfn.regIndex(ex)
				}
			case *ssa.DebugRef:
				continue
			default:
				return nil
			}
		}
	}
	used := false
	for _, d := range dests {
		if d >= 0 {
			used = true
			break
		}
	}
	if !used {
		return nil
	}
	if refs != nil {
		if pfn.elidedExtract == nil {
			pfn.elidedExtract = make(map[*ssa.Extract]struct{})
		}
		for _, ref := range *refs {
			if ex, ok := ref.(*ssa.Extract); ok {
				pfn.elidedExtract[ex] = struct{}{}
			}
		}
	}
	pfn.elidedTuples = append(pfn.elidedTuples, pfn.regIndex(instr))
	return dests
}

func lowerCall(pfn *compileFunction, interp *Interp, instr ssa.Value, call *ssa.CallCommon) func(fr *frame) {
	ir := pfn.regIndex(instr)
	iv, ia, ib := getCallIndex(pfn, call)
	nres := callResultCount(call)
	switch fn := call.Value.(type) {
	case *ssa.Builtin:
		return lowerBuiltin(interp, pfn.functions.source, fn, call.Args, ir, ia, instr.Pos())
	case *ssa.MakeClosure:
		ifn := pfn.functions.functionRecord(interp, fn.Fn.(*ssa.Function)).fn
		ia = append(ia, ib...)
		dests := elideCallExtracts(pfn, instr, ifn.nres)
		return bindStaticCall(interp, ifn, ir, ia, dests)
	case *ssa.Function:
		// "static func/method call"
		if adapter, ok := staticDirectAdapter(fn, pfn.functions.source); ok {
			return bindDirectCall(interp, adapter, ir, ia)
		}
		if fn.Blocks == nil {
			dests := elideCallExtracts(pfn, instr, nres)
			ext, ok := findExternFunc(interp, &pfn.functions.source.override, pfn.functions.source.Loader, fn)
			if !ok {
				// skip pkg.init
				if skipMissingInit(interp, fn, pfn.functions.source) {
					return nil
				}
				panic(fmt.Errorf("no code for function: %v", fn))
			}
			return bindExternalCall(interp, ext, ir, ia, dests)
		}
		ifn := pfn.functions.functionRecord(interp, fn).fn
		dests := elideCallExtracts(pfn, instr, ifn.nres)
		return bindStaticCall(interp, ifn, ir, ia, dests)
	}
	dests := elideCallExtracts(pfn, instr, nres)
	// "dynamic method call" // ("invoke" mode)
	if call.IsInvoke() {
		return bindInvoke(interp, instr, call.Method.Name(), ir, iv, ia, dests)
	}
	// dynamic func call
	typ := interp.preToType(call.Value.Type())
	if typ.Kind() != reflect.Func {
		panic("unsupport")
	}
	return bindDynamicCall(interp, iv, ir, ia, dests)
}

func toKind(typ types.Type) reflect.Kind {
retry:
	switch t := typ.(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.Bool:
			return reflect.Bool
		case types.Int:
			return reflect.Int
		case types.Int8:
			return reflect.Int8
		case types.Int16:
			return reflect.Int16
		case types.Int32:
			return reflect.Int32
		case types.Int64:
			return reflect.Int64
		case types.Uint:
			return reflect.Uint
		case types.Uint8:
			return reflect.Uint8
		case types.Uint16:
			return reflect.Uint16
		case types.Uint32:
			return reflect.Uint32
		case types.Uint64:
			return reflect.Uint64
		case types.Uintptr:
			return reflect.Uintptr
		case types.Float32:
			return reflect.Float32
		case types.Float64:
			return reflect.Float64
		case types.Complex64:
			return reflect.Complex64
		case types.Complex128:
			return reflect.Complex128
		case types.String:
			return reflect.String
		case types.UnsafePointer:
			return reflect.UnsafePointer
		// types for untyped values
		case types.UntypedBool:
			return reflect.Bool
		case types.UntypedInt:
			return reflect.Int
		case types.UntypedRune:
			return reflect.Int32
		case types.UntypedFloat:
			return reflect.Float64
		case types.UntypedComplex:
			return reflect.Complex128
		case types.UntypedString:
			return reflect.String
		case types.UntypedNil:
			return reflect.Invalid
		}
	case *types.Chan:
		return reflect.Chan
	case *types.Named:
		typ = t.Underlying()
		goto retry
	case *types.Signature:
		return reflect.Func
	case *types.Slice:
		return reflect.Slice
	case *types.Array:
		return reflect.Array
	case *types.Pointer:
		return reflect.Ptr
	case *types.Struct:
		return reflect.Struct
	case *types.Map:
		return reflect.Map
	case *types.Interface:
		return reflect.Interface
	case *types.Tuple:
		return reflect.Slice
	case *types.Alias:
		typ = types.Unalias(t)
		goto retry
	}
	return reflect.Invalid
}

const rangeOverFuncYieldSynthetic = "range-over-func yield"

// deferStackOwner is the enclosing source function for a range-over-func
// yield closure. Yields are transparent; generic instances keep their own
// frames. Matches llgo/cl.deferStackOwner.
func deferStackOwner(fn *ssa.Function) *ssa.Function {
	for fn != nil && fn.Synthetic == rangeOverFuncYieldSynthetic {
		fn = fn.Parent()
	}
	return fn
}

func lowerDefer(interp *Interp, pfn *compileFunction, instr *ssa.Defer) func(fr *frame) {
	iv, ia, ib := getCallIndex(pfn, &instr.Call)
	desc := pfn.functions.describeCall(interp, &instr.Call, iv, ia, ib)
	interfaceArgs := builtinInterfaceArgs(interp, desc.builtinName(), instr.Call.Args)
	if instr.DeferStack == nil {
		return bindDefer(interp, desc, interfaceArgs)
	}
	ownerFn := deferStackOwner(pfn.Fn)
	if ownerFn == nil {
		panic("range-over-func defer has no enclosing source function")
	}
	if ofn := pfn.functions.recordFor(ownerFn); ofn != nil {
		ofn.needInject = true
	}
	id := pfn.regIndex(instr.DeferStack)
	return bindOuterDefer(interp, desc, interfaceArgs, id)
}

func (c *functionIndex) describeCall(i *Interp, call *ssa.CallCommon, iv register, ia, ib []register) callDescription {
	d := callDescription{receiver: iv, args: ia}
	if call.Method != nil {
		d.method = call.Method.Name()
		return d
	}
	switch f := call.Value.(type) {
	case *ssa.Builtin:
		d.target = &builtinDescription{name: f.Name()}
	case *ssa.Function:
		if f.Blocks != nil {
			d.target = c.functionRecord(i, f).fn
		} else if ext, ok := findExternFunc(i, &c.source.override, c.source.Loader, f); ok {
			d.target = ext
		} else if f.Pkg != nil && f.Name() == "init" {
			d.target = func() {}
		} else {
			panic(fmt.Errorf("no code for function: %v", f))
		}
	case *ssa.MakeClosure:
		d.closure, d.bindings = c.functionRecord(i, f.Fn.(*ssa.Function)).fn, ib
	}
	return d
}

func builtinInterfaceArgs(i *Interp, name string, args []ssa.Value) []bool {
	if name != "print" && name != "println" {
		return nil
	}
	result := make([]bool, len(args))
	for n, arg := range args {
		result[n] = i.preToType(arg.Type()).Kind() == reflect.Interface
	}
	return result
}

func lowerBuiltin(interp *Interp, ctx *Context, fn *ssa.Builtin, ssaArgs []ssa.Value, ir register, ia []register, pos token.Pos) func(*frame) {
	name := fn.Name()
	switch name {
	case "Sizeof", "Alignof": // instances of generic functions
		typ := ssaArgs[0].Type()
		if len(ssaArgs) == 2 {
			// unsaferewrite.Rewrite carries the operand type in a typed pointer.
			typ = typ.Underlying().(*types.Pointer).Elem()
		}
		var result uintptr
		if name == "Sizeof" {
			result = uintptr(ctx.sizes.Sizeof(typ))
		} else {
			result = uintptr(ctx.sizes.Alignof(typ))
		}
		return bindUintptrConstant(ir, result)
	case "Offsetof": // instance of generic function
		var offset int64
		var err error
		if len(ssaArgs) > 1 {
			// unsaferewrite.Rewrite carries the struct type and field-index path.
			typ := ssaArgs[0].Type().Underlying().(*types.Pointer).Elem()
			for _, arg := range ssaArgs[1:] {
				index, _ := constant.Int64Val(arg.(*ssa.Const).Value)
				st := typ.Underlying().(*types.Struct)
				offset += structOffsetsof(ctx.sizes, st)[int(index)]
				typ = st.Field(int(index)).Type()
			}
		} else {
			offset, err = builtinOffsetof(ctx, pos, ssaArgs)
		}
		if err != nil {
			return bindPlainError(fn, err.Error())
		}
		return bindUintptrConstant(ir, uintptr(offset))
	default:
		return bindBuiltin(interp, fn, name, ir, ia, builtinInterfaceArgs(interp, name, ssaArgs))
	}
}

// builtinOffsetof resolves generic field selections while compiler metadata is available.
func builtinOffsetof(ctx *Context, pos token.Pos, args []ssa.Value) (int64, error) {
	if len(args) != 1 {
		return -1, PlainError("unsafe.Offsetof not found call operand")
	}
	paths, info, ok := pathEnclosingInterval(ctx, pos)
	if !ok || len(paths) == 0 {
		return -1, PlainError("unsafe.Offsetof not found code")
	}
	call, ok := paths[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return -1, PlainError("unsafe.Offsetof not found call")
	}
	selx, ok := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	if !ok {
		return -1, PlainError("unsafe.Offsetof not found selector expr")
	}
	sel := info.Selections[selx]
	if sel == nil {
		return -1, PlainError("unsafe.Offsetof not found selector type")
	}
	// Only implicit selections belong to this offset, not explicit x.A.B steps.
	operand := args[0]
	for range sel.Index() {
		if load, ok := operand.(*ssa.UnOp); ok && load.Op == token.MUL {
			operand = load.X
		}
		switch field := operand.(type) {
		case *ssa.FieldAddr:
			operand = field.X
		case *ssa.Field:
			operand = field.X
		default:
			return -1, PlainError("unsafe.Offsetof not found field operand")
		}
	}
	typ := operand.Type().Underlying()
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem().Underlying()
	}
	return selOffsetof(ctx.sizes, typ, sel.Index(), selx.Sel.Name)
}

func pathEnclosingInterval(ctx *Context, pos token.Pos) (path []ast.Node, info *types.Info, exact bool) {
	for _, sp := range ctx.pkgs {
		for _, file := range sp.Files {
			if pos >= file.Pos() && pos < file.End() {
				path, exact = astutil.PathEnclosingInterval(file, pos, pos)
				if exact {
					info = sp.Info
					return
				}
			}
		}
	}
	return
}

func selOffsetof(sizes types.Sizes, typ types.Type, index []int, sel string) (int64, error) {
	var o int64
	var indirectType int
	for n, i := range index {
		if n > 0 {
			if t, ok := typ.(*types.Pointer); ok {
				typ = t.Elem()
				indirectType = n
			}
			if t, ok := typ.(*types.Named); ok {
				typ = t.Underlying()
			}
		}
		s := typ.(*types.Struct)
		o += structOffsetsof(sizes, s)[i]
		typ = s.Field(i).Type()
	}
	if indirectType > 0 {
		return -1, fmt.Errorf("invalid argument: field %v is embedded via a pointer", sel)
	}
	return o, nil
}

func structOffsetsof(sizes types.Sizes, t *types.Struct) []int64 {
	fields := make([]*types.Var, t.NumFields())
	for i := range fields {
		fields[i] = t.Field(i)
	}
	return sizes.Offsetsof(fields)
}

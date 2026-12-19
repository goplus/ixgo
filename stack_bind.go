//go:build ixgo_legacy_stack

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
	"go/token"
	"go/types"
	"io"
	"log"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
)

// Stack binders receive lowered operands and build the specialized frame closures.
func bindAlloc(ir register, typ reflect.Type, heap bool) func(*frame) {
	if heap {
		t := xtype.TypeOfType(typ.Elem())
		pt := xtype.TypeOfType(typ)
		return func(fr *frame) {
			fr.setReg(ir, xtype.New(t, pt))
		}
	}
	t := xtype.TypeOfType(typ.Elem())
	pt := xtype.TypeOfType(typ)
	elem := reflect.New(typ.Elem()).Elem()
	return func(fr *frame) {
		if v := fr.reg(ir); v != nil {
			reflect.ValueOf(v).Elem().Set(elem)
		} else {
			fr.setReg(ir, xtype.New(t, pt))
		}
	}
}

func bindPhi(ir []register, ie [][]register, preds []int32) func(*frame) {
	// A two-way merge is common at loop headers. Bind both input sets
	// here so the frame only selects its predecessor during execution.
	if len(preds) == 2 && len(ir) <= 2 {
		p0, p1 := preds[0], preds[1]
		r, a, b := ir[0], ie[0][0], ie[0][1]
		if len(ir) == 1 {
			return func(fr *frame) {
				switch fr.pred {
				case p0:
					fr.stack[r] = fr.stack[a]
				case p1:
					fr.stack[r] = fr.stack[b]
				}
			}
		}
		s, c, d := ir[1], ie[1][0], ie[1][1]
		return func(fr *frame) {
			switch fr.pred {
			case p0:
				fr.stack[r], fr.stack[s] = fr.stack[a], fr.stack[c]
			case p1:
				fr.stack[r], fr.stack[s] = fr.stack[b], fr.stack[d]
			}
		}
	}
	if len(ir) == 1 {
		result, edges := ir[0], ie[0]
		return func(fr *frame) {
			for i, pred := range preds {
				if fr.pred == pred {
					fr.setReg(result, fr.reg(edges[i]))
					return
				}
			}
		}
	}
	if phiDirectAssignment(ir, ie) {
		return func(fr *frame) {
			for j, pred := range preds {
				if fr.pred == pred {
					for i, result := range ir {
						fr.setReg(result, fr.reg(ie[i][j]))
					}
					return
				}
			}
		}
	}
	return func(fr *frame) {
		predIndex := -1
		for i, pred := range preds {
			if fr.pred == pred {
				predIndex = i
				break
			}
		}
		if predIndex < 0 {
			return
		}
		// Phi nodes are parallel assignments: read every input before
		// overwriting any register that another phi may use.
		if cap(fr.phiVals) < len(ir) {
			fr.phiVals = make([]value, len(ir))
		}
		values := fr.phiVals[:len(ir)]
		for i := range ir {
			values[i] = fr.reg(ie[i][predIndex])
		}
		for i := range ir {
			fr.setReg(ir[i], values[i])
		}
	}
}

func bindMakeInterface(ir, ix register, kx kind, vx value, typ reflect.Type) func(*frame) {
	if kx.isStatic() {
		if typ == tyEmptyInterface {
			return func(fr *frame) {
				fr.setReg(ir, vx)
			}
		}
		v := reflect.New(typ).Elem()
		if vx != nil {
			SetValue(v, reflect.ValueOf(vx))
		}
		vx = v.Interface()
		return func(fr *frame) {
			fr.setReg(ir, vx)
		}
	}
	if typ == tyEmptyInterface {
		return func(fr *frame) {
			fr.setReg(ir, fr.reg(ix))
		}
	}
	return func(fr *frame) {
		v := reflect.New(typ).Elem()
		if x := fr.reg(ix); x != nil {
			vx := reflect.ValueOf(x)
			SetValue(v, vx)
		}
		fr.setReg(ir, v.Interface())
	}
}

func bindClosure(ir register, ib []register, body *function, typ reflect.Type) func(*frame) {
	return func(fr *frame) {
		var bindings []value
		for _, reg := range ib {
			bindings = append(bindings, fr.reg(reg))
		}
		v := body.makeFunction(typ, bindings)
		fr.setReg(ir, v.Interface())
	}
}

func bindMakeChan(ir, is register, typ reflect.Type, source funcInstr) func(*frame) {
	if typ.ChanDir() == reflect.BothDir {
		return func(fr *frame) {
			size := fr.reg(is)
			buffer := asInt(size)
			if buffer < 0 {
				panic(fr.runtimeError(source, "makechan: size out of range"))
			}
			fr.setReg(ir, reflect.MakeChan(typ, buffer).Interface())
		}
	}
	ctyp := reflect.ChanOf(reflect.BothDir, typ.Elem())
	return func(fr *frame) {
		size := fr.reg(is)
		buffer := asInt(size)
		if buffer < 0 {
			panic(fr.runtimeError(source, "makechan: size out of range"))
		}
		fr.setReg(ir, reflect.MakeChan(ctyp, buffer).Convert(typ).Interface())
	}
}

func bindMakeSlice(ir, il, ic register, typ reflect.Type, source funcInstr) func(*frame) {
	return func(fr *frame) {
		Len := asInt(fr.reg(il))
		if Len < 0 || Len >= maxMemLen {
			panic(fr.runtimeError(source, "makeslice: len out of range"))
		}
		Cap := asInt(fr.reg(ic))
		if Cap < 0 || Cap >= maxMemLen {
			panic(fr.runtimeError(source, "makeslice: cap out of range"))
		}
		fr.setReg(ir, reflect.MakeSlice(typ, Len, Cap).Interface())
	}
}

func bindSlice(ir, ix, ih, il, im register, typ reflect.Type, isNamed bool, bounds sliceOperands, makesliceCheck bool, source funcInstr) func(*frame) {
	if isNamed {
		return func(fr *frame) {
			fr.setReg(ir, slice(fr, source, bounds, makesliceCheck, ix, ih, il, im).Convert(typ).Interface())
		}
	}
	return func(fr *frame) {
		fr.setReg(ir, slice(fr, source, bounds, makesliceCheck, ix, ih, il, im).Interface())
	}
}

func bindField(ir, ix register, field int, source funcInstr) func(*frame) {
	return func(fr *frame) {
		v, err := fieldX(fr.reg(ix), field)
		if err != nil {
			panic(fr.runtimeError(source, err.Error()))
		}
		fr.setReg(ir, v)
	}
}

func bindIndexAddr(ir, ix, ii register, source funcInstr) func(*frame) {
	return func(fr *frame) {
		x := fr.reg(ix)
		idx := fr.reg(ii)
		v := reflect.ValueOf(x)
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		switch v.Kind() {
		case reflect.Slice:
		case reflect.Array:
		case reflect.Invalid:
			panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
		default:
			panic(fmt.Sprintf("unexpected x type in IndexAddr: %T", x))
		}
		idxb := asBound(idx)
		length := v.Len()
		if !idxb.ok || idxb.n >= length {
			panicIndexBound(fr, source, idxb, length)
		}
		fr.setReg(ir, v.Index(idxb.n).Addr().Interface())
	}
}

func bindIndex(ir, ix, ii register, source funcInstr) func(*frame) {
	return func(fr *frame) {
		x := fr.reg(ix)
		idx := fr.reg(ii)
		idxb := asBound(idx)
		v := reflect.ValueOf(x)
		length := v.Len()
		if !idxb.ok || idxb.n >= length {
			panicIndexBound(fr, source, idxb, length)
		}
		fr.setReg(ir, v.Index(idxb.n).Interface())
	}
}

func bindLookup(ir, ix, ii register, typ reflect.Type, commaOK bool) func(*frame) {
	switch typ.Kind() {
	case reflect.String:
		return func(fr *frame) {
			v := fr.reg(ix)
			idx := fr.reg(ii)
			fr.setReg(ir, reflect.ValueOf(v).String()[asInt(idx)])
		}
	case reflect.Map:
		return func(fr *frame) {
			m := fr.reg(ix)
			idx := fr.reg(ii)
			vm := reflect.ValueOf(m)
			v := vm.MapIndex(mapKeyValue(vm, idx))
			ok := v.IsValid()
			var rv value
			if ok {
				rv = v.Interface()
			} else {
				rv = reflect.New(typ.Elem()).Elem().Interface()
			}
			if commaOK {
				fr.setReg(ir, tuple{rv, ok})
			} else {
				fr.setReg(ir, rv)
			}
		}
	default:
		panic("unreachable")
	}
}

func bindSelect(interp *Interp, ir register, blocking bool, states []selectOperands) func(*frame) {
	return func(fr *frame) {
		cases := make([]reflect.SelectCase, 0, len(states)+1)
		if !blocking {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
		}
		for _, state := range states {
			ch := reflect.ValueOf(fr.reg(state.channel))
			var send reflect.Value
			if state.hasSend {
				v := fr.reg(state.send)
				if v == nil {
					send = reflect.New(state.elem).Elem()
				} else {
					send = reflect.ValueOf(v)
				}
			}
			cases = append(cases, reflect.SelectCase{Dir: state.dir, Chan: ch, Send: send})
		}
		if interp.gcEnabled {
			fr.gcFrames()
		}
		chosen, recv, recvOk := reflect.Select(cases)
		if !blocking {
			// default case should have index -1.
			chosen--
		}
		r := tuple{chosen, recvOk}
		for n, state := range states {
			if state.dir == reflect.SelectRecv {
				var v value
				if n == chosen && recvOk {
					// No need to copy since send makes an unaliased copy.
					v = recv.Interface()
				} else {
					v = reflect.New(state.elem).Elem().Interface()
				}
				r = append(r, v)
			}
		}
		fr.setReg(ir, r)
	}
}

func bindSliceToArrayPointer(ir, ix register, typ reflect.Type, source funcInstr) func(*frame) {
	return func(fr *frame) {
		x := fr.reg(ix)
		v := reflect.ValueOf(x)
		vLen := v.Len()
		tLen := typ.Elem().Len()
		if tLen > vLen {
			panic(fr.runtimeError(source, fmt.Sprintf(errSliceToArrayPointer, vLen, tLen)))
		}
		fr.setReg(ir, v.Convert(typ).Interface())
	}
}

func bindRange(ir, ix register, kind reflect.Kind) func(*frame) {
	switch kind {
	case reflect.String:
		return func(fr *frame) {
			v := fr.string(ix)
			fr.setReg(ir, &stringIter{Reader: strings.NewReader(v)})
		}
	case reflect.Map:
		return func(fr *frame) {
			v := fr.reg(ix)
			fr.setReg(ir, &mapIter{iter: reflect.ValueOf(v).MapRange()})
		}
	default:
		panic("unreachable")
	}
}

func bindNext(ir, ii register, isString bool) func(*frame) {
	if isString {
		return func(fr *frame) {
			fr.setReg(ir, fr.reg(ii).(*stringIter).next())
		}
	}
	return func(fr *frame) {
		fr.setReg(ir, fr.reg(ii).(*mapIter).next())
	}
}

func bindTypeAssert(ir, ix register, kx kind, vx value, operands typeAssertOperands, source funcInstr) func(*frame) {
	if kx.isStatic() {
		return func(fr *frame) {
			fr.setReg(ir, typeAssert(fr, source, operands, vx))
		}
	}
	return func(fr *frame) {
		v := fr.reg(ix)
		fr.setReg(ir, typeAssert(fr, source, operands, v))
	}
}

func bindExtract(ir, it register, index int) func(*frame) {
	return func(fr *frame) {
		fr.setReg(ir, fr.reg(it).(tuple)[index])
	}
}

// Keep the factory out of line so the compiler can inline frame helpers in its closures.
//
//go:noinline
func bindIf(ic register, kc kind, vc value, yes, no int32, basic bool) func(*frame) {
	if kc == kindConst {
		target := no
		if xtype.Bool(vc) {
			target = yes
		}
		return func(fr *frame) { fr.jump(target) }
	}
	if basic {
		return func(fr *frame) {
			target := no
			if fr.reg(ic).(bool) {
				target = yes
			}
			fr.jump(target)
		}
	}
	return func(fr *frame) {
		target := no
		if fr.bool(ic) {
			target = yes
		}
		fr.jump(target)
	}
}

func bindPanic(interp *Interp, ix register, source funcInstr) func(*frame) {
	if interp.config.PanicFunc != nil {
		return func(fr *frame) {
			var err error = PanicError{stack: debugStack(fr), Value: fr.reg(ix)}
			panic(interp.handlePanic(fr, source, err))
		}
	}
	return func(fr *frame) {
		panic(PanicError{stack: debugStack(fr), Value: fr.reg(ix)})
	}
}

func bindGo(interp *Interp, desc callDescription, interfaceArgs []bool) func(*frame) {
	return func(fr *frame) {
		fn, args := desc.prepare(interp, fr)
		root := rootFrame()
		run := interp.prepareGoCall(root, fn, args, interfaceArgs)
		interp.startGo(root, run)
	}
}

func bindSend(interp *Interp, ic, ix register) func(*frame) {
	return func(fr *frame) {
		c := fr.reg(ic)
		x := fr.reg(ix)
		ch := reflect.ValueOf(c)
		if interp.gcEnabled {
			fr.gcFrames()
		}
		if x == nil {
			ch.Send(reflect.New(ch.Type().Elem()).Elem())
		} else {
			ch.Send(reflect.ValueOf(x))
		}
	}
}

func bindStore(ia, iv register, kv kind, vv value, source funcInstr) func(*frame) {
	if kv.isStatic() {
		if vv == nil {
			return func(fr *frame) {
				x := reflect.ValueOf(fr.reg(ia))
				if !x.IsValid() || x.IsNil() {
					panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
				}
				SetValue(x.Elem(), reflect.New(x.Elem().Type()).Elem())
			}
		}
		return func(fr *frame) {
			x := reflect.ValueOf(fr.reg(ia))
			if !x.IsValid() || x.IsNil() {
				panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
			}
			SetValue(x.Elem(), reflect.ValueOf(vv))
		}
	}
	return func(fr *frame) {
		x := reflect.ValueOf(fr.reg(ia))
		if !x.IsValid() || x.IsNil() {
			panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
		}
		val := fr.reg(iv)
		v := reflect.ValueOf(val)
		if v.IsValid() {
			SetValue(x.Elem(), v)
		} else {
			SetValue(x.Elem(), reflect.New(x.Elem().Type()).Elem())
		}
	}
}

//go:noinline
func bindReturn1(ir register, ik kind, iv value) func(*frame) {
	if ik.isStatic() {
		return func(fr *frame) {
			fr.stack[0] = iv
			fr.ipc = -1
		}
	}
	return func(fr *frame) {
		fr.stack[0] = fr.reg(ir)
		fr.ipc = -1
	}
}

func bindReturn2(r1, r2 register, k1, k2 kind, v1, v2 value) func(*frame) {
	if k1.isStatic() && k2.isStatic() {
		return func(fr *frame) {
			fr.stack[0] = v1
			fr.stack[1] = v2
			fr.ipc = -1
		}
	} else if k1.isStatic() {
		return func(fr *frame) {
			fr.stack[0] = v1
			fr.stack[1] = fr.reg(r2)
			fr.ipc = -1
		}
	} else if k2.isStatic() {
		return func(fr *frame) {
			fr.stack[0] = fr.reg(r1)
			fr.stack[1] = v2
			fr.ipc = -1
		}
	}
	return func(fr *frame) {
		fr.stack[0] = fr.reg(r1)
		fr.stack[1] = fr.reg(r2)
		fr.ipc = -1
	}
}

func runReturn0(fr *frame) { fr.ipc = -1 }

//go:noinline
func bindReturnN(ir []register) func(*frame) {
	return func(fr *frame) {
		for i, src := range ir {
			fr.stack[i] = fr.reg(src)
		}
		fr.ipc = -1
	}
}
func runDefersByStack(fr *frame) { fr.runDefers() }

//go:noinline
func bindJump(target int32) func(*frame)    { return func(fr *frame) { fr.jump(target) } }
func bindCopy(ir, ix register) func(*frame) { return func(fr *frame) { fr.setReg(ir, fr.reg(ix)) } }

func bindFieldAddr(ir, ix register, offset uintptr, fieldTyp reflect.Type, source funcInstr) func(*frame) {
	return func(fr *frame) {
		v, err := fieldAddrAt(fr.reg(ix), offset, fieldTyp)
		if err != nil {
			panic(fr.runtimeError(source, err.Error()))
		}
		fr.setReg(ir, v)
	}
}

func bindCachedFieldAddr(ir, ix, recvCacheReg register, offset uintptr, fieldTyp reflect.Type, source funcInstr) func(*frame) {
	return func(fr *frame) {
		receiver := fr.reg(ix)
		// Same *T yields the same field address; retaining it keeps pooled entries safe.
		// fieldAddrX returns non-nil on success, so ir != nil marks initialization.
		if fr.stack[ir] != nil && fr.stack[recvCacheReg] == receiver {
			return
		}
		v, err := fieldAddrAt(receiver, offset, fieldTyp)
		if err != nil {
			panic(fr.runtimeError(source, err.Error()))
		}
		fr.stack[recvCacheReg] = receiver
		fr.setReg(ir, v)
	}
}

func bindDebugRef(ix register, v *types.Var, functionName string, sourcePos token.Pos, object types.Object, expr ast.Expr, isAddr bool, fset *token.FileSet, pos token.Position, debugSlot func(*DebugInfo), tracker *ExecutionTracker) func(*frame) {
	if tracker != nil && !tracker.accepts(pos) {
		tracker = nil
	}
	return func(fr *frame) {
		if tracker != nil {
			tracker.setPosition(fr, pos)
		}
		debug := debugSlot
		if debug == nil {
			return
		}
		info := &DebugInfo{function: functionName, pos: sourcePos, object: object, Expr: expr, IsAddr: isAddr, fset: fset}
		if v != nil {
			info.toValue = func() (*types.Var, interface{}, bool) {
				return v, fr.reg(ix), true
			}
		}
		debug(info)
	}
}

func bindMakeMap(ir register, typ reflect.Type) func(*frame) {
	return func(fr *frame) { fr.setReg(ir, reflect.MakeMap(typ).Interface()) }
}
func bindMakeMapWithSize(ir, iv register, typ reflect.Type) func(*frame) {
	return func(fr *frame) { fr.setReg(ir, reflect.MakeMapWithSize(typ, asInt(fr.reg(iv))).Interface()) }
}
func bindStaticMapUpdate(im, ik register, v reflect.Value) func(*frame) {
	return func(fr *frame) {
		vm := reflect.ValueOf(fr.reg(im))
		vm.SetMapIndex(mapKeyValue(vm, fr.reg(ik)), v)
	}
}
func bindMapUpdate(im, ik, iv register) func(*frame) {
	return func(fr *frame) { setMapIndex(reflect.ValueOf(fr.reg(im)), fr.reg(ik), fr.reg(iv)) }
}

// selectOperands contains everything needed to build a runtime select case.
type selectOperands struct {
	channel, send register
	dir           reflect.SelectDir
	hasSend       bool
	elem          reflect.Type
}

type stringIter struct {
	*strings.Reader
	i int
}

func (it *stringIter) next() tuple {
	okv := make(tuple, 3)
	ch, n, err := it.ReadRune()
	ok := err != io.EOF
	okv[0] = ok
	if ok {
		okv[1] = it.i
		okv[2] = ch
	}
	it.i += n
	return okv
}

type mapIter struct {
	iter *reflect.MapIter
	ok   bool
}

func (it *mapIter) next() tuple {
	it.ok = it.iter.Next()
	if !it.ok {
		return []value{false, nil, nil}
	}
	k, v := it.iter.Key().Interface(), it.iter.Value().Interface()
	return []value{true, k, v}
}

// phiDirectAssignment reports whether the existing Phi order is safe to run
// as sequential register copies for every predecessor.
func phiDirectAssignment(results []register, edges [][]register) bool {
	if len(results) == 0 || len(edges) == 0 {
		return false
	}
	for pred := range edges[0] {
		written := make(map[register]bool, len(results))
		for i, result := range results {
			source := edges[i][pred]
			if written[source] {
				return false
			}
			if source != result {
				written[result] = true
			}
		}
	}
	return true
}

func makeCallSpecializerInstr(interp *Interp, ifn *function, ia, dests []register, result register) func(*frame) {
	if ifn.nres == 1 {
		if result < 0 {
			return nil
		}
	} else if len(dests) != ifn.nres {
		return nil
	}
	for _, dest := range dests {
		if dest < 0 {
			return nil
		}
	}
	factory := callSpecializers[callSpecializerShape{len(ia), ifn.nres}]
	if factory == nil {
		return nil
	}
	return factory(interp, ifn, ia, dests, result)
}

func bindStaticCall(interp *Interp, ifn *function, ir register, ia, dests []register) func(*frame) {
	if ifn.Recover == nil {
		if run := makeCallSpecializerInstr(interp, ifn, ia, dests, ir); run != nil {
			return run
		}
		switch ifn.nres {
		case 0:
			return func(fr *frame) {
				interp.callFunctionByStackNoRecover0(fr, ifn, ir, ia)
			}
		case 1:
			return func(fr *frame) {
				interp.callFunctionByStackNoRecover1(fr, ifn, ir, ia)
			}
		default:
			return func(fr *frame) {
				interp.callFunctionByStackNoRecoverN(fr, ifn, ir, ia, dests)
			}
		}
	}
	switch ifn.nres {
	case 0:
		return func(fr *frame) {
			interp.callFunctionByStack0(fr, ifn, ir, ia)
		}
	case 1:
		return func(fr *frame) {
			interp.callFunctionByStack1(fr, ifn, ir, ia)
		}
	default:
		return func(fr *frame) {
			interp.callFunctionByStackN(fr, ifn, ir, ia, dests)
		}
	}
}

var typFramePtr = reflect.TypeOf((*frame)(nil))

func bindExternalCall(interp *Interp, ext reflect.Value, ir register, ia, dests []register) func(*frame) {
	if typ := ext.Type(); typ.NumIn() > 0 && typ.In(0) == typFramePtr {
		return func(fr *frame) {
			interp.callExternalWithFrameByStack(fr, ext, ir, ia, dests)
		}
	}
	return func(fr *frame) {
		interp.callExternalByStack(fr, ext, ir, ia, dests)
	}
}

func bindDynamicCall(interp *Interp, iv, ir register, ia, dests []register) func(*frame) {
	if supportFuncVal && (interp.config.Mode&DisableDynamicFuncCallAnalysis == 0) {
		return dynamicFunCall(interp, iv, ir, ia, dests)
	}
	return func(fr *frame) {
		fn := fr.reg(iv)
		v := reflect.ValueOf(fn)
		interp.callExternalByStack(fr, v, ir, ia, dests)
	}
}

var (
	typeOfType      = reflect.TypeOf(reflect.TypeOf(0))
	vfnMethod       = reflect.ValueOf(reflectx.MethodByIndex)
	vfnMethodByName = reflect.ValueOf(reflectx.MethodByName)
)

func findUserMethod(interp *Interp, typ reflect.Type, name string) (ext reflect.Value, ok bool) {
	if ext, ok = findOverrideInvokeMethod(interp, typ, name); ok {
		return
	}
	if m, ok := reflectx.MethodByName(typ, name); ok {
		// A promoted method from an embedded native type misses the
		// call-site key (typed against the embedding receiver); resolve
		// the declaring type so the override still applies.
		if ext, idx, ok := findDeclaredOverride(interp, typ, name); ok {
			return adaptEmbeddedOverride(ext, typ, idx), true
		}
		return m.Func, true
	}
	return
}

// findDeclaredOverride walks the embedded fields of an interpreted type and
// looks for an override registered on the type that actually declares the
// method. The invoke-site receiver (e.g. *main.W embedding *net.Dialer) would
// otherwise miss the key the override is registered under.
//
// The walk is breadth-first so the shallowest promotion wins, matching Go's
// selector rule, and it tracks visited types because mutually recursive
// embedding is legal Go.
func findDeclaredOverride(interp *Interp, typ reflect.Type, name string) (ext reflect.Value, idx []int, ok bool) {
	structOf := func(t reflect.Type) reflect.Type {
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return nil
		}
		return t
	}
	start := structOf(typ)
	if start == nil {
		return
	}
	visited := map[reflect.Type]bool{start: true}
	type item struct {
		typ reflect.Type
		idx []int
	}
	level := []item{{start, nil}}
	for len(level) > 0 {
		var next []item
		for _, it := range level {
			for i := 0; i < it.typ.NumField(); i++ {
				f := it.typ.Field(i)
				if !f.Anonymous {
					continue
				}
				childIdx := append(append([]int(nil), it.idx...), i)
				if _, has := reflectx.MethodByName(f.Type, name); has {
					if ext, ok = findOverrideInvokeMethod(interp, f.Type, name); ok {
						return ext, childIdx, true
					}
				}
				if t := structOf(f.Type); t != nil && !visited[t] {
					visited[t] = true
					next = append(next, item{t, childIdx})
				}
			}
		}
		level = next
	}
	return
}

// adaptEmbeddedOverride wraps an override declared on an embedded type so it
// can be called with the embedding receiver: the embedded field is extracted
// before forwarding to the replacement.
func adaptEmbeddedOverride(ext reflect.Value, typ reflect.Type, idx []int) reflect.Value {
	rt := ext.Type()
	base := 0
	if rt.NumIn() > 0 && rt.In(0) == typFramePtr {
		base = 1
	}
	ins := make([]reflect.Type, rt.NumIn())
	for i := 0; i < base; i++ {
		ins[i] = rt.In(i)
	}
	ins[base] = typ
	for i := base + 1; i < rt.NumIn(); i++ {
		ins[i] = rt.In(i)
	}
	outs := make([]reflect.Type, rt.NumOut())
	for i := range outs {
		outs[i] = rt.Out(i)
	}
	wt := reflect.FuncOf(ins, outs, rt.IsVariadic())
	return reflect.MakeFunc(wt, func(args []reflect.Value) []reflect.Value {
		rcv := args[base]
		for _, i := range idx {
			if rcv.Kind() == reflect.Ptr {
				if rcv.IsNil() {
					panic("invalid memory address or nil pointer dereference")
				}
				rcv = rcv.Elem()
			}
			rcv = rcv.Field(i)
		}
		callArgs := make([]reflect.Value, len(args))
		copy(callArgs[:base], args[:base])
		callArgs[base] = rcv
		copy(callArgs[base+1:], args[base+1:])
		if rt.IsVariadic() {
			return ext.CallSlice(callArgs)
		}
		return ext.Call(callArgs)
	})
}

func findExternMethod(interp *Interp, typ reflect.Type, name string) (ext reflect.Value, ok bool) {
	if ext, ok = findOverrideInvokeMethod(interp, typ, name); ok {
		return
	}
	return findExternMethodNative(typ, name)
}

// findExternMethodNative resolves a method on a native type without consulting
// the override map. Invoke sites that already probed the override map use it
// to avoid a second lookup on the common miss path.
func findExternMethodNative(typ reflect.Type, name string) (ext reflect.Value, ok bool) {
	if typ == typeOfType {
		switch name {
		case "Method":
			return vfnMethod, true
		case "MethodByName":
			return vfnMethodByName, true
		}
	}
	if m, ok := typ.MethodByName(name); ok {
		return m.Func, true
	}
	return
}

// checkOverrideReceiver panics with the override key when a registered
// replacement does not take the receiver its key declares, instead of failing
// deep in the call path with an opaque reflect error.
func checkOverrideReceiver(ext reflect.Value, star string, typ reflect.Type, key string) {
	if ext.Kind() != reflect.Func {
		panic(fmt.Sprintf("ixgo: override %s is not a func (%s)", key, ext.Kind()))
	}
	expected := typ
	if star == "*" {
		expected = reflect.PtrTo(typ)
	}
	rt := ext.Type()
	if rt.NumIn() == 0 {
		panic(fmt.Sprintf("ixgo: override %s must take a %s receiver, got no parameters", key, expected))
	}
	got := rt.In(0)
	if got == typFramePtr {
		// Externs registered with the hidden interpreter frame parameter
		// carry the receiver as the next argument.
		if rt.NumIn() < 2 {
			panic(fmt.Sprintf("ixgo: override %s must take a %s receiver, got only the frame", key, expected))
		}
		got = rt.In(1)
	}
	// An empty interface receiver accepts any value, so the call cannot fail
	// on assignability; typed receivers must match what the key declares.
	if got != expected && !isEmptyInterface(got) {
		panic(fmt.Sprintf("ixgo: override %s must take a %s receiver, got %s", key, expected, got))
	}
}

func isEmptyInterface(t reflect.Type) bool {
	return t.Kind() == reflect.Interface && t.NumMethod() == 0
}

// loadOverride looks up an override key in the per-Context map first and then
// in the process-global registry (package-level RegisterExternal).
func loadOverride(interp *Interp, key string) (ext reflect.Value, ok bool) {
	if m := interp.overrideMap(); m != nil {
		if v, found := m.Load(key); found {
			if ext, ok = v.(reflect.Value); ok {
				return
			}
		}
	}
	return lookupRegisteredExternal(key)
}

// findOverrideInvokeMethod lets RegisterExternal intercept method dispatch on
// native types the same way it intercepts direct calls: it is consulted by
// findUserMethod/findExternMethod and by the invoke paths before they fall
// back to native methods or direct-call adapters. Methods defined by the
// interpreted program itself (msets) take precedence and are not overridable.
func findOverrideInvokeMethod(interp *Interp, typ reflect.Type, name string) (ext reflect.Value, ok bool) {
	star := ""
	if typ.Kind() == reflect.Ptr {
		star = "*"
		typ = typ.Elem()
	}
	if typ.PkgPath() == "" {
		return
	}
	key := "(" + star + typ.PkgPath() + "." + typ.Name() + ")." + name
	if ext, ok = loadOverride(interp, key); ok {
		checkOverrideReceiver(ext, star, typ, key)
		return
	}
	// A value-receiver method is also callable through a pointer, so a
	// pointer-key miss falls back to the value form (directcall generators
	// register both forms for the same reason). The replacement's receiver is
	// then adapted to the pointer the invoke site actually holds.
	if star == "*" {
		vkey := "(" + typ.PkgPath() + "." + typ.Name() + ")." + name
		if ext, ok = loadOverride(interp, vkey); ok {
			ext = adaptValueReceiverOverride(ext, typ, vkey)
		}
	}
	return
}

// hasFrameParam reports whether an extern takes the hidden interpreter frame
// parameter as its first argument.
func hasFrameParam(ext reflect.Value) bool {
	typ := ext.Type()
	return typ.NumIn() > 0 && typ.In(0) == typFramePtr
}

// makeInvokeExternalCall builds the invoke executor for an override or extern
// replacement, using the frame-aware call path when the extern takes the
// hidden interpreter frame parameter.
func makeInvokeExternalCall(interp *Interp, ext reflect.Value, ir register, ia, dests []register) func(*frame) {
	if hasFrameParam(ext) {
		return func(fr *frame) {
			interp.callExternalWithFrameByStack(fr, ext, ir, ia, dests)
		}
	}
	return func(fr *frame) {
		interp.callExternalByStack(fr, ext, ir, ia, dests)
	}
}

// invokeCacheEntry is a cached per-receiver invoke executor paired with the
// override version it resolved at. A version mismatch re-resolves, so a
// RegisterExternal call after compilation takes effect on invoke sites.
type invokeCacheEntry struct {
	fn  func(*frame)
	ver uint64
}

// adaptValueReceiverOverride wraps a value-receiver replacement so a call
// site holding a *T receiver can invoke it: the wrapper's first parameter is
// *T and it dereferences the argument before calling the replacement. A
// replacement whose signature does not take a value receiver is a user
// configuration error and panics with the key in the message.
func adaptValueReceiverOverride(ext reflect.Value, typ reflect.Type, key string) reflect.Value {
	if ext.Kind() != reflect.Func {
		panic(fmt.Sprintf("ixgo: override %s is not a func (%s)", key, ext.Kind()))
	}
	rt := ext.Type()
	base := 0
	if rt.NumIn() > 0 && rt.In(0) == typFramePtr {
		base = 1
	}
	if rt.NumIn() <= base {
		panic(fmt.Sprintf("ixgo: override %s must take a %s receiver, got no parameters", key, typ))
	}
	if got := rt.In(base); got != typ && !isEmptyInterface(got) {
		panic(fmt.Sprintf("ixgo: override %s must take a %s receiver, got %s", key, typ, got))
	}
	ins := make([]reflect.Type, rt.NumIn())
	for i := 0; i < base; i++ {
		ins[i] = rt.In(i)
	}
	ins[base] = reflect.PtrTo(typ)
	for i := base + 1; i < rt.NumIn(); i++ {
		ins[i] = rt.In(i)
	}
	outs := make([]reflect.Type, rt.NumOut())
	for i := range outs {
		outs[i] = rt.Out(i)
	}
	wt := reflect.FuncOf(ins, outs, rt.IsVariadic())
	return reflect.MakeFunc(wt, func(args []reflect.Value) []reflect.Value {
		recv := args[base]
		if recv.IsNil() {
			panic("invalid memory address or nil pointer dereference")
		}
		args[base] = recv.Elem()
		if rt.IsVariadic() {
			return ext.CallSlice(args)
		}
		return ext.Call(args)
	})
}

// makeInvokeAdapterMethod wraps a direct-call adapter for an invoke site,
// handling elided tuple slots with a scratch register. Shared by the stack
// and instruction backends so the adapter logic stays in one place.
func makeInvokeAdapterMethod(interp *Interp, adapter DirectCallAdapter, ir, iv register, ia, dests []register) func(*frame) {
	return func(fr *frame) {
		if dests == nil {
			interp.invokeDirectCall(fr, adapter, ir, ia)
			return
		}
		// Adapters return a tuple, while invokes may elide its slot.
		scratch := ir
		if scratch < 0 {
			scratch = iv
		}
		spare := fr.reg(scratch)
		interp.invokeDirectCall(fr, adapter, scratch, ia)
		values := fr.reg(scratch).(tuple)
		fr.setReg(scratch, spare)
		for i, dest := range dests {
			if dest >= 0 {
				fr.setReg(dest, values[i])
			}
		}
	}
}

func (i *Interp) findMethod(typ reflect.Type, mname string) (fn *function, ok bool) {
	if mset, mok := i.msets[typ]; mok {
		fn, ok = mset[mname]
	}
	return
}

// bindSingleArgMethod fixes the receiver, argument and result slots while
// retaining the regular frame runner for recovery, tracing and exit checks.
func bindSingleArgMethod(fn *function, recv, arg, result register) func(*frame) {
	if fn.nres != 1 || fn.narg != 2 {
		panic("ixgo: single-argument method requires one result and two parameter slots")
	}
	return func(fr *frame) {
		if fn.frameCacheSafe && fr.pfn != nil && fr.pfn.childFrameReg >= 0 {
			runSingleArgMethodFromCaller(fr, fn, recv, arg, result)
			return
		}
		child := fn.allocFrame(fr)
		slots := child.stack[:3]
		slots[1] = fr.stack[recv]
		slots[2] = fr.stack[arg]
		child.run()
		fr.stack[result] = slots[0]
		fn.deleteFrame(fr, child)
	}
}

func runSingleArgMethodFromCaller(fr *frame, fn *function, recv, arg, result register) {
	child := fn.allocFrameFromCaller(fr)
	slots := child.stack[:3]
	slots[1] = fr.stack[recv]
	slots[2] = fr.stack[arg]
	child.run()
	fr.stack[result] = slots[0]
	fn.deleteFrameToCaller(fr, child)
}

func bindInvoke(interp *Interp, instr funcInstr, mname string, ir, iv register, ia, dests []register) func(*frame) {
	ia = append([]register{iv}, ia...)
	// A call site commonly sees one concrete receiver. Keep its first
	// binding available without hashing the type on every invocation.
	type methodBinding struct {
		typ  reflect.Type
		ver  uint64
		call func(*frame)
	}
	var first atomic.Pointer[methodBinding]
	var methods sync.Map // map[reflect.Type]invokeCacheEntry
	return func(fr *frame) {
		// Keep the receiver slot read in the cache-hit closure.
		v := fr.stack[iv]
		if v == nil {
			panic(fr.runtimeError(instr, "invalid memory address or nil pointer dereference"))
		}
		rtype := reflect.TypeOf(v)
		ver := interp.overrideVersion()
		if binding := first.Load(); binding != nil && binding.typ == rtype && binding.ver == ver {
			binding.call(fr)
			return
		}
		if e, ok := methods.Load(rtype); ok {
			e := e.(invokeCacheEntry)
			if e.ver == ver {
				e.fn(fr)
				return
			}
		}

		var method func(*frame)
		// Find an interpreted method.
		if mset, ok := interp.msets[rtype]; ok {
			if fn, ok := mset[mname]; ok {
				if fn.nres == 1 && len(ia) == 2 && dests == nil {
					method = bindSingleArgMethod(fn, ia[0], ia[1], ir)
				} else {
					method = func(fr *frame) {
						interp.callFunctionByStack(fr, fn, ir, ia, dests)
					}
				}
			} else {
				ext, found := findUserMethod(interp, rtype, mname)
				if !found {
					panic(fr.plainError(instr, fmt.Sprintf("no code for method: %v.%v", rtype, mname)))
				}
				method = makeInvokeExternalCall(interp, ext, ir, ia, dests)
			}
		} else if ext, found := findOverrideInvokeMethod(interp, rtype, mname); found {
			method = makeInvokeExternalCall(interp, ext, ir, ia, dests)
		} else if adapter, ok := resolveInvokeDirectCall(rtype, mname); ok {
			if dests == nil {
				method = bindDirectCall(interp, adapter, ir, ia)
			} else {
				method = func(fr *frame) {
					// Elided tuples still need a temporary result slot for adapters.
					scratch := ir
					if scratch < 0 {
						scratch = iv
					}
					spare := fr.reg(scratch)
					interp.invokeDirectCall(fr, adapter, scratch, ia)
					values := fr.reg(scratch).(tuple)
					fr.setReg(scratch, spare)
					for j, dest := range dests {
						if dest >= 0 {
							fr.setReg(dest, values[j])
						}
					}
				}
			}
		} else {
			ext, found := findExternMethodNative(rtype, mname)
			if !found {
				panic(fr.plainError(instr, fmt.Sprintf("no code for method: %v.%v", rtype, mname)))
			}
			method = makeInvokeExternalCall(interp, ext, ir, ia, dests)
		}
		methods.Store(rtype, invokeCacheEntry{fn: method, ver: ver})
		bound := method
		if b := first.Load(); b == nil || b.ver != ver {
			first.Store(&methodBinding{rtype, ver, bound})
		}
		bound(fr)
	}
}

func bindDefer(interp *Interp, desc callDescription, interfaceArgs []bool) func(*frame) {
	return func(fr *frame) {
		fn, args := desc.prepare(interp, fr)
		fr._defer = &_defer{
			fn:            fn,
			args:          args,
			interfaceArgs: interfaceArgs,
			tail:          fr._defer,
		}
	}
}

func bindOuterDefer(interp *Interp, desc callDescription, interfaceArgs []bool, id register) func(*frame) {
	return func(fr *frame) {
		fn, args := desc.prepare(interp, fr)
		d := &_defer{
			fn:            fn,
			args:          args,
			interfaceArgs: interfaceArgs,
		}
		// ssa:deferstack token is &owner._defer, captured by the yield
		// closure. Writing through it matches gc's deferprocat and works
		// when yield runs on another goroutine. After x/tools v0.52 the
		// token may be boxed as unsafe.Pointer.
		head, ok := deferStackHead(fr.reg(id))
		if !ok {
			panic("range-over-func defer: missing deferstack token")
		}
		pushDeferAt(head, d)
	}
}

// callDescription resolves static targets during compilation. Dynamic calls only
// read registers and method bindings when arguments are evaluated.
type callDescription struct {
	target   value
	closure  *function
	bindings []register
	receiver register
	method   string
	args     []register
}

func (d *callDescription) prepare(i *Interp, fr *frame) (fv value, args []value) {
	fv = d.target
	if d.method != "" {
		v := fr.reg(d.receiver)
		typ := reflect.TypeOf(v)
		if methods, ok := i.msets[typ]; ok {
			if fn, ok := methods[d.method]; ok {
				fv = fn
			} else {
				ext, ok := findUserMethod(i, typ, d.method)
				if !ok {
					panic(fmt.Errorf("no code for method: %v.%v", typ, d.method))
				}
				fv = ext
			}
		} else {
			ext, ok := findExternMethod(i, typ, d.method)
			if !ok {
				panic(fmt.Errorf("no code for method: %v.%v", typ, d.method))
			}
			fv = ext
		}
		args = append(args, v)
	} else if d.closure != nil {
		env := make([]value, len(d.bindings))
		for n, reg := range d.bindings {
			env[n] = fr.reg(reg)
		}
		fv = &closure{pfn: d.closure, env: env}
	} else if fv == nil {
		fv = fr.reg(d.receiver)
	}
	for _, reg := range d.args {
		args = append(args, fr.reg(reg))
	}
	return
}

// builtinFunction also accepts compiler builtins for compiler-aware helpers.
type builtinFunction interface {
	funcInstr
	Name() string
}
type builtinDescription struct{ name string }

func (b *builtinDescription) Name() string   { return b.name }
func (b *builtinDescription) String() string { return b.name }
func (b *builtinDescription) Pos() token.Pos { return token.NoPos }
func (d *callDescription) builtinName() string {
	if b, ok := d.target.(*builtinDescription); ok {
		return b.name
	}
	return ""
}

func bindUintptrConstant(ir register, v uintptr) func(*frame) {
	return func(fr *frame) { fr.setReg(ir, v) }
}

func bindPlainError(source funcInstr, msg string) func(*frame) {
	return func(fr *frame) { panic(fr.plainError(source, msg)) }
}

func bindEvalCall(run func(*frame), eval func(interface{}, ...interface{}), source funcInstr, result register, count int) func(*frame) {
	switch count {
	case 0:
		return func(fr *frame) { run(fr); eval(source) }
	case 1:
		return func(fr *frame) { run(fr); eval(source, fr.reg(result)) }
	default:
		return func(fr *frame) {
			run(fr)
			// A call with elided extracts leaves the tuple register unset.
			if results, ok := fr.reg(result).(tuple); ok {
				eval(source, results...)
			}
		}
	}
}

func bindTraceInstruction(run func(*frame), text string, blockStart bool, block int, comment string, returns bool) func(*frame) {
	return func(fr *frame) {
		if blockStart {
			if block == 0 {
				p := fr.pfn
				log.Printf("Entering %v%v.", p.metadata.name, loc(p.metadata.fileSet, p.metadata.entryPos))
			}
			log.Printf(".%v %v\n", block, comment)
		}
		log.Print(text)
		run(fr)
		if returns {
			if caller := fr.caller; caller != nil && caller.pfn != nil {
				p, pc := caller.pfn, int(caller.ipc)-1
				if pc >= 0 && pc < len(p.metadata.traceInstructions) {
					log.Printf("Leaving %v, resuming %v call %v%v.\n", fr.pfn.metadata.name, p.metadata.name, p.metadata.traceInstructions[pc], loc(p.metadata.fileSet, p.PosForPC(pc)))
					return
				}
			}
			log.Printf("Leaving %v.\n", fr.pfn.metadata.name)
		}
	}
}

func (p *function) installEntryHook(hook func(*Frame)) {
	first := p.Instrs[0]
	p.replaceInstruction(0, func(fr *frame) {
		hook(fr)
		first(fr)
	})
}

func (p *function) installLeaveHook(hook reflect.Value, arg func(*Frame) value) {
	first := p.Instrs[0]
	p.replaceInstruction(0, func(fr *frame) {
		// Register first so the hook runs after user defers.
		pushDeferAt(&fr._defer, &_defer{fn: hook, args: []value{arg(fr)}})
		first(fr)
	})
}

func (p *function) installDeferredReturn(pc int, regs []register) {
	orig := p.Instrs[pc]
	p.replaceInstruction(pc, func(fr *frame) {
		if fr._defer != nil {
			fr.runDefers()
		}
		orig(fr)
		for i, reg := range regs {
			if reg >= 0 {
				if ptr := fr.reg(reg); ptr != nil {
					fr.stack[i] = reflect.ValueOf(ptr).Elem().Interface()
				}
			}
		}
	})
}

func loc(fset *token.FileSet, pos token.Pos) string {
	if pos == token.NoPos {
		return ""
	}
	return " at " + fset.Position(pos).String()
}

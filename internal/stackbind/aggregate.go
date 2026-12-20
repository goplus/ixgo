/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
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

package stackbind

import (
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/reflectx"
)

const maxSliceLen = min(1<<59, int64(math.MaxInt))

func bindFieldAddr(dst, src register, field reflect.StructField, source interp.Source) interp.Instruction {
	return func(fr *frame) {
		p := reflect.ValueOf(fr.Get(src))
		if !p.IsValid() || p.IsNil() {
			fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
		}
		fr.Set(dst, reflect.NewAt(field.Type, unsafe.Add(p.UnsafePointer(), field.Offset)).Interface())
	}
}

func bindCachedFieldAddr(dst, src, cache register, field reflect.StructField, source interp.Source) interp.Instruction {
	bind := bindFieldAddr(dst, src, field, source)
	return func(fr *frame) {
		receiver := fr.Stack[src]
		if fr.Stack[dst] != nil && fr.Stack[cache] == receiver {
			return
		}
		bind(fr)
		fr.Stack[cache] = receiver
	}
}

func fieldX(v value, index int) (value, error) {
	x := reflect.ValueOf(v)
	for x.Kind() == reflect.Ptr {
		x = x.Elem()
	}
	if !x.IsValid() {
		return nil, fmt.Errorf("invalid memory address or nil pointer dereference")
	}
	return reflectx.FieldX(x, index).Interface(), nil
}

func bindMakeChan(ir, is register, typ reflect.Type, source interp.Source) func(*frame) {
	if typ.ChanDir() == reflect.BothDir {
		return func(fr *frame) {
			size := fr.Get(is)
			buffer := asInt(size)
			if buffer < 0 {
				fr.RaiseRuntimeError(source, "makechan: size out of range")
			}
			fr.Set(ir, reflect.MakeChan(typ, buffer).Interface())
		}
	}
	ctyp := reflect.ChanOf(reflect.BothDir, typ.Elem())
	return func(fr *frame) {
		size := fr.Get(is)
		buffer := asInt(size)
		if buffer < 0 {
			fr.RaiseRuntimeError(source, "makechan: size out of range")
		}
		fr.Set(ir, reflect.MakeChan(ctyp, buffer).Convert(typ).Interface())
	}
}

func bindMakeSlice(ir, il, ic register, typ reflect.Type, source interp.Source) func(*frame) {
	return func(fr *frame) {
		Len := asInt(fr.Get(il))
		if Len < 0 || int64(Len) >= maxSliceLen {
			fr.RaiseRuntimeError(source, "makeslice: len out of range")
		}
		Cap := asInt(fr.Get(ic))
		if Cap < 0 || int64(Cap) >= maxSliceLen {
			fr.RaiseRuntimeError(source, "makeslice: cap out of range")
		}
		if Len > Cap {
			fr.RaiseRuntimeError(source, "makeslice: cap out of range")
		}
		fr.Set(ir, reflect.MakeSlice(typ, Len, Cap).Interface())
	}
}

func bindSlice(ir, ix, ih, il, im register, typ reflect.Type, isNamed bool, bounds sliceOperands, makesliceCheck bool, source interp.Source) func(*frame) {
	if isNamed {
		return func(fr *frame) {
			fr.Set(ir, slice(fr, source, bounds, makesliceCheck, ix, ih, il, im).Convert(typ).Interface())
		}
	}
	return func(fr *frame) {
		fr.Set(ir, slice(fr, source, bounds, makesliceCheck, ix, ih, il, im).Interface())
	}
}

func bindField(ir, ix register, field int, source interp.Source) func(*frame) {
	return func(fr *frame) {
		v, err := fieldX(fr.Get(ix), field)
		if err != nil {
			fr.RaiseRuntimeError(source, err.Error())
		}
		fr.Set(ir, v)
	}
}

func bindIndexAddr(ir, ix, ii register, source interp.Source) func(*frame) {
	return func(fr *frame) {
		x := fr.Get(ix)
		idx := fr.Get(ii)
		v := reflect.ValueOf(x)
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		switch v.Kind() {
		case reflect.Slice:
		case reflect.Array:
		case reflect.Invalid:
			fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
		default:
			panic(fmt.Sprintf("unexpected x type in IndexAddr: %T", x))
		}
		i := interp.CheckedIndex(fr, source, idx, v.Len())
		fr.Set(ir, v.Index(i).Addr().Interface())
	}
}

func bindIndex(ir, ix, ii register, source interp.Source) func(*frame) {
	return func(fr *frame) {
		x := fr.Get(ix)
		idx := fr.Get(ii)
		v := reflect.ValueOf(x)
		i := interp.CheckedIndex(fr, source, idx, v.Len())
		if v.Kind() == reflect.String {
			fr.Set(ir, v.String()[i])
			return
		}
		fr.Set(ir, v.Index(i).Interface())
	}
}

func bindLookup(ir, ix, ii register, typ reflect.Type, commaOK bool, source interp.Source) func(*frame) {
	switch typ.Kind() {
	case reflect.String:
		return bindIndex(ir, ix, ii, source)
	case reflect.Map:
		return func(fr *frame) {
			m := fr.Get(ix)
			idx := fr.Get(ii)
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
				fr.Set(ir, interp.Tuple{rv, ok})
			} else {
				fr.Set(ir, rv)
			}
		}
	default:
		panic("unreachable")
	}
}

func bindSelect(ir register, blocking bool, states []selectOperands) func(*frame) {
	return func(fr *frame) {
		cases := make([]reflect.SelectCase, 0, len(states)+1)
		if !blocking {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
		}
		for _, state := range states {
			ch := reflect.ValueOf(fr.Get(state.channel))
			var send reflect.Value
			if state.hasSend {
				v := fr.Get(state.send)
				if v == nil {
					send = reflect.New(state.elem).Elem()
				} else {
					send = reflect.ValueOf(v)
				}
			}
			cases = append(cases, reflect.SelectCase{Dir: state.dir, Chan: ch, Send: send})
		}
		if fr.Function.ReleaseOnChannel {
			fr.Release()
		}
		chosen, recv, recvOk := fr.ChanSelect(cases, blocking)
		if chosen < 0 {
			return
		}
		if !blocking {
			// default case should have index -1.
			chosen--
		}
		r := interp.Tuple{chosen, recvOk}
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
		fr.Set(ir, r)
	}
}

func bindSliceToArrayPointer(ir, ix register, typ reflect.Type, source interp.Source) func(*frame) {
	return func(fr *frame) {
		x := fr.Get(ix)
		v := reflect.ValueOf(x)
		vLen := v.Len()
		tLen := typ.Elem().Len()
		if tLen > vLen {
			fr.RaiseRuntimeError(source, fmt.Sprintf("cannot convert slice with length %v to array or pointer to array with length %v", vLen, tLen))
		}
		fr.Set(ir, v.Convert(typ).Interface())
	}
}

func bindRange(ir, ix register, kind reflect.Kind) func(*frame) {
	switch kind {
	case reflect.String:
		return func(fr *frame) {
			v := reflect.ValueOf(fr.Get(ix)).String()
			fr.Set(ir, &stringIter{Reader: strings.NewReader(v)})
		}
	case reflect.Map:
		return func(fr *frame) {
			v := fr.Get(ix)
			fr.Set(ir, &mapIter{iter: reflect.ValueOf(v).MapRange()})
		}
	default:
		panic("unreachable")
	}
}

func bindNext(ir, ii register, isString bool) func(*frame) {
	if isString {
		return func(fr *frame) {
			fr.Set(ir, fr.Get(ii).(*stringIter).next())
		}
	}
	return func(fr *frame) {
		fr.Set(ir, fr.Get(ii).(*mapIter).next())
	}
}

func bindMakeMap(ir register, typ reflect.Type) func(*frame) {
	return func(fr *frame) { fr.Set(ir, reflect.MakeMap(typ).Interface()) }
}
func bindMakeMapWithSize(ir, iv register, typ reflect.Type) func(*frame) {
	return func(fr *frame) { fr.Set(ir, reflect.MakeMapWithSize(typ, asInt(fr.Get(iv))).Interface()) }
}
func bindMapUpdate(im, ik, iv register) func(*frame) {
	return func(fr *frame) { setMapIndex(reflect.ValueOf(fr.Get(im)), fr.Get(ik), fr.Get(iv)) }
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

func (it *stringIter) next() interp.Tuple {
	okv := make(interp.Tuple, 3)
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
}

func (it *mapIter) next() interp.Tuple {
	if !it.iter.Next() {
		return []value{false, nil, nil}
	}
	k, v := it.iter.Key().Interface(), it.iter.Value().Interface()
	return []value{true, k, v}
}

func asInt(x value) int {
	switch x := x.(type) {
	case int:
		return x
	case int8:
		return int(x)
	case int16:
		return int(x)
	case int32:
		return int(x)
	case int64:
		return int(x)
	case uint:
		return int(x)
	case uint8:
		return int(x)
	case uint16:
		return int(x)
	case uint32:
		return int(x)
	case uint64:
		return int(x)
	case uintptr:
		return int(x)
	default:
		v := reflect.ValueOf(x)
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(v.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return int(v.Uint())
		}
	}
	panic(fmt.Sprintf("cannot convert %T to int", x))
}

type sliceOperands struct {
	low, high, max bool
}

func slice(fr *frame, instr interp.Source, bounds sliceOperands, makesliceCheck bool, ix, ih, il, im register) reflect.Value {
	var low, high, maximum value
	if bounds.low {
		low = fr.Get(il)
	}
	if bounds.high {
		high = fr.Get(ih)
	}
	if bounds.max {
		maximum = fr.Get(im)
	}
	return interp.CheckedSlice(fr, instr, reflect.ValueOf(fr.Get(ix)), low, high, maximum, makesliceCheck)
}

func mapKeyValue(m reflect.Value, key value) reflect.Value {
	if key == nil {
		return reflect.Zero(m.Type().Key())
	}
	return reflect.ValueOf(key)
}

// setMapIndex assigns elem under key, preserving nil interface elements as entries.
func setMapIndex(m reflect.Value, key, elem value) {
	v := reflect.ValueOf(elem)
	if elem == nil {
		// SetMapIndex interprets an invalid value as deletion, not assignment.
		v = reflect.Zero(m.Type().Elem())
	}
	m.SetMapIndex(mapKeyValue(m, key), v)
}

func bindSend(ch, src register) interp.Instruction {
	return func(fr *frame) {
		c := reflect.ValueOf(fr.Get(ch))
		v := reflect.ValueOf(fr.Get(src))
		if !v.IsValid() {
			v = reflect.Zero(c.Type().Elem())
		}
		if fr.Function.ReleaseOnChannel {
			fr.Release()
		}
		fr.ChanSend(c, v)
	}
}

func bindTypeAssert(dst, src register, target, sourceType reflect.Type, commaOK, reportFailures bool, source interp.Source, describe func(target, source, actual reflect.Type) string) interp.Instruction {
	return func(fr *frame) {
		v := fr.Get(src)
		rt := reflect.TypeOf(v)
		ok := rt == target || rt != nil && target.Kind() == reflect.Interface && rt.Implements(target)
		if !ok {
			if !commaOK || reportFailures {
				message, plain := assertionFailure(target, sourceType, rt, describe)
				if commaOK {
					var err error = interp.PlainError(message)
					if !plain {
						err = fr.RuntimeError(message)
					}
					fr.ReportError(source, err)
				} else if plain {
					fr.RaisePlainError(source, message)
				} else {
					fr.RaiseRuntimeError(source, message)
				}
			}
			v = reflect.Zero(target).Interface()
		} else if rt != target {
			v = reflect.ValueOf(v).Convert(target).Interface()
		}
		if commaOK {
			v = interp.Tuple{v, ok}
		}
		fr.Set(dst, v)
	}
}

func assertionFailure(target, source, actual reflect.Type, describe func(target, source, actual reflect.Type) string) (message string, plain bool) {
	if actual == nil {
		if source == reflect.TypeFor[error]() {
			return "invalid memory address or nil pointer dereference", false
		}
		if source == target {
			return fmt.Sprintf("interface conversion: interface is nil, not %v", target), true
		}
		return fmt.Sprintf("interface conversion: %v is nil, not %v", source, target), true
	}
	if describe != nil {
		if message := describe(target, source, actual); message != "" {
			return message, false
		}
	}
	return fmt.Sprintf("interface conversion: %v is %v, not %v", source, actual, target), false
}

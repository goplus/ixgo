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

package interp

import (
	"fmt"
	"math"
	"reflect"
)

// boundIndex is an integer used as a slice or array index.
// ok means n is a non-negative int that can be used as an index.
// signedNeg means the original value was a negative signed integer.
// disp is set only on the panic path so the success path does not box.
type boundIndex struct {
	n         int
	disp      any
	signedNeg bool
	ok        bool
}

func boundFromSigned(i int64) boundIndex {
	if i < 0 {
		return boundIndex{n: int(i), disp: i, signedNeg: true}
	}
	if uint64(i) > uint64(math.MaxInt) {
		return boundIndex{disp: i}
	}
	return boundIndex{n: int(i), ok: true}
}

func boundFromUnsigned(u uint64) boundIndex {
	if u > uint64(math.MaxInt) {
		return boundIndex{disp: u}
	}
	return boundIndex{n: int(u), ok: true}
}

func (b boundIndex) msg() any {
	if b.ok {
		return b.n
	}
	return b.disp
}

// asBound converts x, which must be an integer, to a boundIndex.
// Unsigned values that do not fit in int are reported as !ok (not signedNeg),
// so panic text prints the original unsigned value with length/capacity.
func asBound(x Value) boundIndex {
	switch v := x.(type) {
	case int:
		return boundFromSigned(int64(v))
	case int8:
		return boundFromSigned(int64(v))
	case int16:
		return boundFromSigned(int64(v))
	case int32:
		return boundFromSigned(int64(v))
	case int64:
		return boundFromSigned(v)
	case uint:
		return boundFromUnsigned(uint64(v))
	case uint8:
		return boundFromUnsigned(uint64(v))
	case uint16:
		return boundFromUnsigned(uint64(v))
	case uint32:
		return boundFromUnsigned(uint64(v))
	case uint64:
		return boundFromUnsigned(v)
	case uintptr:
		return boundFromUnsigned(uint64(v))
	default:
		rv := reflect.ValueOf(x)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return boundFromSigned(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return boundFromUnsigned(rv.Uint())
		}
	}
	panic(fmt.Sprintf("cannot convert %T to boundIndex", x))
}

func panicIndexBound(fr *Frame, instr Source, idx boundIndex, length int) {
	if idx.signedNeg {
		fr.RaiseRuntimeError(instr, fmt.Sprintf("index out of range [%v]", idx.msg()))
	}
	fr.RaiseRuntimeError(instr, fmt.Sprintf("index out of range [%v] with length %v", idx.msg(), length))
}

// CheckedIndex returns an index within length or raises a runtime error.
func CheckedIndex(fr *Frame, instr Source, x Value, length int) int {
	idx := asBound(x)
	if !idx.ok || idx.n >= length {
		panicIndexBound(fr, instr, idx, length)
	}
	return idx.n
}

// CheckedSlice slices v using nil for omitted bounds.
func CheckedSlice(fr *Frame, instr Source, v reflect.Value, low, high, maximum Value, makesliceCheck bool) reflect.Value {
	var Len, Cap int
	// *array
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	kind := v.Kind()
	if !v.IsValid() {
		fr.RaiseRuntimeError(instr, "invalid memory address or nil pointer dereference")
	}
	switch kind {
	case reflect.String:
		Len = v.Len()
		Cap = Len
	case reflect.Slice, reflect.Array:
		Len = v.Len()
		Cap = v.Cap()
	}

	lo := boundIndex{n: 0, ok: true}
	hi := boundIndex{n: Len, ok: true}
	max := boundIndex{n: Cap, ok: true}
	var slice3 bool
	if low != nil {
		lo = asBound(low)
	}
	if high != nil {
		hi = asBound(high)
	}
	if maximum != nil {
		max = asBound(maximum)
		slice3 = true
	}

	if makesliceCheck {
		if !hi.ok || hi.signedNeg {
			fr.RaiseRuntimeError(instr, "makeslice: len out of range")
		} else if !max.ok || max.signedNeg || hi.n > max.n {
			fr.RaiseRuntimeError(instr, "makeslice: cap out of range")
		}
	} else {
		if slice3 {
			if max.signedNeg {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [::%v]", max.msg()))
			} else if !max.ok || max.n > Cap {
				if kind == reflect.Slice {
					fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [::%v] with capacity %v", max.msg(), Cap))
				} else {
					fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [::%v] with length %v", max.msg(), Cap))
				}
			} else if hi.signedNeg {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [:%v:]", hi.msg()))
			} else if !hi.ok || hi.n > max.n {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [:%v:%v]", hi.msg(), max.msg()))
			} else if lo.signedNeg {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [%v::]", lo.msg()))
			} else if !lo.ok || lo.n > hi.n {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [%v:%v:]", lo.msg(), hi.msg()))
			}
		} else {
			if hi.signedNeg {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [:%v]", hi.msg()))
			} else if !hi.ok || hi.n > Cap {
				if kind == reflect.Slice {
					fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [:%v] with capacity %v", hi.msg(), Cap))
				} else {
					fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [:%v] with length %v", hi.msg(), Cap))
				}
			} else if lo.signedNeg {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [%v:]", lo.msg()))
			} else if !lo.ok || lo.n > hi.n {
				fr.RaiseRuntimeError(instr, fmt.Sprintf("slice bounds out of range [%v:%v]", lo.msg(), hi.msg()))
			}
		}
	}
	switch kind {
	case reflect.String:
		// optimization x[len(x):], see $GOROOT/test/slicecap.go
		if lo.n == hi.n {
			return v.Slice(0, 0)
		}
		return v.Slice(lo.n, hi.n)
	case reflect.Slice, reflect.Array:
		return v.Slice3(lo.n, hi.n, max.n)
	}
	panic(fmt.Sprintf("slice: unexpected kind: %v", kind))
}

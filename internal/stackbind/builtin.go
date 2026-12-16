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

package stackbind

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/visualfc/xtype"
)

// bindBuiltin binds a builtin to resolved stack operands, or returns nil if unsupported.
func bindBuiltin(source interp.Source, name string, ir register, ia []register, interfaceArgs []bool) interp.Instruction {
	switch name {
	case "append":
		if len(ia) == 1 {
			return func(fr *frame) {
				fr.Set(ir, fr.Get(ia[0]))
			}
		}
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			v0 := reflect.ValueOf(arg0)
			v1 := reflect.ValueOf(arg1)
			// append([]byte, ...string) []byte
			if v1.Kind() == reflect.String {
				v1 = reflect.ValueOf([]byte(v1.String()))
			}
			i0 := v0.Len()
			i1 := v1.Len()
			if i0+i1 < i0 {
				fr.RaiseRuntimeError(source, "len out of range")
			}
			fr.Set(ir, reflect.AppendSlice(v0, v1).Interface())
		}
	case "copy": // copy([]T, []T) int or copy([]byte, string) int
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			n := reflect.Copy(reflect.ValueOf(arg0), reflect.ValueOf(arg1))
			if ir >= 0 {
				fr.Set(ir, n)
			}
		}

	case "close": // close(chan T)
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			reflect.ValueOf(arg0).Close()
		}

	case "delete": // delete(map[K]value, K)
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			m := reflect.ValueOf(arg0)
			m.SetMapIndex(mapKeyValue(m, arg1), reflect.Value{})
		}

	case "print", "println":
		ln := name == "println"
		regs := ia
		if regs == nil {
			regs = []register{}
		}
		return func(fr *frame) { fr.Print(ln, interfaceArgs, fr.Stack, regs) }

	case "len":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			fr.Set(ir, reflect.ValueOf(arg0).Len())
		}

	case "cap":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			fr.Set(ir, reflect.ValueOf(arg0).Cap())
		}

	case "real":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			c := reflect.ValueOf(arg0)
			switch c.Kind() {
			case reflect.Complex64:
				fr.Set(ir, real(complex64(c.Complex())))
			case reflect.Complex128:
				fr.Set(ir, real(c.Complex()))
			default:
				panic(fmt.Sprintf("real: illegal operand: %T", c))
			}
		}

	case "imag":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			c := reflect.ValueOf(arg0)
			switch c.Kind() {
			case reflect.Complex64:
				fr.Set(ir, imag(complex64(c.Complex())))
			case reflect.Complex128:
				fr.Set(ir, imag(c.Complex()))
			default:
				panic(fmt.Sprintf("imag: illegal operand: %T", c))
			}
		}

	case "complex":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			r := reflect.ValueOf(arg0)
			i := reflect.ValueOf(arg1)
			switch r.Kind() {
			case reflect.Float32:
				fr.Set(ir, complex(float32(r.Float()), float32(i.Float())))
			case reflect.Float64:
				fr.Set(ir, complex(r.Float(), i.Float()))
			default:
				panic(fmt.Sprintf("complex: illegal operand: %v", r.Kind()))
			}
		}

	case "panic":
		return bindPanicAt(ia[0], source)
	case "recover":
		return bindRecover(ir)

	case "ssa:wrapnilchk":
		return func(fr *frame) {
			recv := fr.Get(ia[0])
			if reflect.ValueOf(recv).IsNil() {
				recvType := fr.Get(ia[1])
				methodName := fr.Get(ia[2])
				var info value
				if s, ok := recvType.(string); ok && strings.HasPrefix(s, "main.") {
					info = s[5:]
				} else {
					info = recvType
				}
				fr.RaisePlainError(source, fmt.Sprintf("value method %s.%s called using nil *%s pointer",
					recvType, methodName, info))
			}
			fr.Set(ir, recv)
		}

	case "Add":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			ptr := arg0.(unsafe.Pointer)
			length := asInt(arg1)
			fr.Set(ir, unsafe.Add(ptr, length))
		}
	case "Slice":
		//func Slice(ptr *ArbitraryType, len IntegerType) []ArbitraryType
		//(*[len]ArbitraryType)(unsafe.Pointer(ptr))[:]
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			arg1 := fr.Get(ia[1])
			ptr := reflect.ValueOf(arg0)
			etyp := ptr.Type().Elem()
			length := asInt(arg1)
			if ptr.IsNil() {
				if length == 0 {
					fr.Set(ir, reflect.New(reflect.SliceOf(etyp)).Elem().Interface())
					return
				}
				fr.RaiseRuntimeError(source, "unsafe.Slice: ptr is nil and len is not zero")
			}
			mem, overflow := mulUintptr(etyp.Size(), uintptr(length))
			if overflow || mem > -uintptr(ptr.Pointer()) {
				fr.RaiseRuntimeError(source, "unsafe.Slice: len out of range")
			}
			typ := reflect.ArrayOf(length, etyp)
			v := reflect.NewAt(typ, ptr.UnsafePointer())
			fr.Set(ir, v.Elem().Slice(0, length).Interface())
		}
	case "SliceData":
		// SliceData returns a pointer to the underlying array of the argument
		// slice.
		//   - If cap(slice) > 0, SliceData returns &slice[:1][0].
		//   - If slice == nil, SliceData returns nil.
		//   - Otherwise, SliceData returns a non-nil pointer to an
		//     unspecified memory address.
		// func SliceData(slice []ArbitraryType) *ArbitraryType
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			v := reflect.ValueOf(arg0)
			if v.Cap() > 0 {
				fr.Set(ir, v.Slice(0, 1).Index(0).Addr().Interface())
			} else if v.IsNil() {
				fr.Set(ir, reflect.Zero(reflect.PtrTo(v.Type().Elem())).Interface())
			} else {
				fr.Set(ir, reflect.New(v.Type().Elem()).Interface())
			}
		}
	case "String":
		// String returns a string value whose underlying bytes
		// start at ptr and whose length is len.
		//
		// The len argument must be of integer type or an untyped constant.
		// A constant len argument must be non-negative and representable by a value of type int;
		// if it is an untyped constant it is given type int.
		// At run time, if len is negative, or if ptr is nil and len is not zero,
		// a run-time panic occurs.
		//
		// Since Go strings are immutable, the bytes passed to String
		// must not be modified afterwards.
		// func String(ptr *byte, len IntegerType) string
		return func(fr *frame) {
			ptr := fr.Get(ia[0]).(*byte)
			length := asInt(fr.Get(ia[1]))
			if ptr == nil {
				if length == 0 {
					fr.Set(ir, "")
					return
				}
				fr.RaiseRuntimeError(source, "unsafe.String: ptr is nil and len is not zero")
			}
			mem, overflow := mulUintptr(1, uintptr(length))
			if overflow || mem > -uintptr(unsafe.Pointer(ptr)) {
				fr.RaiseRuntimeError(source, "unsafe.String: len out of range")
			}
			fr.Set(ir, unsafe.String(ptr, length))
		}
	case "StringData":
		// StringData returns a pointer to the underlying bytes of str.
		// For an empty string the return value is unspecified, and may be nil.
		//
		// Since Go strings are immutable, the bytes returned by StringData
		// must not be modified.
		// func StringData(str string) *byte
		return func(fr *frame) {
			fr.Set(ir, unsafe.StringData(xtype.String(fr.Get(ia[0]))))
		}
	case "clear":
		return func(fr *frame) {
			arg0 := fr.Get(ia[0])
			valueClear(reflect.ValueOf(arg0))
		}
	case "max":
		return func(fr *frame) {
			v := reflect.ValueOf(fr.Get(ia[0]))
			for i, r := range ia {
				arg := reflect.ValueOf(fr.Get(r))
				if i > 0 {
					switch v.Kind() {
					case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
						if v.Int() < arg.Int() {
							v = arg
						}
					case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
						if v.Uint() < arg.Uint() {
							v = arg
						}
					case reflect.Float32, reflect.Float64:
						x, y := v.Float(), arg.Float()
						if x < y || math.IsNaN(y) || x == 0 && y == 0 && !math.Signbit(y) {
							v = arg
						}
					case reflect.String:
						if v.String() < arg.String() {
							v = arg
						}
					}
				}
			}
			fr.Set(ir, v.Interface())
		}
	case "min":
		return func(fr *frame) {
			v := reflect.ValueOf(fr.Get(ia[0]))
			for i, r := range ia {
				arg := reflect.ValueOf(fr.Get(r))
				if i > 0 {
					switch v.Kind() {
					case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
						if v.Int() > arg.Int() {
							v = arg
						}
					case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
						if v.Uint() > arg.Uint() {
							v = arg
						}
					case reflect.Float32, reflect.Float64:
						x, y := v.Float(), arg.Float()
						if x > y || math.IsNaN(y) || x == 0 && y == 0 && math.Signbit(y) {
							v = arg
						}
					case reflect.String:
						if v.String() > arg.String() {
							v = arg
						}
					}
				}
			}
			fr.Set(ir, v.Interface())
		}
	default:
		return nil
	}
}

func valueClear(v reflect.Value) {
	v.Clear()
}

const ptrSize = 4 << (^uintptr(0) >> 63)

const maxUintptr = ^uintptr(0)

// mulUintptr returns a * b and whether the multiplication overflowed.
// On supported platforms this is an intrinsic lowered by the compiler.
func mulUintptr(a, b uintptr) (uintptr, bool) {
	if a|b < 1<<(4*ptrSize) || a == 0 {
		return a * b, false
	}
	overflow := b > maxUintptr/a
	return a * b, overflow
}

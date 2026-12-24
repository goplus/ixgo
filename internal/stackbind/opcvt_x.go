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
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/visualfc/xtype"
)

func bindTypeChange(ir, ix register, kx kind, vx value, typ reflect.Type) func(fr *frame) {
	if kx.IsStatic() {
		var v interface{}
		if vx == nil {
			v = reflect.New(typ).Elem().Interface()
		} else {
			v = reflect.ValueOf(vx).Convert(typ).Interface()
		}
		return func(fr *frame) {
			fr.Set(ir, v)
		}
	}
	kind := typ.Kind()
	switch kind {
	case reflect.Ptr, reflect.Chan, reflect.Map, reflect.Slice:
		t := xtype.TypeOfType(typ)
		return func(fr *frame) {
			x := fr.Get(ix)
			fr.Set(ir, xtype.ConvertPtr(t, x))
		}
	case reflect.Func:
		t := xtype.TypeOfType(typ)
		return func(fr *frame) {
			x := fr.Get(ix)
			fr.Set(ir, xtype.ConvertFunc(t, x))
		}
	case reflect.Struct, reflect.Array:
		if bytecodeexec.IsDirectIface(typ) {
			return func(fr *frame) {
				x := fr.Get(ix)
				if x == nil {
					fr.Set(ir, reflect.Zero(typ).Interface())
				} else {
					fr.Set(ir, reflect.ValueOf(x).Convert(typ).Interface())
				}
			}
		}
		t := xtype.TypeOfType(typ)
		return func(fr *frame) {
			x := fr.Get(ix)
			fr.Set(ir, xtype.ConvertDirect(t, x))
		}
	case reflect.Interface:
		return func(fr *frame) {
			x := fr.Get(ix)
			if x == nil {
				fr.Set(ir, reflect.New(typ).Elem().Interface())
			} else {
				fr.Set(ir, reflect.ValueOf(x).Convert(typ).Interface())
			}
		}
	case reflect.Bool:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Bool(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertBool(t, x))
			}
		}
	case reflect.Int:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Int(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertInt(t, x))
			}
		}
	case reflect.Int8:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Int8(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertInt8(t, x))
			}
		}
	case reflect.Int16:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Int16(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertInt16(t, x))
			}
		}
	case reflect.Int32:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Int32(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertInt32(t, x))
			}
		}
	case reflect.Int64:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Int64(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertInt64(t, x))
			}
		}
	case reflect.Uint:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uint(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUint(t, x))
			}
		}
	case reflect.Uint8:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uint8(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUint8(t, x))
			}
		}
	case reflect.Uint16:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uint16(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUint16(t, x))
			}
		}
	case reflect.Uint32:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uint32(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUint32(t, x))
			}
		}
	case reflect.Uint64:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uint64(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUint64(t, x))
			}
		}
	case reflect.Uintptr:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Uintptr(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertUintptr(t, x))
			}
		}
	case reflect.Float32:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Float32(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertFloat32(t, x))
			}
		}
	case reflect.Float64:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Float64(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertFloat64(t, x))
			}
		}
	case reflect.Complex64:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Complex64(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertComplex64(t, x))
			}
		}
	case reflect.Complex128:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.Complex128(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertComplex128(t, x))
			}
		}
	case reflect.String:
		if typ.PkgPath() == "" {
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.String(x))
			}
		} else {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				x := fr.Get(ix)
				fr.Set(ir, xtype.ConvertString(t, x))
			}
		}
	case reflect.UnsafePointer:
		t := xtype.TypeOfType(typ)
		return func(fr *frame) {
			x := fr.Get(ix)
			fr.Set(ir, xtype.ConvertPtr(t, x))
		}
	}
	panic("unreachable")
}

func bindConvert(ir, ix register, kx kind, vx value, typ, xtyp reflect.Type) func(fr *frame) {
	kind, xkind := typ.Kind(), xtyp.Kind()
	switch kind {
	case reflect.UnsafePointer:
		if xkind == reflect.Uintptr {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				v := xtype.Uintptr(fr.Get(ix))
				fr.Set(ir, xtype.ConvertPtr(t, toUnsafePointer(v)))
			}
		} else if xkind == reflect.Ptr {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				v := fr.Get(ix)
				fr.Set(ir, xtype.ConvertPtr(t, v))
			}
		}
	case reflect.Uintptr:
		if xkind == reflect.UnsafePointer {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				v := xtype.Pointer(fr.Get(ix))
				fr.Set(ir, xtype.MakeUintptr(t, uintptr(v)))
			}
		}
	case reflect.Ptr:
		if xkind == reflect.UnsafePointer {
			t := xtype.TypeOfType(typ)
			return func(fr *frame) {
				v := fr.Get(ix)
				fr.Set(ir, xtype.Make(t, v))
			}
		}
	case reflect.Slice:
		if xkind == reflect.String {
			t := xtype.TypeOfType(typ)
			elem := typ.Elem()
			switch elem.Kind() {
			case reflect.Uint8:
				return func(fr *frame) {
					v := xtype.String(fr.Get(ix))
					fr.Set(ir, xtype.Make(t, []byte(v)))
				}
			case reflect.Int32:
				return func(fr *frame) {
					v := xtype.String(fr.Get(ix))
					fr.Set(ir, xtype.Make(t, []rune(v)))
				}
			}
		}
	case reflect.String:
		if xkind == reflect.Slice {
			t := xtype.TypeOfType(typ)
			elem := xtyp.Elem()
			switch elem.Kind() {
			case reflect.Uint8:
				return func(fr *frame) {
					v := xtype.Bytes(fr.Get(ix))
					fr.Set(ir, xtype.Make(t, string(v)))
				}
			case reflect.Int32:
				return func(fr *frame) {
					v := xtype.Runes(fr.Get(ix))
					fr.Set(ir, xtype.Make(t, string(v)))
				}
			}
		}
	}
	if kx.IsStatic() {
		if vx == nil {
			zero := reflect.Zero(typ).Interface()
			return func(fr *frame) { fr.Set(ir, zero) }
		}
		v := reflect.ValueOf(vx)
		return func(fr *frame) {
			fr.Set(ir, v.Convert(typ).Interface())
		}
	}
	switch kind {
	case reflect.Int:
		return cvtInt(ir, ix, xkind, xtyp, typ)
	case reflect.Int8:
		return cvtInt8(ir, ix, xkind, xtyp, typ)
	case reflect.Int16:
		return cvtInt16(ir, ix, xkind, xtyp, typ)
	case reflect.Int32:
		return cvtInt32(ir, ix, xkind, xtyp, typ)
	case reflect.Int64:
		return cvtInt64(ir, ix, xkind, xtyp, typ)
	case reflect.Uint:
		return cvtUint(ir, ix, xkind, xtyp, typ)
	case reflect.Uint8:
		return cvtUint8(ir, ix, xkind, xtyp, typ)
	case reflect.Uint16:
		return cvtUint16(ir, ix, xkind, xtyp, typ)
	case reflect.Uint32:
		return cvtUint32(ir, ix, xkind, xtyp, typ)
	case reflect.Uint64:
		return cvtUint64(ir, ix, xkind, xtyp, typ)
	case reflect.Uintptr:
		return cvtUintptr(ir, ix, xkind, xtyp, typ)
	case reflect.Float32:
		return cvtFloat32(ir, ix, xkind, xtyp, typ)
	case reflect.Float64:
		return cvtFloat64(ir, ix, xkind, xtyp, typ)
	case reflect.Complex64:
		return cvtComplex64(ir, ix, xkind, xtyp, typ)
	case reflect.Complex128:
		return cvtComplex128(ir, ix, xkind, xtyp, typ)
	}
	return func(fr *frame) {
		v := reflect.ValueOf(fr.Get(ix))
		fr.Set(ir, v.Convert(typ).Interface())
	}
}

//go:nocheckptr
func toUnsafePointer(v uintptr) unsafe.Pointer {
	return unsafe.Pointer(v)
}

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

package main

import (
	"bytes"
	"strings"
)

func convert(buf *bytes.Buffer) {

	for _, typ := range ints {
		makeConvert(buf, "cvt"+strings.Title(typ), typ)
	}
	for _, typ := range floats {
		makeConvert(buf, "cvt"+strings.Title(typ), typ)
	}
	for _, typ := range comps {
		makeComplexConvert(buf, "cvt"+strings.Title(typ), typ)
	}

}

func makeConvert(buf *bytes.Buffer, fnname string, typ string) {
	r := strings.NewReplacer("cvtInt", fnname, "type T = int", "type T = "+typ)
	r.WriteString(buf, cvt_func)
}

func makeComplexConvert(buf *bytes.Buffer, fnname string, typ string) {
	r := strings.NewReplacer("cvtComplex64", fnname, "type T = complex64", "type T = "+typ)
	r.WriteString(buf, cvt_func2)
}

var cvt_func = `func cvtInt(ir, ix register, xkind reflect.Kind, xtyp reflect.Type, typ reflect.Type) func(fr *frame) {
	type T = int
	t := xtype.TypeOfType(typ)
	isBasic := typ.PkgPath() == ""
	if xtyp.PkgPath() == "" {
		return func(fr *frame) {
			var v T
			switch xkind {
			case reflect.Int:
				v = T(fr.Get(ix).(int))
			case reflect.Int8:
				v = T(fr.Get(ix).(int8))
			case reflect.Int16:
				v = T(fr.Get(ix).(int16))
			case reflect.Int32:
				v = T(fr.Get(ix).(int32))
			case reflect.Int64:
				v = T(fr.Get(ix).(int64))
			case reflect.Uint:
				v = T(fr.Get(ix).(uint))
			case reflect.Uint8:
				v = T(fr.Get(ix).(uint8))
			case reflect.Uint16:
				v = T(fr.Get(ix).(uint16))
			case reflect.Uint32:
				v = T(fr.Get(ix).(uint32))
			case reflect.Uint64:
				v = T(fr.Get(ix).(uint64))
			case reflect.Uintptr:
				v = T(fr.Get(ix).(uintptr))
			case reflect.Float32:
				v = T(fr.Get(ix).(float32))
			case reflect.Float64:
				v = T(fr.Get(ix).(float64))
			}
			if isBasic {
				fr.Set(ir, v)
			} else {
				fr.Set(ir, xtype.Make(t, v))
			}
		}
	} else {
		return func(fr *frame) {
			var v T
			switch xkind {
			case reflect.Int:
				v = T(xtype.Int(fr.Get(ix)))
			case reflect.Int8:
				v = T(xtype.Int8(fr.Get(ix)))
			case reflect.Int16:
				v = T(xtype.Int16(fr.Get(ix)))
			case reflect.Int32:
				v = T(xtype.Int32(fr.Get(ix)))
			case reflect.Int64:
				v = T(xtype.Int64(fr.Get(ix)))
			case reflect.Uint:
				v = T(xtype.Uint(fr.Get(ix)))
			case reflect.Uint8:
				v = T(xtype.Uint8(fr.Get(ix)))
			case reflect.Uint16:
				v = T(xtype.Uint16(fr.Get(ix)))
			case reflect.Uint32:
				v = T(xtype.Uint32(fr.Get(ix)))
			case reflect.Uint64:
				v = T(xtype.Uint64(fr.Get(ix)))
			case reflect.Uintptr:
				v = T(xtype.Uintptr(fr.Get(ix)))
			case reflect.Float32:
				v = T(xtype.Float32(fr.Get(ix)))
			case reflect.Float64:
				v = T(xtype.Float64(fr.Get(ix)))
			}
			if isBasic {
				fr.Set(ir, v)
			} else {
				fr.Set(ir, xtype.Make(t, v))
			}
		}
	}
}
`

var cvt_func2 = `func cvtComplex64(ir, ix register, xkind reflect.Kind, xtyp reflect.Type, typ reflect.Type) func(fr *frame) {
	type T = complex64
	t := xtype.TypeOfType(typ)
	isBasic := typ.PkgPath() == ""
	if xtyp.PkgPath() == "" {
		return func(fr *frame) {
			var v T
			switch xkind {
			case reflect.Complex64:
				v = T(fr.Get(ix).(complex64))
			case reflect.Complex128:
				v = T(fr.Get(ix).(complex128))
			}
			if isBasic {
				fr.Set(ir, v)
			} else {
				fr.Set(ir, xtype.Make(t, v))
			}
		}
	} else {
		return func(fr *frame) {
			var v T
			switch xkind {
			case reflect.Complex64:
				v = T(xtype.Complex64(fr.Get(ix)))
			case reflect.Complex128:
				v = T(xtype.Complex128(fr.Get(ix)))
			}
			if isBasic {
				fr.Set(ir, v)
			} else {
				fr.Set(ir, xtype.Make(t, v))
			}
		}
	}
}
`

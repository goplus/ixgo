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

package bytecodeexec

import (
	"math"
	"reflect"
)

func NumericType(t reflect.Type) bool {
	if t == nil {
		return false
	}
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true
	}
	return false
}

func NumericBits(v any) (out [2]uint64) {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Bool:
		if r.Bool() {
			out[0] = 1
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		out[0] = uint64(r.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		out[0] = r.Uint()
	case reflect.Float32:
		out[0] = uint64(math.Float32bits(float32(r.Float())))
	case reflect.Float64:
		out[0] = math.Float64bits(r.Float())
	case reflect.Complex64:
		c := r.Complex()
		out[0] = uint64(math.Float32bits(float32(real(c)))) | uint64(math.Float32bits(float32(imag(c))))<<32
	case reflect.Complex128:
		c := r.Complex()
		out[0], out[1] = math.Float64bits(real(c)), math.Float64bits(imag(c))
	default:
		panic("invalid numeric boundary value")
	}
	return
}

func NumericValue(t reflect.Type, bits []uint64) any {
	if t.PkgPath() == "" {
		switch t.Kind() {
		case reflect.Bool:
			return bits[0] != 0
		case reflect.Int:
			return int(bits[0])
		case reflect.Int8:
			return int8(bits[0])
		case reflect.Int16:
			return int16(bits[0])
		case reflect.Int32:
			return int32(bits[0])
		case reflect.Int64:
			return int64(bits[0])
		case reflect.Uint:
			return uint(bits[0])
		case reflect.Uint8:
			return uint8(bits[0])
		case reflect.Uint16:
			return uint16(bits[0])
		case reflect.Uint32:
			return uint32(bits[0])
		case reflect.Uint64:
			return bits[0]
		case reflect.Uintptr:
			return uintptr(bits[0])
		case reflect.Float32:
			return math.Float32frombits(uint32(bits[0]))
		case reflect.Float64:
			return math.Float64frombits(bits[0])
		case reflect.Complex64:
			return complex(math.Float32frombits(uint32(bits[0])), math.Float32frombits(uint32(bits[0]>>32)))
		case reflect.Complex128:
			return complex(math.Float64frombits(bits[0]), math.Float64frombits(bits[1]))
		}
	}
	panic("bytecodeexec: unsupported numeric type")
}

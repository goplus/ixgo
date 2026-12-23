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
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"unsafe"
)

// writevalue for write argument pass to print
func writevalue(buf *bytes.Buffer, v interface{}, enableAny bool) {
	switch v := v.(type) {
	case float64:
		writefloat64(buf, v)
	case float32:
		writefloat32(buf, v)
	case complex128:
		writecomplex128(buf, v)
	case complex64:
		writecomplex64(buf, v)
	case nil, bool, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr,
		string:
		fmt.Fprintf(buf, "%v", v)
	default:
		i := reflect.ValueOf(v)
		switch i.Kind() {
		case reflect.Float32:
			writefloat32(buf, float32(i.Float()))
		case reflect.Float64:
			writefloat64(buf, i.Float())
		case reflect.Complex64:
			writecomplex64(buf, complex64(i.Complex()))
		case reflect.Complex128:
			writecomplex128(buf, i.Complex())
		case reflect.Map, reflect.Ptr, reflect.Func, reflect.Chan, reflect.UnsafePointer:
			fmt.Fprintf(buf, "%p", v)
		case reflect.Slice:
			fmt.Fprintf(buf, "[%v/%v]%p", i.Len(), i.Cap(), v)
		case reflect.String:
			fmt.Fprintf(buf, "%v", v)
		case reflect.Interface:
			eface := *(*emptyInterface)(unsafe.Pointer(&i))
			fmt.Fprintf(buf, "(%p,%p)", eface.typ, eface.word)
		case reflect.Struct, reflect.Array:
			if enableAny {
				fmt.Fprintf(buf, "%v", v)
			} else {
				panic(fmt.Sprintf("illegal types for operand: print\n\t%T", v))
			}
		default:
			fmt.Fprintf(buf, "%v", v)
		}
	}
}

// emptyInterface is the header for an interface{} value.
type emptyInterface struct {
	typ  unsafe.Pointer
	word unsafe.Pointer
}

func writeinterface(out *bytes.Buffer, i interface{}) {
	eface := *(*emptyInterface)(unsafe.Pointer(&i))
	fmt.Fprintf(out, "(%p,%p)", eface.typ, eface.word)
}

// writeany for write argument pass to panic
func writeany(buf *bytes.Buffer, v interface{}) {
	switch v := v.(type) {
	case nil, bool, int, int8, int16, int32, int64,
		float32, float64, complex64, complex128,
		uint, uint8, uint16, uint32, uint64, uintptr,
		string:
		writevalue(buf, v, true)
	case error:
		fmt.Fprintf(buf, "%v", v)
	default:
		i := reflect.ValueOf(v)
		typ := i.Type()
		switch i.Kind() {
		case reflect.String:
			fmt.Fprintf(buf, "%v(%q)", typ, i)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			fmt.Fprintf(buf, "%v(%v)", typ, i)
		case reflect.Float32:
			buf.WriteString(typ.String())
			buf.WriteByte('(')
			writefloat32(buf, float32(i.Float()))
			buf.WriteByte(')')
		case reflect.Float64:
			buf.WriteString(typ.String())
			buf.WriteByte('(')
			writefloat64(buf, i.Float())
			buf.WriteByte(')')
		case reflect.Complex64:
			buf.WriteString(typ.String())
			buf.WriteByte('(')
			writecomplex64(buf, complex64(i.Complex()))
			buf.WriteByte(')')
		case reflect.Complex128:
			buf.WriteString(typ.String())
			buf.WriteByte('(')
			writecomplex128(buf, i.Complex())
			buf.WriteByte(')')
		default:
			eface := *(*emptyInterface)(unsafe.Pointer(&i))
			fmt.Fprintf(buf, "(%v) %p", typ, eface.word)
		}
	}
}

func writefloat64(out *bytes.Buffer, v float64) {
	var buf [20]byte
	out.Write(strconv.AppendFloat(buf[:0], v, 'g', -1, 64))
}

func writefloat32(out *bytes.Buffer, v float32) {
	var buf [20]byte
	out.Write(strconv.AppendFloat(buf[:0], float64(v), 'g', -1, 32))
}

func writecomplex128(out *bytes.Buffer, c complex128) {
	var buf [44]byte
	out.Write(appendComplex(buf[:0], c, 'g', -1, 128))
}

func writecomplex64(out *bytes.Buffer, c complex64) {
	var buf [44]byte
	out.Write(appendComplex(buf[:0], complex128(c), 'g', -1, 64))
}

/*
func writeuint(out *bytes.Buffer, v uint64) {
	// Note: Avoiding strconv.AppendUint so that it's clearer
	// that there are no allocations in this routine.
	// cmd/link/internal/ld.TestAbstractOriginSanity
	// sees the append and doesn't realize it doesn't allocate.
	var buf [20]byte
	i := strconv.RuntimeFormatBase10(buf[:], v)
	out.Write(buf[i:])
}

func writeint(out *bytes.Buffer, v int64) {
	// Note: Avoiding strconv.AppendUint so that it's clearer
	// that there are no allocations in this routine.
	// cmd/link/internal/ld.TestAbstractOriginSanity
	// sees the append and doesn't realize it doesn't allocate.
	neg := v < 0
	u := uint64(v)
	if neg {
		u = -u
	}
	var buf [20]byte
	i := strconv.RuntimeFormatBase10(buf[:], u)
	if neg {
		i--
		buf[i] = '-'
	}
	out.Write(buf[i:])
}
*/

// appendComplex appends the result of FormatComplex to dst.
// It is here for the runtime.
// There is no public strconv.appendComplex.
func appendComplex(dst []byte, c complex128, fmt byte, prec, bitSize int) []byte {
	if bitSize != 64 && bitSize != 128 {
		panic("invalid bitSize")
	}
	bitSize >>= 1 // complex64 uses float32 internally

	dst = append(dst, '(')
	dst = strconv.AppendFloat(dst, real(c), fmt, prec, bitSize)
	i := len(dst)
	dst = strconv.AppendFloat(dst, imag(c), fmt, prec, bitSize)
	// Check if imaginary part has a sign. If not, add one.
	if dst[i] != '+' && dst[i] != '-' {
		dst = append(dst, 0)
		copy(dst[i+1:], dst[i:])
		dst[i] = '+'
	}
	dst = append(dst, "i)"...)
	return dst
}

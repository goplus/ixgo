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

package interp

import (
	"bytes"
	"fmt"
	"io"
	"os"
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

// Print writes through the interpreter output configuration.

// PrintBuiltin writes a builtin print or println using captured arguments or frame registers.
// A nil register list denotes captured arguments.
func PrintBuiltin(out io.Writer, enableAny, newline bool, interfaceArgs []bool, args []Value, regs []Register) {
	n := len(args)
	if regs != nil {
		n = len(regs)
	}
	var buf bytes.Buffer
	for j := 0; j < n; j++ {
		var arg Value
		if regs != nil {
			arg = args[regs[j]]
		} else {
			arg = args[j]
		}
		if newline && j > 0 {
			buf.WriteByte(' ')
		}
		if j < len(interfaceArgs) && interfaceArgs[j] {
			writeinterface(&buf, arg)
		} else {
			writevalue(&buf, arg, enableAny)
		}
	}
	if newline {
		buf.WriteByte('\n')
	}
	if out == nil {
		out = os.Stdout
	}
	_, _ = out.Write(buf.Bytes())
}

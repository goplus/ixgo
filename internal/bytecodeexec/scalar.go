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
	"go/token"
	"math"
	"reflect"
)

// ScalarOp is selected once at bind time and operates on raw registers.
type ScalarOp func(x, y [2]uint64) [2]uint64

type integer interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64 | uintptr
}
type realNumber interface{ integer | float32 | float64 }
type scalarNumber interface {
	realNumber | complex64 | complex128
}

type codec[T any] struct {
	read  func([2]uint64) T
	write func(T) [2]uint64
}

func intCodec[T integer]() codec[T] {
	return codec[T]{func(s [2]uint64) T { return T(s[0]) }, func(v T) [2]uint64 { return [2]uint64{uint64(v)} }}
}

var float32Codec = codec[float32]{func(s [2]uint64) float32 { return math.Float32frombits(uint32(s[0])) }, func(v float32) [2]uint64 { return [2]uint64{uint64(math.Float32bits(v))} }}
var float64Codec = codec[float64]{func(s [2]uint64) float64 { return math.Float64frombits(s[0]) }, func(v float64) [2]uint64 { return [2]uint64{math.Float64bits(v)} }}
var complex64Codec = codec[complex64]{func(s [2]uint64) complex64 {
	return complex(math.Float32frombits(uint32(s[0])), math.Float32frombits(uint32(s[0]>>32)))
}, func(v complex64) [2]uint64 {
	return [2]uint64{uint64(math.Float32bits(real(v))) | uint64(math.Float32bits(imag(v)))<<32}
}}
var complex128Codec = codec[complex128]{func(s [2]uint64) complex128 { return complex(math.Float64frombits(s[0]), math.Float64frombits(s[1])) }, func(v complex128) [2]uint64 { return [2]uint64{math.Float64bits(real(v)), math.Float64bits(imag(v))} }}

func binaryOp[T any](c codec[T], fn func(T, T) T) ScalarOp {
	return func(x, y [2]uint64) [2]uint64 { return c.write(fn(c.read(x), c.read(y))) }
}
func unaryOp[T any](c codec[T], fn func(T) T) ScalarOp {
	return func(x, _ [2]uint64) [2]uint64 { return c.write(fn(c.read(x))) }
}
func compareOp[T any](c codec[T], fn func(T, T) bool) ScalarOp {
	return func(x, y [2]uint64) [2]uint64 { return [2]uint64{bit(fn(c.read(x), c.read(y)))} }
}
func arithmetic[T scalarNumber](c codec[T], op token.Token, unary bool) ScalarOp {
	if unary {
		if op == token.SUB {
			return unaryOp(c, func(a T) T { return -a })
		}
		if op == token.ADD {
			return unaryOp(c, func(a T) T { return a })
		}
		return nil
	}
	switch op {
	case token.ADD:
		return binaryOp(c, func(a, b T) T { return a + b })
	case token.SUB:
		return binaryOp(c, func(a, b T) T { return a - b })
	case token.MUL:
		return binaryOp(c, func(a, b T) T { return a * b })
	case token.QUO:
		return binaryOp(c, func(a, b T) T { return a / b })
	case token.EQL:
		return compareOp(c, func(a, b T) bool { return a == b })
	case token.NEQ:
		return compareOp(c, func(a, b T) bool { return a != b })
	}
	return nil
}
func ordered[T realNumber](c codec[T], op token.Token, unary bool) ScalarOp {
	if !unary {
		switch op {
		case token.LSS:
			return compareOp(c, func(a, b T) bool { return a < b })
		case token.LEQ:
			return compareOp(c, func(a, b T) bool { return a <= b })
		case token.GTR:
			return compareOp(c, func(a, b T) bool { return a > b })
		case token.GEQ:
			return compareOp(c, func(a, b T) bool { return a >= b })
		}
	}
	return arithmetic(c, op, unary)
}
func integers[T integer](op token.Token, rhs reflect.Kind, unary bool) ScalarOp {
	c := intCodec[T]()
	if unary && op == token.XOR {
		return unaryOp(c, func(a T) T { return ^a })
	}
	if !unary {
		switch op {
		case token.REM:
			return binaryOp(c, func(a, b T) T { return a % b })
		case token.AND:
			return binaryOp(c, func(a, b T) T { return a & b })
		case token.OR:
			return binaryOp(c, func(a, b T) T { return a | b })
		case token.XOR:
			return binaryOp(c, func(a, b T) T { return a ^ b })
		case token.AND_NOT:
			return binaryOp(c, func(a, b T) T { return a &^ b })
		case token.SHL, token.SHR:
			signed := rhs >= reflect.Int && rhs <= reflect.Int64
			if !signed && (rhs < reflect.Uint || rhs > reflect.Uintptr) {
				return nil
			}
			if op == token.SHL {
				return func(x, y [2]uint64) [2]uint64 {
					n := y[0]
					if signed {
						return [2]uint64{uint64(T(x[0]) << int64(n))}
					}
					return [2]uint64{uint64(T(x[0]) << n)}
				}
			}
			return func(x, y [2]uint64) [2]uint64 {
				n := y[0]
				if signed {
					return [2]uint64{uint64(T(x[0]) >> int64(n))}
				}
				return [2]uint64{uint64(T(x[0]) >> n)}
			}
		}
	}
	return ordered(c, op, unary)
}

func BindScalar(op token.Token, lhs, rhs reflect.Kind, unary bool) ScalarOp {
	if !unary && op != token.SHL && op != token.SHR && lhs != rhs {
		return nil
	}
	switch lhs {
	case reflect.Bool:
		if unary && op == token.NOT {
			return func(x, _ [2]uint64) [2]uint64 { return [2]uint64{bit(x[0] == 0)} }
		}
		if !unary && op == token.EQL {
			return func(x, y [2]uint64) [2]uint64 { return [2]uint64{bit(x[0] == y[0])} }
		}
		if !unary && op == token.NEQ {
			return func(x, y [2]uint64) [2]uint64 { return [2]uint64{bit(x[0] != y[0])} }
		}
	case reflect.Int:
		return integers[int](op, rhs, unary)
	case reflect.Int8:
		return integers[int8](op, rhs, unary)
	case reflect.Int16:
		return integers[int16](op, rhs, unary)
	case reflect.Int32:
		return integers[int32](op, rhs, unary)
	case reflect.Int64:
		return integers[int64](op, rhs, unary)
	case reflect.Uint:
		return integers[uint](op, rhs, unary)
	case reflect.Uint8:
		return integers[uint8](op, rhs, unary)
	case reflect.Uint16:
		return integers[uint16](op, rhs, unary)
	case reflect.Uint32:
		return integers[uint32](op, rhs, unary)
	case reflect.Uint64:
		return integers[uint64](op, rhs, unary)
	case reflect.Uintptr:
		return integers[uintptr](op, rhs, unary)
	case reflect.Float32:
		return ordered(float32Codec, op, unary)
	case reflect.Float64:
		return ordered(float64Codec, op, unary)
	case reflect.Complex64:
		return arithmetic(complex64Codec, op, unary)
	case reflect.Complex128:
		return arithmetic(complex128Codec, op, unary)
	}
	return nil
}

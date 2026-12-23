package bytecode_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
)

func TestNumericScalarOperations(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func CheckInt(a, b int) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && -a == -6 && +a == 6 && ^a == -7 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckInt8(a, b int8) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && -a == -6 && +a == 6 && ^a == -7 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckInt16(a, b int16) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && -a == -6 && +a == 6 && ^a == -7 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckInt32(a, b int32) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && -a == -6 && +a == 6 && ^a == -7 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckInt64(a, b int64) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && -a == -6 && +a == 6 && ^a == -7 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckUint(a, b uint) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckUint8(a, b uint8) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckUint16(a, b uint16) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckUint32(a, b uint32) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckUint64(a, b uint64) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckUintptr(a, b uintptr) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1 && a%b == 2 &&
		a&b == 4 && a|b == 6 && a^b == 2 && a&^b == 2 &&
		a<<1 == 12 && b>>1 == 2 && +a == 6 && a > b && a >= b && !(a == b) && a != b
}
func CheckF64(a, b float64) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1.5 && -a == -6 && +a == 6 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckF32(a, b float32) bool {
	return a+b == 10 && a-b == 2 && a*b == 24 && a/b == 1.5 && -a == -6 && +a == 6 &&
		!(a < b) && !(a <= b) && a > b && a >= b && !(a == b) && a != b
}
func CheckZ128(a, b complex128) bool {
	return a+b == 4+2i && a-b == 2+2i && a*b == 3+2i && a/b == 3+2i &&
		-a == -3-2i && +a == 3+2i && a == a && !(a == b) && a != b
}
func CheckZ64(a, b complex64) bool {
	return a+b == 4+2i && a-b == 2+2i && a*b == 3+2i && a/b == 3+2i &&
		-a == -3-2i && +a == 3+2i && a == a && !(a == b) && a != b
}
func CheckBool(a, b bool) bool {
	return !a && b && (a || b) && (a != b) && (a == false) && (b == true)
}
`)
	cases := []struct {
		name string
		args []any
	}{
		{"CheckInt", []any{6, 4}},
		{"CheckInt8", []any{int8(6), int8(4)}},
		{"CheckInt16", []any{int16(6), int16(4)}},
		{"CheckInt32", []any{int32(6), int32(4)}},
		{"CheckInt64", []any{int64(6), int64(4)}},
		{"CheckUint", []any{uint(6), uint(4)}},
		{"CheckUint8", []any{uint8(6), uint8(4)}},
		{"CheckUint16", []any{uint16(6), uint16(4)}},
		{"CheckUint32", []any{uint32(6), uint32(4)}},
		{"CheckUint64", []any{uint64(6), uint64(4)}},
		{"CheckUintptr", []any{uintptr(6), uintptr(4)}},
		{"CheckF64", []any{6.0, 4.0}},
		{"CheckF32", []any{float32(6), float32(4)}},
		{"CheckZ128", []any{complex(3, 2), complex(1, 0)}},
		{"CheckZ64", []any{complex64(complex(3, 2)), complex64(complex(1, 0))}},
		{"CheckBool", []any{false, true}},
	}
	for _, tc := range cases {
		checkDispatch(t, i, tc.name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		got, err := i.RunFunc(tc.name, tc.args...)
		if err != nil || got != true {
			t.Fatalf("%s = %v, %v", tc.name, got, err)
		}
	}
	// NaN comparisons and infinities.
	if got, err := i.RunFunc("CheckF64", math.NaN(), 1.0); err != nil || got != false {
		t.Fatalf("CheckF64(NaN) = %v, %v", got, err)
	}
}

func TestNumericControlAndCalls(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func leafAdd(a, b int) int { return a + b }
func leafSub(a, b int) int { return a - b }
func leafMul(a, b int) int { return a * b }
func leafLess(a, b int) bool { return a < b }
func leafEqual(a, b int) bool { return a == b }
func leafScalar(a, b int8) int8 { return a + b }
func leafFAdd(a, b float64) float64 { return a + b }
func leafFSub(a, b float64) float64 { return a - b }
func leafFMul(a, b float64) float64 { return a * b }
func leafFDiv(a, b float64) float64 { return a / b }
func leafFLess(a, b float64) bool { return a < b }
func leafFLeq(a, b float64) bool { return a <= b }
func leafFGtr(a, b float64) bool { return a > b }
func leafFGeq(a, b float64) bool { return a >= b }
func leafFEqual(a, b float64) bool { return a == b }
func leafFNotEqual(a, b float64) bool { return a != b }
func leafFNeg(a float64) float64 { return -a }
func leafFPos(a float64) float64 { return +a }
func leafIntToF(a int) float64 { return float64(a) }
func leafFToInt(a float64) int { return int(a) }
func leafZAdd(a, b complex128) complex128 { return a + b }
func leafZSub(a, b complex128) complex128 { return a - b }
func leafZMul(a, b complex128) complex128 { return a * b }
func leafZDiv(a, b complex128) complex128 { return a / b }
func leafZNeg(a complex128) complex128 { return -a }
func leafZPos(a complex128) complex128 { return +a }
func leafZEqual(a, b complex128) bool { return a == b }
func leafZNotEqual(a, b complex128) bool { return a != b }
func UseLeaves(n int, s int8) bool {
	ok := true
	z := complex(3, 2)
	for i := 0; i < n; i++ {
		if leafAdd(i, 1) != i+1 || leafSub(i, 1) != i-1 || leafMul(i, 2) != 2*i {
			ok = false
		}
		if leafLess(i, n) != (i < n) || leafEqual(i, 0) != (i == 0) {
			ok = false
		}
		if leafScalar(s, 1) != s+1 {
			ok = false
		}
		if leafFAdd(1.5, 2.5) != 4 || leafFSub(1.5, 2.5) != -1 || leafFMul(1.5, 2.5) != 3.75 || leafFNeg(1.5) != -1.5 || leafFPos(1.5) != 1.5 {
			ok = false
		}
		if leafIntToF(i) != float64(i) || leafFToInt(1.5) != 1 {
			ok = false
		}
		if !leafFLess(1.5, 2.5) || !leafFLeq(1.5, 2.5) || leafFGtr(1.5, 2.5) || leafFGeq(1.5, 2.5) || leafFEqual(1.5, 2.5) || !leafFNotEqual(1.5, 2.5) {
			ok = false
		}
		if leafZAdd(z, 1) != 4+2i || leafZSub(z, 1) != 2+2i || leafZMul(z, 1) != 3+2i || leafZNeg(z) != -3-2i || leafZPos(z) != 3+2i {
			ok = false
		}
		if !leafZEqual(z, z) || leafZNotEqual(z, z) {
			ok = false
		}
	}
	return ok
}
var gLeaf float64 = 2.5
func leafGlobal() float64 { return gLeaf }
func UseLeafGlobal(n int) float64 {
	s := 0.0
	for i := 0; i < n; i++ { s += leafGlobal() }
	return s
}
func inner(a, b int) int {
	s := 0
	for i := 0; i < a; i++ { s += b }
	return s
}
func pair(a, b int) (int, int) { return a + b, a - b }
func zcall(a, b complex128) complex128 {
	if b == 0 { return a }
	return a * b
}
func UseCalls(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += inner(i, 2)
		a, b := pair(i, 1)
		s += a + b
	}
	return s
}
func UseZCall(n int, a complex128) complex128 {
	z := a
	for i := 0; i < n; i++ { z = zcall(z, 1+1i) }
	return z
}
func SwapInt(n int, a, b int) int { for i := 0; i < n; i++ { a, b = b, a }; return a }
func SwapFloat(n int, a, b float64) float64 { for i := 0; i < n; i++ { a, b = b, a }; return a }
func SwapComplex(n int, a, b complex128) complex128 { for i := 0; i < n; i++ { a, b = b, a }; return a }
func FloatCompareVals(a, b float64) int {
	lt := a < b
	le := a <= b
	gt := a > b
	ge := a >= b
	eq := a == b
	ne := a != b
	c := 0
	if lt { c++ }
	if le { c++ }
	if gt { c++ }
	if ge { c++ }
	if eq { c++ }
	if ne { c++ }
	return c
}
func IntBranches(n int, a, b int) int {
	s := 0
	for i := 0; i < n; i++ {
		if a < b { s++ }
		if a == b { s-- }
		if i+1 < n { s += 2 }
		if i+1 == n { s += 3 }
	}
	return s
}
func FloatBranches(n int, a, b float64) int {
	s := 0
	for i := 0; i < n; i++ {
		if a < b { s++ }
		if a <= b { s++ }
		if a > b { s++ }
		if a >= b { s++ }
		if a == b { s++ }
		if a != b { s++ }
	}
	return s
}
func FloatAddBranches(n int, a float64) int {
	s := 0
	for i := 0; i < n; i++ {
		if a+1 < 10 { s++ }
		if a+2 <= 10 { s++ }
		if a+3 > 10 { s++ }
		if a+4 >= 10 { s++ }
		if a+5 == 10 { s++ }
		if a+6 != 10 { s++ }
	}
	return s
}
func IfBool(n int, flag bool) int {
	s := 0
	for i := 0; i < n; i++ {
		if flag { s++ } else { s-- }
	}
	return s
}
func Early(n int) int {
	for i := 0; i < n; i++ {
		if i == 3 { return i }
	}
	return -1
}
`)
	check := func(name string, want any, args ...any) {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		got, err := i.RunFunc(name, args...)
		if err != nil || got != want {
			t.Fatalf("%s%v = %v, %v; want %v", name, args, got, err, want)
		}
	}
	check("UseLeaves", true, 4, int8(2))
	check("UseLeafGlobal", 10.0, 4)
	check("UseCalls", 24, 4)
	checkDispatch(t, i, "UseZCall", reflect.TypeFor[*bytecodeexec.NumericCode]())
	if got, err := i.RunFunc("UseZCall", 2, complex(1, 1)); err != nil || got != complex(-2, 2) {
		t.Fatalf("UseZCall = %v, %v", got, err)
	}
	check("SwapInt", 1, 2, 1, 2)
	check("SwapFloat", 1.0, 2, 1.0, 2.0)
	if got, err := i.RunFunc("SwapComplex", 2, complex(1, 0), complex(2, 0)); err != nil || got != complex(1, 0) {
		t.Fatalf("SwapComplex = %v, %v", got, err)
	}
	check("FloatCompareVals", 3, 1.0, 2.0)
	check("FloatCompareVals", 3, 2.0, 2.0)
	check("IntBranches", 13, 4, 1, 2)
	check("FloatBranches", 12, 4, 1.0, 2.0)
	check("FloatAddBranches", 16, 4, 6.0)
	check("FloatAddBranches", 5, 1, 8.0)
	// Exceed the hot-loop tick limit so each branch op reloads and checks exit state.
	check("IntBranches", 3301, 1100, 1, 2)
	check("FloatBranches", 3300, 1100, 1.0, 2.0)
	check("FloatAddBranches", 4400, 1100, 6.0)
	check("IfBool", 4, 4, true)
	check("IfBool", -2, 2, false)
	check("Early", 3, 10)
	check("Early", -1, 2)
}

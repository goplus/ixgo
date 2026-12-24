package bytecode_test

import (
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func TestNumericLeafFloatRegression(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func half(x float64) float64 { return x * 2 }
func neg(x float64) float64 { return -x }
func UseHalf(n int, x float64) float64 {
	s := 0.0
	for i := 0; i < n; i++ { s += half(x) }
	return s
}
func UseNeg(n int, x float64) float64 {
	s := 0.0
	for i := 0; i < n; i++ { s += neg(x) }
	return s
}
`)
	checkDispatch(t, i, "half", reflect.TypeFor[*bytecodeexec.NumericCode]())
	checkDispatch(t, i, "UseHalf", reflect.TypeFor[*bytecodeexec.NumericCode]())
	checkDispatch(t, i, "UseNeg", reflect.TypeFor[*bytecodeexec.NumericCode]())
	sym, _ := i.GetSymbol("UseHalf")
	fn, _, _ := i.LookupFunctionValue(sym)
	plan := fn.Dispatch.(*bytecodeexec.NumericCode)
	leafCalls := 0
	for _, d := range plan.Code {
		if d.Op == bytecodeexec.NumberCallLeaf {
			leafCalls++
		}
	}
	if leafCalls == 0 {
		t.Fatal("UseHalf has no leaf call")
	}
	if got, err := i.RunFunc("UseHalf", 3, 2.0); err != nil || got != 12.0 {
		t.Fatalf("UseHalf = %v, %v; want 12", got, err)
	}
	if got, err := i.RunFunc("UseNeg", 3, 2.0); err != nil || got != -6.0 {
		t.Fatalf("UseNeg = %v, %v; want -6", got, err)
	}
}

func TestDirectInterfaceComparisons(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
type P struct{ X *int }
type A [1]*int
type S struct{ X, Y *int }
func PtrEq(a, b int) bool {
	x, y := a, b
	return P{&x} == P{&y}
}
func PtrNeq(a, b int) bool {
	x, y := a, b
	return P{&x} != P{&y}
}
func PtrSame(a int) bool {
	x := a
	p := P{&x}
	return p == p
}
func ArrayEq(a, b int) bool {
	x, y := a, b
	return A{&x} == A{&y}
}
func ArraySame(a int) bool {
	x := a
	p := A{&x}
	return p == p
}
func StructEq(a, b int) bool {
	x, y := a, b
	s1 := S{&x, &y}
	s2 := S{&x, &y}
	return s1 == s2
}
func StructNeq(a, b, c int) bool {
	x, y, z := a, b, c
	return S{&x, &y} == S{&x, &z}
}
func DerefEq(a, b int) bool {
	x, y := a, b
	p1 := &P{&x}
	p2 := &P{&y}
	return *p1 == *p2
}
func DerefSame(a int) bool {
	x := a
	p := &P{&x}
	return *p == *p
}
`)
	for _, tc := range []struct {
		name string
		args []any
		want bool
	}{
		{"PtrEq", []any{1, 1}, false},
		{"PtrNeq", []any{1, 1}, true},
		{"PtrSame", []any{1}, true},
		{"ArrayEq", []any{1, 1}, false},
		{"ArraySame", []any{1}, true},
		{"StructEq", []any{1, 2}, true},
		{"StructNeq", []any{1, 2, 3}, false},
		{"DerefEq", []any{1, 1}, false},
		{"DerefSame", []any{1}, true},
	} {
		got, err := i.RunFunc(tc.name, tc.args...)
		if err != nil || got != tc.want {
			t.Fatalf("%s%v = %v, %v; want %v", tc.name, tc.args, got, err, tc.want)
		}
	}
}

func TestNumericNilObjectMapUpdate(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func FillNil(m map[int]any, n int) int {
	for i := 0; i < n; i++ { m[i] = nil }
	return len(m)
}
func FillNilKey(m map[any]int) int {
	var k any
	m[k] = 7
	return len(m)
}
`)
	checkDispatch(t, i, "FillNil", reflect.TypeFor[*bytecodeexec.NumericCode]())
	checkDispatch(t, i, "FillNilKey", reflect.TypeFor[*bytecodeexec.NumericCode]())
	m := map[int]any{}
	if got, err := i.RunFunc("FillNil", m, 3); err != nil || got != 3 {
		t.Fatalf("FillNil = %v, %v; want 3", got, err)
	}
	if len(m) != 3 {
		t.Fatalf("FillNil map len = %d, want 3", len(m))
	}
	for k, v := range m {
		if v != nil {
			t.Fatalf("m[%d] = %v, want nil", k, v)
		}
	}
	mk := map[any]int{}
	if got, err := i.RunFunc("FillNilKey", mk); err != nil || got != 1 {
		t.Fatalf("FillNilKey = %v, %v; want 1", got, err)
	}
	if v, ok := mk[nil]; !ok || v != 7 {
		t.Fatalf("m[nil] = %v, %v; want 7", v, ok)
	}
}

func TestNestedNumericObjectPanics(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func NestedIndex(s []int, i int) int { return s[i] }
func CallNestedIndex(s []int, i int) int { return NestedIndex(s, i) }
func NestedDeref(p *int) int { return *p }
func CallNestedDeref(p *int) int { return NestedDeref(p) }
`)
	for _, name := range []string{"NestedIndex", "CallNestedIndex", "NestedDeref", "CallNestedDeref"} {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
	}
	sym, _ := i.GetSymbol("CallNestedIndex")
	fn, _, _ := i.LookupFunctionValue(sym)
	plan := fn.Dispatch.(*bytecodeexec.NumericCode)
	hasCall := false
	for _, d := range plan.Code {
		if d.Op == bytecodeexec.NumberCall {
			hasCall = true
		}
	}
	if !hasCall {
		t.Fatal("CallNestedIndex has no numeric call")
	}
	if _, err := i.RunFunc("CallNestedIndex", []int{1, 2}, 5); err == nil || !strings.Contains(err.Error(), "index out of range") || strings.Contains(err.Error(), "invalid memory address") {
		t.Fatalf("CallNestedIndex error = %v", err)
	}
	if _, err := i.RunFunc("CallNestedIndex", []int{1, 2}, -1); err == nil || !strings.Contains(err.Error(), "index out of range") {
		t.Fatalf("CallNestedIndex(-1) error = %v", err)
	}
	if _, err := i.RunFunc("CallNestedDeref", (*int)(nil)); err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
		t.Fatalf("CallNestedDeref error = %v", err)
	}
}

func TestFloatToIntNumericConsistency(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func ToI(f float64) int { return int(f) }
`)
	checkDispatch(t, i, "ToI", reflect.TypeFor[*bytecodeexec.NumericCode]())
	for _, x := range []float64{1e20, -1e20, 1.5, -1.5, 0} {
		got, err := i.RunFunc("ToI", x)
		if err != nil || got != int(x) {
			t.Fatalf("ToI(%v) = %v, %v; want %v", x, got, err, int(x))
		}
	}
}

var reviewHostFn = func(x float64) float64 { return x + 1 }

var registerReviewHostOnce sync.Once

func registerReviewHost(t *testing.T) {
	registerReviewHostOnce.Do(func() {
		reg.RegisterPackage(&reg.Package{
			Name:  "reviewhost",
			Path:  "example.org/reviewhost",
			Funcs: map[string]reflect.Value{"PlusOne": reflect.ValueOf(reviewHostFn)},
		})
	})
}

func TestNumericBranchFusionUsesOffsets(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func F(s []int, a, b int) int {
	x := a < b
	r := 0
	if x { r += 1 }
	if x { r += 10 }
	return r + len(s)
}
`)
	checkDispatch(t, i, "F", reflect.TypeFor[*bytecodeexec.NumericCode]())
	if got, err := i.RunFunc("F", []int(nil), 1, 2); err != nil || got != 11 {
		t.Fatalf("F(nil, 1, 2) = %v, %v; want 11", got, err)
	}
}

func TestNumericIntComparisons(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Leq(n int) int { s := 0; for i := 0; i <= n; i++ { s += i }; return s }
func Gtr(n int) int { s := 0; for i := n; i > 0; i-- { s += i }; return s }
func Geq(n int) int { s := 0; for i := n; i >= 0; i-- { s += i }; return s }
func Neq(n int) int { s := 0; for i := 0; i != n; i++ { s += i }; return s }
`)
	for _, tc := range []struct {
		name string
		n    int
		want int
	}{
		{"Leq", 10, 55}, {"Gtr", 10, 55}, {"Geq", 10, 55}, {"Neq", 10, 45},
	} {
		checkDispatch(t, i, tc.name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		sym, _ := i.GetSymbol(tc.name)
		fn, _, _ := i.LookupFunctionValue(sym)
		plan := fn.Dispatch.(*bytecodeexec.NumericCode)
		for _, d := range plan.Code {
			if d.Op == bytecodeexec.NumberScalar {
				t.Fatalf("%s still uses NumberScalar", tc.name)
			}
		}
		if got, err := i.RunFunc(tc.name, tc.n); err != nil || got != tc.want {
			t.Fatalf("%s(%d) = %v, %v; want %d", tc.name, tc.n, got, err, tc.want)
		}
	}
}

func TestNumericFrameCleanupMode(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Scalar(n int) int { s := 0; for i := 0; i < n; i++ { s += i }; return s }
func Objects(m map[int]int, s []int, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		m[i] = i + 1
		total += len(s)
	}
	return total
}
`)
	for _, tc := range []struct {
		name      string
		skipLocal bool
	}{
		{"Scalar", true},
		{"Objects", false},
	} {
		checkDispatch(t, i, tc.name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		sym, _ := i.GetSymbol(tc.name)
		fn, _, _ := i.LookupFunctionValue(sym)
		if got := fn.CleanupMode == interp.CleanupSkipLocals; got != tc.skipLocal {
			t.Fatalf("%s CleanupMode = %v, want skip locals %v", tc.name, fn.CleanupMode, tc.skipLocal)
		}
	}
}

func TestHostLoopFastOffRemap(t *testing.T) {
	registerReviewHost(t)
	i := compileNumericObjectTest(t, `package main
import "example.org/reviewhost"
func HostLoop(n int, x float64) float64 {
	s := 0.0
	for i := 0; i < n; i++ {
		s += reviewhost.PlusOne(x)
		x = x + 1
	}
	return s
}
`)
	checkDispatch(t, i, "HostLoop", reflect.TypeFor[*bytecodeexec.NumericCode]())
	sym, _ := i.GetSymbol("HostLoop")
	fn, _, _ := i.LookupFunctionValue(sym)
	plan := fn.Dispatch.(*bytecodeexec.NumericCode)
	for idx := range plan.Hosts {
		site := &plan.Hosts[idx]
		if site.Fast == nil {
			continue
		}
		for argIdx, arg := range site.Args {
			if argIdx < len(site.FastOff) && site.FastOff[argIdx] >= 0 && site.FastOff[argIdx] != int32(arg.Offset) {
				t.Fatalf("host %d arg %d: FastOff=%d Offset=%d", idx, argIdx, site.FastOff[argIdx], arg.Offset)
			}
		}
	}
	if got, err := i.RunFunc("HostLoop", 3, 1.0); err != nil || got != 9.0 {
		t.Fatalf("HostLoop = %v, %v; want 9", got, err)
	}
}

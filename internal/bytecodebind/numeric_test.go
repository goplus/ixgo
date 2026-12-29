package bytecodebind

import (
	"math"
	"reflect"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func hostArgs(types ...reflect.Type) []reflect.Type {
	return types
}

func TestBindNumericHostCall(t *testing.T) {
	intT := reflect.TypeFor[int]()
	floatT := reflect.TypeFor[float64]()
	var called int
	for _, tc := range []struct {
		name   string
		result reflect.Type
		args   []reflect.Type
		host   reflect.Value
		x0, x1 uint64
		want   uint64
	}{
		{"void0", nil, nil, reflect.ValueOf(func() { called++ }), 0, 0, 0},
		{"int0", intT, nil, reflect.ValueOf(func() int { return 7 }), 0, 0, 7},
		{"float0", floatT, nil, reflect.ValueOf(func() float64 { return 2.5 }), 0, 0, math.Float64bits(2.5)},
		{"void1int", nil, hostArgs(intT), reflect.ValueOf(func(int) { called++ }), 3, 0, 0},
		{"int1int", intT, hostArgs(intT), reflect.ValueOf(func(x int) int { return x + 1 }), 3, 0, 4},
		{"float1int", floatT, hostArgs(intT), reflect.ValueOf(func(x int) float64 { return float64(x) }), 3, 0, math.Float64bits(3)},
		{"void1float", nil, hostArgs(floatT), reflect.ValueOf(func(float64) { called++ }), math.Float64bits(1.5), 0, 0},
		{"int1float", intT, hostArgs(floatT), reflect.ValueOf(func(x float64) int { return int(x) }), math.Float64bits(1.5), 0, 1},
		{"float1float", floatT, hostArgs(floatT), reflect.ValueOf(func(x float64) float64 { return x * 2 }), math.Float64bits(1.5), 0, math.Float64bits(3)},
		{"void2int", nil, hostArgs(intT, intT), reflect.ValueOf(func(int, int) { called++ }), 1, 2, 0},
		{"int2int", intT, hostArgs(intT, intT), reflect.ValueOf(func(x, y int) int { return x + y }), 1, 2, 3},
		{"float2int", floatT, hostArgs(intT, intT), reflect.ValueOf(func(x, y int) float64 { return float64(x + y) }), 1, 2, math.Float64bits(3)},
		{"void2intfloat", nil, hostArgs(intT, floatT), reflect.ValueOf(func(int, float64) { called++ }), 1, math.Float64bits(2.5), 0},
		{"int2intfloat", intT, hostArgs(intT, floatT), reflect.ValueOf(func(x int, y float64) int { return x + int(y) }), 1, math.Float64bits(2.5), 3},
		{"float2intfloat", floatT, hostArgs(intT, floatT), reflect.ValueOf(func(x int, y float64) float64 { return float64(x) + y }), 1, math.Float64bits(2.5), math.Float64bits(3.5)},
		{"void2floatint", nil, hostArgs(floatT, intT), reflect.ValueOf(func(float64, int) { called++ }), math.Float64bits(2.5), 1, 0},
		{"int2floatint", intT, hostArgs(floatT, intT), reflect.ValueOf(func(x float64, y int) int { return int(x) + y }), math.Float64bits(2.5), 1, 3},
		{"float2floatint", floatT, hostArgs(floatT, intT), reflect.ValueOf(func(x float64, y int) float64 { return x + float64(y) }), math.Float64bits(2.5), 1, math.Float64bits(3.5)},
		{"void2float", nil, hostArgs(floatT, floatT), reflect.ValueOf(func(float64, float64) { called++ }), math.Float64bits(1.5), math.Float64bits(2.5), 0},
		{"int2float", intT, hostArgs(floatT, floatT), reflect.ValueOf(func(x, y float64) int { return int(x + y) }), math.Float64bits(1.5), math.Float64bits(2.5), 4},
		{"float2float", floatT, hostArgs(floatT, floatT), reflect.ValueOf(func(x, y float64) float64 { return x + y }), math.Float64bits(1.5), math.Float64bits(2.5), math.Float64bits(4)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call, ok := bindNumericHostCall(tc.host, tc.result, tc.args)
			if !ok || call == nil {
				t.Fatalf("bindNumericHostCall = %v, %v", call, ok)
			}
			if got := call(tc.x0, tc.x1); got != tc.want {
				t.Fatalf("call = %v, want %v", got, tc.want)
			}
		})
	}
	if called == 0 {
		t.Fatal("void host functions were not called")
	}
	// Reject unsupported shapes.
	if call, ok := bindNumericHostCall(reflect.ValueOf(func() {}), nil, hostArgs(make([]reflect.Type, 3)...)); ok || call != nil {
		t.Fatalf("3 args accepted: %v, %v", call, ok)
	}
	if call, ok := bindNumericHostCall(reflect.ValueOf(func() {}), nil, hostArgs(make([]reflect.Type, 9)...)); ok || call != nil {
		t.Fatalf("9 args accepted: %v, %v", call, ok)
	}
	if call, ok := bindNumericHostCall(reflect.ValueOf(func() string { return "" }), reflect.TypeFor[string](), nil); ok || call != nil {
		t.Fatalf("string result accepted: %v, %v", call, ok)
	}
	if call, ok := bindNumericHostCall(reflect.ValueOf(func(int8) {}), nil, hostArgs(reflect.TypeFor[int8]())); ok || call != nil {
		t.Fatalf("int8 arg accepted: %v, %v", call, ok)
	}
	// Wrong function value for each supported key hits the assertion failure path.
	types := []struct {
		result reflect.Type
		args   []reflect.Type
	}{
		{nil, nil}, {intT, nil}, {floatT, nil},
		{nil, hostArgs(intT)}, {intT, hostArgs(intT)}, {floatT, hostArgs(intT)},
		{nil, hostArgs(floatT)}, {intT, hostArgs(floatT)}, {floatT, hostArgs(floatT)},
		{nil, hostArgs(intT, intT)}, {intT, hostArgs(intT, intT)}, {floatT, hostArgs(intT, intT)},
		{nil, hostArgs(intT, floatT)}, {intT, hostArgs(intT, floatT)}, {floatT, hostArgs(intT, floatT)},
		{nil, hostArgs(floatT, intT)}, {intT, hostArgs(floatT, intT)}, {floatT, hostArgs(floatT, intT)},
		{nil, hostArgs(floatT, floatT)}, {intT, hostArgs(floatT, floatT)}, {floatT, hostArgs(floatT, floatT)},
	}
	for _, tc := range types {
		wrong := reflect.ValueOf(func() {})
		if tc.result == nil && len(tc.args) == 0 {
			wrong = reflect.ValueOf(func(int) {})
		}
		if call, ok := bindNumericHostCall(wrong, tc.result, tc.args); ok || call != nil {
			t.Fatalf("wrong host signature accepted for result=%v args=%v", tc.result, len(tc.args))
		}
	}
}

func TestNumericPointer(t *testing.T) {
	f := 1.0
	i := 2
	i64 := int64(3)
	u := uint(4)
	u64 := uint64(5)
	for _, tc := range []struct {
		v  any
		ok bool
	}{
		{&f, true}, {&i, true}, {&i64, true}, {&u, true}, {&u64, true},
		{(*float64)(nil), false}, {(*int)(nil), false}, {(*int64)(nil), false}, {(*uint)(nil), false}, {(*uint64)(nil), false},
		{&[]int{1}, false}, {&[]byte("x")[0], false}, {nil, false},
	} {
		ptr, typ, ok := numericPointer(tc.v)
		if ok != tc.ok {
			t.Errorf("numericPointer(%T) ok = %v, want %v", tc.v, ok, tc.ok)
		}
		if ok && (ptr == nil || typ == nil) {
			t.Errorf("numericPointer(%T) = %v, %v", tc.v, ptr, typ)
		}
	}
	// 32-bit integer aliases must not be exposed as machine words.
	var i32 int32
	if _, _, ok := numericPointer(&i32); ok {
		t.Fatal("int32 pointer accepted")
	}
}

func TestNumericBranch(t *testing.T) {
	for _, op := range []ex.NumberOp{
		ex.NumberLess, ex.NumberEqual, ex.NumberLeq, ex.NumberGtr, ex.NumberGeq, ex.NumberNotEqual,
		ex.NumberFloat64Less, ex.NumberFloat64Leq, ex.NumberFloat64Gtr,
		ex.NumberFloat64Geq, ex.NumberFloat64Equal, ex.NumberFloat64NotEqual,
	} {
		if _, ok := numericBranch(op); !ok {
			t.Errorf("numericBranch(%v) = false", op)
		}
	}
	if _, ok := numericBranch(ex.NumberAdd); ok {
		t.Fatal("numericBranch(Add) = true")
	}
}

func TestNumericLayoutFallbackOps(t *testing.T) {
	for _, op := range []obj.Opcode{obj.OpLookup, obj.OpSend} {
		t.Run(op.String(), func(t *testing.T) {
			f := &bc.Function{Code: make([]bc.Instruction, 2), Numeric: &bc.NumericInput{}}
			code := ex.Code{{Op: op, Result: -1}, {Op: obj.OpReturn, Result: -1}}
			fn := &interp.Function{}
			fn.Dispatch = code
			if layout := numericLayout(f, fn, nil, nil); layout != nil {
				t.Fatal("unsupported opcode allocated a numeric layout")
			}
			code[0].Skip = true
			layout := numericLayout(f, fn, nil, nil)
			if layout == nil || !bindNumberInstructions(fn, layout, nil) {
				t.Fatal("skipped opcode prevented numeric binding")
			}
			if got := layout.plan.Code[0].Op; got != ex.NumberNop {
				t.Fatalf("skipped opcode bound as %v, want NumberNop", got)
			}
		})
	}
}

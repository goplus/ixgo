package bytecodeexec

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

type namedBool bool
type namedInt int
type namedInt8 int8
type namedInt16 int16
type namedInt32 int32
type namedInt64 int64
type namedUint uint
type namedUint8 uint8
type namedUint16 uint16
type namedUint32 uint32
type namedUint64 uint64
type namedUintptr uintptr
type namedFloat32 float32
type namedFloat64 float64
type namedComplex64 complex64
type namedComplex128 complex128
type namedString string

func negBits(v int64) uint64 { return uint64(v) }

func TestNumericArgBits(t *testing.T) {
	for _, tc := range []struct {
		v    any
		typ  reflect.Type
		want uint64
		ok   bool
	}{
		{int(-2), reflect.TypeFor[int](), negBits(-2), true},
		{int8(-8), reflect.TypeFor[int8](), negBits(-8), true},
		{int16(-16), reflect.TypeFor[int16](), negBits(-16), true},
		{int32(-32), reflect.TypeFor[int32](), negBits(-32), true},
		{int64(-64), reflect.TypeFor[int64](), negBits(-64), true},
		{uint(2), reflect.TypeFor[uint](), 2, true},
		{uint8(8), reflect.TypeFor[uint8](), 8, true},
		{uint16(16), reflect.TypeFor[uint16](), 16, true},
		{uint32(32), reflect.TypeFor[uint32](), 32, true},
		{uint64(64), reflect.TypeFor[uint64](), 64, true},
		{uintptr(12), reflect.TypeFor[uintptr](), 12, true},
		{float32(1.5), reflect.TypeFor[float32](), uint64(math.Float32bits(1.5)), true},
		{float64(2.5), reflect.TypeFor[float64](), math.Float64bits(2.5), true},
		{true, reflect.TypeFor[bool](), 1, true},
		{false, reflect.TypeFor[bool](), 0, true},
		{complex64(complex(1.5, 2.5)), reflect.TypeFor[complex64](), uint64(math.Float32bits(1.5)) | uint64(math.Float32bits(2.5))<<32, true},
		{complex(1.5, 2.5), reflect.TypeFor[complex64](), 0, false},
		{complex(1.5, 2.5), reflect.TypeFor[complex128](), 0, false},
		{int8(1), reflect.TypeFor[int](), 0, false},
		{"x", reflect.TypeFor[string](), 0, false},
	} {
		got, ok := numericArgBits(tc.v, tc.typ)
		if got != tc.want || ok != tc.ok {
			t.Errorf("numericArgBits(%T, %v) = %#x, %v; want %#x, %v", tc.v, tc.typ, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNumericHostBits(t *testing.T) {
	for _, tc := range []struct {
		v    any
		kind reflect.Kind
		typ  reflect.Type
		want uint64
	}{
		{float64(1.5), reflect.Float64, reflect.TypeFor[float64](), math.Float64bits(1.5)},
		{float32(1.5), reflect.Float32, reflect.TypeFor[float32](), uint64(math.Float32bits(1.5))},
		{int(-2), reflect.Int, reflect.TypeFor[int](), negBits(-2)},
		{int64(-2), reflect.Int64, reflect.TypeFor[int64](), negBits(-2)},
		{int32(-2), reflect.Int32, reflect.TypeFor[int32](), negBits(-2)},
		{int16(-2), reflect.Int16, reflect.TypeFor[int16](), negBits(-2)},
		{int8(-2), reflect.Int8, reflect.TypeFor[int8](), negBits(-2)},
		{uint(2), reflect.Uint, reflect.TypeFor[uint](), 2},
		{uint64(2), reflect.Uint64, reflect.TypeFor[uint64](), 2},
		{uint32(2), reflect.Uint32, reflect.TypeFor[uint32](), 2},
		{uint16(2), reflect.Uint16, reflect.TypeFor[uint16](), 2},
		{uint8(2), reflect.Uint8, reflect.TypeFor[uint8](), 2},
		{uintptr(2), reflect.Uintptr, reflect.TypeFor[uintptr](), 2},
		{true, reflect.Bool, reflect.TypeFor[bool](), 1},
		{false, reflect.Bool, reflect.TypeFor[bool](), 0},
		{int8(-2), reflect.Invalid, reflect.TypeFor[int8](), negBits(-2)},
	} {
		if got := numericHostBits(tc.v, tc.typ, tc.kind); got != tc.want {
			t.Errorf("numericHostBits(%T) = %#x, want %#x", tc.v, got, tc.want)
		}
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("numericHostBits mismatch did not panic")
			}
		}()
		numericHostBits("bad", reflect.TypeFor[int](), reflect.Invalid)
	}()
}

func TestScalarBitsHelpers(t *testing.T) {
	type scalarCase struct {
		t    reflect.Type
		val  any
		bits uint64
	}
	cases := []scalarCase{
		{reflect.TypeFor[bool](), true, 1},
		{reflect.TypeFor[int](), -7, negBits(-7)},
		{reflect.TypeFor[int8](), int8(-8), negBits(-8)},
		{reflect.TypeFor[int16](), int16(-16), negBits(-16)},
		{reflect.TypeFor[int32](), int32(-32), negBits(-32)},
		{reflect.TypeFor[int64](), int64(-64), negBits(-64)},
		{reflect.TypeFor[uint](), uint(7), 7},
		{reflect.TypeFor[uint8](), uint8(8), 8},
		{reflect.TypeFor[uint16](), uint16(16), 16},
		{reflect.TypeFor[uint32](), uint32(32), 32},
		{reflect.TypeFor[uint64](), uint64(64), 64},
		{reflect.TypeFor[uintptr](), uintptr(12), 12},
		{reflect.TypeFor[float32](), float32(1.5), uint64(math.Float32bits(1.5))},
		{reflect.TypeFor[float64](), float64(2.5), math.Float64bits(2.5)},
		{reflect.TypeFor[namedInt8](), namedInt8(-8), negBits(-8)},
		{reflect.TypeFor[namedFloat64](), namedFloat64(2.5), math.Float64bits(2.5)},
	}
	for _, tc := range cases {
		kind := tc.t.Kind()
		v := reflectScalarValue(tc.t, kind, tc.bits)
		if v.Type() != tc.t || !v.IsValid() {
			t.Fatalf("reflectScalarValue(%v) type = %v", tc.t, v.Type())
		}
		if got := reflectScalarBits(v, kind); got != tc.bits {
			t.Errorf("reflectScalarBits(%v) = %#x, want %#x", tc.t, got, tc.bits)
		}
		ptr := reflect.New(tc.t)
		ptr.Elem().Set(v)
		if got := readScalarBits(unsafe.Pointer(ptr.Pointer()), tc.t); got != tc.bits {
			t.Errorf("readScalarBits(%v) = %#x, want %#x", tc.t, got, tc.bits)
		}
		got := derefScalar(unsafe.Pointer(ptr.Pointer()), tc.t)
		if !reflect.DeepEqual(got, tc.val) {
			t.Errorf("derefScalar(%v) = %v (%T), want %v (%T)", tc.t, got, got, tc.val, tc.val)
		}
	}
	// Complex dereference and unsupported type.
	z64 := complex64(complex(1.5, 2.5))
	if got := derefScalar(unsafe.Pointer(&z64), reflect.TypeFor[complex64]()); got != z64 {
		t.Errorf("derefScalar(complex64) = %v", got)
	}
	z128 := complex(1.5, 2.5)
	if got := derefScalar(unsafe.Pointer(&z128), reflect.TypeFor[complex128]()); got != z128 {
		t.Errorf("derefScalar(complex128) = %v", got)
	}
	var str string
	if got := derefScalar(unsafe.Pointer(&str), reflect.TypeFor[string]()); got != nil {
		t.Errorf("derefScalar(string) = %v", got)
	}
}

func TestBindReflectBoxAllKinds(t *testing.T) {
	vals := []struct {
		t   reflect.Type
		val any
	}{
		{reflect.TypeFor[bool](), true},
		{reflect.TypeFor[int](), 1234},
		{reflect.TypeFor[int8](), int8(-8)},
		{reflect.TypeFor[int16](), int16(-16)},
		{reflect.TypeFor[int32](), int32(-32)},
		{reflect.TypeFor[int64](), int64(-64)},
		{reflect.TypeFor[uint](), uint(1234)},
		{reflect.TypeFor[uint8](), uint8(8)},
		{reflect.TypeFor[uint16](), uint16(16)},
		{reflect.TypeFor[uint32](), uint32(32)},
		{reflect.TypeFor[uint64](), uint64(64)},
		{reflect.TypeFor[uintptr](), uintptr(12)},
		{reflect.TypeFor[float32](), float32(1.5)},
		{reflect.TypeFor[float64](), float64(2.5)},
		{reflect.TypeFor[complex64](), complex64(complex(1.5, 2.5))},
		{reflect.TypeFor[complex128](), complex(1.5, 2.5)},
		{reflect.TypeFor[string](), "hello"},
		{reflect.TypeFor[namedBool](), namedBool(true)},
		{reflect.TypeFor[namedInt](), namedInt(1234)},
		{reflect.TypeFor[namedInt8](), namedInt8(-8)},
		{reflect.TypeFor[namedInt16](), namedInt16(-16)},
		{reflect.TypeFor[namedInt32](), namedInt32(-32)},
		{reflect.TypeFor[namedInt64](), namedInt64(-64)},
		{reflect.TypeFor[namedUint](), namedUint(1234)},
		{reflect.TypeFor[namedUint8](), namedUint8(8)},
		{reflect.TypeFor[namedUint16](), namedUint16(16)},
		{reflect.TypeFor[namedUint32](), namedUint32(32)},
		{reflect.TypeFor[namedUint64](), namedUint64(64)},
		{reflect.TypeFor[namedUintptr](), namedUintptr(12)},
		{reflect.TypeFor[namedFloat32](), namedFloat32(1.5)},
		{reflect.TypeFor[namedFloat64](), namedFloat64(2.5)},
		{reflect.TypeFor[namedComplex64](), namedComplex64(complex(1.5, 2.5))},
		{reflect.TypeFor[namedComplex128](), namedComplex128(complex(1.5, 2.5))},
		{reflect.TypeFor[namedString](), namedString("hello")},
	}
	for _, tc := range vals {
		v := reflect.New(tc.t).Elem()
		v.Set(reflect.ValueOf(tc.val))
		got := BindReflectBox(tc.t)(v)
		if !reflect.DeepEqual(got, tc.val) {
			t.Errorf("BindReflectBox(%v) = %v (%T), want %v (%T)", tc.t, got, got, tc.val, tc.val)
		}
	}
	// Fallback kinds return the reflect value unchanged.
	slice := []int{1, 2}
	if got := BindReflectBox(reflect.TypeFor[[]int]())(reflect.ValueOf(slice)); !reflect.DeepEqual(got, slice) {
		t.Errorf("slice box = %v", got)
	}
	ptr := new(int)
	if got := BindReflectBox(reflect.TypeFor[*int]())(reflect.ValueOf(ptr)); got != ptr {
		t.Errorf("pointer box = %v", got)
	}
	if got := BindReflectBox(nil)(reflect.ValueOf(42)); got != 42 {
		t.Errorf("nil type box = %v", got)
	}
}

func TestReflectedNumberNamedTypes(t *testing.T) {
	bitsOf := func(v any) [2]uint64 {
		return NumericBits(v)
	}
	for _, tc := range []struct {
		t    reflect.Type
		val  any
		bits [2]uint64
	}{
		{reflect.TypeFor[namedBool](), namedBool(true), [2]uint64{1}},
		{reflect.TypeFor[namedInt](), namedInt(-2), [2]uint64{negBits(-2)}},
		{reflect.TypeFor[namedInt8](), namedInt8(-8), [2]uint64{negBits(-8)}},
		{reflect.TypeFor[namedInt16](), namedInt16(-16), [2]uint64{negBits(-16)}},
		{reflect.TypeFor[namedInt32](), namedInt32(-32), [2]uint64{negBits(-32)}},
		{reflect.TypeFor[namedInt64](), namedInt64(-64), [2]uint64{negBits(-64)}},
		{reflect.TypeFor[namedUint](), namedUint(2), [2]uint64{2}},
		{reflect.TypeFor[namedUint8](), namedUint8(8), [2]uint64{8}},
		{reflect.TypeFor[namedUint16](), namedUint16(16), [2]uint64{16}},
		{reflect.TypeFor[namedUint32](), namedUint32(32), [2]uint64{32}},
		{reflect.TypeFor[namedUint64](), namedUint64(64), [2]uint64{64}},
		{reflect.TypeFor[namedUintptr](), namedUintptr(12), [2]uint64{12}},
		{reflect.TypeFor[namedFloat32](), namedFloat32(1.5), [2]uint64{uint64(math.Float32bits(1.5))}},
		{reflect.TypeFor[namedFloat64](), namedFloat64(2.5), [2]uint64{math.Float64bits(2.5)}},
		{reflect.TypeFor[namedComplex64](), namedComplex64(complex(1.5, 2.5)), [2]uint64{uint64(math.Float32bits(1.5)) | uint64(math.Float32bits(2.5))<<32}},
		{reflect.TypeFor[namedComplex128](), namedComplex128(complex(1.5, 2.5)), [2]uint64{math.Float64bits(1.5), math.Float64bits(2.5)}},
	} {
		got := reflectedNumber(tc.t, bitsOf(tc.val))
		if !reflect.DeepEqual(got, tc.val) {
			t.Errorf("reflectedNumber(%v) = %v (%T), want %v (%T)", tc.t, got, got, tc.val, tc.val)
		}
	}
}

func TestBindConvertMatrix(t *testing.T) {
	baseTypes := []reflect.Type{
		reflect.TypeFor[bool](),
		reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](),
		reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[float32](), reflect.TypeFor[float64](),
		reflect.TypeFor[complex64](), reflect.TypeFor[complex128](),
	}
	sampleFor := func(t reflect.Type) any {
		v := reflect.New(t).Elem()
		switch t.Kind() {
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v.SetInt(3)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			v.SetUint(3)
		case reflect.Float32, reflect.Float64:
			v.SetFloat(1.5)
		case reflect.Complex64, reflect.Complex128:
			v.SetComplex(complex(1.5, 2.5))
		}
		return v.Interface()
	}
	for _, src := range baseTypes {
		for _, target := range baseTypes {
			if !src.ConvertibleTo(target) || src == target {
				continue
			}
			fn := BindConvert(src, target)
			if fn == nil {
				t.Errorf("BindConvert(%v, %v) = nil", src, target)
				continue
			}
			x := sampleFor(src)
			got := fn(x)
			want := reflect.ValueOf(x).Convert(target).Interface()
			if !reflect.DeepEqual(got, want) {
				t.Errorf("BindConvert(%v, %v)(%v) = %v, want %v", src, target, x, got, want)
			}
		}
	}
	// Named source and target combinations.
	namedTypes := []reflect.Type{
		reflect.TypeFor[namedBool](),
		reflect.TypeFor[namedInt](), reflect.TypeFor[namedInt8](), reflect.TypeFor[namedInt64](),
		reflect.TypeFor[namedUint](), reflect.TypeFor[namedUint8](), reflect.TypeFor[namedUint64](),
		reflect.TypeFor[namedFloat32](), reflect.TypeFor[namedFloat64](),
		reflect.TypeFor[namedComplex64](), reflect.TypeFor[namedComplex128](),
	}
	all := append(append([]reflect.Type{}, baseTypes...), namedTypes...)
	for _, src := range all {
		for _, target := range all {
			if !src.ConvertibleTo(target) || src == target {
				continue
			}
			fn := BindConvert(src, target)
			if fn == nil {
				t.Errorf("BindConvert(%v, %v) = nil", src, target)
				continue
			}
			x := sampleFor(src)
			got := fn(x)
			want := reflect.ValueOf(x).Convert(target).Interface()
			if !reflect.DeepEqual(got, want) {
				t.Errorf("BindConvert(%v, %v)(%v) = %v, want %v", src, target, x, got, want)
			}
		}
	}
	// Conversions that need the generic reflect path.
	for _, tc := range []struct{ src, target reflect.Type }{
		{reflect.TypeFor[int](), reflect.TypeFor[int]()},
		{reflect.TypeFor[any](), reflect.TypeFor[int]()},
		{reflect.TypeFor[int](), reflect.TypeFor[any]()},
		{reflect.TypeFor[string](), reflect.TypeFor[namedString]()},
		{reflect.TypeFor[string](), reflect.TypeFor[[]byte]()},
		{reflect.TypeFor[[]byte](), reflect.TypeFor[string]()},
		{reflect.TypeFor[uintptr](), reflect.TypeFor[*int]()},
		{reflect.TypeFor[*int](), reflect.TypeFor[unsafe.Pointer]()},
		{reflect.TypeFor[string](), reflect.TypeFor[int]()},
		{reflect.TypeFor[[]int](), reflect.TypeFor[int]()},
	} {
		if fn := BindConvert(tc.src, tc.target); fn != nil {
			t.Errorf("BindConvert(%v, %v) = non-nil, want nil", tc.src, tc.target)
		}
	}
	// Nil inputs return zero targets.
	for _, tc := range []struct {
		src, target reflect.Type
	}{
		{reflect.TypeFor[[]int](), reflect.TypeFor[namedIntSlice]()},
		{reflect.TypeFor[map[int]int](), reflect.TypeFor[namedIntMap]()},
		{reflect.TypeFor[chan int](), reflect.TypeFor[namedIntChan]()},
		{reflect.TypeFor[func(int) int](), reflect.TypeFor[namedIntFunc]()},
		{reflect.TypeFor[*int](), reflect.TypeFor[*namedInt]()},
		{reflect.TypeFor[convPlainStruct](), reflect.TypeFor[convNamedStruct]()},
		{reflect.TypeFor[convPlainArray](), reflect.TypeFor[convNamedArray]()},
		{reflect.TypeFor[int](), reflect.TypeFor[namedInt]()},
	} {
		fn := BindConvert(tc.src, tc.target)
		if fn == nil {
			t.Fatalf("BindConvert(%v, %v) = nil", tc.src, tc.target)
		}
		got := fn(nil)
		want := reflect.Zero(tc.target).Interface()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("BindConvert(%v, %v)(nil) = %#v, want %#v", tc.src, tc.target, got, want)
		}
	}
}

type namedIntSlice []int
type namedIntMap map[int]int
type namedIntChan chan int
type namedIntFunc func(int) int

func TestNumericCallFrameSizes(t *testing.T) {
	i := interp.New(interp.Config{})
	for _, scratch := range []int{0, 1, 2} {
		p := &NumericCode{Initial: make([]uint64, smallCallSlots-1), Scratch: scratch,
			Code: []NumberInstruction{{Op: NumberReturn, ReturnRegs: []obj.Register{14, 0}}},
			Fast: []NumberFast{{Op: NumberFastSlow}}}
		p.Initial[0] = 17
		call := &NumberInstruction{Callee: p, CallArgs: NumberMoves{Narrow: []NumberMove{{Src: 0, Dst: 14}}}, ReturnDests: []NumberMove{{Src: 0, Dst: 1}, {Src: 1, Dst: 0}}}
		call.Op = NumberCall
		caller := &NumericCode{Code: []NumberInstruction{*call, {Op: NumberReturn}}, Fast: []NumberFast{{Op: NumberFastSlow}, {Op: NumberFastSlow, X: 1}}}
		caller.BindCallFrames()
		if (caller.Code[0].Op == NumberCallSmall) != (len(p.Initial)+scratch <= smallCallSlots) {
			t.Fatalf("scratch=%d: opcode %d", scratch, caller.Code[0].Op)
		}
		regs := []uint64{42, 0}
		done := make(chan struct{})
		close(done)
		if caller.run(i, done, nil, nil, regs, nil, nil, nil, nil, nil, nil) != nil || regs[0] != 42 || regs[1] != 0 {
			t.Fatalf("scratch=%d: canceled call changed results: %v", scratch, regs)
		}
		if caller.run(i, nil, nil, nil, regs, nil, nil, nil, nil, nil, nil) == nil || regs[0] != 17 || regs[1] != 42 {
			t.Fatalf("scratch=%d: results = %v, want [17 42]", scratch, regs)
		}
	}
}

func TestBindCallFramesNilCallee(t *testing.T) {
	plan := NumericCode{Code: []NumberInstruction{{Op: NumberCall}}}
	plan.BindCallFrames()
	if plan.Code[0].Op != NumberCall {
		t.Fatalf("nil callee changed opcode to %d", plan.Code[0].Op)
	}
}

func TestBindCallFramesExclusions(t *testing.T) {
	for _, callee := range []*NumericCode{{scalarMemo: &MemoCode{}}, {InitialComplex: make([]complex128, 1)}, {ComplexScratch: 1}, {ObjectCount: smallObjectSlots + 1}, {ObjectCount: smallObjectSlots, ObjectScratch: 1}, {Iterators: 1}} {
		p := NumericCode{Code: []NumberInstruction{{Op: NumberCall, Callee: callee}, {Op: NumberCallLeaf, Callee: callee}}}
		p.BindCallFrames()
		if p.Code[0].Op != NumberCall || p.Code[1].Op != NumberCallLeaf {
			t.Fatal("unexpected call specialization")
		}
	}
}

func TestSmallObjectFrameCapacity(t *testing.T) {
	for _, tc := range []struct {
		slots, scratch int
		want           NumberOp
	}{
		{1, 0, NumberCallSmallObject}, {smallObjectSlots - 1, 1, NumberCallSmallObject}, {smallObjectSlots, 1, NumberCall},
	} {
		p := NumericCode{Code: []NumberInstruction{{Op: NumberCall, Callee: &NumericCode{ObjectCount: tc.slots, ObjectScratch: tc.scratch}}}}
		p.BindCallFrames()
		if got := p.Code[0].Op; got != tc.want {
			t.Errorf("slots=%d scratch=%d: op %d, want %d", tc.slots, tc.scratch, got, tc.want)
		}
	}
}

package bytecodeexec

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestConvertFloatToInt(t *testing.T) {
	big := 1e20
	negBig := -1e20
	neg := -1.0
	f200 := 200.0
	fNeg300 := -300.0
	f300 := 300.0
	for _, tc := range []struct {
		x      float64
		target reflect.Type
		want   any
	}{
		{12.9, reflect.TypeFor[int](), 12},
		{12.9, reflect.TypeFor[int8](), int8(12)},
		{200, reflect.TypeFor[int8](), int8(f200)},
		{-300, reflect.TypeFor[int8](), int8(fNeg300)},
		{big, reflect.TypeFor[int64](), int64(big)},
		{negBig, reflect.TypeFor[int64](), int64(negBig)},
		{12.9, reflect.TypeFor[uint8](), uint8(12)},
		{neg, reflect.TypeFor[uint8](), uint8(neg)},
		{300, reflect.TypeFor[uint8](), uint8(f300)},
		{100.5, reflect.TypeFor[uint64](), uint64(100)},
		{neg, reflect.TypeFor[uint64](), uint64(neg)},
		{big, reflect.TypeFor[uint64](), uint64(big)},
		{100.5, reflect.TypeFor[uintptr](), uintptr(100)},
	} {
		got, ok := convertFloatToInt(reflect.ValueOf(tc.x), tc.target)
		if !ok || got != tc.want {
			t.Errorf("convertFloatToInt(%v, %v) = %v, %t; want %v", tc.x, tc.target, got, ok, tc.want)
		}
	}
	if got, ok := convertFloatToInt(reflect.ValueOf(float32(12.9)), reflect.TypeFor[int]()); !ok || got != 12 {
		t.Errorf("float32 conversion = %v, %t; want 12", got, ok)
	}
	if got, ok := convertFloatToInt(reflect.ValueOf(1.0), reflect.TypeFor[string]()); ok || got != nil {
		t.Errorf("conversion to string = %v, %t; want nil, false", got, ok)
	}
}

type convNamedInt int
type convNamedInt8 int8
type convNamedUint uint
type convNamedFloat32 float32
type convNamedFloat64 float64
type convNamedComplex complex128
type convNamedBool bool
type convNamedSlice []int
type convNamedMap map[int]int
type convNamedChan chan int
type convNamedFunc func(int) int
type convNamedStruct struct{ A, B float64 }
type convPlainStruct struct{ A, B float64 }
type convNamedArray [4]int
type convPlainArray [4]int
type convDirectStruct struct{ P *int }
type convDirectStructAlias struct{ P *int }
type convDirectArray [1]*int
type convDirectArrayAlias [1]*int

func TestBindConvert(t *testing.T) {
	big := 1e20
	neg := -1.0
	for _, tc := range []struct {
		name   string
		src    reflect.Type
		target reflect.Type
		x      any
		want   any
	}{
		{"int->named", reflect.TypeFor[int](), reflect.TypeFor[convNamedInt](), 100, convNamedInt(100)},
		{"named->int", reflect.TypeFor[convNamedInt](), reflect.TypeFor[int](), convNamedInt(100), 100},
		{"int->int8", reflect.TypeFor[int](), reflect.TypeFor[convNamedInt8](), 200, convNamedInt8(-56)},
		{"uint->int8", reflect.TypeFor[uint8](), reflect.TypeFor[convNamedInt8](), uint8(200), convNamedInt8(-56)},
		{"int8->uint", reflect.TypeFor[int8](), reflect.TypeFor[convNamedUint](), int8(-1), convNamedUint(^uint(0))},
		{"int->float32", reflect.TypeFor[int](), reflect.TypeFor[convNamedFloat32](), 100, convNamedFloat32(100)},
		{"float32->float64", reflect.TypeFor[float32](), reflect.TypeFor[convNamedFloat64](), float32(1.5), convNamedFloat64(1.5)},
		{"float64->int", reflect.TypeFor[float64](), reflect.TypeFor[convNamedInt](), 12.9, convNamedInt(12)},
		{"float64->int8", reflect.TypeFor[float64](), reflect.TypeFor[convNamedInt8](), 1e20, convNamedInt8(big)},
		{"float64->uint8", reflect.TypeFor[float64](), reflect.TypeFor[uint8](), -1.0, uint8(neg)},
		{"complex64->complex128", reflect.TypeFor[complex64](), reflect.TypeFor[convNamedComplex](), complex64(complex(1, 2)), convNamedComplex(complex(1, 2))},
		{"complex128->complex64", reflect.TypeFor[complex128](), reflect.TypeFor[complex64](), complex(1, 2), complex64(complex(1, 2))},
		{"bool", reflect.TypeFor[bool](), reflect.TypeFor[convNamedBool](), true, convNamedBool(true)},
		{"slice", reflect.TypeFor[[]int](), reflect.TypeFor[convNamedSlice](), []int{1, 2}, convNamedSlice{1, 2}},
		{"map", reflect.TypeFor[map[int]int](), reflect.TypeFor[convNamedMap](), map[int]int{1: 2}, convNamedMap{1: 2}},
		{"chan", reflect.TypeFor[chan int](), reflect.TypeFor[convNamedChan](), make(chan int, 1), nil},
		{"func", reflect.TypeFor[func(int) int](), reflect.TypeFor[convNamedFunc](), func(x int) int { return x + 1 }, nil},
		{"struct", reflect.TypeFor[convPlainStruct](), reflect.TypeFor[convNamedStruct](), convPlainStruct{1, 2}, convNamedStruct{1, 2}},
		{"array", reflect.TypeFor[convPlainArray](), reflect.TypeFor[convNamedArray](), convPlainArray{1, 2, 3, 4}, convNamedArray{1, 2, 3, 4}},
		{"nil slice", reflect.TypeFor[[]int](), reflect.TypeFor[convNamedSlice](), nil, convNamedSlice(nil)},
		{"nil pointer", reflect.TypeFor[*int](), reflect.TypeFor[*convNamedInt](), nil, (*convNamedInt)(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn := BindConvert(tc.src, tc.target)
			if fn == nil {
				t.Fatalf("BindConvert(%v, %v) returned nil", tc.src, tc.target)
			}
			got := fn(tc.x)
			switch tc.target {
			case reflect.TypeFor[convNamedChan]():
				ch, ok := got.(convNamedChan)
				if !ok || cap(ch) != 1 {
					t.Fatalf("chan conversion = %T %v", got, got)
				}
			case reflect.TypeFor[convNamedFunc]():
				f, ok := got.(convNamedFunc)
				if !ok || f(2) != 3 {
					t.Fatalf("func conversion = %T %v", got, got)
				}
			case reflect.TypeFor[convNamedSlice](), reflect.TypeFor[convNamedMap]():
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %T %v, want %T %v", got, got, tc.want, tc.want)
				}
			default:
				if got != tc.want {
					t.Fatalf("got %T %v, want %T %v", got, got, tc.want, tc.want)
				}
			}
		})
	}
	for _, tc := range []struct {
		src, target reflect.Type
	}{
		{reflect.TypeFor[any](), reflect.TypeFor[int]()},
		{reflect.TypeFor[int](), reflect.TypeFor[any]()},
		{reflect.TypeFor[string](), reflect.TypeFor[convNamedSlice]()},
		{reflect.TypeFor[string](), reflect.TypeFor[convNamedInt]()},
		{reflect.TypeFor[uintptr](), reflect.TypeFor[*int]()},
		{reflect.TypeFor[convDirectStruct](), reflect.TypeFor[convDirectStructAlias]()},
		{reflect.TypeFor[convDirectArray](), reflect.TypeFor[convDirectArrayAlias]()},
	} {
		if fn := BindConvert(tc.src, tc.target); fn != nil {
			t.Errorf("BindConvert(%v, %v) = non-nil, want nil", tc.src, tc.target)
		}
	}
}

func TestBindConvertClosure(t *testing.T) {
	convert := BindConvert(reflect.TypeFor[func(int) int](), reflect.TypeFor[convNamedFunc]())
	makeFunc := func(base int) func(int) int {
		return func(n int) int { return base + n }
	}
	left := convert(makeFunc(10)).(convNamedFunc)
	right := convert(makeFunc(20)).(convNamedFunc)
	if left(1) != 11 || right(1) != 21 {
		t.Fatal("converted functions lost their closure environments")
	}
	for _, v := range []any{nil, (func(int) int)(nil)} {
		if got := convert(v).(convNamedFunc); got != nil {
			t.Fatal("converted nil function is non-nil")
		}
	}
}

func TestDerefScalar(t *testing.T) {
	i := 42
	if got := derefScalar(unsafe.Pointer(&i), reflect.TypeFor[int]()); got != 42 {
		t.Fatalf("int deref = %T %v", got, got)
	}
	ni := convNamedInt(7)
	if got := derefScalar(unsafe.Pointer(&ni), reflect.TypeFor[convNamedInt]()); got != convNamedInt(7) {
		t.Fatalf("named int deref = %T %v", got, got)
	}
	f := 1.5
	if got := derefScalar(unsafe.Pointer(&f), reflect.TypeFor[float64]()); got != 1.5 {
		t.Fatalf("float deref = %T %v", got, got)
	}
}

func TestConvertPointer(t *testing.T) {
	x := 7
	up := reflect.ValueOf(unsafe.Pointer(&x))
	if got := convertPointer(up, reflect.TypeFor[*int]()).(*int); got != &x {
		t.Fatalf("unsafe pointer -> *int = %p, want %p", got, &x)
	}
	if got := convertPointer(up, reflect.TypeFor[uintptr]()); got != uintptr(unsafe.Pointer(&x)) {
		t.Fatalf("unsafe pointer -> uintptr = %v", got)
	}
	if got := convertPointer(reflect.ValueOf(uintptr(unsafe.Pointer(&x))), reflect.TypeFor[unsafe.Pointer]()); got != unsafe.Pointer(&x) {
		t.Fatalf("uintptr -> unsafe pointer = %v", got)
	}
	var nilp unsafe.Pointer
	if got := convertPointer(reflect.ValueOf(nilp), reflect.TypeFor[*int]()).(*int); got != nil {
		t.Fatalf("nil unsafe pointer -> *int = %v", got)
	}
	if got := convertPointer(reflect.ValueOf(&x), reflect.TypeFor[unsafe.Pointer]()); got != unsafe.Pointer(&x) {
		t.Fatalf("*int -> unsafe pointer = %v", got)
	}
	if got := convertPointer(reflect.ValueOf(&x), reflect.TypeFor[uintptr]()); got != uintptr(unsafe.Pointer(&x)) {
		t.Fatalf("*int -> uintptr = %v", got)
	}
}

func TestConvertEdgeBranches(t *testing.T) {
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("floatToIntValue unsupported target did not panic")
			}
		}()
		floatToIntValue(1.5, reflect.TypeFor[string]())
	}()
	if v, ok := convertNumber(reflect.TypeFor[string](), reflect.TypeFor[int](), "x"); v != nil || ok {
		t.Fatalf("convertNumber(string, int) = %v, %v", v, ok)
	}
	if fn := BindConvert(reflect.TypeFor[[]byte](), reflect.TypeFor[*[4]byte]()); fn != nil {
		t.Fatal("BindConvert([]byte, *[4]byte) = non-nil")
	}
	if convertibleNumber(reflect.TypeFor[string](), reflect.TypeFor[string]()) {
		t.Fatal("convertibleNumber(string, string) = true")
	}
}

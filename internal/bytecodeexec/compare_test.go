package bytecodeexec

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/visualfc/xtype"
)

type cmpPoint struct{ X, Y float64 }
type cmpRow struct{ Data [16]int }
type cmpPadded struct {
	A int8
	B int64
	C uint16
}
type cmpWithString struct {
	Name string
	N    int
}
type cmpWithPtr struct {
	P *int
	C chan int
}
type cmpWithInterface struct {
	V any
}

func compareValues[T comparable](t *testing.T, x, y T, want bool) {
	t.Helper()
	cmp := BindComparer(reflect.TypeFor[T]())
	if cmp == nil {
		t.Fatalf("BindComparer(%T) = nil", x)
	}
	if got := cmp(unsafe.Pointer(&x), unsafe.Pointer(&y)); got != want {
		t.Fatalf("compare(%T) = %v, want %v", x, got, want)
	}
	var ix, iy any = x, y
	if got := cmp(xtype.Pointer(ix), xtype.Pointer(iy)); got != want {
		t.Fatalf("interface compare(%T) = %v, want %v", x, got, want)
	}
}

func TestBindComparer(t *testing.T) {
	var p0, p1 cmpPoint
	compareValues(t, p0, p1, true)
	p1.Y = 1
	compareValues(t, p0, p1, false)
	p1 = p0
	p1.X = math.Copysign(0, -1)
	compareValues(t, p0, p1, true)
	p1.X = math.NaN()
	compareValues(t, p1, p1, false)

	var a0, a1 [16]cmpPoint
	compareValues(t, a0, a1, true)
	a1[15].Y = 2
	compareValues(t, a0, a1, false)

	var r0, r1 cmpRow
	compareValues(t, r0, r1, true)
	r1.Data[15] = 7
	compareValues(t, r0, r1, false)

	var pad0, pad1 cmpPadded
	pad0.A, pad0.B, pad0.C = 1, 2, 3
	pad1 = pad0
	compareValues(t, pad0, pad1, true)
	pad1.B = 4
	compareValues(t, pad0, pad1, false)

	s0 := string([]byte("abc"))
	s1 := string([]byte("abc"))
	w0 := cmpWithString{Name: s0, N: 1}
	w1 := cmpWithString{Name: s1, N: 1}
	compareValues(t, w0, w1, true)
	w1.Name = "abd"
	compareValues(t, w0, w1, false)

	arrS0 := [3]string{"a", "b", "c"}
	arrS1 := [3]string{string([]byte("a")), string([]byte("b")), string([]byte("c"))}
	compareValues(t, arrS0, arrS1, true)
	arrS1[2] = "d"
	compareValues(t, arrS0, arrS1, false)

	x := 1
	ch := make(chan int)
	pt0 := cmpWithPtr{P: &x, C: ch}
	pt1 := pt0
	compareValues(t, pt0, pt1, true)
	pt1.P = nil
	compareValues(t, pt0, pt1, false)

	c0 := [2]complex128{complex(1, 2), complex(3, 4)}
	c1 := c0
	compareValues(t, c0, c1, true)
	c1[1] = complex(math.NaN(), 4)
	compareValues(t, c1, c1, false)

	compareValues(t, struct{}{}, struct{}{}, true)
	compareValues(t, [0]int{}, [0]int{}, true)

	if cmp := BindComparer(reflect.TypeFor[cmpWithInterface]()); cmp != nil {
		t.Fatal("BindComparer(interface field) = non-nil, want nil")
	}
	if cmp := BindComparer(reflect.TypeFor[int]()); cmp != nil {
		t.Fatal("BindComparer(int) = non-nil, want nil")
	}
}

type cmpBlank struct {
	A int8
	_ int8
	B int64
}

type cmpKinds struct {
	B    bool
	I8   int8
	U16  uint16
	F32  float32
	F64  float64
	Z64  complex64
	Z128 complex128
	S    string
	P    *int
	C    chan int
	UP   unsafe.Pointer
}

func TestBindComparerKinds(t *testing.T) {
	x := 1
	ch := make(chan int)
	var word int64 = 9
	k0 := cmpKinds{
		B: true, I8: -2, U16: 3, F32: 1.5, F64: 2.5,
		Z64: complex(1.5, 2.5), Z128: complex(3.5, 4.5),
		S: string([]byte("hello")), P: &x, C: ch, UP: unsafe.Pointer(&word),
	}
	k1 := k0
	compareValues(t, k0, k1, true)
	for _, mutate := range []func(*cmpKinds){
		func(k *cmpKinds) { k.B = false },
		func(k *cmpKinds) { k.I8 = 7 },
		func(k *cmpKinds) { k.U16 = 9 },
		func(k *cmpKinds) { k.F32 = 9.5 },
		func(k *cmpKinds) { k.F64 = 9.5 },
		func(k *cmpKinds) { k.Z64 = complex(9, 9) },
		func(k *cmpKinds) { k.Z128 = complex(9, 9) },
		func(k *cmpKinds) { k.S = string([]byte("world")) },
		func(k *cmpKinds) { k.P = nil },
		func(k *cmpKinds) { k.C = make(chan int) },
		func(k *cmpKinds) { k.UP = unsafe.Pointer(&ch) },
	} {
		k := k0
		mutate(&k)
		compareValues(t, k0, k, false)
	}
	// NaN and signed zero for float32/complex64.
	kNaN := k0
	kNaN.F32 = float32(math.NaN())
	compareValues(t, kNaN, kNaN, false)
	kNegZero := k0
	kNegZero.F32 = float32(math.Copysign(0, -1))
	kPosZero := k0
	kPosZero.F32 = 0
	compareValues(t, kNegZero, kPosZero, true)
	kZNaN := k0
	kZNaN.Z64 = complex64(complex(float32(math.NaN()), 1))
	compareValues(t, kZNaN, kZNaN, false)

	// Arrays and strings.
	sa0 := [3]string{"a", "b", "c"}
	sa1 := [3]string{string([]byte("a")), string([]byte("b")), string([]byte("c"))}
	compareValues(t, sa0, sa1, true)
	sa1[1] = "x"
	compareValues(t, sa0, sa1, false)

	za0 := [2]complex64{complex(1, 2), complex(3, 4)}
	za1 := za0
	compareValues(t, za0, za1, true)
	za1[1] = complex(3, 5)
	compareValues(t, za0, za1, false)

	ba0 := [3]int8{-1, 0, 1}
	ba1 := ba0
	compareValues(t, ba0, ba1, true)
	ba1[0] = 2
	compareValues(t, ba0, ba1, false)

	// Blank fields are ignored by Go equality.
	var b0, b1 cmpBlank
	b0.A, b0.B = 1, 2
	b1.A, b1.B = 1, 2
	blankOff := reflect.TypeFor[cmpBlank]().Field(1).Offset
	*(*int8)(unsafe.Add(unsafe.Pointer(&b0), blankOff)) = 7
	*(*int8)(unsafe.Add(unsafe.Pointer(&b1), blankOff)) = 9
	cmp := BindComparer(reflect.TypeFor[cmpBlank]())
	if cmp == nil || !cmp(unsafe.Pointer(&b0), unsafe.Pointer(&b1)) {
		t.Fatal("blank field was compared")
	}

	// Unsupported and non-comparable types.
	if cmp := BindComparer(reflect.TypeFor[[]int]()); cmp != nil {
		t.Fatal("slice comparer = non-nil")
	}
	if cmp := BindComparer(reflect.TypeFor[struct{ V any }]()); cmp != nil {
		t.Fatal("interface comparer = non-nil")
	}
	if cmp := BindComparer(nil); cmp != nil {
		t.Fatal("nil comparer = non-nil")
	}
}

func TestBindComparerDirectIface(t *testing.T) {
	type directPtr struct{ P *int }
	type directArray [1]*int
	type nestedDirect struct{ D directPtr }
	type indirect struct {
		P *int
		N int
	}
	type plainInt struct{ N int }
	for _, typ := range []reflect.Type{
		reflect.TypeFor[directPtr](),
		reflect.TypeFor[directArray](),
		reflect.TypeFor[nestedDirect](),
	} {
		if cmp := BindComparer(typ); cmp != nil {
			t.Errorf("BindComparer(%v) = non-nil for direct interface type", typ)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[indirect](),
		reflect.TypeFor[plainInt](),
	} {
		if cmp := BindComparer(typ); cmp == nil {
			t.Errorf("BindComparer(%v) = nil for indirect type", typ)
		}
	}
}

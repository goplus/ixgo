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

package bytecode_test

import (
	"strings"
	"testing"

	"github.com/goplus/ixgo"
)

func TestFloatToIntBoundaries(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("convert.go", `package main
func ToI8(f float64) int8 { return int8(f) }
func ToI16(f float64) int16 { return int16(f) }
func ToI32(f float64) int32 { return int32(f) }
func ToI64(f float64) int64 { return int64(f) }
func ToU8(f float64) uint8 { return uint8(f) }
func ToU16(f float64) uint16 { return uint16(f) }
func ToU32(f float64) uint32 { return uint32(f) }
func ToU64(f float64) uint64 { return uint64(f) }
func ToF32I8(f float32) int8 { return int8(f) }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	for _, x := range []float64{1e38, -1e38, -1.5, -1.4e-45, 1.5, 0, 127.9, -128.9} {
		for _, tc := range []struct {
			name string
			want any
		}{
			{"ToI8", int8(x)},
			{"ToI16", int16(x)},
			{"ToI32", int32(x)},
			{"ToI64", int64(x)},
			{"ToU8", uint8(x)},
			{"ToU16", uint16(x)},
			{"ToU32", uint32(x)},
			{"ToU64", uint64(x)},
		} {
			got, err := vm.RunFunc(tc.name, x)
			if err != nil || got != tc.want {
				t.Fatalf("%s(%v) = %v, %v; want %v", tc.name, x, got, err, tc.want)
			}
		}
		f32 := float32(x)
		got, err := vm.RunFunc("ToF32I8", f32)
		if err != nil || got != int8(f32) {
			t.Fatalf("ToF32I8(%v) = %v, %v; want %v", f32, got, err, int8(f32))
		}
	}
}

func TestNamedConversions(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("convert.go", `package main
type MyInt int
type MyInt8 int8
type MyUint uint
type MyFloat32 float32
type MyFloat64 float64
type MyComplex64 complex64
type MyComplex128 complex128
type MyBool bool
type MySlice []int
type MyMap map[int]int
type MyChan chan int
type MyFunc func(int) int
type MyPoint struct{ X, Y float64 }
type OtherPoint struct{ X, Y float64 }
type MyArray [4]int
type OtherArray [4]int
type MyPtr *int

func Check() bool {
	var i MyInt = 100
	var i8 MyInt8 = MyInt8(i)
	var u MyUint = MyUint(i8)
	var f32 MyFloat32 = MyFloat32(i)
	var f64 MyFloat64 = MyFloat64(f32)
	var c64 MyComplex64 = MyComplex64(complex(f32, 2))
	var c128 MyComplex128 = MyComplex128(c64)
	var b MyBool = MyBool(i > 0)
	var back MyInt = MyInt(f64)
	var clamp MyInt8 = MyInt8(float64(f64) + 27)
	var neg MyInt8 = MyInt8(float64(f64) - 228)
	var u8 uint8 = uint8(float64(f64) + 155)
	var c200 = 200
	var wrap MyInt8 = MyInt8(c200)
	var s MySlice = MySlice([]int{1, 2, 3})
	var s2 []int = []int(s)
	var m MyMap = MyMap(map[int]int{1: 2})
	var ch MyChan = make(chan int, 1)
	var ch2 chan int = chan int(ch)
	var fn MyFunc = func(x int) int { return x + 1 }
	var fn2 func(int) int = func(int) int(fn)
	var p MyPoint = MyPoint{1.5, 2.5}
	var op OtherPoint = OtherPoint(p)
	var arr MyArray = MyArray{1, 2, 3, 4}
	var oa OtherArray = OtherArray(arr)
	x := 41
	var mp MyPtr = MyPtr(&x)
	*mp = *mp + 1
	var iptr *int = (*int)(mp)
	var fv float64 = 7.5
	var fptr *float64 = &fv
	var nv MyInt = MyInt(3)
	var nptr *MyInt = &nv
	return i8 == 100 && u == 100 && f32 == 100 && f64 == 100 &&
		c64 == MyComplex64(complex(100, 2)) && c128 == MyComplex128(c64) &&
		bool(b) && back == 100 && clamp == 127 && neg == -128 && u8 == 255 && wrap == -56 &&
		len(s) == 3 && s2[2] == 3 && len(m) == 1 && m[1] == 2 && cap(ch2) == 1 &&
		fn2(2) == 3 && op.X == 1.5 && oa[3] == 4 &&
		*iptr == 42 && *fptr == 7.5 && *nptr == 3
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	got, err := vm.RunFunc("Check")
	if err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}

func TestDirectInterfaceConversions(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("convert.go", `package main
type A struct{ P *int }
type B struct{ P *int }
type ArrA [1]*int
type ArrB [1]*int
func Check() bool {
	var a A
	if B(a).P != nil {
		return false
	}
	x := 7
	b := B(A{&x})
	c := A{&x}
	d := B(c)
	e := ArrB(ArrA{&x})
	f := ArrA{&x}
	g := ArrB(f)
	return b.P == &x && d.P == &x && e[0] == &x && g[0] == &x
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	got, err := vm.RunFunc("Check")
	if err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}

func TestBoxedEquality(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("compare.go", `package main
type Point struct{ X, Y float64 }

func Check() bool {
	a := [16]Point{{1, 2}}
	b := a
	var x, y, z any = a, b, [16]Point{{1, 3}}
	p := &a
	var px, py any = p, p
	var q any = &b
	var n, m any
	return x == y && x != z && px == py && px != q && a == b && n == m && x != n
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	got, err := vm.RunFunc("Check")
	if err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}

func TestDerefCompareFusion(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("compare.go", `package main
type Point struct{ X, Y float64 }

func Check() bool {
	a := &Point{1, 2}
	b := &Point{1, 2}
	c := &Point{1, 3}
	return *a == *b && *a != *c
}

func CheckReuse() bool {
	a := &Point{1, 2}
	b := &Point{1, 2}
	x := *a
	return x == *b && x.X == 1 && x.Y == 2
}

func CheckNil() bool {
	var a *Point
	b := &Point{}
	return *a == *b
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	for _, name := range []string{"Check", "CheckReuse"} {
		got, err := vm.RunFunc(name)
		if err != nil || got != true {
			t.Fatalf("%s = %v, %v", name, got, err)
		}
	}
	if _, err := vm.RunFunc("CheckNil"); err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
		t.Fatalf("CheckNil error = %v", err)
	}
}

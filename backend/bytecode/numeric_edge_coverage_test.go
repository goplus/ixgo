package bytecode_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
)

func TestNumericObjectSlotFallbacks(t *testing.T) {
	var src strings.Builder
	src.WriteString("package main\n")
	fmt.Fprintf(&src, "func ManyObjects(n int) int {\n")
	for i := 0; i < 17; i++ {
		fmt.Fprintf(&src, "\tm%d := make(map[int]int, n)\n", i)
	}
	src.WriteString("\treturn ")
	for i := 0; i < 17; i++ {
		if i != 0 {
			src.WriteString(" + ")
		}
		fmt.Fprintf(&src, "len(m%d)", i)
	}
	src.WriteString("\n}\n")
	src.WriteString(`func ManyIters(n int) int {
	m := make(map[int]int, n)
	for i := 0; i < n; i++ { m[i] = i + 1 }
	s := 0
	for _, v := range m { s += v }
	for _, v := range m { s += v }
	for _, v := range m { s += v }
	for _, v := range m { s += v }
	for _, v := range m { s += v }
	return s
}
func CallMany(n int) int { return ManyObjects(n) + ManyIters(n) }
`)
	i := compileNumericObjectTest(t, src.String())
	check := func(name string, want any, args ...any) {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		got, err := i.RunFunc(name, args...)
		if err != nil || got != want {
			t.Fatalf("%s%v = %v, %v; want %v", name, args, got, err, want)
		}
	}
	check("ManyObjects", 0, 2)
	check("ManyIters", 15, 2)
	check("CallMany", 15, 2)
}

func TestNumericObjectPanicPaths(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
type PS struct { F64 float64; I8 int8; B bool }
func LenPtrNil(p *map[int]int) int { return len(*p) }
func ReadFieldNil(p *PS) float64 { return p.F64 }
func EqDerefNil(p *int) bool { return *p == 3 }
func IndexOut(s []int, i int) int { return s[i] }
func IndexAddrOut(s []int, i int) *int { return &s[i] }
func MakeMapNeg(n int) int { m := make(map[int]int, n); return len(m) }
func MapLenVar() int { var m map[int]int; return len(m) }
`)
	checkPanic := func(name string, args ...any) {
		t.Helper()
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		_, err := i.RunFunc(name, args...)
		if err == nil {
			t.Fatalf("%s%v did not panic", name, args)
		}
	}
	checkPanic("LenPtrNil", (*map[int]int)(nil))
	checkPanic("ReadFieldNil", (*struct {
		F64 float64
		I8  int8
		B   bool
	})(nil))
	checkPanic("EqDerefNil", (*int)(nil))
	checkPanic("IndexOut", []int{1, 2}, 5)
	checkPanic("IndexAddrOut", []int{1, 2}, -1)
	checkPanic("IndexOut", []int{1, 2}, -1)

	check := func(name string, want any, args ...any) {
		t.Helper()
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		got, err := i.RunFunc(name, args...)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s%v = %v, %v; want %v", name, args, got, err, want)
		}
	}
	check("MakeMapNeg", 0, -1)
	check("MapLenVar", 0)
	nm := map[int]int{1: 2}
	check("LenPtrNil", 1, &nm)
}

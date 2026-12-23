package bytecode_test

import (
	"reflect"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
)

func TestNumericObjectOpsCoverage(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
type S struct {
	B bool
	I8 int8
	I16 int16
	I32 int32
	I64 int64
	U uint
	U8 uint8
	U16 uint16
	U32 uint32
	U64 uint64
	Uptr uintptr
	F32 float32
	F64 float64
}
func (s S) Check() bool {
	return s.B && s.I8 == -1 && s.I16 == -2 && s.I32 == -3 && s.I64 == -4 &&
		s.U == 5 && s.U8 == 6 && s.U16 == 7 && s.U32 == 8 && s.U64 == 9 && s.Uptr == 10 &&
		s.F32 == 1.5 && s.F64 == 2.5
}
func UseS(n int) bool {
	s := S{B: true, I8: -1, I16: -2, I32: -3, I64: -4, U: 5, U8: 6, U16: 7, U32: 8, U64: 9, Uptr: 10, F32: 1.5, F64: 2.5}
	ok := true
	for i := 0; i < n; i++ { ok = ok && s.Check() }
	return ok
}
func (p *S) PtrCheck() bool { return p.F64 == 2.5 && p.I8 == -1 && p.B }
func UseSPtr(n int) bool {
	s := S{B: true, I8: -1, F64: 2.5}
	ok := true
	for i := 0; i < n; i++ { ok = ok && s.PtrCheck() }
	return ok
}
func UseSet(n int, v float64) float64 {
	s := S{}
	for i := 0; i < n; i++ { s.F64 = v }
	return s.F64
}
func MapI8(n int, k int8, v int8) int8 {
	m := make(map[int8]int8, n)
	m[k] = v
	m[k+1] = v + 1
	s := int8(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapI16(n int, k int16, v int16) int16 {
	m := make(map[int16]int16, n)
	m[k] = v
	m[k+1] = v + 1
	s := int16(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapI32(n int, k int32, v int32) int32 {
	m := make(map[int32]int32, n)
	m[k] = v
	m[k+1] = v + 1
	s := int32(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapI64(n int, k int64, v int64) int64 {
	m := make(map[int64]int64, n)
	m[k] = v
	m[k+1] = v + 1
	s := int64(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapU(n int, k uint, v uint) uint {
	m := make(map[uint]uint, n)
	m[k] = v
	m[k+1] = v + 1
	s := uint(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapU8(n int, k uint8, v uint8) uint8 {
	m := make(map[uint8]uint8, n)
	m[k] = v
	m[k+1] = v + 1
	s := uint8(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapU16(n int, k uint16, v uint16) uint16 {
	m := make(map[uint16]uint16, n)
	m[k] = v
	m[k+1] = v + 1
	s := uint16(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapU32(n int, k uint32, v uint32) uint32 {
	m := make(map[uint32]uint32, n)
	m[k] = v
	m[k+1] = v + 1
	s := uint32(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapU64(n int, k uint64, v uint64) uint64 {
	m := make(map[uint64]uint64, n)
	m[k] = v
	m[k+1] = v + 1
	s := uint64(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapUptr(n int, k uintptr, v uintptr) uintptr {
	m := make(map[uintptr]uintptr, n)
	m[k] = v
	m[k+1] = v + 1
	s := uintptr(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapF32(n int, k float32, v float32) float32 {
	m := make(map[float32]float32, n)
	m[k] = v
	m[k+1] = v + 1
	s := float32(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapF64(n int, k float64, v float64) float64 {
	m := make(map[float64]float64, n)
	m[k] = v
	m[k+1] = v + 1
	s := float64(0)
	for mk, mv := range m { s += mk + mv }
	return s
}
func MapBool() int {
	m := make(map[bool]bool, 2)
	m[false] = true
	m[true] = true
	s := 0
	for k, v := range m {
		if k && v { s++ } else if v { s += 2 }
	}
	return s
}
func MapString(n int) int {
	m := make(map[string]int, n)
	for i := 0; i < n; i++ { m["a"] = i }
	s := 0
	for k, v := range m { s += len(k) + v }
	return s
}
func MapStringVal(n int) int {
	m := make(map[int]string, n)
	for i := 0; i < n; i++ { m[i] = "abc" }
	s := 0
	for k, v := range m { s += k + len(v) }
	return s
}
func MapSlice(n int) int {
	m := make(map[int][]int, n)
	for i := 0; i < n; i++ { m[i] = []int{i + 1} }
	s := 0
	for k, v := range m { s += k + v[0] }
	return s
}
func MapStruct(n int) int {
	m := make(map[int]S, n)
	for i := 0; i < n; i++ { m[i] = S{B: true, I8: -1, F64: 2.5} }
	s := 0
	for k, v := range m { if v.PtrCheck() { s += k } }
	return s
}
func NilMap() int {
	var m map[int]int
	s := 0
	for k, v := range m { s += k + v }
	return s
}
func MakeMapNoSize(n int) int {
	m := make(map[int]int)
	for i := 0; i < n; i++ { m[i] = i }
	return len(m)
}
func SumInt(s []int) int {
	total := 0
	for i := 0; i < len(s); i++ { total += s[i] }
	return total
}
func SumI8(s []int8) int8 {
	total := int8(0)
	for i := 0; i < len(s); i++ { total += s[i] }
	return total
}
func SumU16(s []uint16) uint16 {
	total := uint16(0)
	for i := 0; i < len(s); i++ { total += s[i] }
	return total
}
func SumF64(s []float64) float64 {
	total := 0.0
	for i := 0; i < len(s); i++ { total += s[i] }
	return total
}
func SumBool(s []bool) int {
	c := 0
	for i := 0; i < len(s); i++ { if s[i] { c++ } }
	return c
}
func StrLen(s string) int { return len(s) }
type RowI8 struct{ Data [4]int8 }
func FrameI8(v int8) bool {
	var a, b RowI8
	view := a.Data[:]
	view[1] = v
	b.Data[1] = v
	return a == b
}
type RowU16 struct{ Data [4]uint16 }
func FrameU16(v uint16) bool {
	var a, b RowU16
	view := a.Data[:]
	view[1] = v
	b.Data[1] = v
	return a == b
}
type RowF64 struct{ Data [4]float64 }
func FrameF64(v float64) bool {
	var a, b RowF64
	view := a.Data[:]
	view[1] = v
	b.Data[1] = v
	return a == b
}
type RowBool struct{ Data [4]bool }
func FrameBool(v bool) bool {
	var a, b RowBool
	view := a.Data[:]
	view[1] = v
	b.Data[1] = v
	return a == b
}
func CompareNeq() bool {
	var a, b [4]int8
	return a != b
}
func CompareStr() bool {
	var a, b [2]string
	a[0] = "x"
	b[0] = "x"
	return a == b && a != [2]string{"y", ""}
}
func DerefI(p *int) int { return *p }
func DerefI8(p *int8) int8 { return *p }
func DerefU16(p *uint16) uint16 { return *p }
func DerefF32(p *float32) float32 { return *p }
func DerefF64(p *float64) float64 { return *p }
func DerefBool(p *bool) bool { return *p }
func MapArgLen(p *map[int]int) int { return len(*p) }
func RangeSlice(s []int) int {
	t := 0
	for _, v := range s { t += v }
	return t
}
func CallRange(s []int) int { return RangeSlice(s) + 1 }
func RangeMap(m map[int]int) int {
	t := 0
	for _, v := range m { t += v }
	return t
}
func CallMap(m map[int]int) int { return RangeMap(m) + 1 }
`)
	check := func(name string, want any, args ...any) {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
		got, err := i.RunFunc(name, args...)
		if err != nil || got != want {
			t.Fatalf("%s%v = %v, %v; want %v", name, args, got, err, want)
		}
	}
	check("UseS", true, 2)
	check("UseSPtr", true, 2)
	check("UseSet", 2.5, 2, 2.5)
	check("MapI8", int8(8), 3, int8(1), int8(2))
	check("MapI16", int16(8), 3, int16(1), int16(2))
	check("MapI32", int32(8), 3, int32(1), int32(2))
	check("MapI64", int64(8), 3, int64(1), int64(2))
	check("MapU", uint(8), 3, uint(1), uint(2))
	check("MapU8", uint8(8), 3, uint8(1), uint8(2))
	check("MapU16", uint16(8), 3, uint16(1), uint16(2))
	check("MapU32", uint32(8), 3, uint32(1), uint32(2))
	check("MapU64", uint64(8), 3, uint64(1), uint64(2))
	check("MapUptr", uintptr(8), 3, uintptr(1), uintptr(2))
	check("MapF32", float32(8), 3, float32(1), float32(2))
	check("MapF64", 8.0, 3, float64(1), float64(2))
	check("MapBool", 3)
	check("MapString", 2, 2)
	check("MapStringVal", 7, 2)
	check("MapSlice", 9, 3)
	check("MapStruct", 1, 2)
	check("NilMap", 0)
	check("MakeMapNoSize", 3, 3)
	check("SumInt", 6, []int{1, 2, 3})
	check("SumI8", int8(6), []int8{1, 2, 3})
	check("SumU16", uint16(6), []uint16{1, 2, 3})
	check("SumF64", 6.0, []float64{1, 2, 3})
	check("SumBool", 2, []bool{true, false, true})
	check("StrLen", 5, "hello")
	check("FrameI8", true, int8(2))
	check("FrameU16", true, uint16(2))
	check("FrameF64", true, 2.0)
	check("FrameBool", true, true)
	check("CompareNeq", false)
	check("CompareStr", true)
	x := 7
	check("DerefI", 7, &x)
	i8 := int8(-8)
	check("DerefI8", int8(-8), &i8)
	u16 := uint16(16)
	check("DerefU16", uint16(16), &u16)
	f32 := float32(1.5)
	check("DerefF32", float32(1.5), &f32)
	f64 := 2.5
	check("DerefF64", 2.5, &f64)
	b := true
	check("DerefBool", true, &b)
	m := map[int]int{1: 2}
	check("MapArgLen", 1, &m)
	check("RangeSlice", 6, []int{1, 2, 3})
	check("CallRange", 7, []int{1, 2, 3})
	mm := map[int]int{1: 2, 3: 4}
	check("RangeMap", 6, mm)
	check("CallMap", 7, mm)
}

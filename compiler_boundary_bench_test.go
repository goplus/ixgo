package ixgo

import "testing"

// BenchmarkStackCompile starts with a built SSA package so front-end loading
// doesn't mask changes in stack lowering and runtime binding.
func BenchmarkStackCompile(b *testing.B) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("bench.go", `package main
 type T int
 func(t T) Add(n int) int{return int(t)+n}
 func Work()func(int)int{t:=T(3); return t.Add}
 func main(){_ = Work()(1)}`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		i, e := NewInterp(ctx, pkg)
		if e != nil {
			b.Fatal(e)
		}
		i.UnsafeRelease()
	}
}

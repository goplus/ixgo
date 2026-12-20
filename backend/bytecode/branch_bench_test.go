package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
)

func BenchmarkBranchPhi(b *testing.B) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("branches.go", `package main
func Run(n int, m map[int]int) int {
 total:=0
 for j:=0; j<n; j++ { if v,ok:=m[j&3]; ok {total+=v} else {total--} }
 return total
}`)
	if err != nil {
		b.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	p, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("lower", func(b *testing.B) {
		for b.Loop() {
			if _, err := bytecode.ExportBytecode(c, pkg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("link", func(b *testing.B) {
		for b.Loop() {
			i, err := c.Link(p)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	b.Run("compile", func(b *testing.B) {
		for b.Loop() {
			i, err := c.Compile(pkg)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	i, err := c.Compile(pkg)
	if err != nil {
		b.Fatal(err)
	}
	defer i.UnsafeRelease()
	if err := i.RunInit(); err != nil {
		b.Fatal(err)
	}
	sym, _ := i.GetSymbol("Run")
	fn, _, ok := i.LookupFunctionValue(sym)
	if !ok {
		b.Fatal("missing Run")
	}
	if _, ok := fn.Dispatch.(bytecodeexec.Code); !ok {
		b.Fatalf("unexpected dispatch %T", fn.Dispatch)
	}
	b.Run("run", func(b *testing.B) {
		m := map[int]int{0: 2, 2: 4}
		for b.Loop() {
			if got, err := i.RunFunc("Run", 128, m); err != nil || got != 128 {
				b.Fatalf("Run = %v, %v", got, err)
			}
		}
	})
}

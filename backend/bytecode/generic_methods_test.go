//go:build go1.27

package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
)

func TestGenericMethodInstances(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("methods.go", `package main
type Box[E any] struct { value E }
func (b *Box[E]) Apply[T any](f func(E) T) T { return f(b.value) }
func (b *Box[E]) Value() E { return b.value }
func run() bool {
	b := &Box[int]{21}
	var v interface{ Value() int } = b
	return b.Apply(func(x int) int { return x * 2 }) == 42 && b.Apply(func(x int) bool { return x == v.Value() })
}`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err = i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("run"); err != nil || got != true {
		t.Fatalf("run = %v, %v", got, err)
	}
}

package stack

import (
	"go/constant"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

func TestLookupSymbol(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("symbols.go", `package main
const C = 1 << 100
var V int
type T = int
type G[T any] struct{ X T }
func F(n int) int { V += n; return V }
func H(n int) int
func Generic[T any](v T) T { return v }
`)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCompiler(ctx)
	c.ResolveHost = func(name string) (reflect.Value, bool) {
		if name == pkg.Func("H").String() {
			return reflect.ValueOf(func(n int) int { return n + 1 }), true
		}
		return reflect.Value{}, false
	}
	b := &compilation{compiler: c, prog: pkg.Prog, runtime: interp.New(c.Config),
		functions: make(map[*ssa.Function]*interp.Function), started: make(map[*ssa.Function]bool), globals: make(map[*ssa.Global]any)}
	b.record = typesrecord.New(reflectx.NewContext(), &pkg.Prog.MethodSets, ctx.Loader, b, nil, false)
	b.bind(pkg.Func("F"))
	lookup := func(name string) any {
		t.Helper()
		v, ok := b.LookupSymbol(pkg.Members[name])
		if !ok {
			t.Fatalf("missing %s", name)
		}
		return v
	}
	if got := lookup("C").(constant.Value).ExactString(); got != "1267650600228229401496703205376" {
		t.Fatal(got)
	}
	if got := lookup("T"); got != reflect.TypeFor[int]() {
		t.Fatal(got)
	}
	p := lookup("V").(*int)
	*p = 39
	if got := lookup("F").(func(int) int)(3); got != 42 || *p != 42 {
		t.Fatalf("F(3) = %d, V = %d", got, *p)
	}
	if got := lookup("H").(func(int) int)(1); got != 2 {
		t.Fatal(got)
	}
	c.ResolveHost = nil
	for _, name := range []string{"G", "Generic", "H", "Missing"} {
		if v, ok := b.LookupSymbol(pkg.Members[name]); v != nil || ok {
			t.Fatalf("LookupSymbol(%q) = %v, %t", name, v, ok)
		}
	}
}

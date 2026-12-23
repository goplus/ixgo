package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
)

func compileNumericObjectTest(t *testing.T, src string) *interp.Interp {
	t.Helper()
	ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
	ctx.Backend = "bytecode"
	ctx.SetLeastCallForEnablePool(0)
	pkg, err := ctx.LoadFile("object.go", src)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	return i
}

func TestNumericObjectPhiSwap(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Swap(n int, a, b string) string {
	for i := 0; i < n; i++ { a, b = b, a }
	return a
}`)
	sym, _ := i.GetSymbol("Swap")
	fn, _, _ := i.LookupFunctionValue(sym)
	if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
		t.Fatalf("Swap dispatch = %T, want NumericCode", fn.Dispatch)
	}
	swap := sym.(func(int, string, string) string)
	for n := 0; n < 4; n++ {
		want := "a"
		if n%2 == 1 {
			want = "b"
		}
		if got := swap(n, "a", "b"); got != want {
			t.Fatalf("Swap(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestNumericObjectMethod(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
type Pair struct{ A, B int }
func (p Pair) Sum() int { return p.A + p.B }
func Total(n int) int {
	p := Pair{A: 3, B: 4}
	s := 0
	for i := 0; i < n; i++ { s += p.Sum() }
	return s
}`)
	sym, _ := i.GetSymbol("Total")
	fn, _, _ := i.LookupFunctionValue(sym)
	if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
		t.Fatalf("Total dispatch = %T, want NumericCode", fn.Dispatch)
	}
	total := sym.(func(int) int)
	for n := 0; n < 4; n++ {
		if got, want := total(n), 7*n; got != want {
			t.Fatalf("Total(%d) = %d, want %d", n, got, want)
		}
	}
}

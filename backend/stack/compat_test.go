package stack_test

import (
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/internal/interp"
)

func compileStackCase(t *testing.T, name, src string) *interp.Interp {
	t.Helper()
	ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
	ctx.Backend = "stack"
	ctx.SetLeastCallForEnablePool(0)
	pkg, err := ctx.LoadFile(name+".go", src)
	if err != nil {
		t.Fatal(err)
	}
	compiler := stack.NewCompiler(ctx)
	compiler.Config.CallForPool = 0
	i, err := compiler.Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	return i
}

func TestStackTypeAssertionDiagnostics(t *testing.T) {
	i := compileStackCase(t, "assertions", `package main

type M interface { m() }
func value() any { type T struct{}; return T{} }
func wrongScope() { type T struct{}; _ = value().(T) }
func missingMethod() { var x any = 1; _ = x.(M) }
`)
	for _, tc := range []struct{ fn, want string }{
		{"wrongScope", "types from different scopes"},
		{"missingMethod", "missing method m"},
	} {
		if _, err := i.RunFunc(tc.fn); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.fn, err, tc.want)
		}
	}
}

func TestStackDirectInterfaceConversions(t *testing.T) {
	i := compileStackCase(t, "directconvert", `package main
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
}
`)
	if got, err := i.RunFunc("Check"); err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}

func TestStackNativeInitTaskLink(t *testing.T) {
	i := compileStackCase(t, "init_task", `package main
import _ "unsafe"

type initTask struct { state, nfns uint32 }
//go:linkname task main..inittask
var task initTask
func nfns() uint32 { return task.nfns }
`)
	if got, err := i.RunFunc("nfns"); err != nil || got != uint32(0) {
		t.Fatalf("nfns = %v, %v; want 0", got, err)
	}
}

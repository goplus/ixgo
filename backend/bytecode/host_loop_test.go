package bytecode_test

import (
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func compileHostLoop(t testing.TB, move func(float64, float64) float64, src string) *interp.Interp {
	t.Helper()
	const path = "example.org/hostloop"

	reg.RegisterPackage(&reg.Package{Name: "sprite", Path: path, Funcs: map[string]reflect.Value{"Move": reflect.ValueOf(move)}})
	reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{"Move": func(c reg.DirectCallContext) {
		c.SetResult(move(reg.DirectCallArg[float64](c, 0), reg.DirectCallArg[float64](c, 1)))
	}})
	t.Cleanup(func() { reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{"Move": nil}) })
	ctx := ixgo.NewContext(ixgo.EnableCachedReg | ixgo.SupportMultipleInterp)
	pkg, err := ctx.LoadFile("frame.go", src)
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

func TestNumericHostCall(t *testing.T) {
	calls := 0
	i := compileHostLoop(t, func(x, y float64) float64 {
		calls++
		if x < 0 {
			panic("host panic")
		}
		return x + y
	}, `package main
 import "example.org/hostloop"
 func Inner(n int, x float64) float64 {
  for i:=0;i<n;i++ { x=sprite.Move(x,1.25) };return x
 }
 func Frame(n int, x float64) float64 { return Inner(n,x)+1 }
 func Recover() (r any) { defer func(){ r=recover() }(); Frame(1,-1); return }
 `)
	sym, _ := i.GetSymbol("Inner")
	fn, _, ok := i.LookupFunctionValue(sym)
	if !ok {
		t.Fatal("missing Inner")
	}
	plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode)
	if !ok || len(plan.Hosts) != 1 || len(plan.Hosts[0].Args) != 1 {
		t.Fatalf("expected numeric host call with one dynamic argument; dispatch %T", fn.Dispatch)
	}
	v, _ := i.GetSymbol("Frame")
	frame := v.(func(int, float64) float64)
	if got := frame(3, 2); got != 6.75 || calls != 3 {
		t.Fatalf("Frame = %v, calls = %d", got, calls)
	}
	v, _ = i.GetSymbol("Recover")
	if got := v.(func() any)(); got != "host panic" || calls != 4 {
		t.Fatalf("Recover = %v, calls = %d", got, calls)
	}
}

// Same call and arithmetic workload as ixgo2's Host benchmark.
func BenchmarkHostLoop(b *testing.B) {
	i := compileHostLoop(b, func(x, y float64) float64 { return x + y }, `package main
 import "example.org/hostloop"
 func Frame(n int) float64 {total:=0.0;for i:=0;i<n;i++ { total+=sprite.Move(1.25,2.5) };return total}`)
	v, ok := i.GetSymbol("Frame")
	if !ok {
		b.Fatal("missing Frame")
	}
	frame := v.(func(int) float64)
	if frame(1024) != 3840 {
		b.Fatal("warmup")
	}
	b.ReportAllocs()
	for b.Loop() {
		if frame(1024) != 3840 {
			b.Fatal("Host result")
		}
	}
}

package bytecode_test

import (
	"reflect"
	"sync"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

var (
	hostEdgeCalls int
	hostEdgeAbort *interp.Interp
)

func heInt(x int) int                                   { hostEdgeCalls++; return x + 1 }
func heFloat(x float64) float64                         { hostEdgeCalls++; return x + 1.5 }
func heNine(a1, a2, a3, a4, a5, a6, a7, a8, a9 int) int { hostEdgeCalls++; return 1 }
func heAbortInt(x int) int                              { hostEdgeAbort.Abort(); return x }
func heAbortFloat(x float64) float64                    { hostEdgeAbort.Abort(); return x }
func heAbortDirect() int                                { return 1 }

var registerHostEdgeOnce sync.Once

func registerHostEdge(t *testing.T) {
	registerHostEdgeOnce.Do(func() {
		const path = "example.org/hostedgecov"
		reg.RegisterPackage(&reg.Package{
			Name: "hostedgecov",
			Path: path,
			Funcs: map[string]reflect.Value{
				"Int":         reflect.ValueOf(heInt),
				"Float":       reflect.ValueOf(heFloat),
				"Nine":        reflect.ValueOf(heNine),
				"AbortInt":    reflect.ValueOf(heAbortInt),
				"AbortFloat":  reflect.ValueOf(heAbortFloat),
				"AbortDirect": reflect.ValueOf(heAbortDirect),
			},
		})
		reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{
			"Nine": func(c reg.DirectCallContext) { c.SetResult(1) },
			"AbortDirect": func(c reg.DirectCallContext) {
				hostEdgeAbort.Abort()
				c.SetResult(1)
			},
		})
		t.Cleanup(func() {
			reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{"Nine": nil, "AbortDirect": nil})
		})
	})
}

func TestNumericHostDeferAndAbort(t *testing.T) {
	registerHostEdge(t)
	i := compileNumericObjectTest(t, `package main
import "example.org/hostedgecov"
func helperFast(n, x int) int {
	for i := 0; i < n; i++ { x = hostedgecov.Int(x) }
	return x
}
func DeferFast(n, x int) int {
	defer func() { _ = helperFast(n, x) }()
	return 0
}
func helperAdd(n, x int) int {
	s := 0
	for i := 0; i < n; i++ { s += hostedgecov.Int(x) }
	return s
}
func DeferAdd(n, x int) int {
	defer func() { _ = helperAdd(n, x) }()
	return 0
}
func helperFloat(n int, x float64) float64 {
	s := 0.0
	for i := 0; i < n; i++ { s += hostedgecov.Float(x) }
	return s
}
func DeferFloat(n int, x float64) float64 {
	defer func() { _ = helperFloat(n, x) }()
	return 0
}
func helperNine(n, a1, a2, a3, a4, a5, a6, a7, a8, a9 int) int {
	s := 0
	for i := 0; i < n; i++ { s += hostedgecov.Nine(a1, a2, a3, a4, a5, a6, a7, a8, a9) }
	return s
}
func DeferNine(n int) int {
	defer func() { _ = helperNine(n, 1, 2, 3, 4, 5, 6, 7, 8, 9) }()
	return 0
}
func UseNine(n, a1, a2, a3, a4, a5, a6, a7, a8, a9 int) int {
	s := 0
	for i := 0; i < n; i++ { s += hostedgecov.Nine(a1, a2, a3, a4, a5, a6, a7, a8, a9) }
	return s
}
func AbortFast(n, x int) int {
	for i := 0; i < n; i++ { x = hostedgecov.AbortInt(x) }
	return x
}
func AbortAddInt(n, x int) int {
	s := 0
	for i := 0; i < n; i++ { s += hostedgecov.AbortInt(x) }
	return s
}
func AbortAddFloat(n int, x float64) float64 {
	s := 0.0
	for i := 0; i < n; i++ { s += hostedgecov.AbortFloat(x) }
	return s
}
func AbortSlow(n int) int {
	s := 0
	for i := 0; i < n; i++ { s += hostedgecov.AbortDirect() }
	return s
}
`)
	for _, name := range []string{"helperFast", "helperAdd", "helperFloat", "helperNine", "UseNine", "AbortFast", "AbortAddInt", "AbortAddFloat", "AbortSlow"} {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.NumericCode]())
	}
	hostEdgeCalls = 0
	if got, err := i.RunFunc("DeferFast", 2, 3); err != nil || got != 0 {
		t.Fatalf("DeferFast = %v, %v", got, err)
	}
	if got, err := i.RunFunc("DeferAdd", 2, 3); err != nil || got != 0 {
		t.Fatalf("DeferAdd = %v, %v", got, err)
	}
	if got, err := i.RunFunc("DeferFloat", 2, 3.0); err != nil || got != 0.0 {
		t.Fatalf("DeferFloat = %v, %v", got, err)
	}
	if got, err := i.RunFunc("DeferNine", 2); err != nil || got != 0 {
		t.Fatalf("DeferNine = %v, %v", got, err)
	}
	if hostEdgeCalls != 6 {
		t.Fatalf("hostEdgeCalls = %d, want 6", hostEdgeCalls)
	}
	if got, err := i.RunFunc("UseNine", 2, 1, 2, 3, 4, 5, 6, 7, 8, 9); err != nil || got != 2 {
		t.Fatalf("UseNine = %v, %v", got, err)
	}

	hostEdgeAbort = i
	if got, err := i.RunFunc("AbortFast", 5, 2); err != nil || got != nil {
		t.Fatalf("AbortFast = %v, %v", got, err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("AbortAddInt", 5, 2); err != nil || got != nil {
		t.Fatalf("AbortAddInt = %v, %v", got, err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("AbortAddFloat", 5, 2.5); err != nil || got != nil {
		t.Fatalf("AbortAddFloat = %v, %v", got, err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("AbortSlow", 5); err != nil || got != nil {
		t.Fatalf("AbortSlow = %v, %v", got, err)
	}
}

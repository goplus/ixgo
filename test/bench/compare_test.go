package bench_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/internal/interp"
)

type backendCompareCase struct {
	name string
	src  string
	fn   string
	args []any
	want any
}

var backendCompareCases = []backendCompareCase{
	{
		name: "frame_add",
		src: `package main
func add(n int) int { return n + 1 }
`,
		fn: "add", args: []any{41}, want: 42,
	},
	{
		name: "arithmetic_loop",
		src: `package main
func arithmetic(n int) int { s := 0; for i := 0; i < n; i++ { s += i }; return s }
`,
		fn: "arithmetic", args: []any{1000}, want: 499500,
	},
	{
		name: "call_loop",
		src: `package main
func add(n int) int { return n + 1 }
func callLoop(n int) int { s := 0; for i := 0; i < n; i++ { s += add(i) }; return s }
`,
		fn: "callLoop", args: []any{1000}, want: 500500,
	},
	{
		name: "pair_loop",
		src: `package main
func pair(n int) (int, int) { return n, n + 1 }
func pairLoop(n int) int { s := 0; for i := 0; i < n; i++ { a, b := pair(i); s += a + b }; return s }
`,
		fn: "pairLoop", args: []any{1000}, want: 1000000,
	},
	{
		name: "fibish",
		src: `package main
func fibish(x int) (int, int) { if x < 3 { return 0, x }; a, b := fibish(x-2); c, d := fibish(x-1); return a+d, b+c }
`,
		fn: "fibish", args: []any{20}, want: "2584,8362",
	},
	{
		name: "closure",
		src: `package main
func closure() int { n := 41; f := func() int { return n + 1 }; return f() }
`,
		fn: "closure", want: 42,
	},
	{
		name: "embedded_methods",
		src: `package main

type leaf struct{ value int }
func (p *leaf) valueOf() int { return p.value }
type middle struct{ *leaf }
type outer struct{ middle }
type value interface{ valueOf() int }
func embedded() int {
	p := &outer{middle: middle{leaf: &leaf{value: 42}}}
	var v value = p
	return p.valueOf() + v.valueOf()
}
`,
		fn: "embedded", want: 84,
	},
	{
		name: "deferred",
		src: `package main
func deferred() (n int) { defer func() { n++ }(); return 41 }
`,
		fn: "deferred", want: 42,
	},
}

type backendRunnable interface {
	RunInit() error
	RunMain() (int, error)
	RunFunc(string, ...any) (any, error)
}

type backendReleasable interface{ UnsafeRelease() }

func compileBackendCase(tb testing.TB, backend string, c backendCompareCase) backendRunnable {
	tb.Helper()
	ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
	ctx.Backend = backend
	ctx.SetLeastCallForEnablePool(0)
	pkg, err := ctx.LoadFile(c.name+".go", c.src)
	if err != nil {
		tb.Fatal(err)
	}
	switch backend {
	case "stack":
		compiler := stack.NewCompiler(ctx)
		compiler.Config.CallForPool = 0
		i, err := compiler.Compile(pkg)
		if err != nil {
			tb.Fatal(err)
		}
		return i
	case "bytecode":
		compiler := bytecode.NewCompiler(ctx)
		compiler.Config.CallForPool = 0
		i, err := compiler.Compile(pkg)
		if err != nil {
			tb.Fatal(err)
		}
		return i
	default:
		tb.Fatalf("unknown backend %q", backend)
		return nil
	}
}

func TestBackendFrameCallCacheSlots(t *testing.T) {
	// A multi-result call reserves a child frame slot for the caller.
	const source = `package main
func add(n int) int { return n + 1 }
func pair(n int) (int, int) { return n, n + 1 }
func singleLoop(n int) int {
	s := 0
	for i := 0; i < n; i++ { s += add(i) }
	a, b := pair(s)
	return a + b - s - 1
}
func singleLoopNoCache(n int) int {
	s := 0
	for i := 0; i < n; i++ { s += add(i) }
	return s
}
`
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			i := compileBackendCase(t, backend, backendCompareCase{name: "frame_cache_slots", src: source}).(*interp.Interp)
			t.Cleanup(i.UnsafeRelease)
			for name, want := range map[string]bool{"singleLoop": true, "singleLoopNoCache": false} {
				v, ok := i.GetSymbol(name)
				if !ok {
					t.Fatalf("missing function %s", name)
				}
				fn, _, ok := i.LookupFunctionValue(v)
				if !ok {
					t.Fatalf("missing compiled function %s", name)
				}
				if slot := fn.ChildFrame; (slot >= 0) != want {
					t.Errorf("%s: child frame slot = %d, want cache = %t", name, slot, want)
				}
			}
		})
	}
}

func checkBackendCase(tb testing.TB, i backendRunnable, c backendCompareCase) {
	tb.Helper()
	if err := i.RunInit(); err != nil {
		tb.Fatal(err)
	}
	got, err := i.RunFunc(c.fn, c.args...)
	valid := reflect.DeepEqual(got, c.want)
	if c.name == "fibish" {
		valid = fmt.Sprint(got) == "[2584 8362]"
	}
	if err != nil || !valid {
		tb.Fatalf("%s = %v, %v; want %v", c.fn, got, err, c.want)
	}
}

func BenchmarkBackendComparison(b *testing.B) {
	for _, c := range backendCompareCases {
		b.Run(c.name, func(b *testing.B) {
			b.Run("load", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
					ctx.Backend = "stack"
					if _, err := ctx.LoadFile(c.name+".go", c.src); err != nil {
						b.Fatal(err)
					}
				}
			})
			for _, backend := range []string{"stack", "bytecode"} {
				b.Run(backend+"/compile", func(b *testing.B) {
					ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
					ctx.Backend = backend
					ctx.SetLeastCallForEnablePool(0)
					pkg, err := ctx.LoadFile(c.name+".go", c.src)
					if err != nil {
						b.Fatal(err)
					}
					b.ReportAllocs()
					for b.Loop() {
						var i backendRunnable
						switch backend {
						case "stack":
							compiler := stack.NewCompiler(ctx)
							compiler.Config.CallForPool = 0
							i, err = compiler.Compile(pkg)
						case "bytecode":
							compiler := bytecode.NewCompiler(ctx)
							compiler.Config.CallForPool = 0
							i, err = compiler.Compile(pkg)
						}
						if err != nil {
							b.Fatal(err)
						}
						if r, ok := i.(backendReleasable); ok {
							r.UnsafeRelease()
						}
					}
				})
				b.Run(backend+"/startup", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
						ctx.Backend = backend
						ctx.SetLeastCallForEnablePool(0)
						pkg, err := ctx.LoadFile(c.name+".go", c.src)
						if err != nil {
							b.Fatal(err)
						}
						var i backendRunnable
						switch backend {
						case "stack":
							compiler := stack.NewCompiler(ctx)
							compiler.Config.CallForPool = 0
							i, err = compiler.Compile(pkg)
						case "bytecode":
							compiler := bytecode.NewCompiler(ctx)
							compiler.Config.CallForPool = 0
							i, err = compiler.Compile(pkg)
						}
						if err != nil {
							b.Fatal(err)
						}
						if r, ok := i.(backendReleasable); ok {
							r.UnsafeRelease()
						}
					}
				})
				b.Run(backend+"/run", func(b *testing.B) {
					i := compileBackendCase(b, backend, c)
					checkBackendCase(b, i, c)
					for range 20 {
						checkBackendCase(b, i, c)
					}
					if r, ok := i.(backendReleasable); ok {
						b.Cleanup(r.UnsafeRelease)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for b.Loop() {
						got, err := i.RunFunc(c.fn, c.args...)
						valid := reflect.DeepEqual(got, c.want)
						if c.name == "fibish" {
							valid = fmt.Sprint(got) == "[2584 8362]"
						}
						if err != nil || !valid {
							b.Fatalf("run = %v, %v", got, err)
						}
					}
				})
			}
		})
	}
}

func TestBackendComparisonCases(t *testing.T) {
	for _, c := range backendCompareCases {
		t.Run(c.name, func(t *testing.T) {
			for _, backend := range []string{"stack", "bytecode"} {
				t.Run(backend, func(t *testing.T) {
					i := compileBackendCase(t, backend, c)
					t.Cleanup(func() {
						if r, ok := i.(backendReleasable); ok {
							r.UnsafeRelease()
						}
					})
					checkBackendCase(t, i, c)
				})
			}
		})
	}
}

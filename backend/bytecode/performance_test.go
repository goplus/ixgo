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

const perfHostPath = "example.org/perfhost"

func perfMove(x, y float64) float64 { return x + y }

var perfLastX, perfLastY float64

func perfSetXYpos(x, y float64) {
	perfLastX, perfLastY = x, y
}

func compilePerfFrame(t testing.TB, src string) *interp.Interp {
	t.Helper()
	reg.RegisterPackage(&reg.Package{
		Name: "perfhost",
		Path: perfHostPath,
		Funcs: map[string]reflect.Value{
			"Move":     reflect.ValueOf(perfMove),
			"SetXYpos": reflect.ValueOf(perfSetXYpos),
		},
	})
	reg.RegisterDirectCalls(perfHostPath, map[string]reg.DirectCallAdapter{
		"Move": func(c reg.DirectCallContext) {
			c.SetResult(perfMove(reg.DirectCallArg[float64](c, 0), reg.DirectCallArg[float64](c, 1)))
		},
		"SetXYpos": func(c reg.DirectCallContext) {
			perfSetXYpos(reg.DirectCallArg[float64](c, 0), reg.DirectCallArg[float64](c, 1))
		},
	})
	t.Cleanup(func() {
		reg.RegisterDirectCalls(perfHostPath, map[string]reg.DirectCallAdapter{"Move": nil, "SetXYpos": nil})
	})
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

func perfFrame(t testing.TB, i *interp.Interp) func(int) float64 {
	t.Helper()
	sym, ok := i.GetSymbol("Frame")
	if !ok {
		t.Fatal("missing Frame")
	}
	return sym.(func(int) float64)
}

const perfNumericSrc = `package main
func Frame(n int) float64 {
 x, vx, total := 1.0, 3.25, 0.0
 for i := 0; i < n; i++ { x += vx; if x > 240.0 || x < -240.0 { vx = -vx }; total += x }
 return total
}`

const perfHostSrc = `package main
import "example.org/perfhost"
func Frame(n int) float64 {
 total := 0.0
 for i := 0; i < n; i++ { total += perfhost.Move(1.25, 2.5) }
 return total
}`

const perfTickSrc = `package main
import "example.org/perfhost"
var x, y = 0.0, 0.0
var vx, vy = 3.25, -2.0
func Frame(dt int) float64 {
 x += vx * float64(dt)
 y += vy * float64(dt)
 if x > 240 || x < -240 { vx = -vx }
 if y > 160 || y < -160 { vy = -vy }
 perfhost.SetXYpos(x, y)
 return x + y
}`

const perfLeavesSrc = `package main
type Vec2 struct{ X, Y float64 }
func (v Vec2) LenSq() float64 { return v.X*v.X + v.Y*v.Y }
func (v Vec2) XValue() float64 { return v.X }
func sq(x int) int { return x * x }
func norm(n int) float64 { v := Vec2{3, 4}; s := 0.0; for i := 0; i < n; i++ { s += v.LenSq() }; return s }
func get(n int) float64 { v := Vec2{3, 4}; s := 0.0; for i := 0; i < n; i++ { s += v.XValue() }; return s }
func series(n int) int { s := 0; for i := 0; i < n; i++ { s += sq(i) }; return s }
`

const perfCopiesSrc = `package main
func sum(n int) int { s := 0; for i := 0; i < n; i++ { a := n; a = i; i = a; a = i; s += a }; return s }
func mixed(n int, x, y string) string { for i := 0; i < n; i++ { z := x; z = y; x = z; z = x }; return x }
`

var perfComposites = [...]struct{ Name, Source string }{
	{"scalarMap", `package main
var m map[int]int
func Frame(n int) float64 {
	if len(m) != n {
		m = make(map[int]int, n)
		for i := 0; i < n; i++ { m[i] = i + 1 }
	}
	s := 0
	for k, v := range m { s += k + v }
	return float64(s)
}`},
	{"sliceMap", `package main
var m map[int][]int
func Frame(n int) float64 {
	if len(m) != n {
		m = make(map[int][]int, n)
		for i := 0; i < n; i++ { m[i] = []int{i + 1} }
	}
	s := 0
	for k, v := range m { s += k + v[0] }
	return float64(s)
}`},
	{"records", `package main
type Point struct{ X, Y float64 }
func Frame(n int) float64 {
	var a, b [16]Point
	s := 0
	for i := 0; i < n; i++ { if a == b { s += 2*i + 1 } }
	return float64(s)
}`},
	{"arrayView", `package main
type Row struct{ Data [16]int }
func Frame(n int) float64 {
	var a, b Row
	view := a.Data[:]
	view[2] = n
	b.Data[2] = n
	s := 0
	for i := 0; i < n; i++ { if a == b { s += 2*i + 1 } }
	return float64(s)
}`},
}

func TestPerfWorkloads(t *testing.T) {
	const n = 1024
	numeric := perfFrame(t, compilePerfFrame(t, perfNumericSrc))
	if got, want := numeric(n), 16871.0; got != want {
		t.Fatalf("Numeric(%d) = %v, want %v", n, got, want)
	}
	host := perfFrame(t, compilePerfFrame(t, perfHostSrc))
	if got, want := host(n), 3840.0; got != want {
		t.Fatalf("Host(%d) = %v, want %v", n, got, want)
	}
	tick := perfFrame(t, compilePerfFrame(t, perfTickSrc))
	x, y, vx, vy := 0.0, 0.0, 3.25, -2.0
	for step := 1; step <= n; step++ {
		x += vx
		y += vy
		if x > 240 || x < -240 {
			vx = -vx
		}
		if y > 160 || y < -160 {
			vy = -vy
		}
		if got, want := tick(1), x+y; got != want {
			t.Fatalf("Tick(%d) = %v, want %v", step, got, want)
		}
	}
}

func BenchmarkPerfNumeric(b *testing.B) {
	frame := perfFrame(b, compilePerfFrame(b, perfNumericSrc))
	const want = 16871.0
	if got := frame(1024); got != want {
		b.Fatalf("warmup = %v, want %v", got, want)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := frame(1024); got != want {
			b.Fatalf("Frame = %v, want %v", got, want)
		}
	}
}

func BenchmarkPerfHost(b *testing.B) {
	frame := perfFrame(b, compilePerfFrame(b, perfHostSrc))
	const want = 3840.0
	if got := frame(1024); got != want {
		b.Fatalf("warmup = %v, want %v", got, want)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := frame(1024); got != want {
			b.Fatalf("Frame = %v, want %v", got, want)
		}
	}
}

func BenchmarkPerfTick(b *testing.B) {
	frame := perfFrame(b, compilePerfFrame(b, perfTickSrc))
	if got := frame(1); got != 1.25 {
		b.Fatalf("warmup = %v, want 1.25", got)
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = frame(1)
	}
}

func TestPerfLeavesAndCopies(t *testing.T) {
	const n = 1024
	leaves := compilePerfFrame(t, perfLeavesSrc)
	for name, want := range map[string]float64{"norm": 25 * n, "get": 3 * n} {
		sym, _ := leaves.GetSymbol(name)
		if got := sym.(func(int) float64)(n); got != want {
			t.Fatalf("%s(%d) = %v, want %v", name, n, got, want)
		}
	}
	sym, _ := leaves.GetSymbol("series")
	if got, want := sym.(func(int) int)(n), 357389824; got != want {
		t.Fatalf("series(%d) = %v, want %v", n, got, want)
	}
	copies := compilePerfFrame(t, perfCopiesSrc)
	sym, _ = copies.GetSymbol("sum")
	if got, want := sym.(func(int) int)(n), 523776; got != want {
		t.Fatalf("sum(%d) = %v, want %v", n, got, want)
	}
	sym, _ = copies.GetSymbol("mixed")
	if got := sym.(func(int, string, string) string)(n, "a", "b"); got != "b" {
		t.Fatalf("mixed(%d) = %q, want b", n, got)
	}
	for _, tc := range perfComposites {
		frame := perfFrame(t, compilePerfFrame(t, tc.Source))
		for _, m := range []int{0, 1, n, n} {
			if got, want := frame(m), float64(m*m); got != want {
				t.Fatalf("%s(%d) = %v, want %v", tc.Name, m, got, want)
			}
		}
	}
}

func BenchmarkPerfLeaves(b *testing.B) {
	const n = 1024
	i := compilePerfFrame(b, perfLeavesSrc)
	for name, want := range map[string]float64{"norm": 25 * n, "get": 3 * n} {
		b.Run(name, func(b *testing.B) {
			sym, _ := i.GetSymbol(name)
			frame := sym.(func(int) float64)
			if got := frame(n); got != want {
				b.Fatalf("warmup = %v, want %v", got, want)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got := frame(n); got != want {
					b.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	}
	b.Run("series", func(b *testing.B) {
		sym, _ := i.GetSymbol("series")
		frame := sym.(func(int) int)
		if got := frame(n); got != 357389824 {
			b.Fatalf("warmup = %v", got)
		}
		b.ReportAllocs()
		for b.Loop() {
			if got := frame(n); got != 357389824 {
				b.Fatalf("got %v", got)
			}
		}
	})
}

func BenchmarkPerfCopies(b *testing.B) {
	const n = 1024
	i := compilePerfFrame(b, perfCopiesSrc)
	b.Run("word", func(b *testing.B) {
		sym, _ := i.GetSymbol("sum")
		frame := sym.(func(int) int)
		if got := frame(n); got != 523776 {
			b.Fatalf("warmup = %v", got)
		}
		b.ReportAllocs()
		for b.Loop() {
			if got := frame(n); got != 523776 {
				b.Fatalf("got %v", got)
			}
		}
	})
	b.Run("mixed", func(b *testing.B) {
		sym, _ := i.GetSymbol("mixed")
		frame := sym.(func(int, string, string) string)
		if got := frame(n, "a", "b"); got != "b" {
			b.Fatalf("warmup = %q", got)
		}
		b.ReportAllocs()
		for b.Loop() {
			if got := frame(n, "a", "b"); got != "b" {
				b.Fatalf("got %q", got)
			}
		}
	})
}

func BenchmarkPerfComposite(b *testing.B) {
	const n = 1024
	for _, tc := range perfComposites {
		b.Run(tc.Name, func(b *testing.B) {
			frame := perfFrame(b, compilePerfFrame(b, tc.Source))
			if got, want := frame(n), float64(n*n); got != want {
				b.Fatalf("warmup = %v, want %v", got, want)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got, want := frame(n), float64(n*n); got != want {
					b.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	}
}

func TestPerfCompositesUseNumeric(t *testing.T) {
	for _, tc := range perfComposites {
		i := compilePerfFrame(t, tc.Source)
		sym, _ := i.GetSymbol("Frame")
		fn, _, _ := i.LookupFunctionValue(sym)
		if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
			t.Errorf("%s dispatch = %T, want *bytecodeexec.NumericCode", tc.Name, fn.Dispatch)
		}
	}
}

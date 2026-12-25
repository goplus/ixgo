package bench_test

import (
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

const (
	perfHostPath      = "example.org/perfhost"
	perfPlainHostPath = "example.org/perfhostplain"
)

var (
	perfPlainHostOnce sync.Once
	perfHostOnce      sync.Once
)

func registerPerfPlainHost() {
	perfPlainHostOnce.Do(func() {
		reg.RegisterPackage(&reg.Package{
			Name: "perfhostplain",
			Path: perfPlainHostPath,
			Funcs: map[string]reflect.Value{
				"Move":     reflect.ValueOf(perfMove),
				"SetXYpos": reflect.ValueOf(perfSetXYpos),
			},
		})
	})
}

func registerPerfHost() {
	perfHostOnce.Do(func() {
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
	})
}

func TestMain(m *testing.M) {
	code := m.Run()
	reg.RegisterDirectCalls(perfHostPath, map[string]reg.DirectCallAdapter{"Move": nil, "SetXYpos": nil})
	os.Exit(code)
}

func perfMove(x, y float64) float64 { return x + y }

var perfLastX, perfLastY float64

func perfSetXYpos(x, y float64) {
	perfLastX, perfLastY = x, y
}

func compilePerfFrame(tb testing.TB, backend, src string) *interp.Interp {
	tb.Helper()
	registerPerfPlainHost()
	registerPerfHost()
	// Perf benchmarks use cached-register mode; see test/bench/README.md.
	ctx := ixgo.NewContext(ixgo.EnableCachedReg | ixgo.SupportMultipleInterp)
	pkg, err := ctx.LoadFile("frame.go", src)
	if err != nil {
		tb.Fatal(err)
	}
	var i *interp.Interp
	switch backend {
	case "stack":
		i, err = stack.NewCompiler(ctx).Compile(pkg)
	case "bytecode":
		i, err = bytecode.NewCompiler(ctx).Compile(pkg)
	default:
		tb.Fatalf("unknown backend %q", backend)
	}
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(i.UnsafeRelease)
	if err := i.RunInit(); err != nil {
		tb.Fatal(err)
	}
	return i
}

func perfFrame(tb testing.TB, i *interp.Interp) func(int) float64 {
	tb.Helper()
	sym, ok := i.GetSymbol("Frame")
	if !ok {
		tb.Fatal("missing Frame")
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

const perfPlainHostSrc = `package main
import "example.org/perfhostplain"
func Frame(n int) float64 {
 total := 0.0
 for i := 0; i < n; i++ { total += perfhostplain.Move(1.25, 2.5) }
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
	m = make(map[int]int, n)
	for i := 0; i < n; i++ { m[i] = i + 1 }
	s := 0
	for k, v := range m { s += k + v }
	return float64(s)
}`},
	{"sliceMap", `package main
var m map[int][]int
func Frame(n int) float64 {
	m = make(map[int][]int, n)
	for i := 0; i < n; i++ { m[i] = []int{i + 1} }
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

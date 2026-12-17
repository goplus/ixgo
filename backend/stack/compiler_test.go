package stack_test

import (
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/strconv"
)

func TestCompile(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strconv"
var state = 3
var result int
func main() { result = Run() }
func Result() int { return result }
type counter int
func (c counter) Get() int { return int(c) }
func Value() any { return counter(state) }
func set(n int) { state = n }
func identity[T any](x T) T { return x }
type getter interface { Get() int }
func invoke(g getter) int { return g.Get() }
func fact(n int) int { if n < 2 { return 1 }; return n*fact(n-1) }
func Run() int {
 n, _ := strconv.Atoi("5")
 f := func() int { return invoke(counter(state)) }
 return identity(f()+fact(n))
}
`)
	if err != nil {
		t.Fatal(err)
	}
	compiler := stack.NewCompiler(ctx)
	var values []interface{ Get() int }
	for n := range 2 {
		i, err := compiler.Compile(pkg)
		if err != nil {
			t.Fatal(err)
		}
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		if code, err := i.RunMain(); code != 0 || err != nil {
			t.Fatalf("RunMain = %d, %v", code, err)
		}
		if result, err := i.RunFunc("Result"); result != 123 || err != nil {
			t.Fatalf("Result = %v, %v", result, err)
		}
		if _, err := i.RunFunc("set", n+7); err != nil {
			t.Fatal(err)
		}
		result, err := i.RunFunc("Value")
		if err != nil {
			t.Fatal(err)
		}
		values = append(values, result.(interface{ Get() int }))
	}
	for n, v := range values {
		if got := v.Get(); got != n+7 {
			t.Fatalf("Get() = %d, want %d", got, n+7)
		}
	}
}

func TestUnresolvedFunction(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
func external() int
func main() { external() }
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := stack.NewCompiler(ctx).Compile(pkg)
	if i != nil || err == nil || !strings.Contains(err.Error(), "unresolved function") {
		t.Fatalf("Compile = %v, %v", i, err)
	}
}

const recursivePairSource = `package main
func pair(n int) (int, int) {
 if n < 3 { return 0, n }
 a, b := pair(n-2)
 c, d := pair(n-1)
 return a+d, b+c
}
func Fib(n int) int { a,b := pair(n); return a+b }
func First(n int) int { a,_ := pair(n); return a }
type pairer interface { Pair(int) (int, int) }
type impl int
func (impl) Pair(n int) (int, int) { return pair(n) }
func Invoke(p pairer, n int) int { a,b:=p.Pair(n); return a+b }
func Methods(n int) int { return Invoke(impl(0),n) }
func Dynamic(f func(int) (int, int), n int) int { a,b:=f(n); return a+b }
func Values(n int) int { return Dynamic(pair,n) }
func Arithmetic(n int) int { x:=0; for i:=0; i<n; i++ { x = (x+i)*3-i }; return x }
`

type recursiveRunner interface {
	RunFunc(string, ...any) (any, error)
}

func compileRecursivePair(t testing.TB, backend string) recursiveRunner {
	t.Helper()
	ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
	ctx.SetLeastCallForEnablePool(0)
	pkg, err := ctx.LoadFile("fib.go", recursivePairSource)
	if err != nil {
		t.Fatal(err)
	}
	switch backend {
	case "oldStack":
		i, err := ctx.NewInterp(pkg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(i.UnsafeRelease)
		return i
	case "newStack":
		c := stack.NewCompiler(ctx)
		c.Config.CallForPool = 0
		i, err := c.Compile(pkg)
		if err != nil {
			t.Fatal(err)
		}
		return i
	default:
		c := bytecode.NewCompiler(ctx)
		c.Config.CallForPool = 0
		i, err := c.Compile(pkg)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
}

func TestRecursivePairReuse(t *testing.T) {
	for _, backend := range []string{"newStack", "newBytecode"} {
		t.Run(backend, func(t *testing.T) {
			i := compileRecursivePair(t, backend)
			check := func(entry string, n, want int) {
				t.Helper()
				if got, err := i.RunFunc(entry, n); err != nil || got != want {
					t.Fatalf("%s(%d) = %v, %v; want %d", entry, n, got, err, want)
				}
			}
			check("First", 20, 2584)
			check("Methods", 20, 10946)
			check("Values", 20, 10946)
			check("Fib", 20, 10946)
			check("Arithmetic", 20, 1743392180)
			if got := testing.AllocsPerRun(10, func() { check("Fib", 20, 10946) }); got > 256 {
				t.Fatalf("Fib(20) allocated %.0f times; want at most 256 after warmup", got)
			}
		})
	}
}

func BenchmarkRecursiveArithmetic(b *testing.B) {
	for _, backend := range []string{"oldStack", "newStack", "newBytecode"} {
		b.Run(backend, func(b *testing.B) {
			i := compileRecursivePair(b, backend)
			for range 80 {
				if got, err := i.RunFunc("Arithmetic", 20); err != nil || got != 1743392180 {
					b.Fatalf("Arithmetic(20) = %v, %v", got, err)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := i.RunFunc("Arithmetic", 20); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRecursivePair(b *testing.B) {
	for _, backend := range []string{"oldStack", "newStack", "newBytecode"} {
		b.Run(backend, func(b *testing.B) {
			i := compileRecursivePair(b, backend)
			for range 80 {
				if got, err := i.RunFunc("Fib", 20); err != nil || got != 10946 {
					b.Fatalf("Fib(20) = %v, %v", got, err)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := i.RunFunc("Fib", 20); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

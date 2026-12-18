package stack_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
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

func TestCompiledPCRanges(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			pkg, err := ctx.LoadFile("pc.go", `package main
func probe()
func First(n int) int {
 n += 1
 probe()
 n *= 2
 probe()
 return Second(n) + 1
}
func Second(n int) int {
 n += 3
 probe()
 return n * 2
}
`)
			if err != nil {
				t.Fatal(err)
			}
			frames := make(map[string]*interp.Function)
			resolve := func(symbol string) (reflect.Value, bool) {
				if symbol != "main.probe" {
					return reflect.Value{}, false
				}
				return reflect.ValueOf(func(fr *interp.Frame) {
					f := fr.Function
					frames[f.Metadata.ShortName] = f
					got, pc, ok := f.Interp.FindFunctionByPC(fr.RuntimePC())
					if !ok || got != f || pc != fr.PC {
						t.Errorf("%s: PC %d: got (%p, %d, %v), want (%p, %d, true)", f.RuntimeName(), fr.RuntimePC(), got, pc, ok, f, fr.PC)
					}
				}), true
			}
			var vm *interp.Interp
			if backend == "stack" {
				c := stack.NewCompiler(ctx)
				c.ResolveHost = resolve
				vm, err = c.Compile(pkg)
			} else {
				c := bytecode.NewCompiler(ctx)
				c.ResolveHost = resolve
				vm, err = c.Compile(pkg)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := vm.RunInit(); err != nil {
				t.Fatal(err)
			}
			if got, err := vm.RunFunc("First", 2); err != nil || got != 19 {
				t.Fatalf("First = %v, %v", got, err)
			}
			for _, name := range []string{"First", "Second"} {
				f := frames[name]
				if f == nil {
					t.Fatalf("missing frame for %s", name)
				}
				count := len(f.Instructions)
				if code, ok := f.Dispatch.(bytecodeexec.Code); ok {
					count = len(code)
				}
				if count <= 2 || f.Base < 100 {
					t.Fatalf("%s: base %d, count %d", name, f.Base, count)
				}
				if got, ok := vm.FindFunctionByEntry(uintptr(f.Base)); !ok || got != f {
					t.Fatalf("%s: wrong entry", name)
				}
				for pc := 0; pc <= count; pc++ {
					if got, rel, ok := vm.FindFunctionByPC(uintptr(f.Base + pc)); !ok || got != f || int(rel) != pc {
						t.Fatalf("%s: wrong mapping at relative PC %d", name, pc)
					}
				}
				if _, _, ok := vm.FindFunctionByPC(uintptr(f.Base + count + 1)); ok {
					t.Fatalf("%s: missing PC gap", name)
				}
			}
		})
	}
}

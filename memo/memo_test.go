package memo_test

import (
	"fmt"
	_ "github.com/goplus/ixgo/memo"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
)

func TestImportEnablesMemoPackage(t *testing.T) {
	ctx := ixgo.NewContext(0)
	interp, err := ctx.LoadInterp("memo.go", `package main
func fib(n int) int { if n < 2 { return n }; return fib(n-1)+fib(n-2) }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	got, err := interp.RunFunc("fib", 20)
	if err != nil || got != 6765 {
		t.Fatalf("fib(20)=%v, err=%v", got, err)
	}
}

func TestDispatchMemoExecution(t *testing.T) {
	const src = `package main
func fib(n int)int{if n<2{return n};return fib(n-1)+fib(n-2)}
func acc(n int,p *int){if n<2{*p+=n;return};acc(n-1,p);acc(n-2,p)}
func state(n int,p *int){if n==0{*p=7;return};state(n-1,p);state(n-1,p)}
type S struct{V int}
func(p *S)f(n int)int{if n==0{p.V++;return 1};return p.f(n-1)+p.f(n-1)}
func Scalar(n int)int{return fib(n)}
func Acc(n int)int{x:=3;acc(n,&x);return x}
func State(n int)int{x:=3;state(n,&x);return x}
func Receiver(n int)int{p:=&S{V:2};x:=p.f(n);return x*1000+p.V}
func Alias(n int)int{x:=2;acc(n,&x);acc(n,&x);return x}
type I interface{Next(int)int}
type T struct{}
func(T)Next(x int)int{return x+1}
func Interface(n int)int{var i I=T{};x:=0;for j:=0;j<n;j++{x=i.Next(x)};return x}
func Nil()(r int){defer func(){if recover()!=nil{r=42}}();acc(2,nil);return 0}`
	for _, mode := range []ixgo.Mode{0, ixgo.EnableInstructionExecution, ixgo.EnableBytecodeDispatch, ixgo.EnableBytecodeDispatch | ixgo.DisableMemo, ixgo.EnableBytecodeDispatch | ixgo.EnableInstructionExecution} {
		for _, pool := range []int{0, 100000} {
			ctx := ixgo.NewContext(mode)
			ctx.SetLeastCallForEnablePool(pool)
			i, err := ctx.LoadInterp("memo_modes.go", src)
			if err != nil {
				t.Fatal(err)
			}
			for repeat := 0; repeat < 3; repeat++ {
				for _, tc := range []struct {
					name    string
					n, want int
				}{{"Scalar", 12, 144}, {"Acc", 12, 147}, {"State", 5, 7}, {"Receiver", 6, 64066}, {"Alias", 10, 112}, {"Interface", 40, 40}, {"Interface", 0, 0}, {"Nil", 0, 42}} {
					var got interface{}
					if tc.name == "Nil" {
						got, err = i.RunFunc(tc.name)
					} else {
						got, err = i.RunFunc(tc.name, tc.n)
					}
					if err != nil || got != tc.want {
						t.Fatalf("mode=%v pool=%d %s=%v,%v want %d", mode, pool, tc.name, got, err, tc.want)
					}
				}
			}
			i.UnsafeRelease()
		}
	}
}

func BenchmarkDispatchMemo(b *testing.B) {
	// Run with -tags instruction; otherwise the Mode flags select stack fallback.
	const src = `package main;func fib(n int)int{if n<2{return n};return fib(n-1)+fib(n-2)};func sum(n int)int{if n==0{return 0};return n+sum(n-1)};func Run(n int)int{return fib(n)}
type I interface{Next(int)int};type T struct{};func(T)Next(x int)int{return x+1}
func Interface(n int)int{var i I=T{};x:=0;for j:=0;j<n;j++{x=i.Next(x)};return x}`
	for _, work := range []struct {
		name    string
		n, want int
	}{{"Run", 20, 6765}, {"sum", 200, 20100}, {"Interface", 40, 40}} {
		for _, m := range []struct {
			name string
			mode ixgo.Mode
		}{{"stack", 0}, {"stack_disabled", ixgo.DisableMemo}, {"dispatch", ixgo.EnableBytecodeDispatch}, {"dispatch_disabled", ixgo.EnableBytecodeDispatch | ixgo.DisableMemo}} {
			b.Run(work.name+"/"+m.name, func(b *testing.B) {
				ctx := ixgo.NewContext(m.mode)
				ctx.SetLeastCallForEnablePool(0)
				i, err := ctx.LoadInterp("memo_bench.go", src)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					got, err := i.RunFunc(work.name, work.n)
					if err != nil || got != work.want {
						b.Fatal(got, err)
					}
				}
			})
		}
	}
}

func TestReceiverHelperTransforms(t *testing.T) {
	const src = `package main
 type S struct{V int;W int}
 func(p *S)h(x int){p.V=p.V*3+x;p.W^=x}
 func(p *S)g(x int){p.h(x)}
 func(p *S)A(n int)int{p.g(n);if n==0{return p.W};return p.B(n-1)+p.B(n-1)}
 func(p *S)B(n int)int{p.g(n+1);if n==0{return p.W};return p.A(n-1)+p.A(n-1)}
 func(p *S)Wrap(n int)int{return p.A(n)}
 func Run(n int)int{p:=&S{V:2,W:7};r:=p.Wrap(n);return r+p.V*13+p.W}`
	baseline, err := ixgo.NewContext(ixgo.DisableMemo).LoadInterp("transforms.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer baseline.UnsafeRelease()
	for _, mode := range []ixgo.Mode{0, ixgo.EnableInstructionExecution, ixgo.EnableBytecodeDispatch} {
		for _, disabled := range []ixgo.Mode{0, ixgo.DisableMemo} {
			for _, pool := range []int{0, 100000} {
				ctx := ixgo.NewContext(mode | disabled)
				ctx.SetLeastCallForEnablePool(pool)
				i, err := ctx.LoadInterp("transforms.go", src)
				if err != nil {
					t.Fatal(err)
				}
				for repeat := 0; repeat < 3; repeat++ {
					for _, n := range []int{0, 1, 5} {
						want, err := baseline.RunFunc("Run", n)
						if err != nil {
							t.Fatal(err)
						}
						got, err := i.RunFunc("Run", n)
						if err != nil || got != want {
							t.Fatalf("mode=%v pool=%d n=%d got=%v err=%v want=%v", mode|disabled, pool, n, got, err, want)
						}
					}
				}
				i.UnsafeRelease()
			}
		}
	}
}

func BenchmarkReceiverMemoLoad(b *testing.B) {
	for _, n := range []int{50, 200, 400} {
		var src strings.Builder
		src.WriteString("package main;type S struct{V int}\n")
		for j := 0; j < n; j++ {
			fmt.Fprintf(&src, "func(p *S)M%d(x int)int{p.V+=x;return p.V}\n", j)
		}
		for _, mode := range []ixgo.Mode{0, ixgo.DisableMemo} {
			b.Run(fmt.Sprintf("methods_%d/mode_%d", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					i, err := ixgo.NewContext(mode).LoadInterp("many_methods.go", src.String())
					if err != nil {
						b.Fatal(err)
					}
					i.UnsafeRelease()
				}
			})
		}
	}
}

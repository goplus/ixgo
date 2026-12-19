package stack_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/stack"
	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/goplus/ixgo/reg"
)

type directIntCallback struct{ reg.DirectFuncVal }

func (c directIntCallback) call(n int) int { return c.Call(n).(int) }

const directCallbackSource = `package main
func Plain() func(int) int { return func(x int) int { return x + 7 } }
func Capture(offset int) func(int) int { return func(x int) int { return x + offset } }
`

func BenchmarkDirectFuncCallback(b *testing.B) {
	b.Cleanup(directfunc.IsolateForTest())
	reg.RegisterDirectFuncFor(func(v reg.DirectFuncVal) func(int) int { return directIntCallback{v}.call })
	for _, backend := range []string{"legacy", "stack", "bytecode"} {
		b.Run(backend, func(b *testing.B) {
			for _, entry := range []string{"Plain", "Capture"} {
				b.Run(entry, func(b *testing.B) {
					ctx := ixgo.NewContext(ixgo.EnableCachedReg | ixgo.SupportMultipleInterp)
					ctx.SetLeastCallForEnablePool(0)
					pkg, err := ctx.LoadFile("direct_callback.go", directCallbackSource)
					if err != nil {
						b.Fatal(err)
					}
					var vm interface {
						RunInit() error
						RunFunc(string, ...any) (any, error)
					}
					switch backend {
					case "legacy":
						i, err := ctx.NewInterp(pkg)
						if err != nil {
							b.Fatal(err)
						}
						b.Cleanup(i.UnsafeRelease)
						vm = i
					case "stack":
						compiler := stack.NewCompiler(ctx)
						compiler.Config.CallForPool = 0
						i, err := compiler.Compile(pkg)
						if err != nil {
							b.Fatal(err)
						}
						vm = i
					case "bytecode":
						compiler := bytecode.NewCompiler(ctx)
						compiler.Config.CallForPool = 0
						i, err := compiler.Compile(pkg)
						if err != nil {
							b.Fatal(err)
						}
						vm = i
					}
					if err := vm.RunInit(); err != nil {
						b.Fatal(err)
					}
					var args []any
					if entry == "Capture" {
						args = []any{7}
					}
					v, err := vm.RunFunc(entry, args...)
					if err != nil {
						b.Fatal(err)
					}
					f := v.(func(int) int)
					for n := range 128 {
						if got := f(n); got != n+7 {
							b.Fatalf("callback(%d) = %d", n, got)
						}
					}
					b.ReportAllocs()
					n := 0
					for b.Loop() {
						f(n & 127)
						n++
					}
				})
			}
		})
	}
}

func TestDirectFuncCapturedPointer(t *testing.T) {
	t.Cleanup(directfunc.IsolateForTest())
	reg.RegisterDirectFuncFor(func(v reg.DirectFuncVal) func(int) int { return directIntCallback{v}.call })
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("direct_pointer.go", `package main
type Number int
func Make(p *int) func(int) int {
	q := Number(3)
	return func(x int) int { return x + *p + int(q) }
}
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := stack.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	makeCallback := func(p *int) func(int) int {
		v, err := i.RunFunc("Make", p)
		if err != nil {
			t.Fatal(err)
		}
		return v.(func(int) int)
	}
	p := 7
	f := makeCallback(&p)
	if got := f(32); got != 42 {
		t.Fatalf("callback = %d; want 42", got)
	}
	p = 9
	if got := f(32); got != 44 {
		t.Fatalf("callback after pointer update = %d; want 44", got)
	}
	defer func() {
		if err, ok := recover().(error); !ok || err.Error() != "runtime error: invalid memory address or nil pointer dereference" {
			t.Fatalf("unexpected nil pointer panic: %v", err)
		}
	}()
	makeCallback(nil)(32)
}

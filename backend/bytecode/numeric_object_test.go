package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
)

func compileNumericObjectTest(t *testing.T, src string) *interp.Interp {
	t.Helper()
	ctx := ixgo.NewContext(ixgo.DisableMemo | ixgo.SupportMultipleInterp)
	ctx.Backend = "bytecode"
	ctx.SetLeastCallForEnablePool(0)
	pkg, err := ctx.LoadFile("object.go", src)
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

func TestNumericObjectPhiSwap(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Swap(n int, a, b string) string {
	for i := 0; i < n; i++ { a, b = b, a }
	return a
}`)
	sym, _ := i.GetSymbol("Swap")
	fn, _, _ := i.LookupFunctionValue(sym)
	if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
		t.Fatalf("Swap dispatch = %T, want NumericCode", fn.Dispatch)
	}
	swap := sym.(func(int, string, string) string)
	for n := 0; n < 4; n++ {
		want := "a"
		if n%2 == 1 {
			want = "b"
		}
		if got := swap(n, "a", "b"); got != want {
			t.Fatalf("Swap(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestNumericObjectMethod(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
type Pair struct{ A, B int }
func (p Pair) Sum() int { return p.A + p.B }
func Total(n int) int {
	p := Pair{A: 3, B: 4}
	s := 0
	for i := 0; i < n; i++ { s += p.Sum() }
	return s
}`)
	sym, _ := i.GetSymbol("Total")
	fn, _, _ := i.LookupFunctionValue(sym)
	if _, ok := fn.Dispatch.(*bytecodeexec.NumericCode); !ok {
		t.Fatalf("Total dispatch = %T, want NumericCode", fn.Dispatch)
	}
	total := sym.(func(int) int)
	for n := 0; n < 4; n++ {
		if got, want := total(n), 7*n; got != want {
			t.Fatalf("Total(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestNumericFallbackDispatch(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Send(c chan int, x int) int { c <- x; return x+1 }
func CallSend(c chan int, x int) int { return Send(c, x)+1 }
func Index(s []int, x int) int { return s[x]+1 }
`)
	lookup := func(name string) *interp.Function {
		t.Helper()
		sym, ok := i.GetSymbol(name)
		if !ok {
			t.Fatalf("missing symbol %s", name)
		}
		fn, _, ok := i.LookupFunctionValue(sym)
		if !ok {
			t.Fatalf("missing function %s", name)
		}
		return fn
	}
	for _, name := range []string{"Send", "CallSend"} {
		dispatch := lookup(name).Dispatch
		if _, ok := dispatch.(bytecodeexec.Code); !ok {
			t.Fatalf("%s dispatch = %T, want Code", name, dispatch)
		}
	}
	dispatch := lookup("Index").Dispatch
	if _, ok := dispatch.(*bytecodeexec.NumericCode); !ok {
		t.Fatalf("Index dispatch = %T, want NumericCode", dispatch)
	}
	if got, err := i.RunFunc("Index", []int{3, 7}, 1); err != nil || got != 8 {
		t.Fatalf("Index = %v, %v, want 8", got, err)
	}
	c := make(chan int, 1)
	if got, err := i.RunFunc("CallSend", c, 7); err != nil || got != 9 {
		t.Fatalf("CallSend = %v, %v, want 9", got, err)
	}
	select {
	case got := <-c:
		if got != 7 {
			t.Fatalf("sent %d, want 7", got)
		}
	default:
		t.Fatal("no value sent")
	}
}

func TestNumericLoadFusion(t *testing.T) {
	i := compileNumericObjectTest(t, `package main
func Index(s []int, x int) int { return s[x]+1 }
func Field(p *struct{ X int }) int { return p.X+1 }
`)
	for _, tc := range []struct {
		name string
		op   bytecodeexec.NumberOp
		args []any
	}{
		{"Index", bytecodeexec.NumberSliceLoad, []any{[]int{3, 7}, 1}},
		{"Field", bytecodeexec.NumberFieldLoadScalar, []any{&struct{ X int }{X: 7}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sym, ok := i.GetSymbol(tc.name)
			if !ok {
				t.Fatalf("missing symbol %s", tc.name)
			}
			fn, _, ok := i.LookupFunctionValue(sym)
			if !ok {
				t.Fatalf("missing function %s", tc.name)
			}
			plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode)
			if !ok {
				t.Fatalf("dispatch = %T, want NumericCode", fn.Dispatch)
			}
			fused := false
			for _, d := range plan.Code {
				fused = fused || d.Op == tc.op
			}
			if !fused {
				t.Errorf("numeric plan is missing fused opcode %v", tc.op)
			}
			if got, err := i.RunFunc(tc.name, tc.args...); err != nil || got != 8 {
				t.Fatalf("%s = %v, %v; want 8", tc.name, got, err)
			}
		})
	}
}

package bytecode_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	_ "github.com/goplus/ixgo/memo"
)

const scalarMemoSource = `package main
func Pair(n int) (int, int) {
	if n < 3 { return 0, n }
	a, b := Pair(n-2)
	c, d := Pair(n-1)
	return a+d, b+c
}
func Sum(n int) int { a, b := Pair(n); return a+b }

type Unused func(int, Unused) (int, int)
func Forward(n int, u Unused) (int, int) {
	if n < 3 { return 0, n }
	a, b := Forward(n-2, u)
	c, d := Forward(n-1, u)
	return a+d, b+c
}
func RunForward(n int) (int, int) { return Forward(n, Forward) }
`

func TestCompileScalarMemo(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode ixgo.Mode
		pair reflect.Type
	}{
		{"numeric", 0, reflect.TypeFor[*bytecodeexec.NumericCode]()},
		{"gc", ixgo.ExperimentalSupportGC, reflect.TypeFor[*bytecodeexec.MemoCode]()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := ixgo.NewContext(tc.mode)
			pkg, err := ctx.LoadFile("main.go", scalarMemoSource)
			if err != nil {
				t.Fatal(err)
			}
			c := bytecode.NewCompiler(ctx)
			c.Config.CallForPool = 0
			i, err := c.Compile(pkg)
			if err != nil {
				t.Fatal(err)
			}
			checkDispatch(t, i, "Pair", tc.pair)
			forward := reflect.TypeFor[*bytecodeexec.NumericCode]()
			if tc.mode != 0 {
				forward = reflect.TypeFor[*bytecodeexec.MemoCode]()
			}
			checkDispatch(t, i, "Forward", forward)
			if tc.mode == 0 {
				checkDispatch(t, i, "Sum", tc.pair)
			}
			for _, n := range []int{40, 3, 40} {
				want := interp.Tuple{39088169, 126491972}
				if n == 3 {
					want = interp.Tuple{2, 1}
				}
				for _, name := range []string{"Pair", "RunForward"} {
					if got, err := i.RunFunc(name, n); err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("%s(%d) = %v, %v; want %v", name, n, got, err, want)
					}
				}
				if got, err := i.RunFunc("Sum", n); err != nil || got != want[0].(int)+want[1].(int) {
					t.Fatalf("Sum(%d) = %v, %v", n, got, err)
				}
			}
		})
	}
}

func TestBytecodeMemoSourceOnly(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	pkg, err := ctx.LoadFile("main.go", scalarMemoSource)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	i, err := c.Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	checkDispatch(t, i, "Forward", reflect.TypeFor[*bytecodeexec.NumericCode]())

	ctx.Mode &^= ixgo.DisableMemo
	p, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := bytecode.WriteBytecode(&b, p); err != nil {
		t.Fatal(err)
	}
	i, err = c.Load(&b, true)
	if err != nil {
		t.Fatal(err)
	}
	checkDispatch(t, i, "Forward", reflect.TypeFor[*bytecodeexec.NumericCode]())
	checkDispatch(t, i, "Pair", reflect.TypeFor[*bytecodeexec.NumericCode]())
}

const accumulatorMemoSource = `package main
func Add(n int, input, out *int) {
	if n == 0 { *out += *input; return }
	Step(n-1, out, input)
	Step(n-1, out, input)
}
func Step(n int, out, input *int) { Add(n, input, out) }

func State(n int, out *float32) {
	if n == 0 { *out += 1; return }
	State(n-1, out)
	State(n-1, out)
}
`

func TestCompileAccumulatorAndStateMemo(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("main.go", accumulatorMemoSource)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	c.Config.CallForPool = 0
	i, err := c.Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Add", "Step", "State"} {
		checkDispatch(t, i, name, reflect.TypeFor[*bytecodeexec.MemoCode]())
	}
	in, out := 1, 5
	if _, err := i.RunFunc("Add", 25, &in, &out); err != nil || out != 5+1<<25 {
		t.Fatalf("Add wrote %d, error = %v", out, err)
	}
	out = 1
	if _, err := i.RunFunc("Add", 3, &out, &out); err != nil || out != 256 {
		t.Fatalf("aliased Add wrote %d, error = %v", out, err)
	}
	if _, err := i.RunFunc("Add", 0, (*int)(nil), &out); err == nil || !strings.Contains(err.Error(), "nil pointer dereference") {
		t.Fatalf("nil input error = %v", err)
	}
	// Each individual addition rounds away; replay must not regroup them.
	state := float32(1 << 24)
	if _, err := i.RunFunc("State", 25, &state); err != nil || state != 1<<24 {
		t.Fatalf("State wrote %g, error = %v", state, err)
	}
	state = 0
	if _, err := i.RunFunc("State", 2, &state); err != nil || state != 4 {
		t.Fatalf("State wrote %g, error = %v", state, err)
	}
}

func TestBytecodeMemoRespectsHostReplacement(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", accumulatorMemoSource)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	ctx.RegisterExternal("main.Step", func(n int, out, input *int) { calls++; *out += calls })
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	checkDispatch(t, i, "Add", reflect.TypeFor[bytecodeexec.Code]())
	in, out := 1, 0
	if _, err := i.RunFunc("Add", 1, &in, &out); err != nil || calls != 2 || out != 3 {
		t.Fatalf("host override: calls = %d, out = %d, error = %v", calls, out, err)
	}
}

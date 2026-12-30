package bytecode_test

import (
	"bytes"
	"go/constant"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	_ "github.com/goplus/ixgo/pkg/strconv"
	"golang.org/x/tools/go/ssa"
)

func TestCompileNilPackage(t *testing.T) {
	c := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo))
	if i, err := c.Compile(nil); i != nil || err == nil || !strings.Contains(err.Error(), "missing SSA package") {
		t.Fatalf("Compile(nil) = %v, %v; want missing SSA package error", i, err)
	}
}

func TestRecompileModifiedSSA(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	pkg, err := ctx.LoadFile("edit.go", `package main; func Value() int { return 1 }`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	compile := func() *interp.Interp {
		t.Helper()
		i, err := c.Compile(pkg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(i.UnsafeRelease)
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		return i
	}
	check := func(i *interp.Interp, want int) {
		t.Helper()
		if got, err := i.RunFunc("Value"); err != nil || got != want {
			t.Fatalf("Value() = %v, %v; want %d", got, err, want)
		}
	}
	first := compile()
	blocks := pkg.Func("Value").Blocks
	if len(blocks) != 1 || len(blocks[0].Instrs) == 0 {
		t.Fatal("expected a single nonempty block for Value")
	}
	instrs := blocks[0].Instrs
	last := instrs[len(instrs)-1]
	ret, ok := last.(*ssa.Return)
	if !ok || len(ret.Results) != 1 {
		t.Fatalf("expected a single-result return, got %T: %v", last, last)
	}
	ret.Results[0] = ssa.NewConst(constant.MakeInt64(2), ret.Results[0].Type())
	check(compile(), 2)
	check(first, 1)
}

func TestLoad(t *testing.T) {
	p := bc.Program{Version: bc.Version, Main: "main", GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler,
		Packages: []bc.Package{{Path: "main", Name: "main"}},
	}
	for _, name := range []string{"init", "main"} {
		p.Functions = append(p.Functions, bc.Function{Name: "main." + name, Package: "main", Member: name, ChildFrame: -1, Blocks: []int{0},
			Code: []bc.Instruction{{Op: obj.OpReturn, Result: -1, RuntimeResult: -1, RuntimeBound: true, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxReturn})}},
		})
	}
	c := bytecode.NewCompiler(ixgo.NewContext(0))
	data, err := bc.Marshal(&p)
	if err != nil {
		t.Fatal(err)
	}
	i, err := c.Load(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := i.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = %d, %v", code, err)
	}
	data[len(data)-1] ^= 1
	if i, err := c.Load(bytes.NewReader(data), true); i != nil || err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Load(corrupt) = %v, %v", i, err)
	}

	// A valid checksum does not replace validation of the type graph.
	p.Types.Types = []bc.TypeNode{{Kind: bc.TypePointer, Elem: 2}}
	data, err = bc.Marshal(&p)
	if err != nil {
		t.Fatal(err)
	}
	if i, err := c.Load(bytes.NewReader(data), true); i != nil || err == nil || !strings.Contains(err.Error(), "invalid node") {
		t.Fatalf("Load(invalid type graph) = %v, %v", i, err)
	}
}

func TestBytecodePublicIO(t *testing.T) {
	p := &bytecode.Program{Version: 1, Main: "main"}
	data, err := bytecode.MarshalBytecode(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := bytecode.ReadBytecode(bytes.NewReader(data), true)
	if err != nil || got.Main != "main" {
		t.Fatalf("ReadBytecode = %v, %v", got, err)
	}
	var out bytes.Buffer
	if err := bytecode.WriteBytecode(&out, p); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, out.Bytes()) {
		t.Fatal("WriteBytecode differs from MarshalBytecode")
	}
}

func TestCompile(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strconv"
var result = 40
func main() { n, _ := strconv.Atoi("2"); result += n }
func Result() int { return result }
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := i.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = %d, %v", code, err)
	}
	if got, err := i.RunFunc("Result"); got != 42 || err != nil {
		t.Fatalf("Result = %v, %v", got, err)
	}
}

func TestGenericLayoutImage(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	pkg, err := ctx.LoadFile("layout.go", `package main
import "unsafe"
type Inner[T any] struct { A byte; B T }
type Outer[T any] struct { C byte; Inner[T] }
func layout[T any](p *Outer[T]) [3]uintptr {
	return [3]uintptr{unsafe.Offsetof(p.B), unsafe.Sizeof(*p), unsafe.Alignof(*p)}
}
func Check() bool {
	var a Outer[byte]
	var b Outer[int64]
	return layout[byte](nil) == [3]uintptr{unsafe.Offsetof(a.B), unsafe.Sizeof(a), unsafe.Alignof(a)} &&
		layout[int64](nil) == [3]uintptr{unsafe.Offsetof(b.B), unsafe.Sizeof(b), unsafe.Alignof(b)}
}`)
	if err != nil {
		t.Fatal(err)
	}
	linked, err := bytecode.NewCompiler(ctx).CompileLinked(pkg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer linked.Interp.UnsafeRelease()
	data, err := bytecode.MarshalBytecode(linked.Artifact)
	if err != nil {
		t.Fatal(err)
	}
	image, err := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo)).Load(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	defer image.UnsafeRelease()
	for name, i := range map[string]*interp.Interp{"source": linked.Interp, "image": image} {
		t.Run(name, func(t *testing.T) {
			if err := i.RunInit(); err != nil {
				t.Fatal(err)
			}
			if got, err := i.RunFunc("Check"); got != true || err != nil {
				t.Fatalf("Check = %v, %v", got, err)
			}
		})
	}
}

func TestExternalFunctionValueInGenericField(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strconv"
type formatter[T any] struct { format func(T) string }
func newFormatter[T any](f func(T) string) *formatter[T] { return &formatter[T]{f} }
func Result() string { return newFormatter[int](strconv.Itoa).format(42) }
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("Result"); err != nil || got != "42" {
		t.Fatalf("Result = %v, %v; want 42", got, err)
	}
}

func TestCompileSSA(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
type counter struct { n int }
func (c counter) Get(x int) int { return c.n+x }
type getter interface { Get(int) int }
func invoke(g getter, n int) int { return g.Get(n) }
func generic[T any](x T) T { return x }
func fact(n int) int { if n == 0 { return 1 }; return n*fact(n-1) }
func recoverValue() (n int) { defer func(){ n = recover().(int) }(); panic(7) }
func Run() int {
	vals := map[string]int{"a": 1, "b": 2}
	sum := 0
	for _, n := range vals { sum += n }
	c := make(chan int, 1)
	go func() { c <- fact(4) }()
	select { case n := <-c: sum += n }
	f := func(x int) int { return invoke(counter{sum},x) }
	return generic(f(recoverValue()))
}
 `)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if v, err := i.RunFunc("Run"); err != nil || v != 34 {
		t.Fatalf("Run = %v, %v; want 34", v, err)
	}
}

func TestCompileNumericResults(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
func Arithmetic(n int) int {
	s := 0
	for i := 0; i < n; i++ { s += i }
	return s
}
func Pair(n int) (int, bool) { return n + 1, n < 0 }
func PairLoop(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		v, negative := Pair(i)
		if !negative { s += v }
	}
	return s
}
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		arg  int
		want any
	}{
		{"Arithmetic", 1000, 499500},
		{"Pair", -2, interp.Tuple{-1, true}},
		{"PairLoop", 1000, 500500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkDispatch(t, i, tc.name, reflect.TypeFor[*bytecodeexec.NumericCode]())
			if got, err := i.RunFunc(tc.name, tc.arg); err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s(%d) = %v, %v; want %v", tc.name, tc.arg, got, err, tc.want)
			}
		})
	}
}

// Inspect the bound entry so a successful boxed fallback cannot hide a regression.
func checkDispatch(t *testing.T, i *interp.Interp, name string, want reflect.Type) {
	t.Helper()
	entries := reflect.ValueOf(i).Elem().FieldByName("entries")
	entry := entries.MapIndex(reflect.ValueOf(name))
	if !entry.IsValid() {
		t.Fatalf("missing entry %s", name)
	}
	dispatch := entry.Elem().FieldByName("Dispatch").Elem()
	if !dispatch.IsValid() {
		t.Fatalf("missing dispatcher for %s", name)
	}
	if got := dispatch.Type(); got != want {
		t.Fatalf("%s dispatcher = %v; want %v", name, got, want)
	}
}

func TestCompileNumericRecursion(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
func Pair(n int) (int, int) {
	if n < 3 { return 0, n }
	a, b := Pair(n-2)
	c, d := Pair(n-1)
	return a+d, b+c
}
func Fib(n int) int { a, b := Pair(n); return a+b }
func First(n int) int { a, _ := Pair(n); return a }
func Even(n int) bool { if n == 0 { return true }; return Odd(n-1) }
func Odd(n int) bool { if n == 0 { return false }; return Even(n-1) }
func Wide(n int, c complex128) (complex128, int) {
	if n == 0 { return c, 1 }
	z, count := Wide(n-1, c+1i)
	return z+2, count+1
}
var items = map[int]int{0: 7}
func FallbackA(n int) int { if n == 0 { return 1 }; return FallbackB(n-1) }
func FallbackB(n int) int { if n == 0 { return items[0] }; return FallbackA(n-1) }
func Divide(n int) int { return 1/n }
func CallDivide(n int) int { return Divide(n) }
`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	c.Config.CallForPool = 0
	i, err := c.Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		args  []any
		want  any
		boxed bool
	}{
		{"Pair", []any{2}, interp.Tuple{0, 2}, false},
		{"Pair", []any{20}, interp.Tuple{2584, 8362}, false},
		{"Fib", []any{20}, 10946, false},
		{"First", []any{20}, 2584, false},
		{"Even", []any{512}, true, false},
		{"Odd", []any{512}, false, false},
		{"Wide", []any{4, complex128(3 + 2i)}, interp.Tuple{complex128(11 + 6i), 5}, false},
		{"FallbackA", []any{3}, 7, true},
		{"FallbackB", []any{2}, 7, true},
		{"CallDivide", []any{1}, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatch := reflect.TypeFor[*bytecodeexec.NumericCode]()
			if tc.boxed {
				dispatch = reflect.TypeFor[bytecodeexec.Code]()
			}
			checkDispatch(t, i, tc.name, dispatch)
			if got, err := i.RunFunc(tc.name, tc.args...); err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s%v = %v, %v; want %v", tc.name, tc.args, got, err, tc.want)
			}
		})
	}
	if _, err := i.RunFunc("CallDivide", 0); err == nil || !strings.Contains(err.Error(), "integer divide by zero") {
		t.Fatalf("CallDivide(0) error = %v; want integer divide by zero", err)
	}
}

func TestLinkedSourcePositions(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("input.go", `package main
//line mapped.go:70
func Run(x int) int {
	return x+1
}`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	check := func(i *interp.Interp) {
		t.Helper()
		defer i.UnsafeRelease()
		sym, ok := i.GetSymbol("Run")
		if !ok {
			t.Fatal("missing Run")
		}
		fn, _, ok := i.LookupFunctionValue(sym)
		if !ok {
			t.Fatal("missing function metadata")
		}
		p := fn.EntryPosition()
		if !strings.HasSuffix(p.Filename, "mapped.go") || p.Line != 70 {
			t.Fatalf("entry = %v", p)
		}
		for pc := range fn.Metadata.SourcePositions {
			p := fn.PositionForPC(interp.PC(pc))
			if p.Filename == fn.EntryPosition().Filename && p.Line == 71 {
				return
			}
		}
		t.Fatal("missing mapped body position")
	}
	i, err := c.Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	check(i)
	linked, err := c.CompileLinked(pkg, nil)
	if err != nil {
		t.Fatal(err)
	}
	check(linked.Interp)
	data, err := bytecode.MarshalBytecode(linked.Artifact)
	if err != nil {
		t.Fatal(err)
	}
	i, err = bytecode.NewCompiler(ixgo.NewContext(0)).Load(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	check(i)
}

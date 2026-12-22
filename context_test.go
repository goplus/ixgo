package ixgo

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo/internal/unsaferewrite"
	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

type invokingTestProcessor struct{}

func (invokingTestProcessor) LoadMain(_ *build.Context, pkg *build.Package) ([]byte, error) {
	return []byte(fmt.Sprintf(`package main
import tested %q
func main() {
	tested.TestSample()
	if !tested.TestSampleRan() { panic("TestSample was not executed") }
}
`, pkg.ImportPath)), nil
}

func TestRunTestPreservesTestingFlags(t *testing.T) {
	oldWorkingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(".", "runtest-flag-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	dir, err = filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	source := []byte(`package sample

var testSampleRan bool

func TestSample() {
	testSampleRan = true
}

func TestSampleRan() bool {
	return testSampleRan
}
`)
	if err := os.WriteFile(filepath.Join(dir, "sample_test.go"), source, 0o644); err != nil {
		t.Fatal(err)
	}

	oldTestProcessor := reg.LookupTestProcessor()
	RegisterTestProcessor(invokingTestProcessor{})
	t.Cleanup(func() { RegisterTestProcessor(oldTestProcessor) })

	if err := NewContext(0).RunTest(dir, nil); err != nil {
		t.Fatal(err)
	}
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if workingDir != oldWorkingDir {
		t.Fatalf("working directory changed from %q to %q", oldWorkingDir, workingDir)
	}
	_ = testing.Verbose()
}

func loadTestSource(ctx *Context, filename string, src interface{}) (*ssa.Package, *Interp, error) {
	pkg, err := ctx.LoadFile(filename, src)
	if err != nil {
		return nil, nil, err
	}
	i, err := ctx.NewInterp(pkg)
	return pkg, i, err
}

func loadMain(t *testing.T, src string) (*Context, *ssa.Package, *Interp) {
	t.Helper()
	ctx := NewContext(0)
	pkg, interp, err := loadTestSource(ctx, "main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, pkg, interp
}

func TestInterpPublicAPI(t *testing.T) {
	src := `package main
const C = 1
var V = 2
type T int
type Box[T any] struct{ Value T }
func Generic[T any](v T) T { return v }
func Add(a, b int) int { return a + b }
func main() {}
`
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	compiler := NewCompiler(ctx, pkg)
	for _, key := range []string{"Add", "V", "C", "T", "main.Add"} {
		m, ok := compiler.GetSymbol(key)
		if !ok || m != pkg.Members[strings.TrimPrefix(key, "main.")] {
			t.Fatalf("GetSymbol(%q) before compilation = %v, %v", key, m, ok)
		}
	}
	for _, key := range []string{"missing.Add", "a.b.c", "missing"} {
		if _, ok := compiler.GetSymbol(key); ok {
			t.Fatalf("unexpected symbol %q", key)
		}
	}
	interp, err := compiler.NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	if compiler.MainPkg() != pkg {
		t.Fatal("MainPkg")
	}
	if f, ok := interp.GetSymbol("Add"); !ok || f.(func(int, int) int)(2, 3) != 5 {
		t.Fatalf("GetSymbol(Add) = %v, %t", f, ok)
	}
	if p, ok := interp.GetSymbol("V"); !ok || p.(*int) == nil {
		t.Fatalf("GetSymbol(V) = %v, %t", p, ok)
	}
	if c, ok := interp.GetSymbol("C"); !ok || constant.Val(c.(constant.Value)) != int64(1) {
		t.Fatalf("GetSymbol(C) = %v, %t", c, ok)
	}
	if typ, ok := interp.GetSymbol("T"); !ok || typ.(reflect.Type).Kind() != reflect.Int {
		t.Fatalf("GetSymbol(T) = %v, %t", typ, ok)
	}
	for _, key := range []string{"missing", "main.Add", "Generic", "Box"} {
		if v, ok := interp.GetSymbol(key); v != nil || ok {
			t.Fatalf("GetSymbol(%q) = %v, %t; want missing", key, v, ok)
		}
	}

	ret, err := ctx.RunFunc(pkg, "Add", 2, 3)
	if err != nil || ret.(int) != 5 {
		t.Fatalf("RunFunc %v %v", ret, err)
	}
	if _, err := ctx.RunFunc(pkg, "missing"); err == nil {
		t.Fatal("RunFunc missing")
	}
	if interp.ExitCode() != 0 {
		t.Fatal("ExitCode")
	}
	interp.Abort()
	code, err := interp.RunMain()
	if err != nil {
		t.Fatal(err)
	}
	if code != interp.ExitCode() {
		t.Fatalf("abort RunMain code %v", code)
	}

	fn := pkg.Func("Add")
	if fn != nil && len(fn.Blocks) > 0 {
		dumpBlock(fn.Blocks[0], 0, fn.Blocks[0].Instrs[0])
	}
}

func TestContextModesAndLoad(t *testing.T) {
	ctx := NewContext(0)
	if ctx.IsEvalMode() {
		t.Fatal("eval default")
	}
	ctx.SetEvalMode(true)
	if !ctx.IsEvalMode() {
		t.Fatal("SetEvalMode")
	}
	ctx.SetEvalMode(false)
	ctx.SetUnsafeSizes(types.SizesFor("gc", "amd64"))
	ctx.SetLeastCallForEnablePool(8)
	var buf bytes.Buffer
	ctx.SetPrintOutput(&buf)
	ctx.SetDebug(func(info *DebugInfo) {
		_ = info.Position()
		info.AsVar()
		info.AsFunc()
	})
	ctx.SetPanic(func(info *PanicInfo) {
		_ = info.Position()
	})

	src := `package main
func main() {
	x := 1
	_ = x
}
`
	pkg, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.NewInterp(pkg); err != nil {
		t.Fatal(err)
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", `package main; func F() int { return 1 }`, 0)
	if err != nil {
		t.Fatal(err)
	}
	apkg := &ast.Package{Name: "main", Files: map[string]*ast.File{"p.go": f}}
	if _, err := ctx.LoadAstPackage("main", apkg); err != nil {
		t.Fatal(err)
	}

	RegisterFileProcess(".covertest", func(ctx *Context, filename string, src interface{}) ([]byte, error) {
		return []byte(`package main; func main() {}`), nil
	})
	if _, err := ctx.ParseFile("x.covertest", "ignored"); err != nil {
		t.Fatal(err)
	}

	list := PackageList()
	if len(list) == 0 {
		t.Fatal("PackageList")
	}
	RegisterPackageLazy("cover95/lazy", func() *Package {
		return &Package{
			Name: "lazy", Path: "cover95/lazy",
			Interfaces:    map[string]reflect.Type{},
			NamedTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			UntypedConsts: map[string]UntypedConst{},
		}
	})
	if _, ok := LookupPackage("cover95/lazy"); !ok {
		t.Fatal("LookupPackage lazy")
	}
	RegisterPackageLazy("cover95/lazy", func() *Package {
		return &Package{
			Name: "lazy", Path: "cover95/lazy",
			Interfaces:    map[string]reflect.Type{"I": reflect.TypeOf((*error)(nil)).Elem()},
			NamedTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			UntypedConsts: map[string]UntypedConst{},
		}
	})
}

func TestRunDirAndTestPkg(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.go")
	if err := os.WriteFile(main, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	ctx := NewContext(0)
	if code, err := ctx.Run(dir, nil); err != nil || code != 0 {
		t.Fatalf("Run dir %v %v", code, err)
	}
	if code, err := ctx.Run(main, nil); err != nil {
		t.Fatalf("Run file %v %v", code, err)
	}

	empty := t.TempDir()
	if err := os.WriteFile(filepath.Join(empty, "lib.go"), []byte("package lib\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ctx.RunTest(empty, nil); err != nil {
		t.Fatal(err)
	}

	src := `package main
func Add(a, b int) int { return a+b }
func main() {}
`
	pkg, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	interp, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := interp.RunFunc("Add", 1, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := interp.RunFunc("missing"); err == nil {
		t.Fatal("missing func")
	}
}

func TestReplAPI(t *testing.T) {
	r := NewRepl(NewContext(0))
	r.SetFileName("repl.go")
	if _, _, err := r.Eval("1+2"); err != nil {
		t.Fatal(err)
	}
	if r.Interp() == nil {
		t.Fatal("Interp")
	}
	if r.Source() == "" {
		t.Fatal("Source")
	}
	_ = (&Eval{constant.MakeFloat64(1.5), reflect.TypeOf(float64(0))}).String()
	_ = (&Eval{constant.MakeInt64(1), reflect.TypeOf(0)}).String()
}

func TestLoadTestPackageXTestAndMain(t *testing.T) {
	old := reg.LookupTestProcessor()
	RegisterTestProcessor(invokingTestProcessor{})
	t.Cleanup(func() { RegisterTestProcessor(old) })

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lib.go"), []byte("package lib\nfunc F() int { return 1 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib_test.go"), []byte(`package lib
func TestSample() {}
func TestSampleRan() bool { return true }
`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte(`package lib_test
func TestX() {}
`), 0644); err != nil {
		t.Fatal(err)
	}
	ctx := NewContext(0)
	if err := ctx.RunTest(dir, []string{"-test.v"}); err != nil {
		t.Fatal(err)
	}

	mainDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(mainDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainDir, "main_test.go"), []byte(`package main
func TestSample() {}
func TestSampleRan() bool { return true }
`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ctx.RunTest(mainDir, nil); err != nil {
		t.Fatal(err)
	}
}

func TestUnsafeAndBuiltinProgram(t *testing.T) {
	src := `package main
import "unsafe"
type T struct { A int; B int }
func main() {
	s := []int{1, 2}
	s = append(s, 3)
	s = append(s)
	copy(s, s)
	m := map[int]int{1: 2}
	delete(m, 1)
	ch := make(chan int, 1)
	close(ch)
	_ = len(s)
	_ = cap(s)
	_ = real(1 + 2i)
	_ = imag(1 + 2i)
	_ = complex(1.0, 2.0)
	var c64 complex64 = 1 + 2i
	_ = real(c64)
	_ = imag(c64)
	_ = complex(float32(1), float32(2))
	p := new(int)
	_ = unsafe.Add(unsafe.Pointer(p), 0)
	sl := unsafe.Slice(p, 1)
	_ = unsafe.SliceData(sl)
	var nilp *int
	_ = unsafe.Slice(nilp, 0)
	empty := []int{}
	_ = unsafe.SliceData(empty)
	var nsl []int
	_ = unsafe.SliceData(nsl)
	b := []byte("hi")
	str := unsafe.String(&b[0], 2)
	if unsafe.StringData(str) != &b[0] {
		panic("StringData")
	}
	_ = unsafe.String((*byte)(nil), 0)
	_ = unsafe.Sizeof(0)
	_ = unsafe.Alignof(0)
	_ = unsafe.Offsetof(T{}.B)
	print("x")
	println("y", 1)
	var i interface{} = 1
	println(i)
}
`
	ctx := NewContext(EnablePrintAny)
	if _, err := ctx.RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}

func TestGenericUnsafeOffsetof(t *testing.T) {
	src := `package main
import "unsafe"
type Inner[T any] struct { Pad byte; Value T; Tail byte }
type Middle[T any] struct { Pad byte; Inner[T] }
type Outer[T any] struct { Pad byte; Middle[T] }
type Pointer[T any] struct { Pad byte; *Inner[T] }
func makeOuter[T any]() Outer[T] { return Outer[T]{} }
func check[T any]() {
	var x Outer[T]
	inner := unsafe.Offsetof(x.Middle.Inner)
	value := unsafe.Offsetof(x.Middle.Inner.Value)
	want := unsafe.Offsetof(x.Middle) + inner + value
	if got := unsafe.Offsetof(x.Value); got != want { panic("promoted value") }
	if got := unsafe.Offsetof((x.Value)); got != want { panic("parenthesized value") }
	if got := unsafe.Offsetof(x.Middle.Value); got != inner + value { panic("explicit prefix") }
	if got := unsafe.Offsetof(makeOuter[T]().Value); got != want { panic("field value") }
	if got := unsafe.Offsetof(makeOuter[T]().Middle.Inner.Value); got != value { panic("nested field value") }
	if got := unsafe.Offsetof((&x).Value); got != want { panic("pointer receiver") }
	tail := unsafe.Offsetof(x.Middle.Inner.Tail)
	if got := unsafe.Offsetof(x.Tail); got != unsafe.Offsetof(x.Middle) + inner + tail { panic("tail") }
	p := Pointer[T]{Inner: new(Inner[T])}
	if got := unsafe.Offsetof(p.Inner.Value); got != value { panic("explicit embedded pointer") }
	if got := unsafe.Offsetof(p.Inner); got != unsafe.Sizeof(uintptr(0)) { panic("embedded pointer field") }
	for i := 0; i < 3; i++ {
		if got := unsafe.Offsetof(x.Value); got != want { panic("repeated offset") }
	}
}
func offset[T any](x struct { Pad byte; Value T }) uintptr {
	return unsafe.Offsetof(x.Value)
}
func main() {
	check[byte]()
	check[int64]()
	check[string]()
	check[[3]uint16]()
	if offset(struct { Pad byte; Value byte }{}) != 1 { panic("byte offset") }
	if offset(struct { Pad byte; Value int64 }{}) != unsafe.Alignof(int64(0)) { panic("int64 offset") }
}
`
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	interp, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	// Offsetof execution must not consult source files after compilation.
	for _, sp := range ctx.pkgs {
		sp.Files = nil
	}
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	if _, err := interp.RunMain(); err != nil {
		t.Fatal(err)
	}
}

func TestGenericUnsafeOffsetofWithoutSource(t *testing.T) {
	const src = `package main
import "unsafe"
func offset[T any](x struct { Value T }) uintptr { return unsafe.Offsetof(x.Value) }
var got uintptr
func main() { got = offset(struct { Value int }{}) }
`
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, sp := range ctx.pkgs {
		sp.Files = nil
	}
	interp, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatalf("load after clearing source files: %v", err)
	}
	defer interp.UnsafeRelease()
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	if _, err = interp.RunFunc("main"); err != nil {
		t.Fatal(err)
	}
}

func TestGenericUnsafeOffsetofUnevaluated(t *testing.T) {
	const source = `package main

import "unsafe"

type Inner[T any] struct {
	Pad byte
	B   T
}
type Outer[T any] struct {
	Pad byte
	Inner[T]
}

type FunctionBox[T any] struct {
	Pad      byte
	Function T
	Tail     byte
}

func afterFunction[T any]() uintptr {
	var p *FunctionBox[T]
	return unsafe.Offsetof(p.Tail)
}

var calls int

func pointer[T any]() *Outer[T] { calls++; panic("evaluated operand") }
func check[T any]() {
	var p *Outer[T]
	want := unsafe.Offsetof(Outer[T]{}.Inner) + unsafe.Offsetof(Inner[T]{}.B)
	if unsafe.Offsetof(p.B) != want {
		panic("promoted offset")
	}
	if unsafe.Offsetof(p.Inner.B) != unsafe.Offsetof(Inner[T]{}.B) {
		panic("nested offset")
	}
	if unsafe.Offsetof(pointer[T]().B) != want {
		panic("call offset")
	}
	if calls != 0 {
		panic("operand called")
	}
}
func ordinary[T any](p *Outer[T]) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	_ = p.B
	return false
}
func makePointer[T any]() *Outer[T] { calls++; return nil }
func unevaluatedControl[T any]() uintptr {
	return unsafe.Offsetof(struct {
		Pad   byte
		Value T
		Flag  bool
	}{Flag: pointer[T]() == nil && pointer[T]() == nil}.Value)
}
func preceding[T any]() {
	x := makePointer[T]()
	_ = unsafe.Offsetof(x.B)
	ch := make(chan *Outer[T], 1)
	ch <- nil
	y := <-ch
	_ = unsafe.Offsetof(y.B)
	if len(ch) != 0 {
		panic("receive skipped")
	}
}
func pair[T any]() (*Outer[T], int) { calls++; return nil, 0 }
func precedingPair[T any]() {
	x, _ := pair[T]()
	_ = unsafe.Offsetof(x.B)
	var value any = 1
	y := value.(*Outer[T])
	_ = unsafe.Offsetof(y.B)
}
func assertionPanics[T any]() (panicked bool) {
	defer func() { panicked = recover() != nil }()
	precedingPair[T]()
	return
}
func precedingLoad[T any]() {
	var p *Outer[T]
	v := *p
	_ = unsafe.Offsetof(v.B)
}
func loadPanics[T any]() (panicked bool) {
	defer func() { panicked = recover() != nil }()
	precedingLoad[T]()
	return
}
func shared[T any](p *Outer[T]) T {
	_ = unsafe.Offsetof(p.B)
	return p.B
}
func main() {
	if got, want := afterFunction[func()](), unsafe.Offsetof(FunctionBox[func()]{}.Tail); got != want {
		panic("offset after function field")
	}
	check[byte]()
	check[int64]()
	check[string]()
	if unevaluatedControl[int64]() != unsafe.Offsetof(Inner[int64]{}.B) {
		panic("control flow operand")
	}
	preceding[int64]()
	if calls != 1 {
		panic("earlier call skipped")
	}
	if !assertionPanics[int64]() || calls != 2 {
		panic("earlier pair or assertion skipped")
	}
	if !loadPanics[int64]() {
		panic("earlier dereference skipped")
	}
	if !ordinary[int64](nil) {
		panic("ordinary field access did not panic")
	}
	p := &Outer[int64]{Inner: Inner[int64]{B: 42}}
	if shared(p) != 42 {
		panic("shared operand")
	}
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(mode)
			if _, err := ctx.RunFile("offsetof.go", source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGenericUnsafeLayoutUnevaluated(t *testing.T) {
	const source = `package main

import "unsafe"

func value[T any]() T    { panic("value evaluated") }
func slice[T any]() []T  { panic("slice evaluated") }
func index() int         { panic("index evaluated") }
func pointer[T any]() *T { panic("pointer evaluated") }
func condition() bool    { panic("condition evaluated") }

var calls int

func check[T any](wantSize, wantAlign uintptr) {
	var p *T
	sizes := []uintptr{
		unsafe.Sizeof(value[T]()),
		unsafe.Sizeof(slice[T]()[index()]),
		unsafe.Sizeof(*pointer[T]()),
		unsafe.Sizeof(*p),
		unsafe.Sizeof(struct{ Value T }{value[T]()}),
	}
	aligns := []uintptr{
		unsafe.Alignof(value[T]()),
		unsafe.Alignof(slice[T]()[index()]),
		unsafe.Alignof(*pointer[T]()),
		unsafe.Alignof(*p),
		unsafe.Alignof(struct{ Value T }{value[T]()}),
	}
	for _, got := range sizes {
		if got != wantSize {
			panic("size")
		}
	}
	for _, got := range aligns {
		if got != wantAlign {
			panic("align")
		}
	}
	x := func() T { calls++; var zero T; return zero }()
	if unsafe.Sizeof(x) != wantSize || unsafe.Alignof(x) != wantAlign {
		panic("local layout")
	}
}
func control[T any]() {
	type S struct {
		Value T
		Flag  bool
	}
	if unsafe.Sizeof(S{Flag: condition() && condition()}) != unsafe.Sizeof(S{}) {
		panic("short circuit size")
	}
	if unsafe.Alignof(S{Flag: condition() || condition()}) != unsafe.Alignof(S{}) {
		panic("short circuit align")
	}
}
func main() {
	check[byte](unsafe.Sizeof(byte(0)), unsafe.Alignof(byte(0)))
	check[int64](unsafe.Sizeof(int64(0)), unsafe.Alignof(int64(0)))
	check[[3]int64](unsafe.Sizeof([3]int64{}), unsafe.Alignof([3]int64{}))
	check[[]int64](unsafe.Sizeof([]int64(nil)), unsafe.Alignof([]int64(nil)))
	check[*int64](unsafe.Sizeof((*int64)(nil)), unsafe.Alignof((*int64)(nil)))
	check[any](unsafe.Sizeof(*new(any)), unsafe.Alignof(*new(any)))
	check[func()](unsafe.Sizeof((func())(nil)), unsafe.Alignof((func())(nil)))
	check[string](unsafe.Sizeof(""), unsafe.Alignof(""))
	check[map[string]int](unsafe.Sizeof(map[string]int(nil)), unsafe.Alignof(map[string]int(nil)))
	check[chan int](unsafe.Sizeof((chan int)(nil)), unsafe.Alignof((chan int)(nil)))
	if calls != 10 {
		panic("earlier call skipped")
	}
	control[int64]()
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(mode)
			interp, err := ctx.LoadInterp("layout.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer interp.UnsafeRelease()
			for _, sp := range ctx.pkgs {
				sp.Files = nil
				sp.Info = nil
			}
			if _, err := interp.RunFunc("main"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func BenchmarkGenericUnsafeLayoutLoad(b *testing.B) {
	for _, count := range []int{1, 100} {
		source := "package main\nimport \"unsafe\"\ntype S[T any] struct { A byte; B T }\n"
		for i := 0; i < count; i++ {
			source += fmt.Sprintf("func f%d[T any](p *S[T]) uintptr { return unsafe.Offsetof(p.B) + unsafe.Sizeof(*p) + unsafe.Alignof(*p) }\n", i)
		}
		source += "func main() {"
		for i := 0; i < count; i++ {
			source += fmt.Sprintf("_ = f%d[int64](nil);", i)
		}
		source += "}"
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				interp, err := NewContext(DisableMemo).LoadInterp("layout_bench.go", source)
				if err != nil {
					b.Fatal(err)
				}
				interp.UnsafeRelease()
			}
		})
	}
}

func TestExternalLayoutAST(t *testing.T) {
	const source = `package main

import u "unsafe"

type Box[T any] struct {
	A byte
	B T
}

func bad[T any]() T { panic("evaluated") }
func (Box[T]) Layout() uintptr {
	return u.Sizeof(bad[T]()) + u.Alignof(bad[T]()) + u.Offsetof((*Box[T])(nil).B)
}
func Answer() bool { return Box[int64]{}.Layout() == u.Sizeof(int64(0))+2*u.Alignof(int64(0)) }
`
	for _, pkgMode := range []bool{false, true} {
		t.Run(fmt.Sprintf("package=%t", pkgMode), func(t *testing.T) {
			fs := token.NewFileSet()
			src := source
			if pkgMode {
				src = strings.ReplaceAll(strings.Replace(source, "import u ", "import . ", 1), "u.", "")
			}
			file, err := parser.ParseFile(fs, "layout.go", src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			other, err := parser.ParseFile(fs, "other.go", "package main", 0)
			if err != nil {
				t.Fatal(err)
			}
			if unsaferewrite.Isolate(other) != other {
				t.Fatal("ordinary file was copied")
			}
			printFile := func() string {
				var buf bytes.Buffer
				if err := printer.Fprint(&buf, fs, file); err != nil {
					t.Fatal(err)
				}
				return buf.String()
			}
			before := printFile()
			// Two independent contexts load the same parser AST concurrently.
			load := func() (*ssa.Package, *Context, error) {
				ctx := NewContext(DisableCustomBuiltin)
				ctx.FileSet = fs
				var pkg *ssa.Package
				var err error
				if pkgMode {
					pkg, err = ctx.LoadAstPackage("main", &ast.Package{Name: "main", Files: map[string]*ast.File{"layout.go": file, "other.go": other}})
				} else {
					pkg, err = ctx.LoadAstFile("main", file)
				}
				return pkg, ctx, err
			}
			done := make(chan error, 1)
			go func() { _, _, err := load(); done <- err }()
			pkg, ctx, err := load()
			otherErr := <-done
			if err != nil || otherErr != nil {
				t.Fatalf("loads: %v, %v", err, otherErr)
			}
			typ, err := types.Instantiate(nil, pkg.Pkg.Scope().Lookup("Box").Type(), []types.Type{types.Typ[types.Uint16]}, true)
			if err != nil {
				t.Fatal(err)
			}
			fn := pkg.Prog.LookupMethod(typ, pkg.Pkg, "Layout")
			if fn == nil || len(fn.Blocks) == 0 {
				t.Fatal("missing late method instance")
			}
			for _, block := range fn.Blocks {
				for _, ins := range block.Instrs {
					if c, ok := ins.(*ssa.Call); ok {
						if _, ok := c.Call.Value.(*ssa.Builtin); !ok {
							t.Fatalf("late instance evaluates operand: %v", c)
						}
					}
				}
			}
			interp, err := NewInterp(ctx, pkg)
			if err != nil {
				t.Fatal(err)
			}
			defer interp.UnsafeRelease()
			got, err := interp.RunFunc("Answer")
			if err != nil || got != true {
				t.Fatalf("Answer: %v, %v", got, err)
			}
			if printFile() != before {
				t.Fatal("external AST changed")
			}
		})
	}
}

func TestExternalLayoutASTDiagnostic(t *testing.T) {
	const source = `package main

import "unsafe"

func size[T any]() uintptr { return unsafe.Sizeof(missing) }
`
	ctx := NewContext(0)
	file, err := ctx.ParseFile("invalid.go", source)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.LoadAstFile("main", file)
	if err == nil || !strings.Contains(err.Error(), "invalid.go:5:51: undefined: missing") {
		t.Fatalf("unexpected diagnostic: %v", err)
	}
}

func BenchmarkExternalLayoutPaths(b *testing.B) {
	for _, count := range []int{0, 1, 100} {
		var src strings.Builder
		src.WriteString("package main\nimport \"unsafe\"\nvar _ unsafe.Pointer\n")
		for i := 0; i < 100; i++ {
			if i < count {
				fmt.Fprintf(&src, "func f%d[T any](x T) uintptr {return unsafe.Sizeof(x)}\n", i)
			} else {
				fmt.Fprintf(&src, "func f%d[T any](x T) uintptr {return 0}\n", i)
			}
		}
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "paths.go", src.String(), 0)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("calls=%d/load", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ctx := NewContext(DisableCustomBuiltin)
				ctx.FileSet = fs
				if _, err := ctx.LoadAstFile("main", file); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestGenericUnsafeImportedSource(t *testing.T) {
	const library = `package layout

import "unsafe"

type Inner[T any] struct{ Value T }
type Box[T any] struct {
	Pad byte
	*Inner[T]
	Tail T
}

func operand[T any]() *Box[T] { panic("imported operand evaluated") }
func Offset[T any]() uintptr  { return unsafe.Offsetof(operand[T]().Tail) }
func (Box[T]) Layout() (uintptr, uintptr, uintptr) {
	return unsafe.Sizeof(*operand[T]()), unsafe.Alignof(*operand[T]()), unsafe.Offsetof(operand[T]().Inner)
}
`
	const source = `package main

import (
	"layout"
	"unsafe"
)

func check[T any]() {
	var p *layout.Box[T]
	if layout.Offset[T]() != unsafe.Offsetof(p.Tail) {
		panic("imported offset")
	}
	size, align, offset := (layout.Box[T]{}).Layout()
	if size != unsafe.Sizeof(*p) {
		panic("imported size")
	}
	if align != unsafe.Alignof(*p) {
		panic("imported alignment")
	}
	if offset != unsafe.Offsetof(p.Inner) {
		panic("embedded pointer offset")
	}
}
func main() {
	check[byte]()
	check[int64]()
	check[any]()
	check[func()]()
	const size16 = unsafe.Sizeof(layout.Box[int16]{})
	const align16 = unsafe.Alignof(layout.Box[int16]{})
	const inner16 = unsafe.Offsetof(layout.Box[int16]{}.Inner)
	const tail16 = unsafe.Offsetof(layout.Box[int16]{}.Tail)
	size, align, offset := (layout.Box[int16]{}).Layout()
	if size != size16 || align != align16 || offset != inner16 || layout.Offset[int16]() != tail16 {
		panic("int16 constant layout mismatch")
	}
	const sizeAny = unsafe.Sizeof(layout.Box[any]{})
	const alignAny = unsafe.Alignof(layout.Box[any]{})
	const innerAny = unsafe.Offsetof(layout.Box[any]{}.Inner)
	const tailAny = unsafe.Offsetof(layout.Box[any]{}.Tail)
	size, align, offset = (layout.Box[any]{}).Layout()
	if size != sizeAny || align != alignAny || offset != innerAny || layout.Offset[any]() != tailAny {
		panic("interface constant layout mismatch")
	}
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(mode)
			if err := ctx.AddImportFile("layout", "layout.go", library); err != nil {
				t.Fatal(err)
			}
			interp, err := ctx.LoadInterp("main.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer interp.UnsafeRelease()
			if err := interp.RunInit(); err != nil {
				t.Fatal(err)
			}
			if _, err := interp.RunFunc("main"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRegisterPatchRejectsInvalidSource(t *testing.T) {
	ctx := NewContext(0)
	if err := ctx.RegisterPatch("example.com/broken", `package broken; func (`); err == nil {
		t.Fatal("RegisterPatch accepted malformed source")
	}
	if ctx.SourcePackage("example.com/broken@patch") != nil {
		t.Fatal("RegisterPatch registered malformed source")
	}
}

func TestCompilerGetSymbolAmbiguousPackage(t *testing.T) {
	ctx := NewContext(0)
	if m, ok := NewCompiler(ctx, nil).GetSymbol("Value"); m != nil || ok {
		t.Fatalf("empty compiler returned %v, %t", m, ok)
	}
	for _, path := range []string{"example.com/one", "example.com/two"} {
		if err := ctx.AddImportFile(path, "shared.go", `package shared; const Value = 42`); err != nil {
			t.Fatal(err)
		}
	}
	pkg, err := ctx.LoadFile("main.go", `package main; import (_ "example.com/one"; _ "example.com/two")`)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCompiler(ctx, pkg)
	if m, ok := c.GetSymbol("shared.Value"); m != nil || ok {
		t.Fatalf("ambiguous qualifier returned %v, %t", m, ok)
	}
	for _, path := range []string{"example.com/one", "example.com/two"} {
		m, ok := c.GetSymbol(path + ".Value")
		if !ok || m.Package().Pkg.Path() != path {
			t.Errorf("GetSymbol(%q) = %v, %t", path+".Value", m, ok)
		}
	}
}

func TestReplKeepsImportedFunctionBindings(t *testing.T) {
	ctx := NewContext(SupportMultipleInterp)
	if err := ctx.AddImportFile("example.com/repllib", "lib.go", `package repllib
var n = 40
func Add(x int) int { return n+x }
`); err != nil {
		t.Fatal(err)
	}
	r := NewRepl(ctx)
	for _, expr := range []string{`import "example.com/repllib"`, `var result = repllib.Add(2)`} {
		if _, _, err := r.Eval(expr); err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		m, v, ok := r.InspectSymbol("repllib.Add")
		fn, isFunc := v.(func(int) int)
		if !ok || !isFunc || fn(2) != 42 {
			t.Fatalf("InspectSymbol after %q = %v, %T, %t", expr, m, v, ok)
		}
	}
}

func TestStackInterfaceSingleArgMethodRecovery(t *testing.T) {
	ctx := NewContext(DisableMemo)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("invoke_recover.go", `package main
type adder interface { Add(int) int }
type counter int
func (c counter) Add(n int) (result int) {
	defer func() { if recover() != nil { result = int(c)+2 } }()
	if n < 0 { panic(n) }
	return int(c)+n
}
func Run(n int) int { var a adder = counter(40); return a.Add(n) }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, n := range []int{2, -1, 2, -1} {
		if got, err := i.RunFunc("Run", n); err != nil || got != 42 {
			t.Fatalf("Run(%d) = %v, %v; want 42", n, got, err)
		}
	}
}

func TestGetSymbolBindsReflectionOnlyPrivateMethod(t *testing.T) {
	ctx := NewContext(DisableMemo | SupportMultipleInterp)
	i, err := ctx.LoadInterp("private.go", `package main
 type hidden int
 func (h hidden) Add(n int) int { return int(h) + n }
 `)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	typ, ok := i.GetSymbol("hidden")
	if !ok {
		t.Fatal("missing hidden type")
	}
	v := reflect.New(typ.(reflect.Type)).Elem()
	v.SetInt(40)
	if got := v.MethodByName("Add").Call([]reflect.Value{reflect.ValueOf(2)})[0].Int(); got != 42 {
		t.Fatalf("hidden.Add(2) = %d, want 42", got)
	}
}

func TestContextCallbacksAndDiagnostics(t *testing.T) {
	ctx := NewContext(0)
	var entries, leaves int
	ctx.SetFuncHook(func(info *FuncInfo) {
		if info.Function == nil || info.Frame == nil {
			t.Fatal("incomplete entry FuncInfo")
		}
		_ = info.Position()
		entries++
	}, func(info *FuncInfo) {
		if info.Function == nil || info.Frame == nil {
			t.Fatal("incomplete leave FuncInfo")
		}
		_ = info.Position()
		leaves++
	})
	var panics []*PanicInfo
	ctx.SetPanic(func(info *PanicInfo) {
		panics = append(panics, info)
	})
	i, err := ctx.LoadInterp("diag.go", `package main
func add(n int) int { return n + 1 }
func Run(n int) int { return add(n) }
func Fail() { panic("script") }
func Host(f func()) { f() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("Run", 41); err != nil || got != 42 {
		t.Fatalf("Run = %v, %v", got, err)
	}
	if entries == 0 || leaves == 0 {
		t.Fatalf("func hooks entries=%d leaves=%d", entries, leaves)
	}
	if _, err := i.RunFunc("Fail"); err == nil {
		t.Fatal("Fail did not panic")
	}
	if _, err := i.RunFunc("Host", func() { panic("native") }); err == nil {
		t.Fatal("Host did not panic")
	}
	if len(panics) != 2 {
		t.Fatalf("panic callbacks = %d", len(panics))
	}
	for idx, info := range panics {
		parent := info.Parent()
		if parent == nil || info.Position().Filename != "diag.go" || info.FunctionName() == "" {
			t.Fatalf("panic %d diagnostic: parent=%v pos=%v", idx, parent, info.Position())
		}
		if parent.Name() == "" || parent.String() == "" || parent.Type() == nil || parent.Pos() == token.NoPos {
			t.Fatalf("panic %d parent metadata: name=%q string=%q type=%v pos=%v",
				idx, parent.Name(), parent.String(), parent.Type(), parent.Pos())
		}
	}
}

func TestFunctionInfoEmpty(t *testing.T) {
	var info functionInfo
	if info.Name() != "" || info.String() != "" || info.Type() != nil || info.Pos() != token.NoPos {
		t.Fatalf("empty functionInfo = %q %q %v %v", info.Name(), info.String(), info.Type(), info.Pos())
	}
}

func TestContextJoinPath(t *testing.T) {
	ctx := NewContext(0)
	if got, want := ctx.joinPath("dir", "file.go"), filepath.Join("dir", "file.go"); got != want {
		t.Fatalf("default joinPath = %q, want %q", got, want)
	}
	ctx.BuildContext.JoinPath = func(elem ...string) string { return strings.Join(elem, "/") }
	if got, want := ctx.joinPath("dir", "file.go"), "dir/file.go"; got != want {
		t.Fatalf("custom joinPath = %q, want %q", got, want)
	}
}

func TestInterpSymbols(t *testing.T) {
	ctx := NewContext(0)
	_, i, err := loadTestSource(ctx, "symbols.go", `package main
func main() {}
`)
	if err != nil {
		t.Fatal(err)
	}
	i.SetSymbol("answer", 42)
	if v, ok := i.GetSymbol("answer"); !ok || v != 42 {
		t.Fatalf("GetSymbol(answer) = %v, %t", v, ok)
	}
	i.SetSymbol("second", "value")
	if v, ok := i.GetSymbol("second"); !ok || v != "value" {
		t.Fatalf("GetSymbol(second) = %v, %t", v, ok)
	}
	if v, ok := i.GetSymbol("missing"); v != nil || ok {
		t.Fatalf("GetSymbol(missing) = %v, %t", v, ok)
	}
}

func dumpBlock(block *ssa.BasicBlock, level int, pc ssa.Instruction) {
	if level == 0 {
		fmt.Printf("--- %v ---\n", block.Parent())
	}
	fmt.Printf("%v.%v %v    Jump:%v Idom:%v\n", strings.Repeat("  ", level), block.Index, block.Comment, block.Succs, block.Idom())
	for _, instr := range block.Instrs {
		var head string
		if instr == pc {
			head = " " + strings.Repeat("    ", level) + "=>"
		} else {
			head = "   " + strings.Repeat("    ", level)
		}
		if value, ok := instr.(ssa.Value); ok {
			fmt.Printf("%v %-20T %-4v = %v %v\n", head, instr, value.Name(), instr, value.Type())
		} else {
			fmt.Printf("%v %-20T   %v\n", head, instr, instr)
		}
	}
	for _, v := range block.Dominees() {
		dumpBlock(v, level+1, pc)
	}
}

type noopEmbedProcessor struct{}

func (noopEmbedProcessor) LoadPkg(*build.Package, *token.FileSet, []*ast.File, bool, bool) (*ast.File, error) {
	return nil, nil
}

func (noopEmbedProcessor) LoadFiles(string, string, *token.FileSet, []*ast.File) (*ast.File, error) {
	return nil, nil
}

func TestSourceProcessorRegistration(t *testing.T) {
	embed, test := reg.LookupEmbedProcessor(), reg.LookupTestProcessor()
	t.Cleanup(func() {
		reg.RegisterEmbedProcessor(embed)
		reg.RegisterTestProcessor(test)
	})
	RegisterEmbedProcessor(noopEmbedProcessor{})
	RegisterTestProcessor(invokingTestProcessor{})
	if _, ok := reg.LookupEmbedProcessor().(noopEmbedProcessor); !ok {
		t.Fatal("embed processor override was not registered")
	}
	if _, ok := reg.LookupTestProcessor().(invokingTestProcessor); !ok {
		t.Fatal("test processor override was not registered")
	}
	RegisterEmbedProcessor(nil)
	RegisterTestProcessor(nil)
	if reg.LookupEmbedProcessor() != nil || reg.LookupTestProcessor() != nil {
		t.Fatal("clearing processors left a registered processor")
	}
}

func TestTestPkgBackendError(t *testing.T) {
	ctx := NewContext(0)
	ctx.Backend = "missing-test-backend"
	pkg, err := ctx.LoadFile("main.go", "package main; func main() {}")
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.TestPkg(pkg, "main.go", nil); err == nil || !strings.Contains(err.Error(), `compiler backend "missing-test-backend" is not registered`) {
		t.Fatalf("TestPkg error = %v", err)
	}
}

type registryTestBackend struct{}

func (registryTestBackend) Compile(*Context, *ssa.Package, CompileOptions) (*BackendRuntime, error) {
	return nil, nil
}

func TestBackendRegistrySelection(t *testing.T) {
	var r backendRegistry
	checkError := func(name, want string) {
		t.Helper()
		if _, b, err := r.selectBackend(name); b != nil || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("selectBackend(%q) = %v, %v; want error containing %q", name, b, err, want)
		}
	}
	checkError("", `import _ "github.com/goplus/ixgo/backend/stack"`)
	checkError("", `import _ "github.com/goplus/ixgo/backend/bytecode"`)
	b := &registryTestBackend{}
	r.register("stack", b)
	for _, name := range []string{"", "stack"} {
		if selected, got, err := r.selectBackend(name); selected != "stack" || got != b || err != nil {
			t.Fatalf("selectBackend(%q) = %q, %v, %v; want stack", name, selected, got, err)
		}
	}
	checkError("missing", `"missing" is not registered`)
	r.register("bytecode", registryTestBackend{})
	checkError("", "select Context.Backend from bytecode, stack")
}

func TestBackendRegistryRejectsInvalidRegistration(t *testing.T) {
	var r backendRegistry
	b := registryTestBackend{}
	r.register("stack", b)
	for _, tc := range []struct {
		label   string
		name    string
		backend Backend
	}{
		{"empty name", "", b},
		{"blank name", "  ", b},
		{"nil backend", "bytecode", nil},
		{"duplicate", "stack", b},
	} {
		t.Run(tc.label, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected registration to panic")
				}
			}()
			r.register(tc.name, tc.backend)
		})
	}
}

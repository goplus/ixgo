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
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goplus/ixgo/internal/unsaferewrite"
	"github.com/goplus/ixgo/reg"
	"github.com/visualfc/gid"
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
	i.BindSymbol("answer", 42)
	if v, ok := i.GetSymbol("answer"); !ok || v != 42 {
		t.Fatalf("GetSymbol(answer) = %v, %t", v, ok)
	}
	i.BindSymbol("second", "value")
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

func (registryTestBackend) Compile(*Context, *ssa.Package, CompileOptions) (*Interp, error) {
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

// Execution tracker tests.

func newExecutionRecorder(t *testing.T) *executionRecorder {
	t.Helper()
	recorder := &executionRecorder{
		active: make(map[uint64]token.Position),
		last:   make(map[uint64]uint64),
	}
	t.Cleanup(func() { recorder.check(t) })
	return recorder
}

func newExecutionTest(t *testing.T, mode Mode) (*Context, *ExecutionTracker, *executionRecorder) {
	t.Helper()
	ctx, recorder := NewContext(mode), newExecutionRecorder(t)
	tracker := NewExecutionTracker(recorder.record)
	ctx.SetExecutionTracker(tracker)
	return ctx, tracker, recorder
}

func loadExecution(t *testing.T, ctx *Context, source string) *Interp {
	t.Helper()
	interp, err := ctx.LoadInterp("execution.go", source)
	if err != nil {
		t.Fatal(err)
	}
	return interp
}

func runExecution(t *testing.T, interp *Interp, name string, want Value, args ...Value) {
	t.Helper()
	got, err := interp.RunFunc(name, args...)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = (%v, %v), want (%v, nil)", name, got, err, want)
	}
}

const executionTestSource = `package main
func Root(n int) int { return n + 1 }
`

type executionRecorder struct {
	mu            sync.Mutex
	events        []ExecutionPosition
	active        map[uint64]token.Position
	last          map[uint64]uint64
	errors        []string
	allowRepeated bool
}

func (r *executionRecorder) record(event ExecutionPosition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Keep the watermark after clear so late events cannot restore a position.
	if event.Sequence <= r.last[event.GoroutineID] {
		return
	}
	r.last[event.GoroutineID] = event.Sequence
	if event.GoroutineID == 0 {
		r.errors = append(r.errors, "event has no goroutine ID")
	}
	previous, exists := r.active[event.GoroutineID]
	if event.Clear {
		// A clear may overtake the goroutine's first position callback.
		delete(r.active, event.GoroutineID)
	} else {
		if !event.Position.IsValid() {
			r.errors = append(r.errors, "position event is invalid")
		}
		if !r.allowRepeated && exists && previous.Filename == event.Position.Filename && previous.Line == event.Position.Line {
			r.errors = append(r.errors, "consecutive notifications for the same source line")
		}
		r.active[event.GoroutineID] = event.Position
	}
	r.events = append(r.events, event)
}

func (r *executionRecorder) snapshot() ([]ExecutionPosition, map[uint64]token.Position) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events), maps.Clone(r.active)
}

func (r *executionRecorder) check(t *testing.T) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, err := range r.errors {
		t.Error(err)
	}
	if len(r.active) != 0 {
		t.Errorf("positions remain after execution: %v", r.active)
	}
}

func (r *executionRecorder) checkLines(t *testing.T, filename string, want []int) {
	t.Helper()
	events, _ := r.snapshot()
	var lines []int
	for _, event := range events {
		line := event.Position.Line
		if event.Clear {
			line = 0
		} else if filepath.Base(event.Position.Filename) != filename {
			t.Errorf("source filename = %q, want %s", event.Position.Filename, filename)
		}
		lines = append(lines, line)
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("source lines = %v, want %v", lines, want)
	}
}

func recvExecution[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for interpreted execution")
		var zero T
		return zero
	}
}

func executionGate(t *testing.T) (<-chan struct{}, func()) {
	t.Helper()
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	return release, unblock
}

func TestNewExecutionTrackerRejectsMultipleOptions(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for multiple options")
		}
	}()
	NewExecutionTracker(nil, ExecutionOptions{}, ExecutionOptions{})
}

func TestExecutionTrackerRecursiveLineAndFrameReuse(t *testing.T) {
	const source = `package main
func Recurse(n int) int { if n == 0 { return n }; return Recurse(n-1) }
`
	for _, mode := range []Mode{0, EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx, _, recorder := newExecutionTest(t, mode)
			ctx.SetLeastCallForEnablePool(0)
			interp := loadExecution(t, ctx, source)
			for run := 0; run < 8; run++ {
				runExecution(t, interp, "Recurse", 0, 10)
				events, active := recorder.snapshot()
				if len(active) != 0 || len(events) != 2*(run+1) {
					t.Fatalf("run %d: events = %v, active = %v; want one position and one clear per run", run, events, active)
				}
				first, last := events[len(events)-2], events[len(events)-1]
				if first.Clear || first.Position.Line != 2 || !last.Clear || first.GoroutineID != last.GoroutineID {
					t.Fatalf("run %d: unexpected events %v", run, events[len(events)-2:])
				}
			}
		})
	}
}

func TestExecutionTrackerRestoresAcrossHostCallback(t *testing.T) {
	const source = `package main
func Invoke(callback func())
func callback() { n := 1; _ = n }
func Root() { Invoke(callback) }
`
	ctx, _, recorder := newExecutionTest(t, 0)
	var callbackRan bool
	ctx.RegisterExternal("main.Invoke", func(callback func()) {
		id := gid.Get()
		_, before := recorder.snapshot()
		caller, ok := before[id]
		if !ok {
			t.Error("caller has no position before the host callback")
		}
		callback()
		callbackRan = true
		_, after := recorder.snapshot()
		if restored, ok := after[id]; !ok || restored.Filename != caller.Filename || restored.Line != caller.Line {
			t.Errorf("position after callback = %v, want caller %v", after, caller)
		}
	})
	interp := loadExecution(t, ctx, source)
	if _, err := interp.RunFunc("Root"); err != nil {
		t.Fatal(err)
	}
	if !callbackRan {
		t.Fatal("host did not invoke the interpreted callback")
	}
	recorder.checkLines(t, "execution.go", []int{4, 3, 4, 0})
}

func TestExecutionTrackerReentrantNotification(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		t.Run(fmt.Sprintf("repeated=%t", repeated), func(t *testing.T) {
			ctx, recorder := NewContext(0), newExecutionRecorder(t)
			recorder.allowRepeated = repeated
			var interp *Interp
			var delayed ExecutionPosition
			ctx.SetExecutionTracker(NewExecutionTracker(func(event ExecutionPosition) {
				if delayed.Sequence == 0 && !event.Clear {
					delayed = event
					runExecution(t, interp, "Nested", 42, 40)
					before, active := recorder.snapshot()
					if len(before) == 0 || active[event.GoroutineID] != event.Position {
						t.Fatalf("reentrant call did not restore %v: events=%v active=%v", event.Position, before, active)
					}
					if restored := before[len(before)-1]; restored.Clear || restored.Sequence <= event.Sequence {
						t.Fatalf("restoration did not advance the sequence: delayed=%v restored=%v", event, restored)
					}
					// The nested call restores the caller before its old notification arrives.
					recorder.record(event)
					if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
						t.Fatalf("late notification passed the sequence watermark: before=%v after=%v", before, after)
					}
					return
				}
				recorder.record(event)
			}, ExecutionOptions{ReportRepeated: repeated}))
			interp = loadExecution(t, ctx, `package main
func Root(n int) int { return n + 1 }
func Nested(n int) int { return n + 2 }
`)
			runExecution(t, interp, "Root", 42, 41)
			events, active := recorder.snapshot()
			if delayed.Sequence == 0 {
				t.Fatal("notification did not reenter the interpreter")
			}
			var lines []int
			var clears int
			sequence := delayed.Sequence
			for _, event := range events {
				if event.Sequence <= sequence || event.GoroutineID != delayed.GoroutineID {
					t.Fatalf("invalid reentrant event order or goroutine: %v", events)
				}
				sequence = event.Sequence
				line := event.Position.Line
				if event.Clear {
					line = 0
					clears++
				}
				if len(lines) == 0 || lines[len(lines)-1] != line {
					lines = append(lines, line)
				}
			}
			if !reflect.DeepEqual(lines, []int{3, 2, 0}) || clears != 1 || len(active) != 0 {
				t.Fatalf("reentrant execution did not restore and clear: events=%v active=%v", events, active)
			}
		})
	}
}

func TestExecutionTrackerGoroutinesOnSameLine(t *testing.T) {
	ctx, _, recorder := newExecutionTest(t, 0)
	interp := loadExecution(t, ctx, `package main
func Worker(id int, wait func(int)) { wait(id) }
`)
	type arrival struct {
		worker int
		id     uint64
	}
	ready := make(chan arrival, 2)
	first, releaseFirst := executionGate(t)
	second, releaseSecond := executionGate(t)
	release := []<-chan struct{}{first, second}
	done := []chan error{make(chan error, 1), make(chan error, 1)}
	wait := func(worker int) {
		ready <- arrival{worker, gid.Get()}
		<-release[worker]
	}
	for worker := 0; worker < 2; worker++ {
		go func(worker int) {
			_, err := interp.RunFunc("Worker", worker, wait)
			done[worker] <- err
		}(worker)
	}
	ids := make(map[int]uint64)
	for worker := 0; worker < 2; worker++ {
		arrived := recvExecution(t, ready)
		ids[arrived.worker] = arrived.id
	}
	_, active := recorder.snapshot()
	if len(active) != 2 || active[ids[0]].Line != 2 || active[ids[1]].Line != 2 {
		t.Errorf("both workers must own the same line independently: %v", active)
	}
	releaseFirst()
	if err := recvExecution(t, done[0]); err != nil {
		t.Error(err)
	}
	_, active = recorder.snapshot()
	if len(active) != 1 || active[ids[1]].Line != 2 {
		t.Errorf("first worker cleared the second worker's position: %v", active)
	}
	releaseSecond()
	if err := recvExecution(t, done[1]); err != nil {
		t.Error(err)
	}
}

func TestExecutionTrackerCloseIgnoresLateHostCallback(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	ready := make(chan struct{})
	release, unblock := executionGate(t)
	var callbackRan bool
	ctx.RegisterExternal("main.Block", func(callback func()) {
		close(ready)
		<-release
		callback()
		callbackRan = true
	})
	interp := loadExecution(t, ctx, `package main
func Block(callback func())
func callback() { n := 1; _ = n }
func Root() { Block(callback) }
`)
	done := make(chan error, 1)
	go func() {
		_, err := interp.RunFunc("Root")
		done <- err
	}()
	recvExecution(t, ready)
	if _, active := recorder.snapshot(); len(active) != 1 {
		t.Errorf("blocked host call has no source position: %v", active)
	}
	tracker.Close()
	stopped, active := recorder.snapshot()
	if len(active) != 0 {
		t.Errorf("Close did not immediately clear positions: %v", active)
	}
	tracker.Close() // Closing a session twice must be harmless.
	unblock()
	if err := recvExecution(t, done); err != nil {
		t.Error(err)
	}
	if !callbackRan {
		t.Error("Close interrupted the program's host callback")
	}
	finished, _ := recorder.snapshot()
	if len(finished) != len(stopped) {
		t.Errorf("late host callback emitted events after Close: before %v, after %v", stopped, finished)
	}
}

func TestExecutionTrackerRunMainKeepsSessionOpen(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	ready, finished := make(chan uint64, 1), make(chan struct{})
	release, unblock := executionGate(t)
	ctx.RegisterExternal("main.Hold", func() {
		ready <- gid.Get()
		<-release
	})
	var workerID uint64
	var callback func(int) int
	ctx.RegisterExternal("main.Await", func() { workerID = <-ready })
	ctx.RegisterExternal("main.Save", func(fn func(int) int) { callback = fn })
	ctx.RegisterExternal("main.Finished", func() { close(finished) })
	interp := loadExecution(t, ctx, `package main
func Hold()
func Await()
func Save(func(int) int)
func Finished()
func worker() { defer Finished(); Hold() }
func Callback(n int) int { return n + 1 }
func main() { Save(Callback); go worker(); Await() }
`)
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := interp.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = (%d, %v), want (0, nil)", code, err)
	}
	before, active := recorder.snapshot()
	if len(active) != 1 || active[workerID].Line != 6 {
		t.Errorf("RunMain cleared the blocked worker: %v", active)
	}
	if callback == nil {
		t.Fatal("main did not export its callback")
	}
	if got := callback(41); got != 42 {
		t.Fatalf("callback after RunMain = %d, want 42", got)
	}
	after, active := recorder.snapshot()
	if len(after) != len(before)+2 || after[len(before)].Position.Line != 7 || !after[len(after)-1].Clear {
		t.Errorf("host callback after RunMain was not tracked: %v", after[len(before):])
	}
	if len(active) != 1 || active[workerID].Line != 6 {
		t.Errorf("host callback changed the blocked worker's position: %v", active)
	}
	tracker.Close()
	stopped, active := recorder.snapshot()
	if len(active) != 0 {
		t.Errorf("Close left worker positions visible: %v", active)
	}
	if got := callback(42); got != 43 {
		t.Errorf("callback after Close = %d, want 43", got)
	}
	unblock()
	recvExecution(t, finished)
	if events, _ := recorder.snapshot(); len(events) != len(stopped) {
		t.Errorf("execution emitted events after Close: %v", events[len(stopped):])
	}
}

func TestExecutionTrackerCloseOrdersInFlightNotification(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		for _, pendingClear := range []bool{false, true} {
			t.Run(fmt.Sprintf("repeated=%t/clear=%t", repeated, pendingClear), func(t *testing.T) {
				ctx, recorder := NewContext(0), newExecutionRecorder(t)
				recorder.allowRepeated = repeated
				started := make(chan ExecutionPosition, 1)
				release, unblock := executionGate(t)
				var blocked atomic.Bool
				tracker := NewExecutionTracker(func(event ExecutionPosition) {
					if event.Clear == pendingClear && blocked.CompareAndSwap(false, true) {
						started <- event
						<-release
					}
					recorder.record(event)
				}, ExecutionOptions{ReportRepeated: repeated})
				ctx.SetExecutionTracker(tracker)
				interp := loadExecution(t, ctx, executionTestSource)
				done := make(chan error, 1)
				go func() {
					_, err := interp.RunFunc("Root", 1)
					done <- err
				}()
				pending := recvExecution(t, started)
				before, _ := recorder.snapshot()
				// Close must return without waiting; its clear supersedes the blocked event.
				closed := make(chan struct{})
				go func() {
					tracker.Close()
					close(closed)
				}()
				recvExecution(t, closed)
				stopped, active := recorder.snapshot()
				if len(active) != 0 || len(stopped) != len(before)+1 {
					t.Errorf("Close did not immediately clear the pending notification: events=%v active=%v", stopped, active)
				} else if last := stopped[len(stopped)-1]; !last.Clear || last.Sequence <= pending.Sequence || last.GoroutineID != pending.GoroutineID {
					t.Errorf("Close did not supersede the pending notification: pending=%v clear=%v", pending, last)
				}
				unblock()
				if err := recvExecution(t, done); err != nil {
					t.Error(err)
				}
				events, active := recorder.snapshot()
				if !reflect.DeepEqual(events, stopped) || len(active) != 0 {
					t.Errorf("in-flight notification changed state after Close: stopped=%v events=%v active=%v", stopped, events, active)
				}
			})
		}
	}
}

func TestExecutionTrackerReentrantClear(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		for _, closeInside := range []bool{false, true} {
			t.Run(fmt.Sprintf("repeated=%t/close=%t", repeated, closeInside), func(t *testing.T) {
				ctx, recorder := NewContext(0), newExecutionRecorder(t)
				recorder.allowRepeated = repeated
				var interp *Interp
				var tracker *ExecutionTracker
				var reentered, closing bool
				tracker = NewExecutionTracker(func(event ExecutionPosition) {
					if !event.Clear {
						recorder.record(event)
						return
					}
					switch {
					case !reentered:
						reentered = true
						runExecution(t, interp, "Nested", 42, 40)
					case closeInside && !closing:
						closing = true
						tracker.Close()
					default:
						recorder.record(event)
						if closing {
							tracker.Close()
						}
						return
					}
					before, active := recorder.snapshot()
					if len(active) != 0 || len(before) == 0 || !before[len(before)-1].Clear || before[len(before)-1].Sequence <= event.Sequence {
						t.Errorf("reentrant clear did not supersede the pending clear: pending=%v events=%v active=%v", event, before, active)
					}
					recorder.record(event)
					if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
						t.Errorf("older clear changed state after reentry: before=%v after=%v", before, after)
					}
				}, ExecutionOptions{ReportRepeated: repeated})
				ctx.SetExecutionTracker(tracker)
				interp = loadExecution(t, ctx, `package main
func Root(n int) int { return n + 1 }
func Nested(n int) int { return n + 2 }
`)
				runExecution(t, interp, "Root", 42, 41)
				if !reentered || closing != closeInside {
					t.Fatalf("clear did not reenter as requested: reentered=%t closing=%t", reentered, closing)
				}
				before, _ := recorder.snapshot()
				tracker.Close()
				if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
					t.Errorf("completed clear callbacks left positions to clear again: before=%v after=%v", before, after)
				}
			})
		}
	}
}

func TestExecutionTrackerCloseMultipleGoroutines(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		t.Run(fmt.Sprintf("repeated=%t", repeated), func(t *testing.T) {
			const workers = 3
			ctx, recorder := NewContext(0), newExecutionRecorder(t)
			recorder.allowRepeated = repeated
			ready := make(chan struct{}, workers)
			release, unblock := executionGate(t)
			ctx.RegisterExternal("main.Hold", func(int) {
				ready <- struct{}{}
				<-release
			})
			clearing := make(chan struct{})
			finishClear, unblockClear := executionGate(t)
			var first sync.Once
			var mu sync.Mutex
			var raw []ExecutionPosition
			var tracker *ExecutionTracker
			tracker = NewExecutionTracker(func(event ExecutionPosition) {
				mu.Lock()
				raw = append(raw, event)
				mu.Unlock()
				recorder.record(event)
				if event.Clear {
					tracker.Close()
					first.Do(func() {
						close(clearing)
						<-finishClear
					})
				}
			}, ExecutionOptions{ReportRepeated: repeated})
			ctx.SetExecutionTracker(tracker)
			interp := loadExecution(t, ctx, `package main
func Hold(int)
func Worker(n int) int {
	Hold(n)
	return n + 1
}
`)
			done := make(chan error, workers)
			for worker := range workers {
				go func() {
					got, err := interp.RunFunc("Worker", worker)
					if err == nil && got != worker+1 {
						err = fmt.Errorf("Worker(%d) = %v, want %d", worker, got, worker+1)
					}
					done <- err
				}()
			}
			for range workers {
				recvExecution(t, ready)
			}
			before, visible := recorder.snapshot()
			if len(visible) != workers {
				t.Fatalf("workers have no distinct visible positions: %v", visible)
			}
			closed := make(chan struct{})
			go func() { tracker.Close(); close(closed) }()
			recvExecution(t, clearing)
			// Other Close calls and natural returns must finish during a clear callback.
			closedAgain := make(chan struct{})
			go func() { tracker.Close(); tracker.Close(); close(closedAgain) }()
			unblock()
			recvExecution(t, closedAgain)
			for range workers {
				if err := recvExecution(t, done); err != nil {
					t.Error(err)
				}
			}
			mu.Lock()
			during := len(raw)
			mu.Unlock()
			if during != len(before)+1 {
				t.Errorf("returns or repeated Close emitted events during the blocked clear: got %d, want %d", during, len(before)+1)
			}
			unblockClear()
			recvExecution(t, closed)
			mu.Lock()
			events := slices.Clone(raw)
			mu.Unlock()
			if len(events) != len(before)+workers {
				t.Fatalf("Close events = %v, want one clear for each worker", events)
			}
			var sequence uint64
			for _, event := range before {
				sequence = max(sequence, event.Sequence)
			}
			clears := make(map[uint64]int)
			for _, event := range events[len(before):] {
				if _, ok := visible[event.GoroutineID]; !ok || !event.Clear || event.Position != (token.Position{}) || event.Sequence <= sequence {
					t.Fatalf("invalid clear batch: %v", events[len(before):])
				}
				sequence = event.Sequence
				clears[event.GoroutineID]++
			}
			for id := range visible {
				if clears[id] != 1 {
					t.Errorf("goroutine %d has %d clears, want 1", id, clears[id])
				}
			}
			runExecution(t, interp, "Worker", 4, 3)
			mu.Lock()
			unchanged := reflect.DeepEqual(raw, events)
			mu.Unlock()
			if !unchanged {
				t.Error("execution emitted new events after Close")
			}
		})
	}
}

func TestExecutionTrackerCloseCannotBeReopened(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	interp := loadExecution(t, ctx, executionTestSource)
	runExecution(t, interp, "Root", 2, 1)
	before, _ := recorder.snapshot()
	tracker.Close()
	interp.Abort()
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	runExecution(t, interp, "Root", 42, 41)
	if after, _ := recorder.snapshot(); len(before) != 2 || len(after) != len(before) {
		t.Errorf("RunInit reopened a closed tracker: before=%v after=%v", before, after)
	}

	// New sessions need a new tracker and interpreter.
	next := newExecutionRecorder(t)
	ctx.SetExecutionTracker(NewExecutionTracker(next.record, ExecutionOptions{}))
	fresh := loadExecution(t, ctx, executionTestSource)
	runExecution(t, fresh, "Root", 43, 42)
	next.checkLines(t, "execution.go", []int{2, 0})
}

func TestExecutionTrackerCapturedAtCompilation(t *testing.T) {
	ctx, _, original := newExecutionTest(t, 0)
	replacement := newExecutionRecorder(t)
	interp := loadExecution(t, ctx, executionTestSource)
	ctx.SetExecutionTracker(NewExecutionTracker(replacement.record, ExecutionOptions{}))
	runExecution(t, interp, "Root", 42, 41)
	if events, _ := original.snapshot(); len(events) != 2 {
		t.Errorf("compiled hook events = %v, want a position and clear", events)
	}
	if events, _ := replacement.snapshot(); len(events) != 0 {
		t.Errorf("replacement hook affected an already compiled interpreter: %v", events)
	}
}

func TestExecutionTrackerReplPreservesValues(t *testing.T) {
	for _, mode := range []Mode{0, EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx, tracker, recorder := newExecutionTest(t, mode)
			repl := NewRepl(ctx)
			repl.SetFileName("execution_repl.go")
			for _, step := range []struct {
				source       string
				want         string
				wantPosition bool
				disabled     bool
			}{
				{`a := 1`, `[]`, true, false},
				{`b := 2`, `[]`, true, false},
				{`a+b`, `[3 int]`, true, false},
				{`func add(n int) int { return n + 10 }`, `[]`, false, false},
				{`add(a+b)`, `[13 int]`, true, false},
				{`a += 4`, `[]`, true, false},
				{`add(a+b)`, `[17 int]`, true, false},
				{`a += 1`, `[]`, false, true},
				{`add(a+b)`, `[18 int]`, false, true},
				{`b += 1`, `[]`, true, false},
				{`add(a+b)`, `[19 int]`, true, false},
			} {
				// Eval recompiles; the tracker keeps one sequence across interpreters.
				if step.disabled {
					ctx.SetExecutionTracker(nil)
				} else {
					ctx.SetExecutionTracker(tracker)
				}
				before, _ := recorder.snapshot()
				_, values, err := repl.Eval(step.source)
				if err != nil {
					t.Fatalf("Eval(%q): %v", step.source, err)
				}
				if got := fmt.Sprint(values); got != step.want {
					t.Fatalf("Eval(%q) = %s, want %s", step.source, got, step.want)
				}
				after, _ := recorder.snapshot()
				events := after[len(before):]
				if step.disabled && len(events) != 0 {
					t.Errorf("Eval(%q) emitted events while tracking was disabled: %v", step.source, events)
				}
				if step.wantPosition && len(events) < 2 {
					t.Errorf("Eval(%q) emitted no position/clear pair: %v", step.source, events)
				}
				if len(events) > 0 && !events[len(events)-1].Clear {
					t.Errorf("Eval(%q) left its final position visible: %v", step.source, events)
				}
				recorder.check(t)
			}
		})
	}
}

func TestExecutionTrackerGoexitInHostGoroutine(t *testing.T) {
	ctx, _, recorder := newExecutionTest(t, 0)
	cleaned := make(chan int, 1)
	ctx.RegisterExternal("main.Finished", func(n int) { cleaned <- n })
	interp := loadExecution(t, ctx, `package main
import "runtime"
func Finished(n int)
func cleanup(n int) { Finished(n) }
func Worker(n int) { defer cleanup(n); runtime.Goexit() }
`)
	done := make(chan struct{})
	go func() {
		// Worker runs off the creating goroutine, exercising native Goexit.
		defer close(done)
		_, _ = interp.RunFunc("Worker", 42)
	}()
	recvExecution(t, done)
	if got := recvExecution(t, cleaned); got != 42 {
		t.Errorf("user defer received %d, want 42", got)
	}
	events, _ := recorder.snapshot()
	if len(events) < 2 || !events[len(events)-1].Clear {
		t.Errorf("Goexit did not clear its final position: %v", events)
	}
	var sawCleanup bool
	for _, event := range events {
		if !event.Clear && event.Position.Line == 4 {
			sawCleanup = true
		}
	}
	if !sawCleanup {
		t.Error("user defer did not report its source position")
	}
}

func TestExecutionTrackerRestoresAcrossInterpreters(t *testing.T) {
	outerContext, tracker, recorder := newExecutionTest(t, SupportMultipleInterp)
	innerContext := NewContext(SupportMultipleInterp)
	innerContext.SetExecutionTracker(tracker)
	inner := loadExecution(t, innerContext, `package main
//line inner.go:20
func Root(n int) int { return n + 1 }
`)
	var calls int
	outerContext.RegisterExternal("main.CallInner", func() {
		calls++
		id := gid.Get()
		_, before := recorder.snapshot()
		caller, ok := before[id]
		if !ok {
			t.Error("outer interpreter has no position before the host call")
		}
		runExecution(t, inner, "Root", 42, 41)
		_, after := recorder.snapshot()
		if restored, ok := after[id]; !ok || restored.Filename != caller.Filename || restored.Line != caller.Line {
			t.Errorf("inner interpreter did not restore its outer caller: got %v, want %v", after, caller)
		}
	})
	outer := loadExecution(t, outerContext, `package main
func CallInner()
func Root() { CallInner() }
`)
	runExecution(t, outer, "Root", nil)
	if calls != 1 {
		t.Fatalf("host calls = %d, want 1", calls)
	}
	events, _ := recorder.snapshot()
	var locations []string
	for _, event := range events {
		location := "clear"
		if !event.Clear {
			location = fmt.Sprintf("%s:%d", filepath.Base(event.Position.Filename), event.Position.Line)
		}
		locations = append(locations, location)
	}
	want := []string{"execution.go:3", "inner.go:20", "execution.go:3", "clear"}
	if !reflect.DeepEqual(locations, want) {
		t.Errorf("shared tracker locations = %v, want %v", locations, want)
	}
}

func TestExecutionTrackerInterpreterLifecycleDoesNotCloseSession(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(*testing.T, *Context, *Interp)
	}{
		{"abort", func(_ *testing.T, _ *Context, interp *Interp) { interp.Abort() }},
		{"init", func(t *testing.T, _ *Context, interp *Interp) {
			if err := interp.RunInit(); err != nil {
				t.Fatal(err)
			}
		}},
		{"main", func(t *testing.T, _ *Context, interp *Interp) {
			if code, err := interp.RunMain(); code != 0 || err != nil {
				t.Fatalf("RunMain = (%d, %v), want (0, nil)", code, err)
			}
		}},
		{"run_interp", func(t *testing.T, ctx *Context, interp *Interp) {
			if code, err := ctx.RunInterp(interp, "execution.go", nil); code != 0 || err != nil {
				t.Fatalf("RunInterp = (%d, %v), want (0, nil)", code, err)
			}
		}},
		{"release", func(_ *testing.T, _ *Context, interp *Interp) { interp.UnsafeRelease() }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, _, recorder := newExecutionTest(t, 0)
			const source = executionTestSource + "func main() {}\n"
			interp := loadExecution(t, ctx, source)
			runExecution(t, interp, "Root", 2, 1)
			test.run(t, ctx, interp)
			before, _ := recorder.snapshot()
			fresh := loadExecution(t, ctx, source)
			runExecution(t, fresh, "Root", 42, 41)
			after, _ := recorder.snapshot()
			if len(after) != len(before)+2 {
				t.Fatalf("interpreter lifecycle closed its shared tracker: before=%v after=%v", before, after)
			}
			if after[len(before)].Sequence <= before[len(before)-1].Sequence {
				t.Error("sequence was reset by an interpreter lifecycle operation")
			}
		})
	}
}

func TestExecutionStackSameLineRecursion(t *testing.T) {
	const source = `package main
func Root(n int, check func(int)) { check(n); if n > 0 { Root(n-1, check) } }
`
	ctx := NewContext(EnableCachedReg)
	ctx.SetLeastCallForEnablePool(0)
	var latest ExecutionPosition
	var snapshots []ExecutionPosition
	tracker := NewExecutionTracker(func(event ExecutionPosition) { latest = event; snapshots = append(snapshots, event) }, ExecutionOptions{TrackStack: true})
	defer tracker.Close()
	ctx.SetExecutionTracker(tracker)
	interp := loadExecution(t, ctx, source)
	for range 2 {
		runExecution(t, interp, "Root", nil, 3, func(n int) {
			if len(latest.Stack) != 4-n {
				t.Fatalf("depth at n=%d: %v", n, latest.Stack)
			}
		})
		if !latest.Clear {
			t.Fatal("root did not clear")
		}
	}
	if len(snapshots[0].Stack) != 1 {
		t.Fatal("later events mutated an earlier snapshot")
	}
}

func BenchmarkRuntimeInstructionOperands(b *testing.B) {
	const source = `package main
func slices() int { a := []int{10,20,30,40}; n:=0; for i:=0;i<100;i++ { n+=len(a[1:3:4]) }; return n }
func assertions() int { var x interface{} = 2; n:=0; for i:=0;i<100;i++ { v,ok:=x.(int);if ok { n+=v } };return n }
func selects() int { a:=make(chan int,1);n:=0;for i:=0;i<100;i++ { a<-2;select {case v:=<-a:n+=v;default:} };return n }
`
	for _, name := range []string{"slices", "assertions", "selects"} {
		b.Run(name, func(b *testing.B) {
			interp, err := NewContext(DisableMemo).LoadInterp("operand_bench.go", source)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(interp.UnsafeRelease)
			got, err := interp.RunFunc(name)
			if err != nil || got != 200 {
				b.Fatalf("got %v, %v; want 200", got, err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := interp.RunFunc(name); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestStackMinMaxCalls(t *testing.T) {
	const source = `package stackminmax

import "math"

type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~string
}
type namedInt int64
type namedFloat float64
type namedString string

func bounds[T ordered](a, b, c T) (T, T)                         { return min(c, b, a), max(a, b, c) }
func invoke[T ordered](f func(T, T, T) (T, T), a, b, c T) (T, T) { return f(a, b, c) }
func check[T ordered](a, b, c T) {
	lo, hi := bounds(a, b, c)
	if lo != a || hi != c {
		panic("direct bounds")
	}
	lo, hi = invoke(bounds[T], a, b, c)
	if lo != a || hi != c {
		panic("dynamic bounds")
	}
	if min(b) != b || max(b) != b || min(b, b) != b || max(b, b) != b {
		panic("single/repeated operands")
	}
}
func zero(a, b int) (int, int)                                  { return min(b, a), max(b, a) }
func callZero(f func(int, int) (int, int), a, b int) (int, int) { return f(a, b) }
func floating(a, b float64) (float64, float64)                  { return min(a, b), max(a, b) }
func callFloat(f func(float64, float64) (float64, float64), a, b float64) (float64, float64) {
	return f(a, b)
}
func Run() int {
	check[int](-3, 1, 5)
	check[int8](-3, 1, 5)
	check[int16](-3, 1, 5)
	check[int32](-3, 1, 5)
	check[int64](-3, 1, 5)
	check[uint](0, 1, 5)
	check[uint8](0, 1, 5)
	check[uint16](0, 1, 5)
	check[uint32](0, 1, 5)
	check[uint64](0, 1, 5)
	check[uintptr](0, 1, 5)
	check[float32](-3, 1, 5)
	check[float64](-3, 1, 5)
	check[string]("a", "b", "c")
	check[namedInt](-3, 1, 5)
	check[namedFloat](-3, 1, 5)
	check[namedString]("a", "b", "c")
	for _, a := range []int{1, 5} {
		b := 6 - a
		lo, hi := zero(a, b)
		if lo != 1 || hi != 5 {
			panic("direct register zero")
		}
		lo, hi = callZero(zero, a, b)
		if lo != 1 || hi != 5 {
			panic("dynamic register zero")
		}
	}
	for _, a := range []float64{1, math.NaN()} {
		b := math.NaN()
		if math.IsNaN(a) {
			b = 1
		}
		lo, hi := floating(a, b)
		if !math.IsNaN(lo) || !math.IsNaN(hi) {
			panic("direct NaN")
		}
		lo, hi = callFloat(floating, a, b)
		if !math.IsNaN(lo) || !math.IsNaN(hi) {
			panic("dynamic NaN")
		}
	}
	for _, a := range []float64{0, math.Copysign(0, -1)} {
		b := math.Copysign(0, -1)
		if math.Signbit(a) {
			b = 0
		}
		lo, hi := floating(a, b)
		if !math.Signbit(lo) || math.Signbit(hi) {
			panic("direct signed zero")
		}
		lo, hi = callFloat(floating, a, b)
		if !math.Signbit(lo) || math.Signbit(hi) {
			panic("dynamic signed zero")
		}
	}
	check[float64](math.Inf(-1), 0, math.Inf(1))
	return 42
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, DisableDynamicFuncCallAnalysis, DisableDynamicFuncCallAnalysis | EnableCachedReg} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("stack_minmax.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n := 0; n < 3; n++ {
				if got, err := i.RunFunc("Run"); err != nil || got != 42 {
					t.Fatalf("Run=%v,%v want 42", got, err)
				}
			}
		})
	}
}

func TestDebugInfoEmptyAccessors(t *testing.T) {
	for _, info := range []*DebugInfo{nil, {}} {
		if info.Pos() != token.NoPos || info.Position() != (token.Position{}) || info.Name() != "" || info.FunctionName() != "" {
			t.Fatalf("unexpected empty metadata: %+v", info)
		}
		if _, _, ok := info.AsVar(); ok {
			t.Fatal("empty variable available")
		}
		if _, ok := info.AsFunc(); ok {
			t.Fatal("empty function available")
		}
	}
	obj := types.NewVar(token.NoPos, nil, "counter", types.Typ[types.Int])
	if got := (&DebugInfo{object: obj}).Name(); got != "counter" {
		t.Fatalf("Name=%q", got)
	}
}

func BenchmarkBackendGuard(b *testing.B) {
	const src = `package main
func add(x int)int{return x+1}
func Arithmetic(n int)int{x:=0;for j:=0;j<n;j++{x=(x+j)*3-j};return x}
func Calls(n int)int{x:=0;for j:=0;j<n;j++{x=add(x)};return x}
func branch(x int)int{if x<0{return -x};return x+1}
func General(n int)int{x:=0;for j:=0;j<n;j++{x=branch(x)};return x}
func Slice(n int)int{s:=make([]int,n);for j:=range s{s[j]=j+1};x:=0;for _,v:=range s{x+=v};return x}
type I interface{Next(int)int};type T struct{};func(T)Next(x int)int{return x+1}
func Interface(n int)int{var i I=T{};x:=0;for j:=0;j<n;j++{x=i.Next(x)};return x}
func rec(n int)int{if n==0{return 1};return n*rec(n-1)}
func Recursive(n int)int{return rec(n)}`
	modes := []struct {
		name string
		mode Mode
	}{{"stack", 0}, {"stack_no_memo", DisableMemo}}
	for _, m := range modes {
		for _, name := range []string{"Arithmetic", "Calls", "General", "Slice", "Interface", "Recursive"} {
			b.Run(name+"/"+m.name, func(b *testing.B) {
				ctx := NewContext(m.mode)
				ctx.SetLeastCallForEnablePool(0)
				i, e := ctx.LoadInterp("guard.go", src)
				if e != nil {
					b.Fatal(e)
				}
				b.Cleanup(i.UnsafeRelease)
				n := 40
				if name == "Recursive" {
					n = 10
				}
				want, e := i.RunFunc(name, n)
				if e != nil {
					b.Fatal(e)
				}
				for j := 0; j < 20; j++ {
					i.RunFunc(name, n)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					got, e := i.RunFunc(name, n)
					if e != nil || got != want {
						b.Fatal(got, e, want)
					}
				}
			})
		}
		b.Run("Load/"+m.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ctx := NewContext(m.mode)
				ctx.SetLeastCallForEnablePool(0)
				i, e := ctx.LoadInterp("guard.go", src)
				if e != nil {
					b.Fatal(e)
				}
				i.UnsafeRelease()
			}
		})
	}
}

// Memo interpreter tests.

func loadMainMemo(t testing.TB, source []byte) *Interp {
	t.Helper()
	i, err := NewContext(0).LoadInterp("memo.go", source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	return i
}

func TestInterpreterMemoConcurrent(t *testing.T) {
	var interps []*Interp
	for j := 0; j < 4; j++ {
		interps = append(interps, loadMainMemo(t, []byte(`package main
func f(n int) int {if n<2{return n};return f(n-1)+f(n-2)}
`)))
	}
	var wg sync.WaitGroup
	for _, i := range interps {
		wg.Add(1)
		go func(i *Interp) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				v, err := i.RunFunc("f", 20)
				if err != nil || v != 6765 {
					t.Errorf("%v %v", v, err)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestInterpreterMemoInput40(t *testing.T) {
	for _, name := range []string{"fibish", "fibish_closure", "fibish_float32", "fibish_float64"} {
		src, err := os.ReadFile("testdata/fibish/" + name + ".go")
		if err != nil {
			t.Fatal(err)
		}
		entry := "f"
		if name == "fibish_closure" {
			src = append(src, []byte("\nfunc runMemoInput(n int) (int, int) { return f(n, f) }\n")...)
			entry = "runMemoInput"
		}
		i := loadMainMemo(t, src)
		var x Value = 40
		var want Value = Tuple{39088169, 126491972}
		if name == "fibish_float32" {
			x = float32(40)
			want = Tuple{float32(39088168), float32(126491968)}
		}
		if name == "fibish_float64" {
			x = float64(40)
			want = Tuple{float64(39088169), float64(126491972)}
		}
		start := time.Now()
		v, err := i.RunFunc(entry, x)
		elapsed := time.Since(start)
		if err != nil || !reflect.DeepEqual(v, want) {
			t.Fatal(name, v, err)
		}
		t.Logf("%s ordinary interpreter f(40): %s (load excluded)", name, elapsed)
	}
}

func TestInterpreterReceiverConcurrent(t *testing.T) {
	var interps []*Interp
	for j := 0; j < 4; j++ {
		interps = append(interps, loadMainMemo(t, []byte(`package main
type S struct{v int}
func(p *S) f(n int)int{if n<2{return n+p.v};return p.f(n-1)+p.f(n-2)}
func run(n int)int{return (&S{}).f(n)}
 `)))
	}
	var wg sync.WaitGroup
	for _, i := range interps {
		wg.Add(1)
		go func(i *Interp) {
			defer wg.Done()
			for n := 0; n < 10; n++ {
				v, err := i.RunFunc("run", 16)
				if err != nil || v != 987 {
					t.Errorf("%v %v", v, err)
				}
			}
		}(i)
	}
	wg.Wait()
}

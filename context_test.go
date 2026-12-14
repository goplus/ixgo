package ixgo

import (
	"bytes"
	"context"
	"errors"
	"flag"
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
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/goplus/ixgo/alias"
	"github.com/goplus/ixgo/internal/unsaferewrite"
	"github.com/goplus/reflectx"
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

	oldTestProcessor := testProcessor
	testProcessor = invokingTestProcessor{}
	t.Cleanup(func() { testProcessor = oldTestProcessor })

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

func loadTestCompiler(ctx *Context, filename string, src interface{}) (*Compiler, *Interp, error) {
	pkg, err := ctx.LoadFile(filename, src)
	if err != nil {
		return nil, nil, err
	}
	compiler := NewCompiler(ctx, pkg)
	compiler.keepCompileRecords = true
	i, err := compiler.NewInterp()
	return compiler, i, err
}

func loadTestSource(ctx *Context, filename string, src interface{}) (*ssa.Package, *Interp, error) {
	c, i, err := loadTestCompiler(ctx, filename, src)
	if c == nil {
		return nil, i, err
	}
	return c.MainPkg(), i, err
}

// testCompile finds the original compile record for a function in this fixture.
func (c *Compiler) testCompile(p *function) *compileFunction {
	for _, record := range c.funcs {
		if record != nil && record.fn == p {
			return record
		}
	}
	return nil
}

// testMainFunc finds a compiled top-level function in package main fixtures.
func testMainFunc(i *Interp, name string) *function {
	return i.entries[name].fn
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
	_ = deref(types.NewPointer(types.Typ[types.Int]))
	_ = deref(types.Typ[types.Int])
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

func TestPanicFuncRewritesUncaughtError(t *testing.T) {
	ctx := NewContext(0)
	want := errors.New("rewritten panic")
	ctx.SetPanic(func(info *PanicInfo) {
		info.Error = want
	})
	i, err := ctx.LoadInterp("panic_rewrite.go", `package main
func Run(host func()) { host() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if _, err := i.RunFunc("Run", func() { panic("host failure") }); err != want {
		t.Fatalf("RunFunc error = %v; want %v", err, want)
	}
}

func TestSetPanicAndDebugRun(t *testing.T) {
	ctx := NewContext(0)
	ctx.SetPanic(func(info *PanicInfo) {
		_ = info.Error
		_ = info.Position()
	})
	if _, err := ctx.RunFile("main.go", `package main
func main() { panic(1) }
`, nil); err == nil {
		t.Fatal("expected panic")
	}

	ctx = NewContext(0)
	var hit bool
	ctx.SetDebug(func(info *DebugInfo) {
		hit = true
		info.Position()
		info.AsVar()
		info.AsFunc()
	})
	if _, err := ctx.RunFile("main.go", `package main
func main() {
	x := 1
	println(x)
}
`, nil); err != nil {
		t.Fatal(err)
	}
	if !hit {
		t.Fatal("debug callback not invoked")
	}
}

func TestSetFuncHook(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		want      []string
		wantPanic bool
		wantCode  int
	}{
		{
			name: "repeated_calls",
			source: `package main
func helper() int { return 1 }
func main() { _ = helper(); _ = helper() }`,
			want: []string{"entry:main", "entry:helper", "leave:helper", "entry:helper", "leave:helper", "leave:main"},
		},
		{
			name: "normal_defer",
			source: `package main
func cleanup() {}
func helper() int { defer cleanup(); return 42 }
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{"entry:main", "entry:helper", "entry:cleanup", "leave:cleanup", "leave:helper", "leave:main"},
		},
		{
			name: "named_result_with_range_defer",
			source: `package main
func each(yield func(int) bool) { yield(2) }
func helper() (n int) {
 for v := range each { defer func() { n += v }() }
 return 40
}
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{
				"entry:main", "entry:helper", "entry:each", "entry:helper$1",
				"leave:helper$1", "leave:each", "entry:helper$1$1", "leave:helper$1$1",
				"leave:helper", "leave:main",
			},
		},
		{
			name: "panic_without_user_defer",
			source: `package main
func helper() { panic("boom") }
func main() { helper() }`,
			want:      []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "panic_with_defers",
			source: `package main
func first() {}
func second() {}
func helper() { defer first(); defer second(); panic("boom") }
func main() { helper() }`,
			want: []string{
				"entry:main", "entry:helper", "entry:second", "leave:second",
				"entry:first", "leave:first", "leave:helper", "leave:main",
			},
			wantPanic: true,
		},
		{
			name: "recovered_in_caller",
			source: `package main
func helper() { panic("boom") }
func main() { defer func() { recover() }(); helper() }`,
			want: []string{
				"entry:main", "entry:helper", "leave:helper",
				"entry:main$1", "leave:main$1", "leave:main",
			},
		},
		{
			name: "runtime_panic",
			source: `package main
func helper(n int) int { return 42 / n }
func main() { _ = helper(0) }`,
			want:      []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "recovered_named_result",
			source: `package main
func helper() (n int) {
 defer func() { recover(); n = 42 }()
 panic("boom")
}
func main() { if helper() != 42 { panic("result") } }`,
			want: []string{"entry:main", "entry:helper", "entry:helper$1", "leave:helper$1", "leave:helper", "leave:main"},
		},
		{
			name: "panic_in_user_defer",
			source: `package main
func cleanup() { panic("boom") }
func helper() { defer cleanup() }
func main() { helper() }`,
			want:      []string{"entry:main", "entry:helper", "entry:cleanup", "leave:cleanup", "leave:helper", "leave:main"},
			wantPanic: true,
		},
		{
			name: "recursive",
			source: `package main
func helper(n int) { if n > 0 { helper(n-1) } }
func main() { helper(1) }`,
			want: []string{"entry:main", "entry:helper", "entry:helper", "leave:helper", "leave:helper", "leave:main"},
		},
		{
			name: "goexit_main",
			source: `package main
import "runtime"
func cleanup() {}
func main() { defer cleanup(); runtime.Goexit() }`,
			want:      []string{"entry:main", "entry:cleanup", "leave:cleanup", "leave:main"},
			wantPanic: true,
		},
		{
			name: "os_exit",
			source: `package main
import "os"
func helper() { os.Exit(7) }
func main() { helper() }`,
			want:     []string{"entry:main", "entry:helper", "leave:helper", "leave:main"},
			wantCode: 7,
		},
	}
	for _, mode := range []struct {
		name string
		mode Mode
	}{
		{"default", 0},
		{"cached", EnableCachedReg},
	} {
		for _, tt := range tests {
			t.Run(mode.name+"/"+tt.name, func(t *testing.T) {
				ctx := NewContext(mode.mode)
				var events []string
				record := func(event string, info *FuncInfo) {
					if info.Function == nil || info.Frame == nil {
						t.Fatalf("%s callback received incomplete FuncInfo", event)
					}
					_ = info.Position()
					if info.Name() != "init" {
						events = append(events, event+":"+info.Name())
					}
				}
				ctx.SetFuncHook(func(info *FuncInfo) { record("entry", info) }, func(info *FuncInfo) { record("leave", info) })
				code, err := ctx.RunFile("main.go", tt.source, nil)
				if (err != nil) != tt.wantPanic {
					t.Fatalf("RunFile error = %v, want panic = %v", err, tt.wantPanic)
				}
				if !tt.wantPanic && code != tt.wantCode {
					t.Fatalf("exit code = %d, want %d", code, tt.wantCode)
				}
				if !reflect.DeepEqual(events, tt.want) {
					t.Fatalf("events = %v, want %v", events, tt.want)
				}
			})
		}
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

func TestCallExternalAndRelease(t *testing.T) {
	_, _, interp := loadMain(t, `package main
func main() {}
`)
	fr := &frame{pfn: &function{Interp: interp}, block: -1}
	toUpper := func(s string) string { return s + "!" }
	if v := interp.callExternal(fr, reflect.ValueOf(toUpper), []value{"ab"}, nil); v != "ab!" {
		t.Fatal("callExternal", v)
	}
	nop := func() {}
	if v := interp.callExternal(fr, reflect.ValueOf(nop), nil, nil); v != nil {
		t.Fatal("callExternal void")
	}
	pair := func(a, b int) (int, int) { return a, b }
	if v := interp.callExternal(fr, reflect.ValueOf(pair), []value{1, 2}, nil); len(v.(tuple)) != 2 {
		t.Fatal("callExternal tuple")
	}
	variadic := func(a string, rest ...int) int { return len(rest) }
	if v := interp.callExternal(fr, reflect.ValueOf(variadic), []value{"x", []int{1, 2}}, nil); v != 2 {
		t.Fatal("callExternal variadic", v)
	}
	ptrfn := func(p *int) int {
		if p == nil {
			return -1
		}
		return *p
	}
	if v := interp.callExternal(fr, reflect.ValueOf(ptrfn), []value{nil}, nil); v != -1 {
		t.Fatal("callExternal nil arg")
	}
	interp.callExternalDiscardsResult(fr, reflect.ValueOf(nop), nil, nil)
	interp.callExternalDiscardsResult(fr, reflect.ValueOf(ptrfn), []value{nil}, nil)
	interp.callExternalDiscardsResult(fr, reflect.ValueOf(variadic), []value{"x", []int{1}}, nil)
	interp.UnsafeRelease()
	ResetAllIcall()
	_, _, _ = IcallStat()
	_ = IcallCached()
}

func TestCallerFramesOnPanic(t *testing.T) {
	ctx := NewContext(0)
	ctx.SetPanic(func(info *PanicInfo) {
		_ = info.CallerFrames()
		debugPrintStack(info.Frame)
	})
	_, _ = ctx.RunFile("main.go", `package main
func main() { panic("boom") }
`, nil)
}

func TestLoadTestPackageXTestAndMain(t *testing.T) {
	old := testProcessor
	testProcessor = invokingTestProcessor{}
	t.Cleanup(func() { testProcessor = old })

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

func TestPackageMergeAndEqualValue(t *testing.T) {
	p := &Package{
		Interfaces:    map[string]reflect.Type{},
		NamedTypes:    map[string]reflect.Type{},
		Vars:          map[string]reflect.Value{},
		Funcs:         map[string]reflect.Value{},
		UntypedConsts: map[string]UntypedConst{},
	}
	p.merge(&Package{
		Interfaces:    map[string]reflect.Type{"E": reflect.TypeOf((*error)(nil)).Elem()},
		NamedTypes:    map[string]reflect.Type{"N": reflect.TypeOf(0)},
		Vars:          map[string]reflect.Value{"v": reflect.ValueOf(1)},
		Funcs:         map[string]reflect.Value{"f": reflect.ValueOf(func() {})},
		UntypedConsts: map[string]UntypedConst{"c": {Typ: "int", Value: constant.MakeInt64(1)}},
		Alias:         map[string]alias.Type{},
		Import:        func(fset *token.FileSet, pkgs map[string]*types.Package) (*types.Package, error) { return nil, nil },
	})
	if p.Import == nil {
		t.Fatal("merge Import")
	}

	ch := make(chan int)
	both := (chan int)(ch)
	send := (chan<- int)(ch)
	if !equalValue(reflect.ValueOf(both), reflect.ValueOf(send)) {
		t.Fatal("equalValue chan convert")
	}
	if !equalValue(reflect.ValueOf(send), reflect.ValueOf(both)) {
		t.Fatal("equalValue chan convert 2")
	}
}

func TestMoreUnopXorAndPrint(t *testing.T) {
	_ = unop(&ssa.UnOp{Op: token.XOR}, uint(0))
	_ = unop(&ssa.UnOp{Op: token.XOR}, uint16(0))
	_ = unop(&ssa.UnOp{Op: token.XOR}, uint32(0))
	_ = unop(&ssa.UnOp{Op: token.XOR}, uint64(0))
	_ = unop(&ssa.UnOp{Op: token.XOR}, uintptr(0))
	_ = unop(&ssa.UnOp{Op: token.XOR}, namedUint(0))
	mustPanic(t, func() { unop(&ssa.UnOp{Op: token.XOR}, 1.0) })
	type namedBool bool
	_ = unop(&ssa.UnOp{Op: token.NOT}, namedBool(true))

	var buf bytes.Buffer
	type namedF32 float32
	type namedC64 complex64
	writeany(&buf, namedF32(1.5))
	writeany(&buf, namedC64(1+2i))
	writevalue(&buf, namedF32(1.5), true)
	writevalue(&buf, namedC64(1+2i), true)
	writevalue(&buf, namedString("s"), true)
	writeany(&buf, struct{ A int }{1})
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

func TestBuiltinOffsetofFallbackError(t *testing.T) {
	const source = `package main
import "unsafe"
type S[T any] struct { Value T }
func f[T any](p *S[T]) uintptr { return unsafe.Offsetof(p.Value) }
func main() {}
`
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("fallback.go", source)
	if err != nil {
		t.Fatal(err)
	}
	interp, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	var builtin *ssa.Builtin
	var call *ssa.Call
	var fn *ssa.Function
	var walk func(*ssa.Function)
	walk = func(candidate *ssa.Function) {
		if candidate == nil || builtin != nil {
			return
		}
		for _, block := range candidate.Blocks {
			for _, instr := range block.Instrs {
				if c, ok := instr.(*ssa.Call); ok && c.Common().Value != nil {
					if b, ok := c.Common().Value.(*ssa.Builtin); ok && b.Name() == "Offsetof" {
						builtin, call, fn = b, c, candidate
						return
					}
				}
			}
		}
		for _, anon := range candidate.AnonFuncs {
			walk(anon)
		}
	}
	for _, member := range pkg.Members {
		if candidate, ok := member.(*ssa.Function); ok {
			walk(candidate)
		}
	}
	if builtin == nil {
		t.Fatal("missing Offsetof builtin")
	}
	// Force the legacy one-argument decoder; frontend-rewritten calls use the
	// multi-argument protocol in ordinary execution.
	if got := lowerBuiltin(interp, ctx, builtin, call.Common().Args[:1], 0, nil, call.Pos()); got == nil {
		t.Fatal("missing fallback instruction")
	}
	_ = fn
}

func TestCallBuiltinLegacy(t *testing.T) {
	src := `package main
import "unsafe"
func main() {
	_ = len("hi")
	_ = cap([]int{1})
	_ = append([]int{1}, 2)
	_ = copy([]int{0}, []int{1})
	delete(map[int]int{1: 1}, 1)
	ch := make(chan int)
	close(ch)
	_ = real(1 + 2i)
	_ = imag(1 + 2i)
	_ = complex(1.0, 2.0)
	_ = unsafe.Add(unsafe.Pointer(new(int)), 0)
	_ = unsafe.Slice(new(int), 1)
	_ = unsafe.SliceData([]int{1})
	b := []byte("ab")
	_ = unsafe.String(&b[0], 2)
	_ = unsafe.StringData("ab")
	print(1)
	println(1)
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
	builtins := map[string]*ssa.Builtin{}
	var walk func(fn *ssa.Function)
	walk = func(fn *ssa.Function) {
		if fn == nil {
			return
		}
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				call, ok := instr.(interface{ Common() *ssa.CallCommon })
				if !ok {
					continue
				}
				if bu, ok := call.Common().Value.(*ssa.Builtin); ok {
					builtins[bu.Name()] = bu
				}
			}
		}
		for _, anon := range fn.AnonFuncs {
			walk(anon)
		}
	}
	for _, m := range pkg.Members {
		if fn, ok := m.(*ssa.Function); ok {
			walk(fn)
		}
	}
	fr := &frame{pfn: &function{Interp: interp}, block: -1}
	maybe := func(name string) *ssa.Builtin { return builtins[name] }
	p := new(int)
	if b := maybe("len"); b != nil {
		if v := interp.callBuiltin(fr, b, []value{"hi"}, nil); v != 2 {
			t.Fatal("len", v)
		}
		mustPanic(t, func() { interp.callBuiltinDiscardsResult(fr, b, []value{"x"}, nil) })
	}
	if b := maybe("cap"); b != nil {
		if v := interp.callBuiltin(fr, b, []value{[]int{1, 2, 3}}, nil); v != 3 {
			t.Fatal("cap", v)
		}
	}
	if b := maybe("append"); b != nil {
		if v := interp.callBuiltin(fr, b, []value{[]int{1}}, nil); len(v.([]int)) != 1 {
			t.Fatal("append one")
		}
		if v := interp.callBuiltin(fr, b, []value{[]int{1}, []int{2}}, nil); len(v.([]int)) != 2 {
			t.Fatal("append")
		}
		if v := interp.callBuiltin(fr, b, []value{[]byte{}, "ab"}, nil); string(v.([]byte)) != "ab" {
			t.Fatal("append bytes")
		}
	}
	if b := maybe("copy"); b != nil {
		if v := interp.callBuiltin(fr, b, []value{[]int{0, 0}, []int{1, 2}}, nil); v != 2 {
			t.Fatal("copy")
		}
		interp.callBuiltinDiscardsResult(fr, b, []value{[]int{0}, []int{1}}, nil)
	}
	if b := maybe("close"); b != nil {
		interp.callBuiltin(fr, b, []value{make(chan int)}, nil)
		interp.callBuiltinDiscardsResult(fr, b, []value{make(chan int)}, nil)
	}
	if b := maybe("delete"); b != nil {
		m := map[int]int{1: 2}
		interp.callBuiltin(fr, b, []value{m, 1}, nil)
		interp.callBuiltinDiscardsResult(fr, b, []value{map[int]int{1: 1}, 1}, nil)
	}
	if b := maybe("real"); b != nil {
		interp.callBuiltin(fr, b, []value{1 + 2i}, nil)
		interp.callBuiltin(fr, b, []value{complex64(3 + 4i)}, nil)
	}
	if b := maybe("imag"); b != nil {
		interp.callBuiltin(fr, b, []value{complex64(1 + 2i)}, nil)
	}
	if b := maybe("complex"); b != nil {
		interp.callBuiltin(fr, b, []value{1.0, 2.0}, nil)
		interp.callBuiltin(fr, b, []value{float32(1), float32(2)}, nil)
	}
	if b := maybe("Add"); b != nil {
		interp.callBuiltin(fr, b, []value{unsafe.Pointer(p), 0}, nil)
	}
	if b := maybe("Slice"); b != nil {
		interp.callBuiltin(fr, b, []value{p, 1}, nil)
		interp.callBuiltin(fr, b, []value{(*int)(nil), 0}, nil)
	}
	if b := maybe("SliceData"); b != nil {
		interp.callBuiltin(fr, b, []value{[]int{1}}, nil)
		interp.callBuiltin(fr, b, []value{[]int{}}, nil)
		interp.callBuiltin(fr, b, []value{[]int(nil)}, nil)
	}
	if b := maybe("String"); b != nil {
		bs := []byte("hi")
		interp.callBuiltin(fr, b, []value{&bs[0], 2}, nil)
		interp.callBuiltin(fr, b, []value{(*byte)(nil), 0}, nil)
	}
	if b := maybe("StringData"); b != nil {
		interp.callBuiltin(fr, b, []value{"hi"}, nil)
	}
	if b := maybe("print"); b != nil {
		interp.callBuiltin(fr, b, []value{1, "x"}, nil)
		interp.callBuiltinDiscardsResult(fr, b, []value{"x"}, nil)
	}
	if b := maybe("println"); b != nil {
		interp.callBuiltin(fr, b, []value{1, "x"}, nil)
		interp.callBuiltinDiscardsResult(fr, b, []value{"x"}, nil)
	}
	if b := maybe("ssa:wrapnilchk"); b != nil {
		interp.callBuiltin(fr, b, []value{p, "T", "M"}, nil)
		interp.callBuiltinDiscardsResult(fr, b, []value{p, "T", "M"}, nil)
		mustPanic(t, func() { interp.callBuiltin(fr, b, []value{(*int)(nil), "main.T", "M"}, nil) })
		mustPanic(t, func() { interp.callBuiltin(fr, b, []value{(*int)(nil), "T", "M"}, nil) })
		mustPanic(t, func() { interp.callBuiltinDiscardsResult(fr, b, []value{(*int)(nil), "T", "M"}, nil) })
	}
	if b := maybe("recover"); b != nil {
		interp.callBuiltinDiscardsResult(fr, b, nil, nil)
		interp.callBuiltin(fr, b, nil, nil)
	}
	if b := maybe("panic"); b != nil {
		mustPanic(t, func() { interp.callBuiltin(fr, b, []value{1}, nil) })
	}
	if len(builtins) == 0 {
		t.Fatal("no builtins found")
	}
}

// Exercise both generic builtin dispatchers in addition to the compiled
// instruction and deferred-call paths covered by TestMapNilInterfaces.
func TestDeleteNilKeyBuiltinDispatch(t *testing.T) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
func remove(m map[any]int) { delete(m, nil) }
func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	var builtin *ssa.Builtin
findDelete:
	for _, block := range pkg.Func("remove").Blocks {
		for _, instr := range block.Instrs {
			if call, ok := instr.(*ssa.Call); ok {
				if candidate, ok := call.Common().Value.(*ssa.Builtin); ok && candidate.Name() == "delete" {
					builtin = candidate
					break findDelete
				}
			}
		}
	}
	if builtin == nil {
		t.Fatal("delete builtin not found")
	}
	// delete uses only the evaluated args, so an empty interpreter and nil
	// frame and SSA args suffice.
	inter := &Interp{}
	for _, discard := range []bool{false, true} {
		m := map[any]int{nil: 1, "keep": 2}
		args := []value{m, nil}
		if discard {
			inter.callBuiltinDiscardsResult(nil, builtin, args, nil)
		} else {
			inter.callBuiltin(nil, builtin, args, nil)
		}
		if len(m) != 1 || m["keep"] != 2 {
			t.Fatalf("discard=%v: delete result = %v", discard, m)
		}
	}
}

func TestDeferStackHead(t *testing.T) {
	var d *_defer
	head := &d

	got, ok := deferStackHead(head)
	if !ok || got != head {
		t.Fatalf("**_defer: got %v ok=%v", got, ok)
	}
	if _, ok := deferStackHead((**_defer)(nil)); ok {
		t.Fatal("nil **_defer")
	}

	got, ok = deferStackHead(unsafe.Pointer(head))
	if !ok || got != head {
		t.Fatalf("unsafe.Pointer: got %v ok=%v", got, ok)
	}
	if _, ok := deferStackHead(unsafe.Pointer(nil)); ok {
		t.Fatal("nil unsafe.Pointer")
	}
	if _, ok := deferStackHead(nil); ok {
		t.Fatal("nil token")
	}

	type namedDeferStack unsafe.Pointer
	got, ok = deferStackHead(namedDeferStack(unsafe.Pointer(head)))
	if !ok || got != head {
		t.Fatalf("named unsafe.Pointer: got %v ok=%v", got, ok)
	}
	if _, ok := deferStackHead(namedDeferStack(nil)); ok {
		t.Fatal("nil named unsafe.Pointer")
	}
	if _, ok := deferStackHead(0); ok {
		t.Fatal("int token")
	}
}

func TestUnsafeReleaseFindMethodAndChanRecv(t *testing.T) {
	src := `package main
type T struct{}
func (T) M() int { return 1 }
var ch = make(chan int, 1)
func init() { ch <- 7 }
func main() {
	x := <-ch
	close(ch)
	y, ok := <-ch
	if x != 7 || ok {
		panic("chan")
	}
	_ = y
	_ = T{}.M()
}
`
	_, pkg, interp := loadMain(t, src)
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	if _, err := interp.RunFunc("main"); err != nil {
		t.Fatal(err)
	}
	obj := pkg.Pkg.Scope().Lookup("T")
	named := obj.Type().(*types.Named)
	fn := named.Method(0)
	mtyp := interp.toType(fn.Type())
	call := interp.FindMethod(mtyp, fn)
	typ, ok := interp.GetSymbol("T")
	if !ok {
		t.Fatal("GetSymbol T")
	}
	out := call([]reflect.Value{reflect.New(typ.(reflect.Type)).Elem()})
	if len(out) != 1 || out[0].Int() != 1 {
		t.Fatal("FindMethod", out)
	}
	mustPanic(t, func() {
		interp.FindMethod(mtyp, types.NewFunc(0, pkg.Pkg, "Missing", types.NewSignatureType(
			types.NewVar(0, pkg.Pkg, "r", obj.Type()), nil, nil, nil, nil, false)))
	})
	_ = interp.IcallAlloc()
	for _, pfn := range interp.funcs {
		_ = pfn.PosForPC(0)
		_ = pfn.PositionForPC(0)
		pfn.UnsafeRelease()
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

func TestPanicInfoFileSet(t *testing.T) {
	if (*PanicInfo)(nil).FileSet() != nil || (&PanicInfo{}).FileSet() != nil {
		t.Fatal("expected no file set for empty panic metadata")
	}
	ctx := NewContext(DisableMemo)
	var decl token.Position
	ctx.SetPanic(func(info *PanicInfo) {
		fn, fs := info.Parent(), info.FileSet()
		if _, ok := fn.(functionInfo); !ok {
			t.Errorf("Parent() type = %T, want executable function metadata", fn)
			return
		}
		if fs != ctx.FileSet {
			t.Error("expected the context file set")
			return
		}
		decl = fs.Position(fn.Pos())
	})
	i, err := ctx.LoadInterp("panic_fileset.go", "package main\nfunc Run() { panic(\"boom\") }")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if _, err := i.RunFunc("Run"); err == nil {
		t.Fatal("expected panic")
	}
	if decl.Filename != "panic_fileset.go" || decl.Line != 2 {
		t.Fatalf("function declaration = %v, want panic_fileset.go:2", decl)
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

// Runtime lookups must remain independent of the compiler's member table.
func TestNamedBindingsIndependentOfMembers(t *testing.T) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("bindings.go", `package main
 type number = int
 const base = 40
 var offset = 1
 func add(x number) number { return base + offset + x }`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	pkg.Members = nil
	ctx.FileSet = token.NewFileSet()
	if i.sourceFileSet() != pkg.Prog.Fset {
		t.Fatal("lost program file set")
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	v, ok := i.GetSymbol("offset")
	if !ok {
		t.Fatal("missing offset")
	}
	*v.(*int) = 2
	c, ok := i.GetSymbol("base")
	if !ok || constant.Val(c.(constant.Value)) != int64(40) {
		t.Fatalf("base: %v, %t", c, ok)
	}
	typ, ok := i.GetSymbol("number")
	if !ok || typ.(reflect.Type).String() != "int" {
		t.Fatalf("number: %v, %t", typ, ok)
	}
	f, ok := i.GetSymbol("add")
	if !ok || f.(func(int) int)(0) != 42 {
		t.Fatal("invalid add binding")
	}
	if got, err := i.RunFunc("add", 1); err != nil || got != 43 {
		t.Fatalf("add: %v, %v", got, err)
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

func TestCompilerSingleUseAndCleanup(t *testing.T) {
	for _, fail := range []bool{false, true} {
		ctx := NewContext(SupportMultipleInterp)
		src := `package main; var V int; const C = 1; type T int; func F() int { return C }`
		if fail {
			src += `; func Missing()`
		}
		pkg, err := ctx.LoadFile("lifetime.go", src)
		if err != nil {
			t.Fatal(err)
		}
		c := NewCompiler(ctx, pkg)
		i, err := c.NewInterp()
		if (err != nil) != fail || i == nil {
			t.Fatalf("first NewInterp: %v, %v", i, err)
		}
		defer i.UnsafeRelease()
		if i.record.Context == nil || i.record.Context == reflectx.Default {
			t.Fatal("interpreter did not receive an independent reflection context")
		}
		if c.funcs != nil || c.freeFuncs != nil {
			t.Fatal("compiler retained lowering records")
		}
		if m, ok := c.GetSymbol("F"); !ok || m != pkg.Func("F") {
			t.Fatalf("retained source lookup = %v, %t", m, ok)
		}
		if next, err := c.NewInterp(); next != nil || err == nil {
			t.Fatalf("second NewInterp: %v, %v", next, err)
		}
		if err := c.CompileInto(i, nil); err == nil {
			t.Fatal("CompileInto accepted a used compiler")
		}
		if fail {
			for _, name := range []string{"V", "C", "T", "F"} {
				if v, ok := i.GetSymbol(name); v != nil || ok {
					t.Fatalf("GetSymbol(%q) = %v, %t", name, v, ok)
				}
			}
		} else if v, err := i.RunFunc("F"); v != 1 || err != nil {
			t.Fatalf("F after rejected reuse = %v, %v", v, err)
		}
	}
}

func TestCompileIntoReflectContext(t *testing.T) {
	for _, tt := range []struct {
		name string
		mode Mode
	}{
		{"default", 0},
		{"multiple", SupportMultipleInterp},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// As on main, the effective interpreter config controls initial context selection.
			ctx := NewContext(tt.mode ^ SupportMultipleInterp)
			pkg, err := ctx.LoadFile("compile_into_context.go", `package main; func F() int { return 1 }`)
			if err != nil {
				t.Fatal(err)
			}
			config := InterpConfig{Mode: tt.mode}
			i, err := NewCompiler(ctx, pkg).NewInterpWithConfig(config)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			previous := i.record.Context
			if err := NewCompiler(ctx, pkg).CompileInto(i, nil); err != nil {
				t.Fatal(err)
			}
			current := i.record.Context
			if tt.mode == SupportMultipleInterp {
				if current == nil || current != previous || current == reflectx.Default {
					t.Fatal("CompileInto should retain the private reflection context")
				}
			} else if previous != reflectx.Default || current != reflectx.Default {
				t.Fatal("CompileInto should use the default reflection context")
			}
			if got, err := i.RunFunc("F"); got != 1 || err != nil {
				t.Fatalf("F = %v, %v; want 1, nil", got, err)
			}
		})
	}
}

func TestCompileIntoPreservesIcallSlots(t *testing.T) {
	if capacity, _, _ := IcallStat(); capacity == 0 {
		t.Skip("no icall pool")
	}
	for _, tt := range []struct {
		name string
		mode Mode
	}{
		{"default", 0},
		{"multiple", SupportMultipleInterp},
	} {
		t.Run(tt.name, func(t *testing.T) {
			testCompileIntoPreservesIcallSlots(t, tt.mode)
		})
	}
}

func testCompileIntoPreservesIcallSlots(t *testing.T, mode Mode) {
	t.Helper()
	ctx := NewContext(mode)
	pkg, err := ctx.LoadFile("original.go", `package main
	type Value struct{ n int }
	func (v *Value) Get() int { return v.n }
	func New() any { return &Value{n: 42} }
	`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewCompiler(ctx, pkg).NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	old := i.record
	if mode == SupportMultipleInterp {
		defer old.ResetContext()
	}
	v, err := i.RunFunc("New")
	if err != nil {
		t.Fatal(err)
	}
	get := v.(interface{ Get() int }).Get
	if got := get(); got != 42 {
		t.Fatalf("Get before recompiling = %d; want 42", got)
	}
	slots := i.IcallAlloc()
	if mode == SupportMultipleInterp && slots == 0 {
		t.Fatal("expected private icall slots")
	}

	_, allocated, _ := IcallStat()
	if allocated == 0 {
		t.Fatal("expected an allocated icall slot")
	}

	next := NewContext(mode)
	nextPkg, err := next.LoadFile("replacement.go", `package main; func F() int { return 1 }`)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewCompiler(next, nextPkg).CompileInto(i, nil); err != nil {
		t.Fatal(err)
	}
	if i.record == old {
		t.Fatal("CompileInto should create a fresh type record")
	}
	if got := i.IcallAlloc(); got != slots {
		t.Errorf("IcallAlloc after recompiling = %d; want %d", got, slots)
	}
	if _, got, _ := IcallStat(); got != allocated {
		t.Fatalf("allocated slots after recompiling = %d; want %d", got, allocated)
	}
	if got := get(); got != 42 {
		t.Errorf("Get after recompiling = %d; want 42", got)
	}
	if got, err := i.RunFunc("F"); got != 1 || err != nil {
		t.Errorf("F = %v, %v; want 1, nil", got, err)
	}
	if mode != SupportMultipleInterp {
		return
	}
	_, before, _ := IcallStat()
	i.UnsafeRelease()
	_, after, _ := IcallStat()
	if old.Context.IcallAlloc() != 0 || before-after != slots {
		t.Fatalf("UnsafeRelease returned %d slots, %d still held; want %d returned, 0 held", before-after, old.Context.IcallAlloc(), slots)
	}
}

func TestCompilerSharesRuntimeFunctionIdentity(t *testing.T) {
	c, i, err := loadTestCompiler(NewContext(DisableMemo), "identity.go", `package main
func Run(n int) int { return Counter(1).Step(n) }
type Counter int
func (c Counter) Step(n int) int {
	if n == 0 { return int(c) }
	return c.Step(n-1)+1
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	run := testMainFunc(i, "Run")
	method := c.MainPkg().Pkg.Scope().Lookup("Counter").Type().(*types.Named).Method(0)
	body := i.methods[method]
	if body == nil || body.Interp != i || i.record.Finder != i {
		t.Fatal("runtime retained an unbound method or its compilation finder")
	}
	if findFuncByEntry(i, body.base) != body {
		t.Fatal("PC lookup did not return the reflected method target")
	}
	for _, f := range []*function{run, body} {
		found := false
		for _, inst := range c.testCompile(f).ssaInstrs {
			if call, ok := inst.(*ssa.Call); ok && c.functionBinding(call.Common().StaticCallee()) == body {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s does not share the reflected method target", f.metadata.name)
		}
	}
	if got, err := i.RunFunc("Run", 41); err != nil || got != 42 {
		t.Fatalf("Run = %v, %v", got, err)
	}
	typ, _ := i.GetSymbol("Counter")
	recv := reflect.New(typ.(reflect.Type)).Elem()
	recv.SetInt(1)
	call := i.FindMethod(i.toType(method.Type()), method)
	if got := call([]reflect.Value{recv, reflect.ValueOf(41)})[0].Int(); got != 42 {
		t.Fatalf("reflected call = %d", got)
	}
}

func TestCompilerBindsReflectionOnlyGenericMethod(t *testing.T) {
	c, i, err := loadTestCompiler(NewContext(DisableMemo|SupportMultipleInterp), "reflect_identity.go", `package main
type source[T ~int] struct{ n T }
func (s source[T]) Add(n T) T { return s.n+n }
type Wrapped struct{ source[int] }
func New() any { return Wrapped{source[int]{40}} }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	wrapped := c.MainPkg().Pkg.Scope().Lookup("Wrapped").Type().Underlying().(*types.Struct)
	receiver := wrapped.Field(0).Type().(*types.Named)
	method := receiver.Method(0)
	body := i.methods[method]
	if body == nil || len(body.Instrs) == 0 || c.functionBinding(c.MainPkg().Prog.LookupMethod(receiver, method.Pkg(), method.Name())) != body {
		t.Fatal("reflection-only generic method did not bind its executable body")
	}
	v, err := i.RunFunc("New")
	if err != nil {
		t.Fatal(err)
	}
	rv := reflect.ValueOf(v)
	m, ok := reflectx.MethodByName(rv.Type(), "Add")
	if !ok {
		t.Fatalf("missing promoted Add on %v", rv.Type())
	}
	if got := m.Func.Call([]reflect.Value{rv, reflect.ValueOf(2)})[0].Int(); got != 42 {
		t.Fatalf("promoted Add = %d, want 42", got)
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

func TestFindMethodResolvesEquivalentDeclaration(t *testing.T) {
	ctx := NewContext(SupportMultipleInterp)
	pkg, err := ctx.LoadFile("method.go", `package main
 type T int
 func (t T) Add(n int) int { return int(t)+n }
 `)
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewInterp(ctx, pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	typ, ok := i.GetSymbol("T")
	if !ok {
		t.Fatal("missing T")
	}
	m := pkg.Pkg.Scope().Lookup("T").Type().(*types.Named).Method(0)
	sig := m.Type().(*types.Signature)
	// A caller can construct a method descriptor from the receiver, package and name.
	query := types.NewFunc(m.Pos(), m.Pkg(), m.Name(), sig)
	v := reflect.New(typ.(reflect.Type)).Elem()
	v.SetInt(40)
	t.Run("concurrent first lookup", func(t *testing.T) {
		for n := 0; n < 8; n++ {
			t.Run(fmt.Sprint(n), func(t *testing.T) {
				t.Parallel()
				if i.FindMethod(reflect.TypeFor[func(int) int](), query) == nil {
					t.Fatal("missing equivalent method")
				}
			})
		}
	})
	call := i.FindMethod(reflect.TypeFor[func(int) int](), query)
	if got := call([]reflect.Value{v, reflect.ValueOf(2)})[0].Int(); got != 42 {
		t.Fatalf("Add = %d, want 42", got)
	}
}

func TestStackSingleArgMethodReusesCallerFrame(t *testing.T) {
	ctx := NewContext(DisableMemo | SupportMultipleInterp)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("invoke_cache.go", `package main
type T int
func (t T) Add(n int) int { return int(t) + n }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	typ, _ := i.GetSymbol("T")
	fn, ok := i.findMethod(typ.(reflect.Type), "Add")
	if !ok || !fn.frameCacheSafe {
		t.Fatal("expected a cacheable interpreted method")
	}
	v := reflect.New(typ.(reflect.Type)).Elem()
	v.SetInt(40)
	caller := &frame{pfn: &function{}, stack: []value{v.Interface(), 2, nil, nil}}
	caller.pfn.childFrameReg = 3
	run := bindSingleArgMethod(fn, 0, 1, 2)
	run(caller)
	spare, ok := caller.stack[3].(*frame)
	if !ok || caller.callee != nil || caller.stack[2] != 42 {
		t.Fatal("method did not return its result and cache its frame")
	}
	caller.stack[1] = 3
	run(caller)
	if caller.stack[3] != spare || caller.callee != nil || caller.stack[2] != 43 {
		t.Fatal("method did not reuse its cached frame")
	}
}

func TestInterpConfigSnapshot(t *testing.T) {
	ctx := NewContext(SupportMultipleInterp)
	ctx.SetLeastCallForEnablePool(1)
	i, err := ctx.LoadInterp("config.go", `package main
func Fail() { panic("config snapshot") }
func F() int { return 42 }`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()

	ctx.Mode = DisableRecover
	ctx.SetLeastCallForEnablePool(0)
	if _, err := i.RunFunc("Fail"); err == nil || !strings.Contains(err.Error(), "config snapshot") {
		t.Fatalf("RunFunc(Fail) = %v; want recovered panic", err)
	}
	f := testMainFunc(i, "F")
	f.newFrame()
	if f.cached != 0 {
		t.Fatal("frame pool activated before the captured threshold")
	}
	f.newFrame()
	if f.cached == 0 {
		t.Fatal("frame pool did not activate after the captured threshold")
	}
}

func TestInterpConfigHostBindings(t *testing.T) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("configured.go", `package main
type HostType int
func host() int { return 0 }
func Run() int { return host() }`)
	if err != nil {
		t.Fatal(err)
	}
	ctx.RegisterExternal("main.host", func() int { return 42 })
	loader := &countingReflectLoader{Loader: ctx.Loader}
	ctx.Loader = loader
	i, err := NewCompiler(ctx, pkg).NewInterpWithConfig(InterpConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if i.record.Lookup != loader {
		t.Fatal("interpreter did not retain its type loader")
	}
	if loader.lookups == 0 {
		t.Fatal("source compilation did not use its Context loader")
	}
	// Create the probe after compilation so the record cannot have cached it.
	type hostType int
	hostPkg := types.NewPackage("ixgo.test/configured", "configured")
	loader.probe = types.NewNamed(types.NewTypeName(token.NoPos, hostPkg, "hostType", nil), types.Typ[types.Int], nil)
	loader.probeType = reflect.TypeFor[hostType]()
	lookups := loader.lookups
	if got, _ := i.record.ToType(loader.probe); got != loader.probeType {
		t.Fatalf("ToType = %v; want %v", got, loader.probeType)
	}
	if got := loader.lookups - lookups; got != 1 {
		t.Fatalf("runtime loader queries = %d; want 1", got)
	}
	if got, err := i.RunFunc("Run"); got != 42 || err != nil {
		t.Fatalf("Run = %v, %v; want 42", got, err)
	}
}

type countingReflectLoader struct {
	Loader
	lookups   int
	probe     types.Type
	probeType reflect.Type
}

func (l *countingReflectLoader) LookupReflect(typ types.Type) (reflect.Type, bool) {
	l.lookups++
	if l.probe != nil && typ == l.probe {
		return l.probeType, true
	}
	return l.Loader.LookupReflect(typ)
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

func TestFunctionBindingPreservesRecursiveIdentity(t *testing.T) {
	ctx := NewContext(0)
	i, err := ctx.LoadInterp("recursive.go", `package main
func Even(n int) bool {
	if n == 0 { return true }
	return Odd(n-1)
}
func Odd(n int) bool {
	if n == 0 { return false }
	return Even(n-1)
}
func Saved() func(int) bool { return Even }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	result, err := i.RunFunc("Saved")
	if err != nil {
		t.Fatal(err)
	}
	saved := result.(func(int) bool)
	if !saved(8) || saved(9) {
		t.Fatal("unexpected recursive result before CompileInto")
	}

	next := NewContext(0)
	pkg, err := next.LoadFile("replacement.go", `package main; func Even(n int) bool { return false }`)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewCompiler(next, pkg).CompileInto(i, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("Even", 8); got != false || err != nil {
		t.Fatalf("replacement Even(8) = %v, %v", got, err)
	}
	if !saved(8) || saved(9) {
		t.Fatal("saved function lost its recursive bindings after CompileInto")
	}
}

func TestRunInterpRestoresHostArguments(t *testing.T) {
	oldArgs, oldFlags := slices.Clone(os.Args), flag.CommandLine
	ctx := NewContext(0)
	var seen []string
	var flagName string
	ctx.RegisterExternal("main.observe", func() {
		seen, flagName = slices.Clone(os.Args), flag.CommandLine.Name()
	})
	const source = `package main
func observe()
func init() { observe(); panic("init failure") }
func main() {}
`
	for _, runCtx := range []context.Context{nil, context.Background()} {
		i, err := ctx.LoadInterp("main.go", source)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		ctx.RunContext = runCtx
		if code, err := ctx.RunInterp(i, "program", []string{"arg"}); code != 2 || err == nil || !strings.Contains(err.Error(), "init failure") {
			t.Fatalf("RunInterp = %d, %v; want init failure", code, err)
		}
		if !slices.Equal(seen, []string{"program", "arg"}) || (!oldFlags.Parsed() && flagName != "program") {
			t.Fatalf("init observed args %q and flag set %q", seen, flagName)
		}
		if !slices.Equal(os.Args, oldArgs) || flag.CommandLine != oldFlags || i.run.Load() != nil {
			t.Fatal("RunInterp left host or session state installed")
		}
	}
}

func TestRunInterpCancellationReleasesSession(t *testing.T) {
	ctx := NewContext(0)
	runCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx.RunContext = runCtx
	entered, resume := make(chan struct{}), make(chan struct{})
	var first atomic.Bool
	ctx.RegisterExternal("main.wait", func() {
		if first.CompareAndSwap(false, true) {
			close(entered)
			<-resume
		}
	})
	i, err := ctx.LoadInterp("main.go", `package main
func wait()
func main() { wait() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	done := make(chan error, 1)
	go func() {
		_, err := ctx.RunInterp(i, "program", nil)
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		close(resume)
		t.Fatal("main did not start")
	}
	code, concurrentErr := ctx.RunInterp(i, "other", nil)
	cancel()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for atomic.LoadInt32(&i.exited) == 0 {
		select {
		case <-ticker.C:
		case <-deadline.C:
			close(resume)
			<-done
			t.Fatal("cancellation did not abort main")
		}
	}
	close(resume)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("RunInterp error = %v; want context.Canceled", err)
	}
	if code != 2 || concurrentErr == nil || !strings.Contains(concurrentErr.Error(), "already running") {
		t.Fatalf("concurrent RunInterp = %d, %v", code, concurrentErr)
	}
	if i.run.Load() != nil {
		t.Fatal("canceled run left its session installed")
	}
	ctx.RunContext = context.Background()
	if code, err := ctx.RunInterp(i, "again", nil); code != 0 || err != nil {
		t.Fatalf("RunInterp after cancellation = %d, %v", code, err)
	}
}

func TestRunInterpForwardsBackgroundPanic(t *testing.T) {
	i := &Interp{}
	state := &interpRun{panics: make(chan PanicError), done: make(chan struct{})}
	i.run.Store(state)
	defer close(state.done)
	root := &frame{pfn: &function{Interp: i}, block: -1}
	i.startGo(root, func() { panic("background failure") })
	select {
	case err := <-state.panics:
		if err.Value != "background failure" {
			t.Fatalf("forwarded panic = %v", err.Value)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("background panic was not forwarded")
	}
}

func TestTestPkgCommandState(t *testing.T) {
	oldArgs, oldFlags, oldTestInit := os.Args, flag.CommandLine, testInit
	defer func() { os.Args, flag.CommandLine, testInit = oldArgs, oldFlags, oldTestInit }()
	testInit = false
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"first", []string{"first", "-test.v"}},
		{"second", []string{"second"}},
	} {
		ctx := NewContext(0)
		var args []string
		flags := flag.NewFlagSet("host", flag.ContinueOnError)
		flag.CommandLine = flags
		var flagName string
		ctx.RegisterExternal("main.observe", func() {
			args, flagName = slices.Clone(os.Args), flag.CommandLine.Name()
		})
		pkg, err := ctx.LoadFile("main.go", `package main
func observe()
func main() { observe() }
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.TestPkg(pkg, tc.name, []string{"-test.v"}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(args, tc.want) || flagName != tc.name {
			t.Fatalf("%s package observed args %q, flag set %q; want %q, %q", tc.name, args, flagName, tc.want, tc.name)
		}
		if !slices.Equal(os.Args, oldArgs) || flag.CommandLine != flags {
			t.Fatal("TestPkg left host state installed")
		}
	}
}

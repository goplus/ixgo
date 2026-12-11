package ixgo

import (
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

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
	v, ok := i.GetVarAddr("offset")
	if !ok {
		t.Fatal("missing offset")
	}
	*v.(*int) = 2
	c, ok := i.GetConst("base")
	if !ok || constant.Val(c) != int64(40) {
		t.Fatalf("base: %v, %t", c, ok)
	}
	typ, ok := i.GetType("number")
	if !ok || typ.String() != "int" {
		t.Fatalf("number: %v, %t", typ, ok)
	}
	f, ok := i.GetFunc("add")
	if !ok || f.(func(int) int)(0) != 42 {
		t.Fatal("invalid add binding")
	}
	if got, err := i.RunFunc("add", 1); err != nil || got != 43 {
		t.Fatalf("add: %v, %v", got, err)
	}
}

func TestCompilerGetSymbolAmbiguousPackage(t *testing.T) {
	ctx := NewContext(0)
	if m, ok := ctx.NewCompiler(nil).GetSymbol("Value"); m != nil || ok {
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
	c := ctx.NewCompiler(pkg)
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
		rctx := reflectx.NewContext()
		c := NewCompiler(ctx, pkg, rctx)
		i, err := c.NewInterp()
		if (err != nil) != fail || i == nil {
			t.Fatalf("first NewInterp: %v, %v", i, err)
		}
		defer i.UnsafeRelease()
		if i.rctx != rctx {
			t.Fatal("interpreter did not receive the supplied runtime context")
		}
		if c.funcs != nil || c.freeFuncs != nil || c.rctx != nil {
			t.Fatal("compiler retained lowering records or runtime context")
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
			if v, ok := i.GetVarAddr("V"); v != nil || ok {
				t.Fatalf("GetVarAddr = %v, %t", v, ok)
			}
			if v, ok := i.GetConst("C"); v != nil || ok {
				t.Fatalf("GetConst = %v, %t", v, ok)
			}
			if v, ok := i.GetType("T"); v != nil || ok {
				t.Fatalf("GetType = %v, %t", v, ok)
			}
			if v, ok := i.GetFunc("F"); v != nil || ok {
				t.Fatalf("GetFunc = %v, %t", v, ok)
			}
		} else if v, err := i.RunFunc("F"); v != 1 || err != nil {
			t.Fatalf("F after rejected reuse = %v, %v", v, err)
		}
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
	if body == nil || body.Interp != i || i.record.finder != i {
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
	typ, _ := i.GetType("Counter")
	recv := reflect.New(typ).Elem()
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

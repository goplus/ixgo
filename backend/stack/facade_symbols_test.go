//go:build !ixgo_legacy_stack

package stack_test

import (
	"go/constant"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
)

func TestFacadeMainSymbols(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "stack"
	ctx.RegisterExternal("main.host", func() int { return 5 })
	i, err := ctx.LoadInterp("symbols.go", `package main
 const large = 1 << 100
 var value = 1
 type number int
 func (n number) Double() int { return int(n)*2 }
 type Box[T any] struct{ X T }
 type Alias = Box[int]
 func identity[T any](v T) T { return v }
 func add(x int) int {value += x; return value}
 func host() int
 `)
	if err != nil {
		t.Fatal(err)
	}
	lookup := func(name string) any {
		t.Helper()
		v, ok := i.GetSymbol(name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		return v
	}
	p := lookup("value").(*int)
	if *p != 0 {
		t.Fatal(*p)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if *p != 1 {
		t.Fatal(*p)
	}
	*p = 41
	if got := lookup("add").(func(int) int)(1); got != 42 || *p != 42 {
		t.Fatal(got, *p)
	}
	if got := lookup("large").(constant.Value).ExactString(); got != "1267650600228229401496703205376" {
		t.Fatal(got)
	}
	rt := lookup("number").(reflect.Type)
	v := reflect.New(rt).Elem()
	v.SetInt(21)
	if got := v.MethodByName("Double").Call(nil)[0].Int(); got != 42 {
		t.Fatal(got)
	}
	if got := lookup("Alias").(reflect.Type).Field(0).Type; got != reflect.TypeFor[int]() {
		t.Fatal(got)
	}
	if got := lookup("host").(func() int)(); got != 5 {
		t.Fatal(got)
	}
	for _, key := range []string{"Box", "identity", "main.value", "missing", "init$guard"} {
		if v, ok := i.GetSymbol(key); v != nil || ok {
			t.Fatalf("%s = %v,%v", key, v, ok)
		}
	}
}

func TestInspectAliasAndLiveGlobal(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "stack"
	if err := ctx.AddImportFile("example.com/lib", "lib.go", `package lib; var N=6`); err != nil {
		t.Fatal(err)
	}
	r := ixgo.NewRepl(ctx)
	for _, src := range []string{`import other "example.com/lib"`, `var local = other.N`} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{"other.N", "example.com/lib.N"} {
		m, v, ok := r.InspectSymbol(key)
		if !ok || m.Name() != "N" || *v.(*int) != 6 {
			t.Fatalf("%s = %v, %v, %t", key, m, v, ok)
		}
	}
	_, v, ok := r.InspectSymbol("main.local")
	got, found := r.Interp().GetSymbol("local")
	if !ok || !found || v != got {
		t.Fatalf("different bindings: %v, %v", v, got)
	}
	*v.(*int) = 42
	if _, values, err := r.Eval("local"); err != nil || len(values) != 1 || values[0].Value != 42 {
		t.Fatal(values, err)
	}
}

func TestSelectBackendWithBothImported(t *testing.T) {
	ctx := ixgo.NewContext(0)
	const source = `package main; func main() {}`
	if _, err := ctx.RunFile("main.go", source, nil); err == nil {
		t.Fatal("expected ambiguous backend error")
	}
	for _, backend := range []string{"stack", "bytecode"} {
		ctx := ixgo.NewContext(0)
		ctx.Backend = backend
		if _, err := ctx.RunFile("main.go", source, nil); err != nil {
			t.Fatalf("%s: %v", backend, err)
		}
	}
}

func TestREPLSessionKeepsSelectedBackend(t *testing.T) {
	for _, name := range []string{"stack", "bytecode"} {
		t.Run(name, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = name
			r := ixgo.NewRepl(ctx)
			if _, _, err := r.Eval("a := 41"); err != nil {
				t.Fatal(err)
			}
			ctx.Backend = "missing"
			if _, _, err := r.Eval("a++"); err != nil {
				t.Fatal(err)
			}
			if _, values, err := r.Eval("a"); err != nil || len(values) != 1 || values[0].Value != 42 {
				t.Fatalf("existing session = %v, %v; want 42", values, err)
			}
			if _, _, err := ixgo.NewRepl(ctx).Eval("a := 1"); err == nil {
				t.Fatal("new session accepted unregistered backend")
			}
		})
	}
}

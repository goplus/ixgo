package ixgo

import (
	"go/constant"
	"go/token"
	"testing"

	"github.com/goplus/reflectx"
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

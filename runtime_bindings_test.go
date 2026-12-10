package ixgo

import (
	"go/constant"
	"go/token"
	"testing"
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

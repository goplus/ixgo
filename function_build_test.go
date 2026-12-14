package ixgo

import "testing"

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

package bytecode_test

import (
	"bytes"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/pkg/reflect"
)

func TestScopedInstanceNames(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("local.go", `package main
import "reflect"
func one() any { type T[_ any] int; return T[int](0) }
func two() any { type T[_ any] int; return T[int](0) }
func inner[A any]() any { type Local[B any] int; return Local[bool](0) }
func check() bool {
 a,b:=one(),two(); return a!=b && reflect.TypeOf(a).String()=="main.T[int]" && reflect.TypeOf(b).String()=="main.T[int]" && reflect.TypeOf(inner[string]()).String()=="main.Local[string;bool]"
}`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.MarshalBytecode(p)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ixgo.NewContext(0)).Load(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	if err = i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("check"); err != nil || got != true {
		t.Fatalf("check = %v, %v", got, err)
	}
}

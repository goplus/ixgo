//go:build !ixgo_legacy_stack

package bytecode_test

import (
	"github.com/goplus/ixgo"
	"testing"
)

func TestDefinedStringSliceConversions(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("convert.go", `package main
 type B byte; type R rune; type S string; type Bytes []B; type Runes []R
 func Run(s S) bool {
 b,r:=Bytes(s),Runes(s); text:=S(b); b[0]=0
 r[0]=-1
 return text==s && S(r)=="�界" && S(Bytes(nil))=="" && S(Runes(nil))=="" && Bytes(S(""))!=nil && Runes(S(""))!=nil
 }
 func Check()bool{return Run("é界")}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	v, err := vm.RunFunc("Check")
	if err != nil || v != true {
		t.Fatalf("Check = %v, %v", v, err)
	}
}

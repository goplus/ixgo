//go:build !ixgo_legacy_stack

package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
)

func TestFloatToIntBoundaries(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	vm, err := ctx.LoadInterp("convert.go", `package main
func Check() bool {
	var f float64 = 1e38
	var n float64 = -1e38
	var u float64 = -1.5
	return int32(f) == 2147483647 && int32(n) == -2147483648 &&
		uint8(u) == 255 && uint32(u) == 4294967295
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer vm.UnsafeRelease()
	got, err := vm.RunFunc("Check")
	if err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}

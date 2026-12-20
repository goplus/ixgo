package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
)

func TestRoundedGenericConstants(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("rounded.go", `package main
func realPart[T ~float32|~float64]() T { return T(1.0/10) }
func pair[T ~complex64|~complex128]() T { return T(0.1-0.2i) }
func f32() float32 { return realPart[float32]() }
func f64() float64 { return realPart[float64]() }
func c64() complex64 { return pair[complex64]() }
func c128() complex128 { return pair[complex128]() }`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]any{"f32": float32(0.1), "f64": 0.1, "c64": complex64(0.1 - 0.2i), "c128": 0.1 - 0.2i} {
		if got, err := i.RunFunc(name); err != nil || got != want {
			t.Errorf("%s = %v, %v; want %v", name, got, err, want)
		}
	}
}

package bytecode_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/interp"
)

func TestGCArtifactRoundTrip(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("gc.go", `package main
func Run(p *int) int { x := p; return *x }
`)
	if err != nil {
		t.Fatal(err)
	}
	compiler := bytecode.NewCompiler(ctx)
	artifact, err := bytecode.ExportBytecode(compiler, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if !artifact.GC {
		t.Fatal("artifact GC flag is false")
	}
	data, err := bytecode.MarshalBytecode(artifact)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := bytecode.ReadBytecode(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.GC {
		t.Fatal("decoded GC flag is false")
	}
	if _, err := compiler.Link(decoded); err != nil {
		t.Fatal(err)
	}
}

func TestGCMismatchRejected(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("gc.go", "package main\nfunc Run() {}\n")
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	artifact.GC = false
	if _, err := bytecode.NewCompiler(ctx).Link(artifact); err == nil {
		t.Fatal("Link accepted mismatched GC artifact")
	}
}

func TestGCPlanBinding(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("gc.go", `package main
func checkpoint()
func Run(dead, a, b *int, left bool) int {
 n := *dead
 checkpoint()
 p := a
 if !left { p = b }
 return n + *p
}
`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	artifact, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.MarshalBytecode(artifact)
	if err != nil {
		t.Fatal(err)
	}
	var dead, a, b = 2, 40, 50
	calls := 0
	c.ResolveHost = func(name string) (reflect.Value, bool) {
		if name != "main.checkpoint" {
			return reflect.Value{}, false
		}
		return reflect.ValueOf(func(fr *interp.Frame) {
			calls++
			deadSlot := fr.Function.Results
			if fr.Get(interp.Register(deadSlot)) != &dead {
				t.Fatalf("dead slot before release = %v", fr.Get(interp.Register(deadSlot)))
			}
			fr.Release()
			if got := fr.Get(interp.Register(deadSlot)); got != nil {
				t.Errorf("dead slot after release = %v", got)
			}
			if fr.Get(interp.Register(deadSlot+1)) != &a || fr.Get(interp.Register(deadSlot+2)) != &b {
				t.Error("release cleared a live phi input")
			}
		}), true
	}
	vm, err := c.Load(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := vm.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		left bool
		want int
	}{{true, 42}, {false, 52}} {
		if got, err := vm.RunFunc("Run", &dead, &a, &b, tc.left); err != nil || got != tc.want {
			t.Fatalf("Run(left=%v) = %v, %v; want %d", tc.left, got, err, tc.want)
		}
	}
	if calls != 2 {
		t.Fatalf("checkpoint calls = %d; want 2", calls)
	}
}

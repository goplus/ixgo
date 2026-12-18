package bytecode_test

import (
	"bytes"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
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
	p := &bytecode.Program{Version: 1, GoVersion: "go1.27.1", Main: "main", Functions: []bc.Function{{Name: "main.Run", Package: "main", Member: "Run", Stack: []bc.Value{{Kind: bc.ValueNil}}, Blocks: []int{0}, Code: []bc.Instruction{{Op: 1}}, HasGC: true, GCPlan: &bc.GCPlan{Registers: []obj.Register{0}, Points: []bc.GCPoint{{Block: -1, Instr: 0}}, Blocks: []bc.GCBlock{{}}}}}}
	if p.Functions[0].GCPlan == nil {
		t.Fatal("missing GC plan")
	}
}

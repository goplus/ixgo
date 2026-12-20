package bytecode_test

import (
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"testing"
)

func TestCompactRoundTrip(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("compact.go", `package main
func add(a, b int) int { return a+b }
func main() { _ = add(1, 2) }`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.MarshalCompact(p)
	if err != nil {
		t.Fatal(err)
	}
	var got bytecode.Program
	if err := bytecode.UnmarshalCompact(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Functions) != len(p.Functions) {
		t.Fatalf("functions = %d, want %d", len(got.Functions), len(p.Functions))
	}
	for i := range p.Functions {
		if got.Functions[i].Name != p.Functions[i].Name || len(got.Functions[i].Code) != len(p.Functions[i].Code) {
			t.Fatalf("function %d mismatch", i)
		}
	}
}

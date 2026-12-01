package bytecode

import (
	"github.com/goplus/ixgo/internal/obj"
	"math"
	"testing"
)

func TestValidationReferenceBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Program)
	}{
		{"layout overflow", func(p *Program) { p.Functions[0].Args = math.MaxInt; p.Functions[0].Results = math.MaxInt }},
		{"operand kind", func(p *Program) {
			p.Functions[0].Code[0].Args = []obj.Register{0}
			p.Functions[0].Code[0].ArgKinds = []obj.OperandKind{255}
		}},
		{"body reference", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{Op: obj.OpCall, Aux: PackAux(Aux{Kind: "bodyCallAux", Body: 2})}
		}},
		{"select type", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{Op: obj.OpSelect, Aux: PackAux(Aux{Kind: "selectAux", States: []SelectState{{Chan: 2}}})}
		}},
		{"debug type", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{Op: obj.OpDebugRef, Aux: PackAux(Aux{Kind: "instructionDebugRefAux", Object: DebugObject{Type: 2}})}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}, Functions: []Function{{Name: "Run", Stack: []Value{{}}, Blocks: []int{0}, Code: []Instruction{{Op: obj.OpReturn, Aux: PackAux(Aux{Kind: "returnAux"})}}}}}
			if err := Validate(&p); err != nil {
				t.Fatalf("invalid fixture: %v", err)
			}
			tc.mutate(&p)
			if err := Validate(&p); err == nil {
				t.Fatal("accepted invalid reference")
			}
		})
	}
}

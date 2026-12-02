package bytecode

import (
	"github.com/goplus/ixgo/internal/obj"
	"math"
	"reflect"
	"testing"
)

func TestValidationReferenceBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Program)
	}{
		{"unbound", func(p *Program) { p.Functions[0].Code[0].RuntimeBound = false }},
		{"call kind", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{RuntimeBound: true, Op: obj.OpCall, Aux: PackAux(Aux{Kind: AuxCall, Call: CallAux{Kind: 255}})}
		}},
		{"select direction", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{RuntimeBound: true, Op: obj.OpSelect, Aux: PackAux(Aux{Kind: AuxSelect, States: []SelectState{{Dir: reflect.SelectDir(255)}}})}
		}},
		{"layout overflow", func(p *Program) { p.Functions[0].Args = math.MaxInt; p.Functions[0].Results = math.MaxInt }},
		{"operand kind", func(p *Program) {
			p.Functions[0].Code[0].Args = []obj.Register{0}
			p.Functions[0].Code[0].ArgKinds = []obj.OperandKind{255}
		}},
		{"body reference", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{RuntimeBound: true, Op: obj.OpCall, Aux: PackAux(Aux{Kind: AuxBodyCall, Body: 2})}
		}},
		{"select type", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{RuntimeBound: true, Op: obj.OpSelect, Aux: PackAux(Aux{Kind: AuxSelect, States: []SelectState{{Chan: 2}}})}
		}},
		{"debug type", func(p *Program) {
			p.Functions[0].Code[0] = Instruction{RuntimeBound: true, Op: obj.OpDebugRef, Aux: PackAux(Aux{Kind: AuxInstructionDebugRef, Object: DebugObject{Type: 2}})}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}, Functions: []Function{{Name: "Run", Stack: []Value{{}}, Blocks: []int{0}, Code: []Instruction{{RuntimeBound: true, Op: obj.OpReturn, Aux: PackAux(Aux{Kind: AuxReturn})}}}}}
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

func TestProgramValidationErrors(t *testing.T) {
	valid := func() Program {
		return Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}, Types: TypeTable{Types: []TypeNode{{Kind: TypeBasic, Basic: 2}}}}
	}
	cases := []struct {
		name   string
		mutate func(*Program)
	}{
		{"version", func(p *Program) { p.Version = Version + 1 }},
		{"main", func(p *Program) { p.Main = "" }},
		{"main missing", func(p *Program) { p.Main = "absent" }},
		{"package empty", func(p *Program) { p.Packages[0].Path = "" }},
		{"package duplicate", func(p *Program) { p.Packages = append(p.Packages, p.Packages[0]) }},
		{"runtime name zero", func(p *Program) { p.RuntimeTypeNames = []RuntimeName{{Type: 0}} }},
		{"runtime name shape", func(p *Program) { p.RuntimeTypeNames = []RuntimeName{{Type: 1, Name: "X"}} }},
		{"global duplicate", func(p *Program) { p.Globals = []Global{{Name: "g"}, {Name: "g"}} }},
		{"global type", func(p *Program) { p.Globals = []Global{{Name: "g", Type: 99}} }},
		{"global alias", func(p *Program) { p.Globals = []Global{{Name: "g", Alias: "g"}} }},
		{"member package", func(p *Program) { p.Members = []Member{{Package: "absent", Name: "X"}} }},
		{"member type", func(p *Program) { p.Members = []Member{{Package: "main", Name: "X", Type: 99}} }},
		{"method type", func(p *Program) { p.Methods = []Method{{Type: 99}} }},
		{"method function", func(p *Program) { p.Methods = []Method{{Type: 1, Function: 1}} }},
	}
	if err := Validate(nil); err == nil {
		t.Fatal("accepted nil")
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := valid()
			if err := Validate(&p); err != nil {
				t.Fatal(err)
			}
			tc.mutate(&p)
			if err := Validate(&p); err == nil {
				t.Fatal("accepted malformed program")
			}
		})
	}
}

func TestFunctionMetadataValidationFailures(t *testing.T) {
	fresh := func() Program {
		return Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}, Functions: []Function{{Name: "F", Stack: []Value{{}}, Blocks: []int{0}, Code: []Instruction{{RuntimeBound: true, Op: obj.OpReturn, Aux: PackAux(Aux{Kind: AuxReturn})}}}}}
	}
	cases := []struct {
		name   string
		mutate func(*Program, *Function)
	}{
		{"signature", func(p *Program, f *Function) { f.Signature = 99 }},
		{"cache", func(p *Program, f *Function) { f.CacheRegs = []obj.Register{2} }},
		{"local", func(p *Program, f *Function) { f.LocalRefs = []obj.Register{2} }},
		{"named result", func(p *Program, f *Function) { f.NamedResults = []obj.Register{2} }},
		{"block", func(p *Program, f *Function) { f.Blocks = []int{1} }},
		{"recover", func(p *Program, f *Function) { f.Recover = true; f.RecoverPC = 1 }},
		{"cleanup", func(p *Program, f *Function) { f.ClearRanges = [][2]obj.Register{{1, 0}} }},
		{"gc count", func(p *Program, f *Function) { p.GC = true; f.HasGC = true }},
		{"gc register", func(p *Program, f *Function) { f.GCRegs = [][]obj.Register{{2}} }},
		{"instruction result", func(p *Program, f *Function) { f.Code[0].Result = 2 }},
		{"injected return", func(p *Program, f *Function) { f.InjectReturns = []int{2} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := fresh()
			if err := Validate(&p); err != nil {
				t.Fatal(err)
			}
			tc.mutate(&p, &p.Functions[0])
			if err := Validate(&p); err == nil {
				t.Fatal("accepted invalid metadata")
			}
		})
	}
}

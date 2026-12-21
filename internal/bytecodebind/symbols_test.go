package bytecodebind

import (
	"go/types"
	"strings"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
)

func TestBindEntrySymbols(t *testing.T) {
	enc := bc.NewTypeEncoder()
	emptySig := enc.Add(types.NewSignatureType(nil, nil, nil, nil, nil, false))
	badArity := enc.Add(types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewParam(0, nil, "", types.Typ[types.Int])), nil, false))
	p := bc.Program{
		Version: bc.Version, Main: "main", Types: enc.Table(),
		Packages: []bc.Package{{Name: "main", Path: "main"}, {Name: "dep", Path: "dep"}},
		Members:  []bc.Member{{Package: "dep", Name: "C", Kind: bc.MemberConstant, Value: "1"}},
	}
	entry := bc.Function{Name: "main.F", Package: "main", Member: "F", ChildFrame: -1, Blocks: []int{0},
		Code: []bc.Instruction{{Op: obj.OpReturn, Result: -1, RuntimeResult: -1, RuntimeBound: true, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxReturn})}},
	}
	p.Functions = []bc.Function{entry}
	i, err := Bind(&p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.RunFunc("F"); err != nil {
		t.Fatalf("legacy entry is not callable: %v", err)
	}
	for _, name := range []string{"F", "C"} {
		if v, ok := i.GetSymbol(name); v != nil || ok {
			t.Errorf("GetSymbol(%q) = %v, %t; want missing", name, v, ok)
		}
	}

	p.Functions[0].Signature = emptySig
	i, err = Bind(&p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := i.GetSymbol("F"); ok {
		v.(func())()
	} else {
		t.Fatal("missing typed entry F")
	}

	p.Functions[0].Signature = badArity
	if i, err := Bind(&p, Options{}); i != nil || err == nil || !strings.Contains(err.Error(), "invalid entry signature") {
		t.Fatalf("Bind mismatched signature = %v, %v", i, err)
	}
	p.Functions[0].Signature = emptySig
	p.Members = append(p.Members, bc.Member{Package: "main", Name: "F", Kind: bc.MemberConstant, Value: "1"})
	if i, err := Bind(&p, Options{}); i != nil || err == nil || !strings.Contains(err.Error(), "duplicate symbol") {
		t.Fatalf("Bind duplicate symbol = %v, %v", i, err)
	}
}

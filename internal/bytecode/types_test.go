package bytecode

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"testing"
)

func bytecodeTypesPackage(t *testing.T, src string) *types.Package {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "types.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := new(types.Config).Check("test/wire", fs, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBytecodeTypesUnsupported(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire; type Box[T any] struct{V T}; func F[T any](v T) T{return v}; type C interface{~int}`)
	for _, name := range []string{"Box", "F", "C"} {
		e := NewTypeEncoder()
		e.Add(p.Scope().Lookup(name).Type())
		if e.Err() == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	tp := types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), types.NewInterfaceType(nil, nil))
	e := NewTypeEncoder()
	e.Add(tp)
	if e.Err() == nil {
		t.Fatal("accepted type parameter")
	}
}

func TestBytecodeTypesCorrupt(t *testing.T) {
	cases := []TypeTable{
		{Types: []TypeNode{{Kind: "unknown"}}},
		{Types: []TypeNode{{Kind: "pointer", Elem: 99}}},
		{Types: []TypeNode{{Kind: "pointer", Elem: 1}}},
		{Types: []TypeNode{{Kind: "basic", Basic: 999}}},
		{Types: []TypeNode{{Kind: "signature", Variadic: true}}},
		{Types: []TypeNode{{Kind: "named", Name: "N", Underlying: 2}, {Kind: "struct", Fields: []TypeVar{{Name: "N", Type: 1}}}}},
		{Types: []TypeNode{{Kind: "named", Name: "I", Underlying: 2}, {Kind: "interface", Embeddeds: []TypeID{1}}}},
		{Types: []TypeNode{{Kind: "interface", Methods: []TypeMethod{{Name: "M", Signature: 1}}}}},
		{Types: []TypeNode{{Kind: "slice", Elem: 2}, {Kind: "array", Elem: 1, Len: -1}}},
		{Packages: []TypePackage{{"p", "p"}, {"p", "p"}}},
		{Types: []TypeNode{{Kind: "basic", Basic: int(types.Int), Scope: 1}}},
		{Types: []TypeNode{{Kind: "named", Name: "T", Scope: 1, Underlying: 3}, {Kind: "named", Name: "T", Scope: 1, Underlying: 3}, {Kind: "basic", Basic: int(types.Int)}}},
		{Packages: []TypePackage{{"p", "p"}}, Types: []TypeNode{{Kind: "named", Name: "T", Package: "p", Underlying: 3}, {Kind: "named", Name: "T", Package: "p", Underlying: 3}, {Kind: "basic", Basic: int(types.Int)}}},
	}
	for i, table := range cases {
		if _, err := NewTypeDecoder(table); err == nil {
			t.Errorf("case %d accepted", i)
		}
	}
	// Mutations exercise cross-node references without relying on checked types.
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		ns := make([]TypeNode, 8)
		kinds := []string{"named", "pointer", "struct", "signature", "interface", "array", "basic", "map", "chan"}
		for j := range ns {
			ns[j] = TypeNode{Kind: kinds[rng.Intn(len(kinds))], Name: "T", Underlying: TypeID(rng.Intn(10)), Elem: TypeID(rng.Intn(10)), Key: TypeID(rng.Intn(10)), Basic: rng.Intn(30), Len: int64(rng.Intn(3) - 1)}
		}
		NewTypeDecoder(TypeTable{Types: ns})
	}
}

func TestTypeGraphIdentity(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire;type Node struct{Next *Node};type Box[T any]struct{V T};var B Box[int];var S Box[string]`)
	e := NewTypeEncoder()
	n := e.Add(p.Scope().Lookup("Node").Type())
	b := e.Add(p.Scope().Lookup("B").Type())
	s := e.Add(p.Scope().Lookup("S").Type())
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if e.Type(n) != p.Scope().Lookup("Node").Type() {
		t.Fatal("reverse type identity")
	}
	d, err := NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	node, err := d.Type(n)
	if err != nil {
		t.Fatal(err)
	}
	if node.Underlying().(*types.Struct).Field(0).Type().(*types.Pointer).Elem() != node {
		t.Fatal("recursive identity lost")
	}
	bt, _ := d.Type(b)
	st, _ := d.Type(s)
	if bt == st {
		t.Fatal("generic identities merged")
	}
	if d.Package(p.Path()).Scope().Lookup("Node").Type() != node {
		t.Fatal("package identity lost")
	}
	if d.EnsurePackage("fresh", "fresh") != d.EnsurePackage("fresh", "fresh") {
		t.Fatal("package duplicated")
	}
}

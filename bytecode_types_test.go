//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"reflect"
	"testing"

	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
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

type bytecodeTypesFinder struct{}

func (bytecodeTypesFinder) FindMethod(reflect.Type, *types.Func) func([]reflect.Value) []reflect.Value {
	return func([]reflect.Value) []reflect.Value { return nil }
}

func TestBytecodeTypesRoundTrip(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type Node struct { Next *Node; hidden string `+"`json:\"hidden\"`"+`; Links map[string][]*Node; C chan<- int; A [3]byte }
 func (n *Node) Push(x int, rest ...string) (out *Node) {return n}
 type Other struct{*Node}
 type I interface { Push(int, ...string) *Node }
 type J interface { I; private() }
 type Left struct {Right *Right}
 type Right struct {Left *Left}
 type Recursive interface { Again() Recursive }
 type Alias = Node
 type Box[T any] struct {Value T; Next *Box[T]}
 func (b Box[T]) Get() T {return b.Value}
 var B Box[int]
 var S Box[string]
 var F func(x Node, rest ...string) (*Node,error)
 `)
	e := newBytecodeTypeEncoder()
	ids := map[string]bytecodeTypeID{}
	for _, name := range []string{"Node", "Other", "I", "J", "Alias", "B", "S", "F", "Left", "Right", "Recursive"} {
		ids[name] = e.add(p.Scope().Lookup(name).Type())
	}
	if e.err != nil {
		t.Fatal(e.err)
	}
	if ids["Alias"] != ids["Node"] {
		t.Fatal("alias was not unaliased")
	}
	if e.add(nil) != 0 {
		t.Fatal("nil ID")
	}
	for _, format := range []string{"gob", "json"} {
		t.Run(format, func(t *testing.T) {
			var table bytecodeTypeTable
			if format == "gob" {
				var b bytes.Buffer
				if err := gob.NewEncoder(&b).Encode(e.table()); err != nil {
					t.Fatal(err)
				}
				if err := gob.NewDecoder(&b).Decode(&table); err != nil {
					t.Fatal(err)
				}
			} else {
				b, err := json.Marshal(e.table())
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(b, &table); err != nil {
					t.Fatal(err)
				}
			}
			d, err := newBytecodeTypeDecoder(table)
			if err != nil {
				t.Fatal(err)
			}
			get := func(name string) types.Type {
				v, err := d.typ(ids[name])
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			node := get("Node").(*types.Named)
			st := node.Underlying().(*types.Struct)
			if st.Field(0).Type().(*types.Pointer).Elem() != node {
				t.Fatal("recursive identity lost")
			}
			if st.Tag(1) != `json:"hidden"` || st.Field(1).Pkg() != d.packages[p.Path()] {
				t.Fatal("field metadata lost")
			}
			sig := node.Method(0).Type().(*types.Signature)
			if sig.Recv().Type().(*types.Pointer).Elem() != node || !sig.Variadic() || sig.Params().At(1).Name() != "rest" || sig.Results().At(0).Name() != "out" {
				t.Fatal("signature metadata lost")
			}
			if get("J").(*types.Named).Underlying().(*types.Interface).NumMethods() != 2 {
				t.Fatal("interface incomplete")
			}
			left := get("Left").(*types.Named)
			right := get("Right").(*types.Named)
			if left.Underlying().(*types.Struct).Field(0).Type().(*types.Pointer).Elem() != right || right.Underlying().(*types.Struct).Field(0).Type().(*types.Pointer).Elem() != left {
				t.Fatal("mutual recursion identity lost")
			}
			ri := get("Recursive").(*types.Named)
			if ri.Underlying().(*types.Interface).Method(0).Type().(*types.Signature).Results().At(0).Type() != ri {
				t.Fatal("recursive interface identity lost")
			}
			if types.NewMethodSet(get("Other")).Len() != 1 {
				t.Fatal("embedded method lost")
			}
			if get("B") == get("S") || get("B").(*types.Named).Obj().Name() != "Box[int]" {
				t.Fatal("instance identity lost")
			}
			if get("B").(*types.Named).Method(0).Type().(*types.Signature).Results().At(0).Type() != types.Typ[types.Int] {
				t.Fatal("instance method not concrete")
			}
			if d.packages[p.Path()].Scope().Lookup("Node").Type() != node {
				t.Fatal("package scope identity lost")
			}
			ctx := NewContext(0)
			for path, pkg := range d.packages {
				if err := ctx.Loader.SetImport(path, pkg, nil); err != nil {
					t.Fatal(err)
				}
			}
			prog := ssa.NewProgram(token.NewFileSet(), 0)
			for _, pkg := range d.packages {
				prog.CreatePackage(pkg, nil, nil, true)
			}
			record := NewTypesRecord(ctx, reflectx.NewContext(), prog, ctx.Loader, bytecodeTypesFinder{}, nil)
			rt, _ := record.ToType(node)
			if rt.Name() != "Node" || rt.PkgPath() != p.Path() || rt.Field(0).Type.Elem() != rt || rt.Field(1).Tag != `json:"hidden"` {
				t.Fatalf("unexpected reflect type %v", rt)
			}
			b, _ := record.ToType(get("B"))
			s, _ := record.ToType(get("S"))
			if b == s || b.Field(0).Type.Kind() != reflect.Int || s.Field(0).Type.Kind() != reflect.String {
				t.Fatal("reflect instance identity lost")
			}
			if v, err := d.typ(0); v != nil || err != nil {
				t.Fatal("nil decode")
			}
			if _, err := d.typ(^bytecodeTypeID(0)); err == nil {
				t.Fatal("accepted invalid ID")
			}
		})
	}
}

func TestBytecodeTypesUnsupported(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire; type Box[T any] struct{V T}; func F[T any](v T) T{return v}; type C interface{~int}`)
	for _, name := range []string{"Box", "F", "C"} {
		e := newBytecodeTypeEncoder()
		e.add(p.Scope().Lookup(name).Type())
		if e.err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	tp := types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), types.NewInterfaceType(nil, nil))
	e := newBytecodeTypeEncoder()
	e.add(tp)
	if e.err == nil {
		t.Fatal("accepted type parameter")
	}
}

func TestBytecodeTypesCorrupt(t *testing.T) {
	cases := []bytecodeTypeTable{
		{Types: []bytecodeTypeNode{{Kind: "unknown"}}},
		{Types: []bytecodeTypeNode{{Kind: "pointer", Elem: 99}}},
		{Types: []bytecodeTypeNode{{Kind: "pointer", Elem: 1}}},
		{Types: []bytecodeTypeNode{{Kind: "basic", Basic: 999}}},
		{Types: []bytecodeTypeNode{{Kind: "signature", Variadic: true}}},
		{Types: []bytecodeTypeNode{{Kind: "named", Name: "N", Underlying: 2}, {Kind: "struct", Fields: []bytecodeTypeVar{{Name: "N", Type: 1}}}}},
		{Types: []bytecodeTypeNode{{Kind: "named", Name: "I", Underlying: 2}, {Kind: "interface", Embeddeds: []bytecodeTypeID{1}}}},
		{Types: []bytecodeTypeNode{{Kind: "interface", Methods: []bytecodeTypeMethod{{Name: "M", Signature: 1}}}}},
		{Types: []bytecodeTypeNode{{Kind: "slice", Elem: 2}, {Kind: "array", Elem: 1, Len: -1}}},
		{Packages: []bytecodeTypePackage{{"p", "p"}, {"p", "p"}}},
		{Types: []bytecodeTypeNode{{Kind: "basic", Basic: int(types.Int), Scope: 1}}},
		{Types: []bytecodeTypeNode{{Kind: "named", Name: "T", Scope: 1, Underlying: 3}, {Kind: "named", Name: "T", Scope: 1, Underlying: 3}, {Kind: "basic", Basic: int(types.Int)}}},
		{Packages: []bytecodeTypePackage{{"p", "p"}}, Types: []bytecodeTypeNode{{Kind: "named", Name: "T", Package: "p", Underlying: 3}, {Kind: "named", Name: "T", Package: "p", Underlying: 3}, {Kind: "basic", Basic: int(types.Int)}}},
	}
	for i, table := range cases {
		if _, err := newBytecodeTypeDecoder(table); err == nil {
			t.Errorf("case %d accepted", i)
		}
	}
	// Mutations exercise cross-node references without relying on checked types.
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		ns := make([]bytecodeTypeNode, 8)
		kinds := []string{"named", "pointer", "struct", "signature", "interface", "array", "basic", "map", "chan"}
		for j := range ns {
			ns[j] = bytecodeTypeNode{Kind: kinds[rng.Intn(len(kinds))], Name: "T", Underlying: bytecodeTypeID(rng.Intn(10)), Elem: bytecodeTypeID(rng.Intn(10)), Key: bytecodeTypeID(rng.Intn(10)), Basic: rng.Intn(30), Len: int64(rng.Intn(3) - 1)}
		}
		newBytecodeTypeDecoder(bytecodeTypeTable{Types: ns})
	}
}

func TestBytecodeTypesLocalIdentity(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "locals.go", `package wire
 type T bool
 func first() { type T struct { Value int }; var _ T }
 func second() { type T struct { Value string }; var _ T }
 func third() { type T struct { Value int }; var _ T }
 `, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	p, err := new(types.Config).Check("test/localidentity", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	e := newBytecodeTypeEncoder()
	packageID := e.add(p.Scope().Lookup("T").Type())
	var ids []bytecodeTypeID
	// Syntax order keeps the same-underlying pair at indices zero and two.
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		obj := info.Defs[spec.Name].(*types.TypeName)
		if obj.Parent() != p.Scope() {
			ids = append(ids, e.add(obj.Type()))
		}
		return true
	})
	if e.err != nil {
		t.Fatal(e.err)
	}
	if len(ids) != 3 {
		t.Fatalf("local types = %d", len(ids))
	}
	for _, format := range []string{"gob", "json"} {
		t.Run(format, func(t *testing.T) {
			var table bytecodeTypeTable
			if format == "gob" {
				var b bytes.Buffer
				if err := gob.NewEncoder(&b).Encode(e.table()); err != nil {
					t.Fatal(err)
				}
				if err := gob.NewDecoder(&b).Decode(&table); err != nil {
					t.Fatal(err)
				}
			} else {
				b, err := json.Marshal(e.table())
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(b, &table); err != nil {
					t.Fatal(err)
				}
			}
			d, err := newBytecodeTypeDecoder(table)
			if err != nil {
				t.Fatal(err)
			}
			pkg := d.packages[p.Path()]
			packageType, err := d.typ(packageID)
			if err != nil {
				t.Fatal(err)
			}
			if packageType.(*types.Named).Obj().Parent() != pkg.Scope() || pkg.Scope().Lookup("T").Type() != packageType {
				t.Fatal("package type scope lost")
			}
			ctx := NewContext(0)
			if err := ctx.Loader.SetImport(pkg.Path(), pkg, nil); err != nil {
				t.Fatal(err)
			}
			prog := ssa.NewProgram(token.NewFileSet(), 0)
			prog.CreatePackage(pkg, nil, nil, true)
			record := NewTypesRecord(ctx, reflectx.NewContext(), prog, ctx.Loader, bytecodeTypesFinder{}, nil)
			var named []*types.Named
			var reflected []reflect.Type
			for _, id := range ids {
				typ, err := d.typ(id)
				if err != nil {
					t.Fatal(err)
				}
				n := typ.(*types.Named)
				named = append(named, n)
				if n.Obj().Parent() == nil || n.Obj().Parent() == pkg.Scope() || n.Obj().Parent().Lookup("T") != n.Obj() {
					t.Fatal("local parent identity lost")
				}
				rt, _ := record.ToType(n)
				reflected = append(reflected, rt)
				again, _ := record.ToType(n)
				if again != rt {
					t.Fatal("reflect cache unstable")
				}
			}
			if !types.Identical(named[0].Underlying(), named[2].Underlying()) {
				t.Fatal("expected equal underlying types")
			}
			for i := range named {
				for j := i + 1; j < len(named); j++ {
					if named[i].Obj().Parent() == named[j].Obj().Parent() || types.Identical(named[i], named[j]) {
						t.Fatal("local named identity merged")
					}
					if reflected[i] == reflected[j] || reflected[i].AssignableTo(reflected[j]) {
						t.Fatal("local reflect identity merged")
					}
				}
			}
			if reflected[0].Field(0).Type.Kind() != reflect.Int || reflected[1].Field(0).Type.Kind() != reflect.String {
				t.Fatal("local underlying types lost")
			}
			for i, rt := range reflected {
				boxed := reflect.New(rt).Elem().Interface()
				dynamic := reflect.TypeOf(boxed)
				for j, target := range reflected {
					// Concrete assertions from interface{} compare dynamic named identity.
					if (dynamic == target) != (i == j) {
						t.Fatal("interface assertion identity mismatch")
					}
				}
			}
		})
	}
}

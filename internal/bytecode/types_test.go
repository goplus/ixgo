package bytecode

import (
	"bytes"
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
		{Types: []TypeNode{{Kind: TypeKind(255)}}},
		{Types: []TypeNode{{Kind: TypePointer, Elem: 99}}},
		{Types: []TypeNode{{Kind: TypePointer, Elem: 1}}},
		{Types: []TypeNode{{Kind: TypeBasic, Basic: 999}}},
		{Types: []TypeNode{{Kind: TypeSignature, Variadic: true}}},
		{Types: []TypeNode{{Kind: TypeNamed, Name: "N", Underlying: 2}, {Kind: TypeStruct, Fields: []TypeVar{{Name: "N", Type: 1}}}}},
		{Types: []TypeNode{{Kind: TypeNamed, Name: "I", Underlying: 2}, {Kind: TypeInterface, Embeddeds: []TypeID{1}}}},
		{Types: []TypeNode{{Kind: TypeInterface, Methods: []TypeMethod{{Name: "M", Signature: 1}}}}},
		{Types: []TypeNode{{Kind: TypeSlice, Elem: 2}, {Kind: TypeArray, Elem: 1, Len: -1}}},
		{Packages: []TypePackage{{"p", "p"}, {"p", "p"}}},
		{Types: []TypeNode{{Kind: TypeBasic, Basic: int(types.Int), Scope: 1}}},
		{Types: []TypeNode{{Kind: TypeNamed, Name: "T", Scope: 1, Underlying: 3}, {Kind: TypeNamed, Name: "T", Scope: 1, Underlying: 3}, {Kind: TypeBasic, Basic: int(types.Int)}}},
		{Packages: []TypePackage{{"p", "p"}}, Types: []TypeNode{{Kind: TypeNamed, Name: "T", Package: "p", Underlying: 3}, {Kind: TypeNamed, Name: "T", Package: "p", Underlying: 3}, {Kind: TypeBasic, Basic: int(types.Int)}}},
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
		kinds := []TypeKind{TypeNamed, TypePointer, TypeStruct, TypeSignature, TypeInterface, TypeArray, TypeBasic, TypeMap, TypeChan}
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

func TestTypeKindTags(t *testing.T) {
	names := []string{"invalid", "basic", "error", "pointer", "slice", "array", "map", "chan", "struct", "tuple", "signature", "named", "interface"}
	for tag, name := range names {
		k := TypeKind(tag)
		if k.String() != name {
			t.Fatalf("tag %d: %s", tag, k)
		}
		e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
		codecbytecodeTypeNodeEncode(&e, &TypeNode{Kind: k})
		want := []byte{1, byte(tag)}
		if tag == 0 {
			want = []byte{0}
		}
		if !bytes.Equal(e.data, want) || e.err != nil {
			t.Fatalf("tag %d: %x, %v", tag, e.data, e.err)
		}
		d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
		var n TypeNode
		codecbytecodeTypeNodeDecode(&d, &n)
		if d.err != nil || n.Kind != k {
			t.Fatalf("tag %d: %v, %v", tag, n.Kind, d.err)
		}
	}
	if TypeKind(255).String() != "unknown" {
		t.Fatal("invalid kind diagnostic")
	}
	for _, k := range []TypeKind{TypeInvalid, TypeInterface + 1, 255} {
		if _, err := NewTypeDecoder(TypeTable{Types: []TypeNode{{Kind: k}}}); err == nil {
			t.Fatalf("accepted kind %d", k)
		}
	}
	d := bytecodeDataDecoder{data: []byte{1, 0x80, 2}, budget: bytecodeCodecBudget}
	var n TypeNode
	codecbytecodeTypeNodeDecode(&d, &n)
	if d.err == nil {
		t.Fatal("accepted overflowing type kind")
	}
}

func TestTypeValidationAPIs(t *testing.T) {
	pkg := bytecodeTypesPackage(t, `package wire;type I interface{M(int)string};type N struct{X int};func F(v int)string{return ""}`)
	e := NewTypeEncoder()
	for _, name := range []string{"I", "N", "F"} {
		e.Add(pkg.Scope().Lookup(name).Type())
	}
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	p := Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}, Types: e.Table()}
	d, err := ValidateTypes(&p)
	if err != nil {
		t.Fatal(err)
	}
	if d.Packages()[pkg.Path()] == nil {
		t.Fatal("missing package")
	}
	if err = ValidateProgram(&p); err != nil {
		t.Fatal(err)
	}
	if err = ValidateProgram(nil); err == nil {
		t.Fatal("accepted nil program")
	}
	p.Types = TypeTable{Types: []TypeNode{{Kind: TypeKind(255)}}}
	if err = ValidateProgram(&p); err == nil {
		t.Fatal("accepted invalid type graph")
	}
	if !RuntimeType(types.Typ[types.Int]) || !RuntimeType(pkg.Scope().Lookup("I").Type()) {
		t.Fatal("rejected runtime type")
	}
	constraint := types.NewInterfaceType(nil, []types.Type{types.NewUnion([]*types.Term{types.NewTerm(true, types.Typ[types.Int])})}).Complete()
	if RuntimeType(constraint) {
		t.Fatal("accepted constraint as runtime type")
	}
}

func TestBytecodeGenericInstanceIdentity(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire;type Box[T any] struct{Next *Box[T];Value T}`)
	origin := p.Scope().Lookup("Box").Type()
	a, err := types.Instantiate(types.NewContext(), origin, []types.Type{types.Typ[types.String]}, true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := types.Instantiate(types.NewContext(), origin, []types.Type{types.Typ[types.String]}, true)
	if err != nil {
		t.Fatal(err)
	}
	c, err := types.Instantiate(types.NewContext(), origin, []types.Type{types.Typ[types.Int]}, true)
	if err != nil {
		t.Fatal(err)
	}
	e := NewTypeEncoder()
	aid, bid, cid := e.Add(a), e.Add(b), e.Add(c)
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if aid != bid || aid == cid {
		t.Fatalf("IDs %d %d %d", aid, bid, cid)
	}
	if _, err := NewTypeDecoder(e.Table()); err != nil {
		t.Fatal(err)
	}
}

func TestBytecodeLocalGenericInstance(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire;type Box[T any] struct{v T}`)
	origin := p.Scope().Lookup("Box").Type()
	e := NewTypeEncoder()
	for i := 0; i < 2; i++ {
		pkg := types.NewPackage("wire", "wire")
		local := types.NewNamed(types.NewTypeName(0, pkg, "L", nil), types.Typ[types.Int], nil)
		arg := types.NewMap(types.Typ[types.String], types.NewSlice(local))
		instance, err := types.Instantiate(types.NewContext(), origin, []types.Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		id := e.Add(instance)
		if e.Err() != nil {
			t.Fatal(e.Err())
		}
		node := e.Table().Types[id-1]
		if node.Scope != id || node.Name != "Box" {
			t.Fatalf("local generic node: %+v", node)
		}
	}
	if _, err := NewTypeDecoder(e.Table()); err != nil {
		t.Fatal(err)
	}
}

func TestTypeHasLocalScope(t *testing.T) {
	pkg := types.NewPackage("wire", "wire")
	local := types.NewNamed(types.NewTypeName(0, pkg, "Local", nil), types.Typ[types.Int], nil)
	globalObj := types.NewTypeName(0, pkg, "Global", nil)
	global := types.NewNamed(globalObj, types.Typ[types.Int], nil)
	pkg.Scope().Insert(globalObj)
	origin := bytecodeTypesPackage(t, `package wire;type Box[T any] struct{Value T}`).Scope().Lookup("Box").Type()
	instance := func(arg types.Type) types.Type {
		t.Helper()
		v, err := types.Instantiate(types.NewContext(), origin, []types.Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	tuple := func(ts ...types.Type) *types.Tuple {
		vars := make([]*types.Var, len(ts))
		for n, typ := range ts {
			vars[n] = types.NewVar(0, nil, "", typ)
		}
		return types.NewTuple(vars...)
	}
	signature := func(in, out *types.Tuple) *types.Signature {
		return types.NewSignatureType(nil, nil, nil, in, out, false)
	}
	iface := func(arg types.Type) types.Type {
		return types.NewInterfaceType([]*types.Func{types.NewFunc(0, pkg, "M", signature(tuple(arg), nil))}, nil).Complete()
	}
	for _, tc := range []struct {
		name string
		typ  types.Type
		want bool
	}{
		{"local", local, true}, {"global", global, false}, {"basic", types.Typ[types.Int], false},
		{"pointer", types.NewPointer(local), true}, {"array", types.NewArray(local, 2), true}, {"slice", types.NewSlice(local), true}, {"channel", types.NewChan(types.SendRecv, local), true},
		{"map key", types.NewMap(local, global), true}, {"map value", types.NewMap(global, local), true},
		{"struct", types.NewStruct([]*types.Var{types.NewField(0, pkg, "X", global, false), types.NewField(0, pkg, "Y", local, false)}, nil), true},
		{"tuple", tuple(global, local), true}, {"repeated", tuple(global, global), false},
		{"parameters", signature(tuple(local), nil), true}, {"results", signature(tuple(global), tuple(local)), true}, {"empty signature", signature(nil, nil), false},
		{"interface", iface(local), true}, {"global interface", iface(global), false},
		{"nested local", instance(instance(local)), true}, {"nested global", instance(instance(global)), false},
		{"alias", types.NewAlias(types.NewTypeName(0, pkg, "Alias", nil), local), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := typeHasLocalScope(tc.typ); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestBytecodeAdditionalTypeRoundTrips(t *testing.T) {
	pkg := bytecodeTypesPackage(t, `package wire
 type N int
 func (N) M(int) string{return ""}
 type I interface{M(int) string}
 type J interface{I}
 `)
	implicit := types.NewInterfaceType(nil, []types.Type{pkg.Scope().Lookup("I").Type()})
	implicit.MarkImplicit()
	implicit.Complete()
	e := NewTypeEncoder()
	inputs := []types.Type{types.Universe.Lookup("error").Type(), types.NewArray(types.Typ[types.Int], 4), types.NewChan(types.RecvOnly, types.Typ[types.String]), types.NewTuple(types.NewVar(0, nil, "", types.Typ[types.Int])), pkg.Scope().Lookup("N").Type(), pkg.Scope().Lookup("J").Type(), implicit}
	ids := make([]TypeID, len(inputs))
	for i, typ := range inputs {
		ids[i] = e.Add(typ)
	}
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	d, err := NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	for i, typ := range inputs {
		got, err := d.Type(ids[i])
		if err != nil {
			t.Fatal(err)
		}
		if types.TypeString(got, nil) != types.TypeString(typ, nil) {
			t.Fatalf("got %v want %v", got, typ)
		}
	}
}

func TestBytecodeTypeEncoderDeduplicatesEquivalentTypes(t *testing.T) {
	e := NewTypeEncoder()
	makeSignature := func() types.Type {
		return types.NewSignatureType(nil, nil, nil, nil, nil, false)
	}
	makeArrayPointer := func() types.Type {
		return types.NewPointer(types.NewArray(types.NewInterfaceType(nil, nil), 1))
	}

	if got, want := e.Add(makeSignature()), e.Add(makeSignature()); got != want {
		t.Fatalf("equivalent signatures got IDs %d and %d", got, want)
	}
	if got, want := e.Add(makeArrayPointer()), e.Add(makeArrayPointer()); got != want {
		t.Fatalf("equivalent pointer arrays got IDs %d and %d", got, want)
	}
	logger1 := types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage("log1", "log"), "Logger", nil), types.NewStruct(nil, nil), nil)
	logger2 := types.NewNamed(types.NewTypeName(token.NoPos, types.NewPackage("log2", "log"), "Logger", nil), types.NewStruct(nil, nil), nil)
	if got, want := e.Add(types.NewPointer(logger1)), e.Add(types.NewPointer(logger1)); got != want {
		t.Fatalf("same named pointer got IDs %d and %d", got, want)
	}
	if got, want := e.Add(types.NewPointer(logger1)), e.Add(types.NewPointer(logger2)); got == want {
		t.Fatalf("different named pointers were merged at ID %d", got)
	}

	p1 := types.NewPackage("p1", "p")
	p2 := types.NewPackage("p2", "p")
	n1 := types.NewNamed(types.NewTypeName(token.NoPos, p1, "T", nil), types.Typ[types.Int], nil)
	n2 := types.NewNamed(types.NewTypeName(token.NoPos, p2, "T", nil), types.Typ[types.Int], nil)
	if got, want := e.Add(n1), e.Add(n2); got == want {
		t.Fatalf("different named types were merged at ID %d", got)
	}
}

func TestBytecodeTypeEncoderDeduplicatesRecursiveMethodReceivers(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type Logger struct{}
 func (*Logger) Print(v ...int) {}
 `)
	named := p.Scope().Lookup("Logger").Type().(*types.Named)
	e := NewTypeEncoder()
	ptr := e.Add(types.NewPointer(named))
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	table := e.Table()
	node := table.Types[ptr-1]
	if node.Kind != TypePointer || node.Elem == 0 {
		t.Fatalf("root pointer node: %+v", node)
	}
	methods := table.Types[node.Elem-1].Methods
	if len(methods) != 1 {
		t.Fatalf("methods: %+v", methods)
	}
	if got := methods[0].Receiver; got != ptr {
		t.Fatalf("method receiver #%d, want existing pointer #%d", got, ptr)
	}
	pointers := 0
	for _, n := range table.Types {
		if n.Kind == TypePointer {
			pointers++
		}
	}
	if pointers != 1 {
		t.Fatalf("got %d pointer nodes, want 1", pointers)
	}
}

func TestBytecodeTypeEncoderDeduplicatesReentrantSignatures(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type A struct{}
 type B struct{}
 func (*A) M() *B { return nil }
 func (*B) N() *B { return nil }
 `)
	e := NewTypeEncoder()
	a := p.Scope().Lookup("A").Type().(*types.Named)
	e.Add(types.NewPointer(a))
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	table := e.Table()
	pointersToB := 0
	for _, n := range table.Types {
		if n.Kind != TypePointer || n.Elem == 0 {
			continue
		}
		if elem := table.Types[n.Elem-1]; elem.Kind == TypeNamed && elem.Name == "B" {
			pointersToB++
		}
	}
	if pointersToB != 1 {
		t.Fatalf("got %d pointer nodes for *B, want 1", pointersToB)
	}
	signaturesReturningB := 0
	for _, n := range table.Types {
		if n.Kind != TypeSignature || n.Receiver != 0 || len(n.Results) != 1 {
			continue
		}
		ret := table.Types[n.Results[0].Type-1]
		if ret.Kind == TypePointer && ret.Elem != 0 {
			if elem := table.Types[ret.Elem-1]; elem.Kind == TypeNamed && elem.Name == "B" {
				signaturesReturningB++
			}
		}
	}
	if signaturesReturningB != 1 {
		t.Fatalf("got %d bare signatures returning *B, want 1", signaturesReturningB)
	}
}

func TestBytecodeEncoderResourceFailures(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		e := NewTypeEncoder()
		if e.Add(nil) != 0 || e.pkg(nil) != "" {
			t.Fatal("nil type or package")
		}
	})
	t.Run("package conflict", func(t *testing.T) {
		e := NewTypeEncoder()
		e.pkg(types.NewPackage("same", "a"))
		e.pkg(types.NewPackage("same", "b"))
		if e.Err() == nil {
			t.Fatal("accepted conflicting package")
		}
	})
	t.Run("depth", func(t *testing.T) {
		e := NewTypeEncoder()
		e.depth = 513
		if e.Add(types.Typ[types.Int]) != 0 || e.Err() == nil {
			t.Fatal("accepted deep type")
		}
	})
	t.Run("invalid ID", func(t *testing.T) {
		d, err := NewTypeDecoder(TypeTable{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = d.Type(1); err == nil {
			t.Fatal("accepted invalid ID")
		}
		if _, err = d.build(0, 513); err == nil {
			t.Fatal("accepted deep graph")
		}
	})
}

func TestBytecodeInterfaceMethodSignaturesAreCopied(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type A interface{ M() }
 type B interface{ N() }
 func F() {}
 `)
	e := NewTypeEncoder()
	aid := e.Add(p.Scope().Lookup("A").Type())
	bid := e.Add(p.Scope().Lookup("B").Type())
	fid := e.Add(p.Scope().Lookup("F").Type())
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	d, err := NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		id   TypeID
	}{
		{"A", aid}, {"B", bid},
	} {
		typ, err := d.Type(tc.id)
		if err != nil {
			t.Fatal(err)
		}
		it := typ.Underlying().(*types.Interface)
		sig := it.ExplicitMethod(0).Type().(*types.Signature)
		if sig.Recv() == nil || !types.IsInterface(sig.Recv().Type()) {
			t.Fatalf("%s method receiver = %v, want interface receiver", tc.name, sig.Recv())
		}
	}
	ft, err := d.Type(fid)
	if err != nil {
		t.Fatal(err)
	}
	if sig := ft.(*types.Signature); sig.Recv() != nil {
		t.Fatalf("free function signature receiver = %v", sig.Recv())
	}
}

func TestBytecodeAnonymousInterfaceIdentity(t *testing.T) {
	pkg := types.NewPackage("wire", "wire")
	sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewVar(0, nil, "", types.Typ[types.Int])), nil, false)
	iface := types.NewInterfaceType([]*types.Func{types.NewFunc(0, pkg, "M", sig)}, nil).Complete()
	e := NewTypeEncoder()
	first, second := e.Add(iface), e.Add(iface)
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if first != second {
		t.Fatalf("same anonymous interface got IDs %d and %d", first, second)
	}
	d, err := NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Type(first)
	if err != nil {
		t.Fatal(err)
	}
	if it, ok := got.(*types.Interface); !ok || it.NumExplicitMethods() != 1 {
		t.Fatalf("decoded anonymous interface = %v", got)
	}
}

func TestBytecodeDedupPointerCache(t *testing.T) {
	anyType := types.Unalias(types.Universe.Lookup("any").Type())
	e := NewTypeEncoder()
	id := e.Add(anyType)
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if got := e.identity[anyType]; got != id {
		t.Fatalf("pointer cache entry = %d, want %d", got, id)
	}
	other := types.NewInterfaceType(nil, nil)
	if got := e.Add(other); got != id {
		t.Fatalf("structurally identical empty interface got ID %d, want %d", got, id)
	}
}

func TestBytecodeMethodPackageValidation(t *testing.T) {
	basic := TypeNode{Kind: TypeBasic, Basic: int(types.Int)}
	sig := TypeNode{Kind: TypeSignature}
	packages := []TypePackage{{"a", "a"}, {"b", "b"}}
	methods := []TypeMethod{{Name: "M", Package: "b", Signature: 2, Receiver: 3}}
	table := TypeTable{
		Packages: packages,
		Types: []TypeNode{
			basic,
			sig,
			{Kind: TypeNamed, Name: "T", Package: "a", Underlying: 1, Methods: methods},
		},
	}
	if _, err := NewTypeDecoder(table); err == nil {
		t.Fatal("accepted method declared outside the named type package")
	} else if err.Error() != "bytecode types: invalid node 3 (named)" {
		t.Fatalf("unexpected validation error: %v", err)
	}
	methods[0].Package = "a"
	if _, err := NewTypeDecoder(table); err != nil {
		t.Fatal(err)
	}
	interfaceTable := TypeTable{
		Packages: packages,
		Types: []TypeNode{
			basic,
			sig,
			{Kind: TypeInterface, Methods: []TypeMethod{{Name: "M", Package: "a", Signature: 2}}},
		},
	}
	if _, err := NewTypeDecoder(interfaceTable); err != nil {
		t.Fatalf("rejected interface method package: %v", err)
	}
}

func TestBytecodeMethodReceiverValidation(t *testing.T) {
	basic := TypeNode{Kind: TypeBasic, Basic: int(types.Int)}
	sig := TypeNode{Kind: TypeSignature}
	namedT := func(methods ...TypeMethod) TypeNode {
		return TypeNode{Kind: TypeNamed, Name: "T", Underlying: 1, Methods: methods}
	}
	method := TypeMethod{Name: "M", Signature: 2, Receiver: 3}
	for _, tc := range []struct {
		name  string
		nodes []TypeNode
	}{
		{"missing named receiver", []TypeNode{basic, sig, namedT(TypeMethod{Name: "M", Signature: 2})}},
		{"invalid named receiver", []TypeNode{basic, sig, namedT(TypeMethod{Name: "M", Signature: 2, Receiver: 99})}},
		{"wrong named receiver", []TypeNode{basic, sig, namedT(TypeMethod{Name: "M", Signature: 2, Receiver: 4}), {Kind: TypeNamed, Name: "U", Underlying: 1}}},
		{"scalar named receiver", []TypeNode{basic, sig, namedT(TypeMethod{Name: "M", Signature: 2, Receiver: 1})}},
		{"wrong pointer receiver", []TypeNode{basic, sig, namedT(TypeMethod{Name: "M", Signature: 2, Receiver: 5}), {Kind: TypeNamed, Name: "U", Underlying: 1}, {Kind: TypePointer, Elem: 4}}},
		{"method signature with receiver", []TypeNode{basic, {Kind: TypeSignature, Receiver: 1}, namedT(TypeMethod{Name: "M", Signature: 2, Receiver: 3})}},
		{"interface method receiver", []TypeNode{basic, sig, {Kind: TypeInterface, Methods: []TypeMethod{{Name: "M", Signature: 2, Receiver: 1}}}}},
		{"interface signature with receiver", []TypeNode{basic, {Kind: TypeSignature, Receiver: 1}, {Kind: TypeInterface, Methods: []TypeMethod{{Name: "M", Signature: 2}}}}},
		{"methods on non-method type", []TypeNode{basic, sig, {Kind: TypeStruct, Fields: []TypeVar{{Name: "X", Type: 1}}, Methods: []TypeMethod{{Name: "M", Signature: 2}}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewTypeDecoder(TypeTable{Types: tc.nodes}); err == nil {
				t.Fatal("accepted malformed method receiver")
			}
		})
	}
	basicNode := basic
	sigNode := sig
	nodes := []TypeNode{
		basicNode,
		sigNode,
		{Kind: TypeNamed, Name: "T", Underlying: 1, Methods: []TypeMethod{method, {Name: "P", Signature: 2, Receiver: 4}}},
		{Kind: TypePointer, Elem: 3},
	}
	d, err := NewTypeDecoder(TypeTable{Types: nodes})
	if err != nil {
		t.Fatal(err)
	}
	typ, err := d.Type(3)
	if err != nil {
		t.Fatal(err)
	}
	named := typ.(*types.Named)
	for i, want := range []types.Type{typ, types.NewPointer(typ)} {
		sig := named.Method(i).Type().(*types.Signature)
		if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), want) {
			t.Fatalf("method %d receiver = %v, want %v", i, sig.Recv(), want)
		}
	}
	bare, err := d.Type(2)
	if err != nil {
		t.Fatal(err)
	}
	if bare.(*types.Signature).Recv() != nil {
		t.Fatal("method metadata mutated bare signature")
	}
}

func TestBytecodeAdditionalMalformedTypes(t *testing.T) {
	basic := TypeNode{Kind: TypeBasic, Basic: int(types.Int)}
	for _, tc := range []struct {
		name  string
		nodes []TypeNode
	}{
		{"unknown package", []TypeNode{{Kind: TypeBasic, Basic: int(types.Int), Package: "absent"}}},
		{"channel direction", []TypeNode{basic, {Kind: TypeChan, Elem: 1, Dir: 99}}},
		{"field reference", []TypeNode{{Kind: TypeStruct, Fields: []TypeVar{{Name: "X", Type: 99}}}}},
		{"variadic scalar", []TypeNode{basic, {Kind: TypeSignature, Variadic: true, Params: []TypeVar{{Type: 1}}}}},
		{"embedded reference", []TypeNode{{Kind: TypeInterface, Embeddeds: []TypeID{99}}}},
		{"noninterface embedding", []TypeNode{basic, {Kind: TypeInterface, Embeddeds: []TypeID{1}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewTypeDecoder(TypeTable{Types: tc.nodes}); err == nil {
				t.Fatal("accepted malformed type table")
			}
		})
	}
}

func TestSourceTypeIndex(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type Node struct { Next *Node }
 func (*Node) Visit() {}
 type Box[T any] struct { Value T }
 var Boxed Box[int]`)
	e := NewTypeEncoder()
	node := p.Scope().Lookup("Node").Type().(*types.Named)
	sig := node.Method(0).Signature()
	id := e.Add(sig)
	index := e.SourceIndex()
	if index == nil {
		t.Fatal("missing source index")
	}
	for id, want := range map[TypeID]types.Type{id: sig, index.ReceiverType(id): sig.Recv().Type()} {
		if got, err := index.Type(id); got != want || err != nil {
			t.Fatalf("Type(%d) = %v, %v; want source object %v", id, got, err, want)
		}
	}
	if _, err := index.Type(^TypeID(0)); err == nil {
		t.Fatal("accepted invalid ID")
	}
	e.Add(p.Scope().Lookup("Boxed").Type())
	if err := e.Err(); err != nil {
		t.Fatal(err)
	}
	if e.SourceIndex() != nil {
		t.Fatal("expected reconstructed graph for instantiated name")
	}
}

func TestTypeArgName(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
type N int
type Box[T any] struct{}
`)
	origin := p.Scope().Lookup("Box").Type()
	instance := func(arg types.Type) types.Type {
		t.Helper()
		v, err := types.Instantiate(types.NewContext(), origin, []types.Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	mainPkg := types.NewPackage("main", "main")
	mainObj := types.NewTypeName(token.NoPos, mainPkg, "M", nil)
	mainPkg.Scope().Insert(mainObj)
	mainNamed := types.NewNamed(mainObj, types.Typ[types.Int], nil)
	otherPkg := types.NewPackage("example.com/other", "other")
	otherObj := types.NewTypeName(token.NoPos, otherPkg, "O", nil)
	otherPkg.Scope().Insert(otherObj)
	otherNamed := types.NewNamed(otherObj, types.Typ[types.Int], nil)
	nType := p.Scope().Lookup("N").Type()
	for _, tc := range []struct {
		typ  types.Type
		want string
	}{
		{instance(nType), "test/wire.Box[test/wire.N]"},
		{instance(types.Typ[types.String]), "test/wire.Box[string]"},
		{instance(types.Universe.Lookup("error").Type()), "test/wire.Box[error]"},
		{instance(types.NewSlice(nType)), "test/wire.Box[[]test/wire.N]"},
		{instance(mainNamed), "test/wire.Box[main.M]"},
		{instance(types.NewSlice(mainNamed)), "test/wire.Box[[]main.M]"},
		{instance(otherNamed), "test/wire.Box[example.com/other.O]"},
		{instance(types.NewSlice(otherNamed)), "test/wire.Box[[]example.com/other.O]"},
	} {
		if got := typeArgName(tc.typ); got != tc.want {
			t.Errorf("typeArgName(%v) = %q; want %q", tc.typ, got, tc.want)
		}
	}
}

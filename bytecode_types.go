//go:build instruction

package ixgo

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"
)

type bytecodeTypeID uint32

// IDs are one-based indices into Types. The wire graph contains no Go objects.
type bytecodeTypeTable struct {
	Types    []bytecodeTypeNode
	Packages []bytecodeTypePackage
}

type bytecodeTypePackage struct{ Path, Name string }
type bytecodeTypeVar struct {
	Name, Package string
	Type          bytecodeTypeID
	Embedded      bool
	Tag           string
}
type bytecodeTypeMethod struct {
	Name, Package string
	Signature     bytecodeTypeID
}
type bytecodeTypeNode struct {
	Kind          string
	Name, Package string
	// Scope is a per-object identity for local names; zero means package scope.
	Scope                 bytecodeTypeID
	Basic                 int
	Len                   int64
	Dir                   int
	Elem, Key, Underlying bytecodeTypeID
	Fields                []bytecodeTypeVar
	Params, Results       []bytecodeTypeVar
	Receiver              *bytecodeTypeVar
	Variadic              bool
	Methods               []bytecodeTypeMethod
	Embeddeds             []bytecodeTypeID
	Implicit              bool
}

type bytecodeTypeEncoder struct {
	ids      map[types.Type]bytecodeTypeID
	reverse  map[bytecodeTypeID]types.Type
	data     bytecodeTypeTable
	packages map[string]string
	err      error
	depth    int
}

func newBytecodeTypeEncoder() *bytecodeTypeEncoder {
	return &bytecodeTypeEncoder{ids: make(map[types.Type]bytecodeTypeID), reverse: make(map[bytecodeTypeID]types.Type), packages: make(map[string]string)}
}

func (e *bytecodeTypeEncoder) pkg(p *types.Package) string {
	if p == nil {
		return ""
	}
	if name, ok := e.packages[p.Path()]; ok {
		if name != p.Name() {
			e.err = fmt.Errorf("bytecode types: conflicting package %q", p.Path())
		}
	} else {
		e.packages[p.Path()] = p.Name()
		e.data.Packages = append(e.data.Packages, bytecodeTypePackage{p.Path(), p.Name()})
	}
	return p.Path()
}

func (e *bytecodeTypeEncoder) variable(v *types.Var) bytecodeTypeVar {
	return bytecodeTypeVar{Name: v.Name(), Package: e.pkg(v.Pkg()), Type: e.add(v.Type()), Embedded: v.Embedded()}
}

func (e *bytecodeTypeEncoder) tuple(t *types.Tuple) []bytecodeTypeVar {
	vs := make([]bytecodeTypeVar, t.Len())
	for i := range vs {
		vs[i] = e.variable(t.At(i))
	}
	return vs
}

func (e *bytecodeTypeEncoder) method(m *types.Func) bytecodeTypeMethod {
	return bytecodeTypeMethod{m.Name(), e.pkg(m.Pkg()), e.add(m.Type())}
}

func (e *bytecodeTypeEncoder) add(t types.Type) bytecodeTypeID {
	if t == nil || e.err != nil {
		return 0
	}
	t = types.Unalias(t)
	if id := e.ids[t]; id != 0 {
		return id
	}
	if e.depth > 512 {
		e.err = fmt.Errorf("bytecode types: graph too deep")
		return 0
	}
	e.depth++
	defer func() { e.depth-- }()
	if len(e.ids) >= 1<<20 {
		e.err = fmt.Errorf("bytecode types: type graph too large")
		return 0
	}
	id := bytecodeTypeID(len(e.data.Types) + 1)
	e.ids[t] = id
	e.reverse[id] = t
	e.data.Types = append(e.data.Types, bytecodeTypeNode{})
	n := bytecodeTypeNode{}
	if t == types.Universe.Lookup("error").Type() {
		n.Kind = "error"
	} else {
		switch t := t.(type) {
		case *types.Basic:
			n.Kind, n.Basic = "basic", int(t.Kind())
		case *types.Pointer:
			n.Kind, n.Elem = "pointer", e.add(t.Elem())
		case *types.Slice:
			n.Kind, n.Elem = "slice", e.add(t.Elem())
		case *types.Array:
			n.Kind, n.Elem, n.Len = "array", e.add(t.Elem()), t.Len()
		case *types.Map:
			n.Kind, n.Key, n.Elem = "map", e.add(t.Key()), e.add(t.Elem())
		case *types.Chan:
			n.Kind, n.Elem, n.Dir = "chan", e.add(t.Elem()), int(t.Dir())
		case *types.Struct:
			n.Kind = "struct"
			for i := 0; i < t.NumFields(); i++ {
				v := e.variable(t.Field(i))
				v.Tag = t.Tag(i)
				n.Fields = append(n.Fields, v)
			}
		case *types.Tuple:
			n.Kind, n.Params = "tuple", e.tuple(t)
		case *types.Signature:
			if t.TypeParams().Len() != 0 {
				e.err = fmt.Errorf("bytecode types: unsupported generic signature %v", t)
				break
			}
			n.Kind, n.Params, n.Results, n.Variadic = "signature", e.tuple(t.Params()), e.tuple(t.Results()), t.Variadic()
			if t.Recv() != nil {
				v := e.variable(t.Recv())
				n.Receiver = &v
			}
		case *types.Named:
			if t.TypeParams().Len() != 0 && t.TypeArgs().Len() == 0 {
				e.err = fmt.Errorf("bytecode types: unsupported generic named type %v", t)
				break
			}
			n.Kind, n.Name, n.Package = "named", t.Obj().Name(), e.pkg(t.Obj().Pkg())
			if p := t.Obj().Pkg(); p == nil || t.Obj().Parent() != p.Scope() {
				n.Scope = id
			}
			if t.TypeArgs().Len() != 0 {
				args := make([]string, t.TypeArgs().Len())
				for i := range args {
					args[i] = types.TypeString(t.TypeArgs().At(i), func(p *types.Package) string { return p.Path() })
				}
				n.Name += "[" + strings.Join(args, ",") + "]"
			}
			n.Underlying = e.add(t.Underlying())
			for i := 0; i < t.NumMethods(); i++ {
				n.Methods = append(n.Methods, e.method(t.Method(i)))
			}
		case *types.Interface:
			t.Complete()
			if !t.IsMethodSet() {
				e.err = fmt.Errorf("bytecode types: unsupported constraint interface %v", t)
				break
			}
			n.Kind, n.Implicit = "interface", t.IsImplicit()
			for i := 0; i < t.NumExplicitMethods(); i++ {
				n.Methods = append(n.Methods, e.method(t.ExplicitMethod(i)))
			}
			for i := 0; i < t.NumEmbeddeds(); i++ {
				n.Embeddeds = append(n.Embeddeds, e.add(t.EmbeddedType(i)))
			}
		default:
			e.err = fmt.Errorf("bytecode types: unsupported type %T", t)
		}
	}
	e.data.Types[int(id)-1] = n
	return id
}

func (e *bytecodeTypeEncoder) table() bytecodeTypeTable { return e.data }

type bytecodeTypeDecoder struct {
	packages map[string]*types.Package
	table    bytecodeTypeTable
	types    []types.Type
	state    []uint8
}

func newBytecodeTypeDecoder(table bytecodeTypeTable) (d *bytecodeTypeDecoder, err error) {
	defer func() {
		if r := recover(); r != nil {
			d = nil
			err = fmt.Errorf("bytecode types: invalid table: %v", r)
		}
	}()
	d = &bytecodeTypeDecoder{packages: make(map[string]*types.Package), table: table, types: make([]types.Type, len(table.Types)+1), state: make([]uint8, len(table.Types)+1)}
	for _, p := range table.Packages {
		if p.Path == "" || p.Name == "" || d.packages[p.Path] != nil {
			return nil, fmt.Errorf("bytecode types: invalid package %q", p.Path)
		}
		d.packages[p.Path] = types.NewPackage(p.Path, p.Name)
	}
	if err = d.validate(); err != nil {
		return nil, err
	}
	for i, n := range table.Types {
		if n.Kind == "named" {
			obj := types.NewTypeName(token.NoPos, d.packages[n.Package], n.Name, nil)
			d.types[i+1] = types.NewNamed(obj, nil, nil)
			var scope *types.Scope
			if p := obj.Pkg(); p != nil {
				scope = p.Scope()
			}
			if n.Scope != 0 {
				// A private scope also separates clones sharing a lexical parent.
				scope = types.NewScope(scope, token.NoPos, token.NoPos, "bytecode local type")
			}
			if scope != nil {
				if scope.Insert(obj) != nil {
					return nil, fmt.Errorf("bytecode types: duplicate package type %q", n.Name)
				}
			}
		}
	}
	for i, n := range table.Types {
		if n.Kind == "named" {
			u, e := d.build(n.Underlying, 0)
			if e != nil {
				return nil, e
			}
			d.types[i+1].(*types.Named).SetUnderlying(u)
		}
	}
	for i := range table.Types {
		if _, err = d.build(bytecodeTypeID(i+1), 0); err != nil {
			return nil, err
		}
	}
	for i, n := range table.Types {
		if n.Kind == "named" {
			for _, m := range n.Methods {
				d.types[i+1].(*types.Named).AddMethod(types.NewFunc(token.NoPos, d.packages[m.Package], m.Name, d.types[m.Signature].(*types.Signature)))
			}
		}
	}
	for _, t := range d.types {
		if it, ok := t.(*types.Interface); ok {
			for i := 0; i < it.NumEmbeddeds(); i++ {
				if _, ok := it.EmbeddedType(i).Underlying().(*types.Interface); !ok {
					return nil, fmt.Errorf("bytecode types: non-interface embedding")
				}
			}
			it.Complete()
			if !it.IsMethodSet() {
				return nil, fmt.Errorf("bytecode types: constraint interface")
			}
		}
	}
	for _, p := range d.packages {
		p.MarkComplete()
	}
	return d, nil
}

func (d *bytecodeTypeDecoder) typ(id bytecodeTypeID) (types.Type, error) {
	if uint64(id) >= uint64(len(d.types)) {
		return nil, fmt.Errorf("bytecode types: invalid type ID %d", id)
	}
	return d.types[id], nil
}

func (d *bytecodeTypeDecoder) build(id bytecodeTypeID, depth int) (types.Type, error) {
	if depth > 512 {
		return nil, fmt.Errorf("bytecode types: graph too deep")
	}
	if d.types[id] != nil {
		return d.types[id], nil
	}
	if d.state[id] != 0 {
		return nil, fmt.Errorf("bytecode types: non-named cycle at %d", id)
	}
	d.state[id] = 1
	n := d.table.Types[id-1]
	var failure error
	get := func(id bytecodeTypeID) types.Type {
		if failure != nil {
			return nil
		}
		t, e := d.build(id, depth+1)
		failure = e
		return t
	}
	variable := func(v bytecodeTypeVar, field bool) *types.Var {
		t := get(v.Type)
		if field {
			return types.NewField(token.NoPos, d.packages[v.Package], v.Name, t, v.Embedded)
		}
		return types.NewVar(token.NoPos, d.packages[v.Package], v.Name, t)
	}
	tuple := func(vs []bytecodeTypeVar) *types.Tuple {
		vars := make([]*types.Var, len(vs))
		for i, v := range vs {
			vars[i] = variable(v, false)
		}
		return types.NewTuple(vars...)
	}
	var t types.Type
	switch n.Kind {
	case "basic":
		t = types.Typ[n.Basic]
	case "error":
		t = types.Universe.Lookup("error").Type()
	case "pointer":
		t = types.NewPointer(get(n.Elem))
	case "slice":
		t = types.NewSlice(get(n.Elem))
	case "array":
		t = types.NewArray(get(n.Elem), n.Len)
	case "map":
		t = types.NewMap(get(n.Key), get(n.Elem))
	case "chan":
		t = types.NewChan(types.ChanDir(n.Dir), get(n.Elem))
	case "struct":
		fs := make([]*types.Var, len(n.Fields))
		tags := make([]string, len(fs))
		for i, v := range n.Fields {
			fs[i] = variable(v, true)
			tags[i] = v.Tag
		}
		t = types.NewStruct(fs, tags)
	case "tuple":
		t = tuple(n.Params)
	case "signature":
		var recv *types.Var
		// Interface constructors assign their own receivers to explicit methods.
		if n.Receiver != nil && d.table.Types[n.Receiver.Type-1].Kind != "interface" {
			recv = variable(*n.Receiver, false)
		}
		t = types.NewSignatureType(recv, nil, nil, tuple(n.Params), tuple(n.Results), n.Variadic)
	case "interface":
		ms := make([]*types.Func, len(n.Methods))
		es := make([]types.Type, len(n.Embeddeds))
		for i, m := range n.Methods {
			sig := get(m.Signature)
			if failure != nil {
				return nil, failure
			}
			ms[i] = types.NewFunc(token.NoPos, d.packages[m.Package], m.Name, sig.(*types.Signature))
		}
		for i, id := range n.Embeddeds {
			es[i] = get(id)
		}
		it := types.NewInterfaceType(ms, es)
		if n.Implicit {
			it.MarkImplicit()
		}
		t = it
	}
	if failure != nil {
		return nil, failure
	}
	d.types[id] = t
	d.state[id] = 2
	return t, nil
}

func (d *bytecodeTypeDecoder) validate() error {
	ref := func(id bytecodeTypeID) bool { return id > 0 && uint64(id) <= uint64(len(d.table.Types)) }
	pkg := func(path string) bool { return path == "" || d.packages[path] != nil }
	scopes := make(map[bytecodeTypeID]bool)
	for i, n := range d.table.Types {
		bad := func() error { return fmt.Errorf("bytecode types: invalid node %d (%s)", i+1, n.Kind) }
		if n.Scope != 0 {
			if n.Kind != "named" || scopes[n.Scope] {
				return bad()
			}
			scopes[n.Scope] = true
		}
		if !pkg(n.Package) {
			return bad()
		}
		switch n.Kind {
		case "basic":
			if n.Basic <= int(types.Invalid) || n.Basic > int(types.UntypedNil) {
				return bad()
			}
		case "error":
		case "pointer", "slice", "array", "map", "chan":
			if !ref(n.Elem) {
				return bad()
			}
			if n.Kind == "array" && n.Len < 0 {
				return bad()
			}
			if n.Kind == "map" && !ref(n.Key) {
				return bad()
			}
			if n.Kind == "chan" && (n.Dir < int(types.SendRecv) || n.Dir > int(types.RecvOnly)) {
				return bad()
			}
		case "named":
			if n.Name == "" || !ref(n.Underlying) {
				return bad()
			}
			k := d.table.Types[n.Underlying-1].Kind
			if k == "named" || k == "tuple" || k == "error" {
				return bad()
			}
		case "struct", "tuple", "signature", "interface":
		default:
			return bad()
		}
		vs := append([]bytecodeTypeVar(nil), n.Fields...)
		vs = append(vs, n.Params...)
		vs = append(vs, n.Results...)
		if n.Receiver != nil {
			vs = append(vs, *n.Receiver)
		}
		for _, v := range vs {
			if !ref(v.Type) || !pkg(v.Package) {
				return bad()
			}
		}
		if n.Variadic {
			if n.Kind != "signature" || len(n.Params) == 0 {
				return bad()
			}
			if d.table.Types[n.Params[len(n.Params)-1].Type-1].Kind != "slice" {
				return bad()
			}
		}
		seen := make(map[string]bool)
		for _, m := range n.Methods {
			key := types.Id(d.packages[m.Package], m.Name)
			if m.Name == "" || !pkg(m.Package) || !ref(m.Signature) || d.table.Types[m.Signature-1].Kind != "signature" || seen[key] {
				return bad()
			}
			seen[key] = true
		}
		for _, id := range n.Embeddeds {
			if !ref(id) {
				return bad()
			}
		}
	}
	// Reject infinite-size values and interface embedding cycles before calling
	// go/types operations, which assume a checked input graph.
	for _, mode := range []string{"layout", "embedding"} {
		state := make([]uint8, len(d.types))
		var visit func(bytecodeTypeID, int) error
		visit = func(id bytecodeTypeID, depth int) error {
			if depth > 512 {
				return fmt.Errorf("bytecode types: graph too deep")
			}
			if state[id] == 1 {
				return fmt.Errorf("bytecode types: %s cycle at %d", mode, id)
			}
			if state[id] == 2 {
				return nil
			}
			state[id] = 1
			n := d.table.Types[id-1]
			var edges []bytecodeTypeID
			if n.Kind == "named" {
				edges = append(edges, n.Underlying)
			}
			if mode == "layout" {
				if n.Kind == "array" {
					edges = append(edges, n.Elem)
				}
				if n.Kind == "struct" {
					for _, v := range n.Fields {
						edges = append(edges, v.Type)
					}
				}
			} else if n.Kind == "interface" {
				edges = append(edges, n.Embeddeds...)
			}
			for _, next := range edges {
				if err := visit(next, depth+1); err != nil {
					return err
				}
			}
			state[id] = 2
			return nil
		}
		for i := range d.table.Types {
			if err := visit(bytecodeTypeID(i+1), 0); err != nil {
				return err
			}
		}
	}
	return nil
}

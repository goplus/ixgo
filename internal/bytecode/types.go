package bytecode

import (
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/goplus/ixgo/internal/typesutil"
	"golang.org/x/tools/go/types/typeutil"
)

type TypeEncoder struct {
	ScopedName        func(TypeID, *types.Named)
	ids               typeutil.Map
	methods           map[methodKey]TypeID
	identity          map[types.Type]TypeID
	active            map[types.Type]TypeID
	instances         typeutil.Map
	reverse           []types.Type
	needsDecodedGraph bool
	data              TypeTable
	packages          map[string]string
	err               error
	depth             int
}

func NewTypeEncoder() *TypeEncoder {
	return &TypeEncoder{
		identity: make(map[types.Type]TypeID),
		active:   make(map[types.Type]TypeID),
		methods:  make(map[methodKey]TypeID),
		reverse:  []types.Type{nil},
		packages: make(map[string]string),
	}
}

type methodKey struct {
	receiver  TypeID
	signature TypeID
}

func canDedupType(t types.Type) bool {
	switch t := t.(type) {
	case *types.Named, *types.TypeParam:
		return false
	case *types.Signature:
		return t.Recv() == nil && t.TypeParams().Len() == 0
	case *types.Interface:
		return t.NumMethods() == 0 && t.NumEmbeddeds() == 0
	default:
		return true
	}
}

func (e *TypeEncoder) lookupTypeID(t types.Type) (TypeID, bool) {
	id, ok := e.ids.At(t).(TypeID)
	return id, ok
}

func (e *TypeEncoder) lookupMethodSignature(sig *types.Signature) (TypeID, bool) {
	recv := e.Add(sig.Recv().Type())
	signature := e.Add(bareSignature(sig))
	id := e.methods[methodKey{receiver: recv, signature: signature}]
	return id, id != 0
}

func (e *TypeEncoder) pkg(p *types.Package) string {
	if p == nil {
		return ""
	}
	if name, ok := e.packages[p.Path()]; ok {
		if name != p.Name() {
			e.err = fmt.Errorf("bytecode types: conflicting package %q", p.Path())
		}
	} else {
		e.packages[p.Path()] = p.Name()
		e.data.Packages = append(e.data.Packages, TypePackage{p.Path(), p.Name()})
	}
	return p.Path()
}

func (e *TypeEncoder) variable(v *types.Var) TypeVar {
	return TypeVar{Name: v.Name(), Package: e.pkg(v.Pkg()), Type: e.Add(v.Type()), Embedded: v.Embedded()}
}

func (e *TypeEncoder) tuple(t *types.Tuple) []TypeVar {
	vs := make([]TypeVar, t.Len())
	for i := range vs {
		vs[i] = e.variable(t.At(i))
	}
	return vs
}

func (e *TypeEncoder) method(m *types.Func) TypeMethod {
	sig := m.Type().(*types.Signature)
	receiver := TypeID(0)
	if sig.Recv() != nil && !types.IsInterface(sig.Recv().Type()) {
		receiver = e.Add(sig.Recv().Type())
	}
	return TypeMethod{
		Name:      m.Name(),
		Package:   e.pkg(m.Pkg()),
		Receiver:  receiver,
		Signature: e.Add(bareSignature(sig)),
	}
}

func bareSignature(sig *types.Signature) *types.Signature {
	return types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), sig.Variadic())
}

func (e *TypeEncoder) Add(t types.Type) TypeID {
	if n, ok := t.(*types.Named); ok && n.Obj().Name() == "deferStack" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "$ssa" {
		e.needsDecodedGraph = true
		t = n.Underlying()
	}
	if t == nil || e.err != nil {
		return 0
	}
	t = types.Unalias(t)
	if id := e.active[t]; id != 0 {
		return id
	}
	if id := e.identity[t]; id != 0 {
		return id
	}
	if sig, ok := t.(*types.Signature); ok && sig.Recv() != nil {
		// Receiver-bearing signatures have method identity in addition to their
		// bare signature. The typeutil map cannot merge these.
		if id, ok := e.lookupMethodSignature(sig); ok {
			return id
		}
	} else if id, ok := e.lookupTypeID(t); ok {
		return id
	}
	// Independent instantiation contexts can produce identical generic instances.
	// Preserve nominal identity for ordinary named and local types.
	if n, ok := t.(*types.Named); ok && n.TypeArgs().Len() != 0 {
		if cached := e.instances.At(n); cached != nil {
			id := cached.(TypeID)
			return id
		}
	}
	if e.depth > 512 {
		e.err = fmt.Errorf("bytecode types: graph too deep")
		return 0
	}
	e.depth++
	defer func() { e.depth-- }()
	if len(e.data.Types) >= 1<<20 {
		e.err = fmt.Errorf("bytecode types: type graph too large")
		return 0
	}
	id := TypeID(len(e.data.Types) + 1)
	// Record pointer identity for all types so repeated Add of the same
	// object avoids structural hashing.
	e.identity[t] = id
	if canDedupType(t) {
		e.active[t] = id
		// Register before building children so identical types reached
		// through recursive construction reuse this provisional ID.
		e.ids.Set(t, id)
	}
	if n, ok := t.(*types.Named); ok && n.TypeArgs().Len() != 0 {
		e.instances.Set(n, id)
	}
	e.reverse = append(e.reverse, t)
	e.data.Types = append(e.data.Types, TypeNode{})
	n := TypeNode{}
	if t == types.Universe.Lookup("error").Type() {
		n.Kind = TypeError
	} else {
		switch t := t.(type) {
		case *types.Basic:
			n.Kind, n.Basic = TypeBasic, int(t.Kind())
		case *types.Pointer:
			n.Kind, n.Elem = TypePointer, e.Add(t.Elem())
		case *types.Slice:
			n.Kind, n.Elem = TypeSlice, e.Add(t.Elem())
		case *types.Array:
			n.Kind, n.Elem, n.Len = TypeArray, e.Add(t.Elem()), t.Len()
		case *types.Map:
			n.Kind, n.Key, n.Elem = TypeMap, e.Add(t.Key()), e.Add(t.Elem())
		case *types.Chan:
			n.Kind, n.Elem, n.Dir = TypeChan, e.Add(t.Elem()), int(t.Dir())
		case *types.Struct:
			n.Kind = TypeStruct
			for i := 0; i < t.NumFields(); i++ {
				v := e.variable(t.Field(i))
				v.Tag = t.Tag(i)
				n.Fields = append(n.Fields, v)
			}
		case *types.Tuple:
			n.Kind, n.Params = TypeTuple, e.tuple(t)
		case *types.Signature:
			if t.TypeParams().Len() != 0 {
				e.err = fmt.Errorf("bytecode types: unsupported generic signature %v", t)
				break
			}
			params := t.Params()
			if t.Variadic() && params.Len() != 0 {
				last := params.At(params.Len() - 1)
				if _, ok := last.Type().(*types.Slice); !ok {
					e.needsDecodedGraph = true
					vars := make([]*types.Var, params.Len())
					for i := range vars {
						vars[i] = params.At(i)
					}
					vars[len(vars)-1] = types.NewVar(last.Pos(), last.Pkg(), last.Name(), types.NewSlice(last.Type()))
					params = types.NewTuple(vars...)
				}
			}
			n.Kind, n.Params, n.Results, n.Variadic = TypeSignature, e.tuple(params), e.tuple(t.Results()), t.Variadic()
			if t.Recv() != nil {
				n.Receiver = e.Add(t.Recv().Type())
				signature := e.Add(bareSignature(t))
				e.methods[methodKey{receiver: n.Receiver, signature: signature}] = id
			}
		case *types.TypeParam:
			e.err = fmt.Errorf("bytecode types: unsupported type %v", t)
		case *types.Named:
			if t.TypeParams().Len() != 0 && t.TypeArgs().Len() == 0 {
				e.err = fmt.Errorf("bytecode types: unsupported generic named type %v", t)
				break
			}
			n.Kind, n.Name, n.Package = TypeNamed, t.Obj().Name(), e.pkg(t.Obj().Pkg())
			if p := t.Obj().Pkg(); p == nil || t.Obj().Parent() != p.Scope() {
				n.Scope = id
			}
			if t.TypeArgs().Len() != 0 {
				e.needsDecodedGraph = true
				args := make([]string, t.TypeArgs().Len())
				local := false
				for i := range args {
					arg := t.TypeArgs().At(i)
					args[i] = typeArgName(arg)
					local = local || typeHasLocalScope(arg)
				}
				if local || n.Scope != 0 { // RuntimeTypeNames supplies the instantiated local spelling.
					n.Scope = id
				} else {
					n.Name += "[" + strings.Join(args, ",") + "]"
				}
			}
			n.Underlying = e.Add(t.Underlying())
			for i := 0; i < t.NumMethods(); i++ {
				m := t.Method(i)
				// A generic method is instantiated at its use site and has no runtime method entry.
				if m.Signature().TypeParams().Len() == 0 && !typesutil.IsXGoOverloadFunc(m.Signature()) {
					n.Methods = append(n.Methods, e.method(m))
				} else {
					e.needsDecodedGraph = true
				}
			}
		case *types.Interface:
			t.Complete()
			if !t.IsMethodSet() {
				e.err = fmt.Errorf("bytecode types: unsupported constraint interface %v", t)
				break
			}
			n.Kind, n.Implicit = TypeInterface, t.IsImplicit()
			for i := 0; i < t.NumExplicitMethods(); i++ {
				m := t.ExplicitMethod(i)
				if typesutil.IsXGoOverloadFunc(m.Signature()) {
					e.needsDecodedGraph = true
					continue
				}
				n.Methods = append(n.Methods, e.method(m))
			}
			for i := 0; i < t.NumEmbeddeds(); i++ {
				n.Embeddeds = append(n.Embeddeds, e.Add(t.EmbeddedType(i)))
			}
		default:
			e.err = fmt.Errorf("bytecode types: unsupported type %T", t)
		}
	}
	e.data.Types[int(id)-1] = n
	delete(e.active, t)
	if n.Scope != 0 && e.ScopedName != nil {
		e.ScopedName(id, t.(*types.Named))
	}
	return id
}

func (e *TypeEncoder) Table() TypeTable { return e.data }

// TypeIndex resolves IDs in one program, using either source or reconstructed types.
type TypeIndex struct {
	table TypeTable
	types []types.Type
}

// SourceIndex is available when encoding preserved the source graph verbatim.
// Keep a single coherent graph even when only one node needs normalization.
func (e *TypeEncoder) SourceIndex() *TypeIndex {
	if e.needsDecodedGraph || e.err != nil {
		return nil
	}
	return &TypeIndex{e.data, e.reverse}
}

type TypeDecoder struct {
	TypeIndex
	packages map[string]*types.Package
	state    []uint8
}

func NewTypeDecoder(table TypeTable) (d *TypeDecoder, err error) {
	defer func() {
		if r := recover(); r != nil {
			d = nil
			err = fmt.Errorf("bytecode types: invalid table: %v", r)
		}
	}()
	d = &TypeDecoder{packages: make(map[string]*types.Package), TypeIndex: TypeIndex{table, make([]types.Type, len(table.Types)+1)}, state: make([]uint8, len(table.Types)+1)}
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
		if n.Kind == TypeNamed {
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
		if n.Kind == TypeNamed {
			u, e := d.build(n.Underlying, 0)
			if e != nil {
				return nil, e
			}
			d.types[i+1].(*types.Named).SetUnderlying(u)
		}
	}
	for i := range table.Types {
		if _, err = d.build(TypeID(i+1), 0); err != nil {
			return nil, err
		}
	}
	for i, n := range table.Types {
		if n.Kind == TypeNamed {
			for _, m := range n.Methods {
				sig, ok := d.types[m.Signature].(*types.Signature)
				if !ok || m.Receiver == 0 {
					return nil, fmt.Errorf("bytecode types: invalid method signature %q", m.Name)
				}
				recv, err := d.Type(m.Receiver)
				if err != nil {
					return nil, err
				}
				methodSig := types.NewSignatureType(types.NewVar(token.NoPos, nil, "", recv), nil, nil, sig.Params(), sig.Results(), sig.Variadic())
				d.types[i+1].(*types.Named).AddMethod(types.NewFunc(token.NoPos, d.packages[m.Package], m.Name, methodSig))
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

// ReceiverType returns the encoded receiver of a signature.
func (d *TypeIndex) ReceiverType(id TypeID) TypeID {
	if id == 0 || uint64(id) > uint64(len(d.table.Types)) {
		return 0
	}
	return d.table.Types[id-1].Receiver
}

func (d *TypeIndex) Type(id TypeID) (types.Type, error) {
	if uint64(id) >= uint64(len(d.types)) {
		return nil, fmt.Errorf("bytecode types: invalid type ID %d", id)
	}
	return d.types[id], nil
}

func (d *TypeDecoder) build(id TypeID, depth int) (types.Type, error) {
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
	get := func(id TypeID) types.Type {
		if failure != nil {
			return nil
		}
		t, e := d.build(id, depth+1)
		failure = e
		return t
	}
	variable := func(v TypeVar, field bool) *types.Var {
		t := get(v.Type)
		if field {
			return types.NewField(token.NoPos, d.packages[v.Package], v.Name, t, v.Embedded)
		}
		return types.NewVar(token.NoPos, d.packages[v.Package], v.Name, t)
	}
	tuple := func(vs []TypeVar) *types.Tuple {
		vars := make([]*types.Var, len(vs))
		for i, v := range vs {
			vars[i] = variable(v, false)
		}
		return types.NewTuple(vars...)
	}
	var t types.Type
	switch n.Kind {
	case TypeBasic:
		t = types.Typ[n.Basic]
	case TypeError:
		t = types.Universe.Lookup("error").Type()
	case TypePointer:
		t = types.NewPointer(get(n.Elem))
	case TypeSlice:
		t = types.NewSlice(get(n.Elem))
	case TypeArray:
		t = types.NewArray(get(n.Elem), n.Len)
	case TypeMap:
		t = types.NewMap(get(n.Key), get(n.Elem))
	case TypeChan:
		t = types.NewChan(types.ChanDir(n.Dir), get(n.Elem))
	case TypeStruct:
		fs := make([]*types.Var, len(n.Fields))
		tags := make([]string, len(fs))
		for i, v := range n.Fields {
			fs[i] = variable(v, true)
			tags[i] = v.Tag
		}
		t = types.NewStruct(fs, tags)
	case TypeTuple:
		t = tuple(n.Params)
	case TypeSignature:
		var recv *types.Var
		if n.Receiver != 0 && d.table.Types[n.Receiver-1].Kind != TypeInterface {
			recvType := get(n.Receiver)
			recv = types.NewVar(token.NoPos, nil, "", recvType)
		}
		t = types.NewSignatureType(recv, nil, nil, tuple(n.Params), tuple(n.Results), n.Variadic)
	case TypeInterface:
		ms := make([]*types.Func, len(n.Methods))
		es := make([]types.Type, len(n.Embeddeds))
		for i, m := range n.Methods {
			t := get(m.Signature)
			if failure != nil {
				return nil, failure
			}
			sig, ok := t.(*types.Signature)
			if !ok {
				return nil, fmt.Errorf("bytecode types: invalid method signature %q", m.Name)
			}
			// NewInterfaceType assigns its receiver to this signature in place.
			bare := types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), sig.Variadic())
			ms[i] = types.NewFunc(token.NoPos, d.packages[m.Package], m.Name, bare)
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

func (d *TypeDecoder) validate() error {
	ref := func(id TypeID) bool { return id > 0 && uint64(id) <= uint64(len(d.table.Types)) }
	pkg := func(path string) bool { return path == "" || d.packages[path] != nil }
	scopes := make(map[TypeID]bool)
	for i, n := range d.table.Types {
		bad := func() error { return fmt.Errorf("bytecode types: invalid node %d (%s)", i+1, n.Kind) }
		if n.Scope != 0 {
			if n.Kind != TypeNamed || scopes[n.Scope] {
				return bad()
			}
			scopes[n.Scope] = true
		}
		if !pkg(n.Package) {
			return bad()
		}
		switch n.Kind {
		case TypeBasic:
			if n.Basic <= int(types.Invalid) || n.Basic > int(types.UntypedNil) {
				return bad()
			}
		case TypeError:
		case TypePointer, TypeSlice, TypeArray, TypeMap, TypeChan:
			if !ref(n.Elem) {
				return bad()
			}
			if n.Kind == TypeArray && n.Len < 0 {
				return bad()
			}
			if n.Kind == TypeMap && !ref(n.Key) {
				return bad()
			}
			if n.Kind == TypeChan && (n.Dir < int(types.SendRecv) || n.Dir > int(types.RecvOnly)) {
				return bad()
			}
		case TypeNamed:
			if n.Name == "" || !ref(n.Underlying) {
				return bad()
			}
			k := d.table.Types[n.Underlying-1].Kind
			if k == TypeNamed || k == TypeTuple || k == TypeError {
				return bad()
			}
		case TypeStruct, TypeTuple, TypeSignature, TypeInterface:
		default:
			return bad()
		}
		vs := append([]TypeVar(nil), n.Fields...)
		vs = append(vs, n.Params...)
		vs = append(vs, n.Results...)
		if n.Receiver != 0 && !ref(n.Receiver) {
			return bad()
		}
		for _, v := range vs {
			if !ref(v.Type) || !pkg(v.Package) {
				return bad()
			}
		}
		if n.Variadic {
			if n.Kind != TypeSignature || len(n.Params) == 0 {
				return bad()
			}
			if d.table.Types[n.Params[len(n.Params)-1].Type-1].Kind != TypeSlice {
				return bad()
			}
		}
		if len(n.Methods) != 0 && n.Kind != TypeNamed && n.Kind != TypeInterface {
			return bad()
		}
		seen := make(map[string]bool)
		for _, m := range n.Methods {
			key := types.Id(d.packages[m.Package], m.Name)
			if m.Name == "" || !pkg(m.Package) || !ref(m.Signature) || seen[key] {
				return bad()
			}
			sig := d.table.Types[m.Signature-1]
			if sig.Kind != TypeSignature || sig.Receiver != 0 {
				return bad()
			}
			switch n.Kind {
			case TypeNamed:
				if m.Package != n.Package || m.Receiver == 0 || !ref(m.Receiver) {
					return bad()
				}
				recv := d.table.Types[m.Receiver-1]
				if recv.Kind == TypeNamed {
					if int(m.Receiver) != i+1 {
						return bad()
					}
				} else if recv.Kind == TypePointer {
					if int(recv.Elem) != i+1 {
						return bad()
					}
				} else {
					return bad()
				}
			case TypeInterface:
				if m.Receiver != 0 {
					return bad()
				}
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
		var visit func(TypeID, int) error
		visit = func(id TypeID, depth int) error {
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
			var edges []TypeID
			if n.Kind == TypeNamed {
				edges = append(edges, n.Underlying)
			}
			if mode == "layout" {
				if n.Kind == TypeArray {
					edges = append(edges, n.Elem)
				}
				if n.Kind == TypeStruct {
					for _, v := range n.Fields {
						edges = append(edges, v.Type)
					}
				}
			} else if n.Kind == TypeInterface {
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
			if err := visit(TypeID(i+1), 0); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *TypeEncoder) Err() error { return e.err }
func (e *TypeEncoder) Type(id TypeID) types.Type {
	if uint64(id) >= uint64(len(e.reverse)) {
		return nil
	}
	return e.reverse[id]
}
func (d *TypeDecoder) Package(path string) *types.Package { return d.packages[path] }
func (d *TypeDecoder) EnsurePackage(path, name string) *types.Package {
	if p := d.packages[path]; p != nil {
		return p
	}
	p := types.NewPackage(path, name)
	d.packages[path] = p
	return p
}

// Packages returns the decoder-owned package map for read-only iteration.
// Use EnsurePackage to add a package.
func (d *TypeDecoder) Packages() map[string]*types.Package { return d.packages }

// RuntimeType reports whether a type can occur as a runtime value.
func RuntimeType(t types.Type) bool {
	if it, ok := t.Underlying().(*types.Interface); ok {
		return it.IsMethodSet()
	}
	return true
}

// ValidateTypes performs structural validation and returns the reconstructed type
// graph so callers can reuse it for binding without a second construction.
func ValidateTypes(p *Program) (*TypeDecoder, error) {
	if err := Validate(p); err != nil {
		return nil, err
	}
	table := p.Types
	if len(p.RuntimeTypeNames) != 0 {
		table.Types = slices.Clone(table.Types)
		for _, n := range p.RuntimeTypeNames {
			table.Types[n.Type-1].Name = n.Name
		}
	}
	return NewTypeDecoder(table)
}

// ValidateProgram checks the description and complete type graph.
func ValidateProgram(p *Program) error { _, err := ValidateTypes(p); return err }

// typeArgName spells a generic type argument the way runtime types record it:
// named types include their package path recursively with no spaces.
func typeArgName(t types.Type) string {
	t = types.Unalias(t)
	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()
		var path string
		if pkg := obj.Pkg(); pkg != nil {
			if pkg.Name() == "main" {
				path = "main"
			} else {
				path = pkg.Path()
			}
		}
		name := obj.Name()
		if args := named.TypeArgs(); args.Len() != 0 {
			parts := make([]string, args.Len())
			for i := range parts {
				parts[i] = typeArgName(args.At(i))
			}
			name += "[" + strings.Join(parts, ",") + "]"
		}
		if path != "" {
			return path + "." + name
		}
		return name
	}
	return types.TypeString(t, func(p *types.Package) string {
		if p.Name() == "main" {
			return "main"
		}
		return p.Path()
	})
}

// Follow argument expressions, not named underlying types: a package-level
// name retains its identity even when its implementation references locals.
func typeHasLocalScope(t types.Type) bool {
	seen := make(map[types.Type]bool)
	var visit func(types.Type) bool
	visit = func(t types.Type) bool {
		t = types.Unalias(t)
		if seen[t] {
			return false
		}
		seen[t] = true
		switch t := t.(type) {
		case *types.Named:
			if p := t.Obj().Pkg(); p == nil || t.Obj().Parent() != p.Scope() {
				return true
			}
			for n := 0; n < t.TypeArgs().Len(); n++ {
				if visit(t.TypeArgs().At(n)) {
					return true
				}
			}
		case *types.Pointer:
			return visit(t.Elem())
		case *types.Slice:
			return visit(t.Elem())
		case *types.Array:
			return visit(t.Elem())
		case *types.Map:
			return visit(t.Key()) || visit(t.Elem())
		case *types.Chan:
			return visit(t.Elem())
		case *types.Struct:
			for n := 0; n < t.NumFields(); n++ {
				if visit(t.Field(n).Type()) {
					return true
				}
			}
		case *types.Tuple:
			for n := 0; n < t.Len(); n++ {
				if visit(t.At(n).Type()) {
					return true
				}
			}
		case *types.Signature:
			return visit(t.Params()) || visit(t.Results())
		case *types.Interface:
			for n := 0; n < t.NumMethods(); n++ {
				if visit(t.Method(n).Type()) {
					return true
				}
			}
		}
		return false
	}
	return visit(t)
}

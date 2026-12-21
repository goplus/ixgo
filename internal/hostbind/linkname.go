package hostbind

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
	"golang.org/x/tools/go/ssa"
)

type Links struct {
	prog     *ssa.Program
	packages map[string]*ssa.Package
	symbols  map[string]*load.LinkSym
}

func IndexLinks(prog *ssa.Program, source func(*ssa.Package) []*load.LinkSym) (Links, error) {
	b := Links{prog, make(map[string]*ssa.Package), make(map[string]*load.LinkSym)}
	for _, pkg := range b.prog.AllPackages() {
		path := pkg.Pkg.Path()
		b.packages[path] = pkg
		for _, link := range source(pkg) {
			key := path + "." + link.Name
			if b.symbols[key] != nil {
				return Links{}, fmt.Errorf("duplicate //go:linkname for %s", key)
			}
			b.symbols[key] = link
		}
	}
	return b, nil
}

func (b Links) Function(fn *ssa.Function) *load.LinkSym {
	if len(fn.Blocks) != 0 || fn.Pkg == nil || fn.Signature.Recv() != nil {
		return nil
	}
	if link := b.symbols[fn.String()]; link != nil && link.Kind == ast.Fun {
		return link
	}
	return nil
}

func (b Links) Global(g *ssa.Global) *load.LinkSym {
	if link := b.symbols[g.String()]; link != nil && link.Kind == ast.Var {
		return link
	}
	return nil
}
func (b Links) SourceGlobal(name load.Linkname) *ssa.Global {
	if pkg := b.packages[name.PkgPath]; pkg != nil {
		return pkg.Var(name.Name)
	}
	return nil
}
func (b Links) SourceFunction(name load.Linkname) *ssa.Function {
	recv, pointer := strings.CutPrefix(name.Recv, "*")
	if pkg := b.packages[name.PkgPath]; pkg != nil {
		if recv == "" {
			return pkg.Func(name.Name)
		} else if obj, ok := pkg.Pkg.Scope().Lookup(recv).(*types.TypeName); ok {
			typ := obj.Type()
			if pointer {
				typ = types.NewPointer(typ)
			}
			if sel := b.prog.MethodSets.MethodSet(typ).Lookup(pkg.Pkg, name.Method); sel != nil {
				return b.prog.MethodValue(sel)
			}
		}
	}
	return nil
}

// LinkTarget reconstructs a target from its serialized package and name.
func LinkTarget(pkg, name string) load.Linkname {
	t := load.Linkname{PkgPath: pkg, Name: name}
	if recv, method, ok := strings.Cut(name, "."); ok {
		t.Recv = strings.Trim(recv, "()")
		t.Method = method
	}
	return t
}

func LinkTargetSymbol(t load.Linkname) string {
	if t.Recv != "" {
		recv, ptr := strings.CutPrefix(t.Recv, "*")
		if ptr {
			recv = "*" + t.PkgPath + "." + recv
		} else {
			recv = t.PkgPath + "." + recv
		}
		return "(" + recv + ")." + t.Method
	}
	return t.PkgPath + "." + t.Name
}

func (b Resolver) LinkFunction(name load.Linkname) reflect.Value {
	key := name.PkgPath + "." + name.Name
	var target reflect.Value
	if v, ok := b.LookupExternal(key); ok {
		target = v
	}
	recv, pointer := strings.CutPrefix(name.Recv, "*")
	if !target.IsValid() && recv != "" {
		prefix := "("
		if pointer {
			prefix += "*"
		}
		if v, ok := b.LookupExternal(prefix + name.PkgPath + "." + recv + ")." + name.Method); ok {
			target = v
		}
	}
	if !target.IsValid() {
		if pkg, ok := b.Installed(name.PkgPath); ok {
			if recv == "" {
				target = pkg.Funcs[name.Name]
			} else if typ := pkg.NamedTypes[recv]; typ != nil {
				if pointer {
					typ = reflect.PointerTo(typ)
				}
				if m, ok := reflectx.MethodByName(typ, name.Method); ok {
					target = m.Func
				}
			}
		}
	}
	return target
}

func WithReceiver(t, recv reflect.Type) reflect.Type {
	if recv == nil {
		return t
	}
	return reflect.FuncOf(append([]reflect.Type{recv}, linkInputs(t)...), linkOutputs(t), t.IsVariadic())
}

func SameLinkLayout(a, b reflect.Type) bool { return sameLinkLayout(a, b, nil) }

func linkInputs(t reflect.Type) []reflect.Type {
	in := make([]reflect.Type, t.NumIn())
	for i := range in {
		in[i] = t.In(i)
	}
	return in
}

func linkOutputs(t reflect.Type) []reflect.Type {
	out := make([]reflect.Type, t.NumOut())
	for i := range out {
		out[i] = t.Out(i)
	}
	return out
}

func AdaptLinkCall(target reflect.Value, want reflect.Type, link any) (reflect.Value, error) {
	return adaptHostCall(target, want, fmt.Sprintf("//go:linkname %s", link))
}

func AdaptExternalCall(target reflect.Value, want reflect.Type, name string) (reflect.Value, error) {
	return adaptHostCall(target, want, "external "+name)
}

func adaptHostCall(target reflect.Value, want reflect.Type, name string) (reflect.Value, error) {
	have := target.Type()
	if interp.HasFrameParameter(have) {
		want = reflect.FuncOf(append([]reflect.Type{reflect.TypeFor[*interp.Frame]()}, linkInputs(want)...), linkOutputs(want), want.IsVariadic())
	}
	if have == want {
		return target, nil
	}
	fail := func() (reflect.Value, error) {
		return reflect.Value{}, fmt.Errorf("incompatible %s: %v and %v", name, want, have)
	}
	if have.NumIn() != want.NumIn() || have.NumOut() != want.NumOut() || have.IsVariadic() != want.IsVariadic() {
		return fail()
	}
	// Linkname resolution follows the Go toolchain: the symbol name selects the
	// target. Private runtime types can have different reflect identities, so do
	// not reject them with a Go-level type or layout check here.
	return reflect.MakeFunc(want, func(args []reflect.Value) []reflect.Value {
		for i := range args {
			args[i] = RetypeLinkValue(args[i], have.In(i))
		}
		var out []reflect.Value
		if have.IsVariadic() {
			out = target.CallSlice(args)
		} else {
			out = target.Call(args)
		}
		for i := range out {
			out[i] = RetypeLinkValue(out[i], want.Out(i))
		}
		return out
	}), nil
}

func RetypeLinkValue(v reflect.Value, to reflect.Type) reflect.Value {
	from := v.Type()
	if from == to {
		return v
	}
	if from.Kind() == reflect.Pointer && to.Kind() == reflect.Pointer {
		return reflect.NewAt(to.Elem(), unsafe.Pointer(v.Pointer()))
	}
	if from.Kind() == reflect.Func && to.Kind() == reflect.Func && from.NumIn() == to.NumIn() && from.NumOut() == to.NumOut() {
		return reflect.MakeFunc(to, func(args []reflect.Value) []reflect.Value {
			in := make([]reflect.Value, len(args))
			for i, arg := range args {
				in[i] = RetypeLinkValue(arg, from.In(i))
			}
			out := v.Call(in)
			for i := range out {
				out[i] = RetypeLinkValue(out[i], to.Out(i))
			}
			return out
		})
	}
	if v.CanConvert(to) {
		return v.Convert(to)
	}
	return reflect.ValueOf(xtype.Make(xtype.TypeOfType(to), v.Interface()))
}

// Link declarations may use separately declared mirrors of private types.
// Check their storage layout before reinterpreting the value.
func sameLinkLayout(a, b reflect.Type, seen map[[2]reflect.Type]bool) bool {
	if a == b {
		return true
	}
	if a.Kind() != b.Kind() || a.Size() != b.Size() || a.Align() != b.Align() {
		return false
	}
	if seen == nil {
		seen = make(map[[2]reflect.Type]bool)
	}
	key := [2]reflect.Type{a, b}
	if seen[key] {
		return true
	}
	seen[key] = true
	switch a.Kind() {
	case reflect.Pointer, reflect.Slice:
		return sameLinkLayout(a.Elem(), b.Elem(), seen)
	case reflect.Array:
		return a.Len() == b.Len() && sameLinkLayout(a.Elem(), b.Elem(), seen)
	case reflect.Struct:
		if a.NumField() != b.NumField() {
			return false
		}
		for i := range a.NumField() {
			x, y := a.Field(i), b.Field(i)
			if x.Offset != y.Offset || !sameLinkLayout(x.Type, y.Type, seen) {
				return false
			}
		}
		return true
	case reflect.Interface, reflect.Func, reflect.Map, reflect.Chan:
		return a.ConvertibleTo(b)
	default:
		return true
	}
}

func GlobalInitialized(g *ssa.Global) bool {
	if g != nil {
		if init := g.Pkg.Func("init"); init != nil {
			for _, block := range init.Blocks {
				for _, instr := range block.Instrs {
					if store, ok := instr.(*ssa.Store); ok && store.Addr == g {
						return true
					}
				}
			}
		}
	}
	return false
}

package bytecode

import (
	"go/types"
	"maps"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/replstate"
	"golang.org/x/tools/go/ssa"
)

type replRevision struct {
	*replstate.State
	namedTypes map[namedTypeKey]namedTypeEntry
	functions  map[*ssa.Function]replFunction
	prog       *ssa.Program
	resolve    func(string) (reflect.Value, bool)
}

type replFunction struct {
	fn  *interp.Function
	typ reflect.Type
}

type namedTypeKey struct{ path, name string }

type namedTypeEntry struct {
	typ         reflect.Type
	fingerprint string
}

func replNamedKey(t *types.Named) (namedTypeKey, bool) {
	obj := t.Obj()
	if pkg := obj.Pkg(); pkg != nil && obj.Parent() == pkg.Scope() {
		name := obj.Name()
		if args := t.TypeArgs(); args.Len() != 0 {
			parts := make([]string, args.Len())
			for i := range parts {
				parts[i] = types.TypeString(args.At(i), replQualifier)
			}
			name += "[" + strings.Join(parts, ",") + "]"
		}
		return namedTypeKey{pkg.Path(), name}, true
	}
	return namedTypeKey{}, false
}

func replQualifier(p *types.Package) string {
	if p.Name() == "main" {
		return "main"
	}
	return p.Path()
}

func replNamedFingerprint(t *types.Named) string {
	var b strings.Builder
	b.WriteString(types.TypeString(t.Underlying(), replQualifier))
	if n := t.NumMethods(); n != 0 {
		methods := make([]string, n)
		for i := range methods {
			m := t.Method(i)
			methods[i] = m.Name() + types.TypeString(m.Type(), replQualifier)
		}
		sort.Strings(methods)
		b.WriteString("|")
		b.WriteString(strings.Join(methods, ";"))
	}
	return b.String()
}

func runREPL(ctx *ixgo.Context, pkg *ssa.Package, prev *replRevision, config interp.Config, resolve func(string) (reflect.Value, bool), hook func(*ssa.Function) (interp.Instruction, interp.Instruction), capture func([]reflect.Type, []any)) (*interp.Interp, *replRevision, error) {
	var last *replstate.State
	if prev != nil {
		last = prev.State
	}
	s := &replRevision{State: replstate.Next(last), namedTypes: make(map[namedTypeKey]namedTypeEntry), functions: make(map[*ssa.Function]replFunction), prog: pkg.Prog, resolve: resolve}
	if prev != nil {
		maps.Copy(s.namedTypes, prev.namedTypes)
	}
	layouts := make(map[string]replstate.Layout)
	typeIDs := make(map[bc.TypeID]bool)
	c := &Compiler{ctx: ctx, Config: config, ResolveHost: resolve, funcHook: hook,
		recordType: func(_ ssa.Member, id bc.TypeID) { typeIDs[id] = true }}
	bodies := make(map[*ssa.Function]*interp.Function)
	source := make(map[int]*ssa.Function)
	captures := make(map[int]map[int][]bc.TypeID)
	var callbacks callbackSources
	bound := make(map[*interp.Function]bytecodeexec.Code)
	enc := bc.NewTypeEncoder()
	p, err := c.lowerWithLayout(pkg, enc, func(index int, f *functionCompiler) {
		source[index] = f.fn
		callbacks.collect(index, f)
		if f.fn.Pkg != pkg || (f.fn.Name() != "main" && f.fn.Name() != "init") {
			return
		}
		layouts[f.fn.Name()] = replstate.Layout{Regs: f.regs, Code: f.sourceInstrs}
		if f.fn.Name() != "main" || capture == nil {
			return
		}
		for pc, in := range f.sourceInstrs {
			call, ok := in.(*ssa.Call)
			if !ok {
				continue
			}
			results := replstate.CallResults(call)
			if results == nil {
				continue
			}
			if captures[index] == nil {
				captures[index] = make(map[int][]bc.TypeID)
			}
			ids := make([]bc.TypeID, results.Len())
			for j := range ids {
				ids[j] = f.typ(results.At(j).Type())
			}
			captures[index][pc] = ids
		}
	})
	if err != nil {
		return nil, nil, err
	}
	i, err := c.linkWithOptions(p, enc, func(o *bytecodebind.Options) {
		callbacks.bind(c, o)
		o.SourceFileSet = pkg.Prog.Fset
		o.ReuseNamedType = func(t *types.Named) reflect.Type {
			k, ok := replNamedKey(t)
			if !ok {
				return nil
			}
			entry, ok := s.namedTypes[k]
			if !ok || entry.fingerprint != replNamedFingerprint(t) {
				return nil
			}
			return entry.typ
		}
		o.BoundNamedType = func(t *types.Named, rt reflect.Type) {
			if k, ok := replNamedKey(t); ok {
				s.namedTypes[k] = namedTypeEntry{typ: rt, fingerprint: replNamedFingerprint(t)}
			}
		}
		o.ForceNamedType = func(id bc.TypeID) bool { return typeIDs[id] }

		lookup := o.ResolveGlobal
		o.ResolveGlobal = func(name string) (reflect.Value, bool) {
			if addr, ok := s.Globals[name]; ok {
				return reflect.ValueOf(addr), true
			}
			return lookup(name)
		}
		o.BoundGlobals = func(values map[string]interp.Value) {
			for name, v := range values {
				s.Globals[name] = v
			}
		}
		o.BoundCode = func(index int, fn *interp.Function, code bytecodeexec.Code, rt func(bc.TypeID) (reflect.Type, error)) error {
			if src := source[index]; src != nil {
				bodies[src] = fn
				if p.Functions[index].Signature != 0 {
					typ, err := rt(p.Functions[index].Signature)
					if err != nil {
						return err
					}
					s.functions[src] = replFunction{fn: fn, typ: typ}
				}
			}
			bound[fn] = code
			for pc, ids := range captures[index] {
				ts := make([]reflect.Type, len(ids))
				for j, id := range ids {
					t, err := rt(id)
					if err != nil {
						return err
					}
					ts[j] = t
				}
				result := code[pc].Result
				code[pc].AfterCall = func(fr *interp.Frame) {
					if fr.Function.Interp.Exited() {
						return
					}
					v := fr.Get(result)
					if len(ts) == 1 {
						capture(ts, []any{v})
					} else if tuple, ok := v.(interp.Tuple); ok {
						capture(ts, tuple)
					}
				}
			}
			return nil
		}
	})
	if err != nil {
		return nil, nil, err
	}
	err = s.Run(last, pkg, i, func(fn *ssa.Function) *interp.Function { return bodies[fn] }, layouts, func(f *interp.Function, pc int) { bound[f][pc].Skip = true })
	if err != nil {
		return nil, nil, err
	}
	return i, s, nil
}

func (s *replRevision) LookupSymbol(m ssa.Member) (any, bool) {
	if m == nil || m.Package() == nil || (s.prog != nil && m.Package().Prog != s.prog) {
		return nil, false
	}
	switch m := m.(type) {
	case *ssa.Global:
		v, ok := s.Globals[m.String()]
		return v, ok
	case *ssa.NamedConst:
		return m.Value.Value, true
	case *ssa.Type:
		t := m.Type()
		if g, ok := t.(interface {
			TypeParams() *types.TypeParamList
			TypeArgs() *types.TypeList
		}); ok && g.TypeParams().Len() > g.TypeArgs().Len() {
			return nil, false
		}
		rt := s.runtimeType(t)
		return rt, rt != nil
	case *ssa.Function:
		if uninstantiated(m) {
			return nil, false
		}
		if f, ok := s.functions[m]; ok && f.fn != nil && f.typ != nil {
			return f.fn.MakeFunction(f.typ, nil).Interface(), true
		}
		if len(m.Blocks) == 0 && s.resolve != nil {
			if v, ok := s.resolve(m.String()); ok && v.IsValid() && v.Kind() == reflect.Func && !v.IsNil() {
				return v.Interface(), true
			}
		}
	}
	return nil, false
}

func (s *replRevision) runtimeType(t types.Type) reflect.Type {
	t = types.Unalias(t)
	switch t := t.(type) {
	case *types.Named:
		if k, ok := replNamedKey(t); ok {
			if entry, ok := s.namedTypes[k]; ok {
				return entry.typ
			}
		}
	case *types.Basic:
		return replBasicType(t.Kind())
	case *types.Pointer:
		if elem := s.runtimeType(t.Elem()); elem != nil {
			return reflect.PointerTo(elem)
		}
	case *types.Slice:
		if elem := s.runtimeType(t.Elem()); elem != nil {
			return reflect.SliceOf(elem)
		}
	case *types.Array:
		if elem := s.runtimeType(t.Elem()); elem != nil {
			return reflect.ArrayOf(int(t.Len()), elem)
		}
	case *types.Map:
		key, elem := s.runtimeType(t.Key()), s.runtimeType(t.Elem())
		if key != nil && elem != nil {
			return reflect.MapOf(key, elem)
		}
	case *types.Chan:
		if elem := s.runtimeType(t.Elem()); elem != nil {
			return reflect.ChanOf(replChanDir(t.Dir()), elem)
		}
	case *types.Interface:
		if t.NumMethods() == 0 {
			return reflect.TypeFor[any]()
		}
	}
	return nil
}

func replChanDir(dir types.ChanDir) reflect.ChanDir {
	switch dir {
	case types.SendOnly:
		return reflect.SendDir
	case types.RecvOnly:
		return reflect.RecvDir
	}
	return reflect.BothDir
}

func replBasicType(k types.BasicKind) reflect.Type {
	switch k {
	case types.Bool:
		return reflect.TypeFor[bool]()
	case types.Int:
		return reflect.TypeFor[int]()
	case types.Int8:
		return reflect.TypeFor[int8]()
	case types.Int16:
		return reflect.TypeFor[int16]()
	case types.Int32:
		return reflect.TypeFor[int32]()
	case types.Int64:
		return reflect.TypeFor[int64]()
	case types.Uint:
		return reflect.TypeFor[uint]()
	case types.Uint8:
		return reflect.TypeFor[uint8]()
	case types.Uint16:
		return reflect.TypeFor[uint16]()
	case types.Uint32:
		return reflect.TypeFor[uint32]()
	case types.Uint64:
		return reflect.TypeFor[uint64]()
	case types.Uintptr:
		return reflect.TypeFor[uintptr]()
	case types.Float32:
		return reflect.TypeFor[float32]()
	case types.Float64:
		return reflect.TypeFor[float64]()
	case types.Complex64:
		return reflect.TypeFor[complex64]()
	case types.Complex128:
		return reflect.TypeFor[complex128]()
	case types.String:
		return reflect.TypeFor[string]()
	case types.UnsafePointer:
		return reflect.TypeFor[unsafe.Pointer]()
	}
	return nil
}

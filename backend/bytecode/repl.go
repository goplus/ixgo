package bytecode

import (
	"go/types"
	"maps"
	"reflect"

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
	namedTypes map[namedTypeKey]reflect.Type
}

type namedTypeKey struct{ path, name string }

func replNamedKey(t *types.Named) (namedTypeKey, bool) {
	obj := t.Obj()
	if pkg := obj.Pkg(); pkg != nil && obj.Parent() == pkg.Scope() {
		return namedTypeKey{pkg.Path(), obj.Name()}, true
	}
	return namedTypeKey{}, false
}

func runREPL(ctx *ixgo.Context, pkg *ssa.Package, prev *replRevision, config interp.Config, resolve func(string) (reflect.Value, bool), hook func(*ssa.Function) (interp.Instruction, interp.Instruction), capture func([]reflect.Type, []any)) (*interp.Interp, *replRevision, error) {
	var last *replstate.State
	if prev != nil {
		last = prev.State
	}
	s := &replRevision{State: replstate.Next(last), namedTypes: make(map[namedTypeKey]reflect.Type)}
	if prev != nil {
		maps.Copy(s.namedTypes, prev.namedTypes)
	}
	layouts := make(map[string]replstate.Layout)
	c := &Compiler{ctx: ctx, Config: config, ResolveHost: resolve, funcHook: hook}
	bodies := make(map[*ssa.Function]*interp.Function)
	source := make(map[int]*ssa.Function)
	captures := make(map[int]map[int][]bc.TypeID)
	var callbacks callbackSources
	bound := make(map[*interp.Function]bytecodeexec.Code)
	p, err := c.lowerWithLayout(pkg, func(index int, f *functionCompiler) {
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
	i, err := c.linkWithOptions(p, func(o *bytecodebind.Options) {
		callbacks.bind(c, o)
		o.SourceFileSet = pkg.Prog.Fset
		o.ReuseNamedType = func(t *types.Named) reflect.Type {
			if k, ok := replNamedKey(t); ok {
				return s.namedTypes[k]
			}
			return nil
		}
		o.BoundNamedType = func(t *types.Named, rt reflect.Type) {
			if k, ok := replNamedKey(t); ok {
				s.namedTypes[k] = rt
			}
		}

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
			bodies[source[index]] = fn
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
	switch m := m.(type) {
	case *ssa.Global:
		v, ok := s.Globals[m.String()]
		return v, ok
	case *ssa.NamedConst:
		return m.Value.Value, true
	}
	return nil, false
}

// Package stack compiles SSA packages for the shared stack interpreter.
package stack

import (
	"fmt"
	"go/types"
	"maps"
	"reflect"
	"slices"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/stackbind"
	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// Compiler uses a source context to resolve host types and packages.
// A compilation must have exclusive use of the context and SSA program.
type Compiler struct {
	ctx *ixgo.Context
	// Config controls execution in the resulting interpreter.
	Config interp.Config
	// ResolveHost optionally supplies host function values by SSA symbol.
	ResolveHost func(string) (reflect.Value, bool)
}

// NewCompiler creates a stack compiler for packages loaded with ctx.
func NewCompiler(ctx *ixgo.Context) *Compiler {
	return &Compiler{ctx: ctx, Config: interp.Config{CallForPool: 64,
		DisableRecover:                 ctx.Mode&ixgo.DisableRecover != 0,
		DisableDynamicFuncCallAnalysis: ctx.Mode&ixgo.DisableDynamicFuncCallAnalysis != 0,
		EnablePrintAny:                 ctx.Mode&ixgo.EnablePrintAny != 0,
	}}
}

// Compile binds a fresh interpreter. Call RunInit before running package code.
func (c *Compiler) Compile(pkg *ssa.Package) (out *interp.Interp, err error) {
	if pkg == nil || pkg.Prog == nil || pkg.Pkg == nil {
		return nil, fmt.Errorf("stack: missing SSA package")
	}
	defer func() {
		if p := recover(); p != nil {
			out = nil
			if e, ok := p.(error); ok {
				err = fmt.Errorf("stack: %w", e)
			} else {
				err = fmt.Errorf("stack: %v", p)
			}
		}
	}()
	b := &compilation{
		compiler: c, prog: pkg.Prog, runtime: interp.New(c.Config),
		functions: make(map[*ssa.Function]*interp.Function),
		started:   make(map[*ssa.Function]bool), globals: make(map[*ssa.Global]any),
	}
	b.record = typesrecord.New(reflectx.NewContext(), &pkg.Prog.MethodSets, c.ctx.Loader, b, nil, c.ctx.Mode&ixgo.CheckGopOverloadFunc != 0)
	for _, name := range slices.Sorted(maps.Keys(pkg.Members)) {
		fn, ok := pkg.Members[name].(*ssa.Function)
		if !ok || len(fn.Blocks) == 0 || uninstantiated(fn) {
			continue
		}
		f := b.reserve(fn)
		b.runtime.BindEntry(name, f)
	}
	// Type conversion reserves reflection-only functions. Drain all such targets
	// before publishing the interpreter.
	for n := 0; n < len(b.pending); n++ {
		fn := b.pending[n]
		f := b.bind(fn)
		if recv := fn.Signature.Recv(); recv != nil {
			b.runtime.BindMethod(b.runtimeType(recv.Type()), fn.Name(), f)
		}
	}
	return b.runtime, nil
}

func uninstantiated(fn *ssa.Function) bool {
	return fn.TypeParams().Len() != 0 && len(fn.TypeArgs()) == 0
}

type compilation struct {
	compiler  *Compiler
	prog      *ssa.Program
	runtime   *interp.Interp
	record    *typesrecord.TypesRecord
	functions map[*ssa.Function]*interp.Function
	started   map[*ssa.Function]bool
	pending   []*ssa.Function
	globals   map[*ssa.Global]any
}

func (b *compilation) reserve(fn *ssa.Function) *interp.Function {
	if f := b.functions[fn]; f != nil {
		return f
	}
	f := b.runtime.ReserveFunction(fn.Signature.Results().Len(), len(fn.Params), len(fn.FreeVars), 0)
	b.functions[fn] = f
	b.pending = append(b.pending, fn)
	return f
}

func (b *compilation) bind(fn *ssa.Function) *interp.Function {
	f := b.reserve(fn)
	if b.started[fn] {
		return f
	}
	b.started[fn] = true
	if args := fn.TypeArgs(); len(args) != 0 {
		b.record.EnterInstance(fn.TypeParams(), args)
		defer b.record.LeaveInstance()
	}
	if err := stackbind.CompileBody(f, fn, stackbind.Options{
		Type: b.runtimeType, Global: b.global, Tracker: b.compiler.Config.ExecutionTracker,
		CacheFieldAddr: b.compiler.ctx.Mode&ixgo.EnableCachedReg != 0,
		Resolve: func(fn *ssa.Function) (any, bool) {
			if len(fn.Blocks) != 0 {
				return b.bind(fn), true
			}
			return b.host(fn)
		},
	}); err != nil {
		panic(err)
	}
	f.AssignPCs(len(f.Instructions))
	return f
}

func (b *compilation) runtimeType(t types.Type) reflect.Type {
	rt, _ := b.record.ToType(t)
	if rt == nil {
		panic(fmt.Errorf("no runtime type for %s", t))
	}
	return rt
}

func (b *compilation) global(g *ssa.Global) (any, bool) {
	if v, ok := b.globals[g]; ok {
		return v, true
	}
	var v reflect.Value
	if pkg, ok := b.compiler.ctx.Loader.Installed(g.Pkg.Pkg.Path()); ok {
		v = pkg.Vars[g.Name()]
	}
	if !v.IsValid() {
		if init := g.Pkg.Func("init"); init == nil || len(init.Blocks) == 0 {
			return nil, false
		}
		v = reflect.New(b.runtimeType(g.Type().Underlying().(*types.Pointer).Elem()))
	}
	addr := v.Interface()
	b.globals[g] = addr
	return addr, true
}

func (b *compilation) host(fn *ssa.Function) (reflect.Value, bool) {
	if resolve := b.compiler.ResolveHost; resolve != nil {
		if v, ok := resolve(fn.String()); ok {
			return v, true
		}
	}
	loader := b.compiler.ctx.Loader
	if recv := fn.Signature.Recv(); recv != nil {
		if t, ok := loader.LookupReflect(recv.Type()); ok {
			if m, ok := reflectx.MethodByName(t, fn.Name()); ok {
				return m.Func, true
			}
		}
	} else if fn.Pkg != nil {
		path := fn.Pkg.Pkg.Path()
		switch path + "." + fn.Name() {
		case "runtime.Goexit":
			return reflect.ValueOf((*interp.Frame).Goexit), true
		case "os.Exit":
			return reflect.ValueOf(func(fr *interp.Frame, code int) { fr.Function.Interp.Exit(code) }), true
		}
		if pkg, ok := loader.Installed(path); ok {
			if v, ok := pkg.Funcs[fn.Name()]; ok {
				return v, true
			}
			if fn.Name() == "init" {
				return reflect.ValueOf(func() {}), true
			}
		}
	}
	return reflect.Value{}, false
}

// FindMethod binds reflection slots while types are constructed. The returned
// closure owns only the executable identity and the runtime signature.
func (b *compilation) FindMethod(mt reflect.Type, method *types.Func) func([]reflect.Value) []reflect.Value {
	fn := b.prog.LookupMethod(method.Signature().Recv().Type(), method.Pkg(), method.Name())
	if fn != nil {
		if len(fn.Blocks) != 0 {
			f := b.reserve(fn)
			return func(args []reflect.Value) []reflect.Value { return f.CallReflect(mt, args, nil) }
		}
		if v, ok := b.host(fn); ok {
			if v.Type().IsVariadic() {
				return v.CallSlice
			}
			return v.Call
		}
	}
	panic(fmt.Errorf("unresolved method %s", method.FullName()))
}

// Package stack compiles SSA packages for the shared stack interpreter.
package stack

import (
	"fmt"
	"github.com/goplus/ixgo/internal/ssalink"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/replstate"
	"github.com/goplus/ixgo/internal/ssarules"
	"github.com/goplus/ixgo/internal/stackbind"
	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// Compiler uses a source context to resolve host types and packages.
// A compilation must have exclusive use of the context and SSA program.
type Compiler struct {
	ctx      *ixgo.Context
	funcHook func(*ssa.Function) (interp.Instruction, interp.Instruction)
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
		EnableTracing:                  ctx.Mode&ixgo.EnableTracing != 0,
	}}
}

// Compile binds a fresh interpreter. Call RunInit before running package code.
func (c *Compiler) Compile(pkg *ssa.Package) (out *interp.Interp, err error) {
	b, err := c.compileState(pkg, nil)
	if err != nil {
		return nil, err
	}
	return b.runtime, nil
}

func (c *Compiler) compileState(pkg *ssa.Package, session *replRunState) (out *compilation, err error) {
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
		compiler: c, prog: pkg.Prog,
		linkingGlobals: make(map[*ssa.Global]bool),
		functions:      make(map[*ssa.Function]*interp.Function),
		started:        make(map[*ssa.Function]bool), globals: make(map[*ssa.Global]any), repl: session,
	}
	b.links, err = ssalink.IndexLinks(pkg.Prog, func(p *ssa.Package) []*load.LinkSym {
		if src := c.ctx.SourcePackage(p.Pkg.Path()); src != nil && src.Package == p.Pkg {
			return src.Links
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if session == nil && c.Config.ExecutionTracker == nil && !c.Config.EnableTracing {
		b.memo = c.ctx.MemoOptimizer()
	}
	config := c.Config
	config.LookupExternalMethod = func(typ reflect.Type, name string) (reflect.Value, bool) {
		return hostbind.LookupMethod(typ, name, b.compiler.ctx.LookupExternalMethod, b.record.LookupLocalTypes)
	}
	b.runtime = interp.New(config)
	b.record = typesrecord.New(reflectx.NewContext(), &pkg.Prog.MethodSets, c.ctx.Loader, b, c.ctx.NestedMap(), c.ctx.Mode&ixgo.CheckGopOverloadFunc != 0)
	defer func() {
		if out == nil {
			b.record.ResetContext()
		}
	}()
	if check := c.ctx.MethodChecker; check != nil {
		b.record.SetMethodChecker(check(c.ctx, pkg.Prog))
	}
	if session == nil {
		b.runtime.SetIcallContext(b.record)
	}

	for _, name := range slices.Sorted(maps.Keys(pkg.Members)) {
		m := pkg.Members[name]
		if fn, ok := m.(*ssa.Function); ok && (len(fn.Blocks) > 0 || func() bool {
			v, ok := b.external(fn.String())
			if !ok {
				return false
			}
			if v.Kind() != reflect.Func || v.IsNil() {
				panic(fmt.Errorf("stack: external %s must be a function", fn))
			}
			return true
		}() || b.links.Function(fn) != nil) {
			if uninstantiated(fn) {
				continue
			}
			b.runtime.BindEntry(name, b.reserve(fn))
			b.runtime.BindEntryType(name, b.runtimeType(fn.Signature))
			continue
		}
		// Only source declarations are public symbols (exclude the SSA init guard).
		if pkg.Pkg.Scope().Lookup(name) == nil {
			continue
		}
		if v, ok := b.LookupSymbol(m); ok {
			b.runtime.BindSymbol(name, v)
		}
	}
	if session != nil {
		for _, im := range pkg.Pkg.Imports() {
			if sp := pkg.Prog.ImportedPackage(im.Path()); sp != nil && c.ctx.SourcePackage(im.Path()) != nil {
				for _, name := range slices.Sorted(maps.Keys(sp.Members)) {
					if f, ok := sp.Members[name].(*ssa.Function); ok && len(f.Blocks) > 0 && !uninstantiated(f) {
						b.reserve(f)
					}
				}
			}
		}
	}
	// Interface dispatch needs the method set of the concrete receiver,
	// including wrappers for value methods called through a pointer.
	for _, typ := range pkg.Prog.RuntimeTypes() {
		if _, native := c.ctx.Loader.LookupReflect(typ); native || types.IsInterface(typ) {
			continue
		}
		set := pkg.Prog.MethodSets.MethodSet(typ)
		for j := 0; j < set.Len(); j++ {
			sel := set.At(j)
			if len(sel.Index()) > 1 {
				recv := sel.Obj().(*types.Func).Signature().Recv().Type()
				if _, native := c.ctx.Loader.LookupReflect(recv); native {
					continue // Host methods use the embedded receiver's native binding.
				}
			}
			if fn := pkg.Prog.MethodValue(sel); fn != nil && len(fn.Blocks) != 0 && !uninstantiated(fn) {
				b.reserve(fn)
			}
		}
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
	return b, nil
}

func uninstantiated(fn *ssa.Function) bool {
	return fn.TypeParams().Len() != 0 && len(fn.TypeArgs()) == 0
}

type compilation struct {
	links          ssalink.Links
	linkingGlobals map[*ssa.Global]bool
	compiler       *Compiler
	prog           *ssa.Program
	runtime        *interp.Interp
	record         *typesrecord.TypesRecord
	functions      map[*ssa.Function]*interp.Function
	started        map[*ssa.Function]bool
	pending        []*ssa.Function
	globals        map[*ssa.Global]any
	memo           ixgo.MemoPlugin
	repl           *replRunState
}

func (b *compilation) reserve(fn *ssa.Function) *interp.Function {
	if f := b.functions[fn]; f != nil {
		return f
	}
	f := b.runtime.ReserveFunction(fn.Signature.Results().Len(), fn.Signature.Params().Len()+boolInt(fn.Signature.Recv() != nil), len(fn.FreeVars), 0)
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
	ext, ok := b.externalFunction(fn)
	if !ok {
		if link := b.links.Function(fn); link != nil {
			ext, ok = b.linkedFunction(fn, link), true
		}
	}
	if ok {
		f.Stack = make([]interp.Value, f.Results+f.Args)
		args := make([]interp.Register, f.Args)
		for j := range args {
			args[j] = interp.Register(f.Results + j)
		}
		dests := make([]interp.Register, f.Results)
		for j := range dests {
			dests[j] = interp.Register(j)
		}
		ft := ext.Type()
		if ft.NumIn()-boolInt(interp.HasFrameParameter(ft)) != f.Args || ft.NumOut() != f.Results {
			panic(fmt.Errorf("external %s has incompatible arity: %s", fn, ft))
		}
		f.Instructions = []interp.Instruction{stackbind.BindExternal(ext, -1, args, dests), interp.RunReturn0}
		f.AssignPCs(len(f.Instructions))
		return f
	}
	if args := fn.TypeArgs(); len(args) != 0 {
		b.record.EnterInstance(fn.TypeParams(), args)
		defer b.record.LeaveInstance()
	}
	var eval func(*ssa.Call, ...any)
	var layout func(map[ssa.Value]interp.Register, []ssa.Instruction)
	var entryAfter func(ssa.Instruction) bool
	if b.repl != nil && fn.Pkg == b.repl.pkg && (fn.Name() == "main" || fn.Name() == "init") {
		if fn.Name() == "main" {
			eval = b.captureReplCall
		}
		entryAfter = replstate.Marker
		layout = func(regs map[ssa.Value]interp.Register, code []ssa.Instruction) {
			b.repl.layouts[fn.Name()] = replstate.Layout{Regs: regs, Code: code}
		}
	}
	var enter, leave interp.Instruction
	if hook := b.compiler.funcHook; hook != nil {
		enter, leave = hook(fn)
	}
	if err := stackbind.CompileBody(f, fn, stackbind.Options{
		Enter: enter, Leave: leave, EntryAfter: entryAfter, Debug: b.compiler.Config.Debug, Trace: b.compiler.Config.EnableTracing,
		PreserveDiagnosticSource: b.compiler.Config.PanicFunc != nil,
		GC:                       b.compiler.ctx.Mode&ixgo.ExperimentalSupportGC != 0,
		Type:                     b.runtimeType, Global: b.global, Tracker: b.compiler.Config.ExecutionTracker,
		CacheFieldAddr: b.compiler.ctx.Mode&ixgo.EnableCachedReg != 0,
		AssertionError: b.assertionError,
		Layout:         layout, EvalCall: eval, Memo: b.memo, MethodVersion: b.compiler.ctx.ExternalVersion,
		Direct:         b.directCall,
		ResolveMethod:  b.resolveMethod,
		SkipArrayDeref: ssarules.SkipArrayRangeDeref,
		Resolve: func(fn *ssa.Function) (any, bool) {
			if len(fn.Blocks) != 0 || b.links.Function(fn) != nil {
				return b.bind(fn), true
			}
			return b.host(fn)
		},
	}); err != nil {
		panic(err)
	}
	name := fn.String()
	runtimeName, autogenerated := interp.FormatRuntimeName(name, fn.Signature.Recv() == nil && fn.Signature.Params().Len() > 0 && types.IsInterface(fn.Signature.Params().At(0).Type()))
	entry := fn.Pos()
	if autogenerated || strings.Contains(runtimeName, "struct{") {
		entry = token.NoPos
	}
	if syntax := fn.Syntax(); fn.Synthetic == "" && syntax != nil {
		entry = syntax.Pos()
	}
	f.Metadata.Name = name
	f.Metadata.RuntimeName = runtimeName
	f.Metadata.Entry = entry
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
	if b.repl != nil {
		if addr, ok := b.repl.Globals[g.String()]; ok {
			b.globals[g] = addr
			return addr, true
		}
	}
	v, found := b.external(g.String())
	if !found {
		v = reflect.Value{}
	}
	if v.IsValid() && v.Type() != b.runtimeType(g.Type()) {
		panic(fmt.Errorf("stack: external %s has type %s; want %s", g, v.Type(), b.runtimeType(g.Type())))
	}
	if pkg, ok := b.compiler.ctx.Loader.Installed(g.Pkg.Pkg.Path()); !v.IsValid() && ok {
		v = hostbind.LocalGlobal(b.runtime, pkg, g.Name())
		if !v.IsValid() {
			v = pkg.Vars[g.Name()]
		}
	}
	if !v.IsValid() {
		if link := b.links.Global(g); link != nil {
			if b.linkingGlobals[g] {
				panic(fmt.Errorf("cyclic //go:linkname %s", link))
			}
			b.linkingGlobals[g] = true
			v = b.linkedGlobal(g, link)
			delete(b.linkingGlobals, g)
		}
	}
	if !v.IsValid() {
		if init := g.Pkg.Func("init"); init == nil || len(init.Blocks) == 0 {
			return nil, false
		}
		v = reflect.New(b.runtimeType(g.Type().Underlying().(*types.Pointer).Elem()))
	}
	addr := v.Interface()
	b.globals[g] = addr
	if b.repl != nil {
		b.repl.Globals[g.String()] = addr
	}
	return addr, true
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (b *compilation) external(name string) (reflect.Value, bool) {
	if resolve := b.compiler.ResolveHost; resolve != nil {
		return resolve(name)
	}
	return b.compiler.ctx.LookupExternal(name)
}

func (b *compilation) externalFunction(fn *ssa.Function) (reflect.Value, bool) {
	v, ok := b.external(fn.String())
	if !ok {
		return reflect.Value{}, false
	}
	if v.Kind() != reflect.Func || v.IsNil() {
		panic(fmt.Errorf("stack: external %s must be a function", fn))
	}
	want := b.runtimeType(fn.Signature)
	if recv := fn.Signature.Recv(); recv != nil {
		want = hostbind.WithReceiver(want, b.runtimeType(recv.Type()))
	}
	if adapted, err := hostbind.AdaptExternalCall(v, want, fn.String()); err == nil {
		v = adapted
	}
	return v, true
}

func (b *compilation) hasExternalFunction(fn *ssa.Function) bool {
	_, ok := b.externalFunction(fn)
	return ok
}

func (b *compilation) host(fn *ssa.Function) (reflect.Value, bool) {
	if v, ok := b.externalFunction(fn); ok {
		return v, true
	}
	if fn.Pkg == nil && fn.Signature.Recv() == nil {
		return reflect.Value{}, false
	}
	var path string
	var recv types.Type
	if fn.Pkg != nil {
		path = fn.Pkg.Pkg.Path()
	}
	if v := fn.Signature.Recv(); v != nil {
		recv = v.Type()
	}
	return b.hostBindings().InstalledFunction(path, fn.Name(), recv)
}

func (b *compilation) hostBindings() hostbind.Resolver {
	ctx := b.compiler.ctx
	return hostbind.Resolver{External: b.external, Installed: ctx.Loader.Installed, ReflectType: ctx.Loader.LookupReflect}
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

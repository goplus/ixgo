//go:build instruction

package ixgo

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"sort"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/load"
	"golang.org/x/tools/go/ssa"
)

// bytecodeExportInfo keeps relocation recipes independent of SSA register maps.
type bytecodeExportInfo struct {
	statics       map[register]bytecodeStaticSymbol
	namedResults  []register
	injectReturns []int
	numeric       *numericBindingInput
	pkg, member   string
}

type bytecodeStaticSymbol struct {
	symbol   string
	name     string
	pkg      string
	receiver types.Type
	global   bool
}

func captureBytecodeExport(p *compileFunction, namedResults []register, injectReturns []int) {
	f := p.fn
	if f.Interp.config.Mode&EnableBytecodeDispatch == 0 {
		return
	}
	f.export.namedResults = namedResults
	f.export.injectReturns = injectReturns
	for v, encoded := range p.index {
		r := register(encoded & 0xffffff)
		var sym bytecodeStaticSymbol
		switch v := v.(type) {
		case *ssa.Function:
			if v.Blocks != nil || f.stack[r] == nil {
				continue
			}
			sym.symbol, sym.name = v.String(), v.Name()
			if v.Pkg != nil {
				sym.pkg = v.Pkg.Pkg.Path()
			}
			if recv := v.Signature.Recv(); recv != nil {
				sym.receiver = recv.Type()
			}
		case *ssa.Global:
			sym.symbol, sym.global = v.String(), true
		default:
			continue
		}
		if f.export.statics == nil {
			f.export.statics = make(map[register]bytecodeStaticSymbol)
		}
		f.export.statics[r] = sym
	}
}

func (e *bytecodeEncoder) runtimeSourceType(id bc.TypeID) types.Type {
	if t := e.types.Type(id); t != nil {
		return t
	}
	return types.Typ[types.Invalid]
}

// ExportBytecode captures executable descriptions and relocation recipes. Global
// values are initialized anew by RunInit after loading. Compile with
// EnableBytecodeDispatch; tracing and REPL evaluation require source compilation.
// Export uses the package and member metadata captured during source compilation.
// The caller must ensure the interpreter and its context are idle throughout
// export, including interpreted goroutines and callbacks. Artifact bytes are not
// guaranteed to be deterministic across exports.
func (i *Interp) ExportBytecode() (b *Bytecode, err error) {
	defer func() {
		if v := recover(); v != nil {
			b = nil
			err = fmt.Errorf("ixgo bytecode export: %v", v)
		}
	}()
	if i.config.Mode&EnableBytecodeDispatch == 0 {
		return nil, fmt.Errorf("ixgo bytecode: export requires EnableBytecodeDispatch")
	}
	if i.exportRestricted {
		return nil, fmt.Errorf("ixgo bytecode: tracing, eval and execution hooks require source compilation")
	}
	if i.loadedBytecode != nil {
		return &Bytecode{program: i.loadedBytecode.program, skipRuntimeChecks: i.loadedBytecode.skipRuntimeChecks}, nil
	}
	if i.exportCompiling {
		return nil, fmt.Errorf("ixgo bytecode: export requires successful compilation")
	}
	if !i.dispatchCompiled {
		return nil, fmt.Errorf("ixgo bytecode: export requires EnableBytecodeDispatch at compile time")
	}
	if i.exportMainPath == "" {
		return nil, fmt.Errorf("ixgo bytecode: missing main package path")
	}
	if i.config.Mode&bytecodeStructuralMode != i.compiledMode {
		return nil, fmt.Errorf("ixgo bytecode: structural mode changed after compilation")
	}
	e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder(), functions: make(map[*function]uint32), globals: make(map[bytecodeGlobalKey]string), externals: make(map[string]bc.External), externalNames: make(map[bytecodeFunctionKey]string), hostGlobals: i.exportHost.globalTypes, usedGlobals: make(map[string]bool)}
	p := bc.Program{Version: bc.Version, GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler, Mode: bc.Mode(i.compiledMode), Main: i.exportMainPath, GC: i.gcEnabled}
	var functions []*function
	for _, f := range i.funcs {
		if len(f.Code) != 0 {
			functions = append(functions, f)
		}
	}
	sort.Slice(functions, func(a, b int) bool {
		if functions[a].metadata.name == functions[b].metadata.name {
			return functions[a].base < functions[b].base
		}
		return functions[a].metadata.name < functions[b].metadata.name
	})
	for n, f := range functions {
		e.functions[f] = uint32(n + 1)
	}

	var globals []string
	for name := range i.globals {
		globals = append(globals, name)
	}
	sort.Strings(globals)
	// Host variables are relocated to the runner's registered storage.
	maps.Copy(e.globals, i.exportHost.globals)
	for _, name := range globals {
		v := reflect.ValueOf(i.globals[name])
		if v.Kind() != reflect.Ptr {
			return nil, fmt.Errorf("ixgo bytecode: global %s has invalid storage", name)
		}
		if _, ok := e.globals[bytecodeGlobalStorage(v)]; !ok {
			e.globals[bytecodeGlobalStorage(v)] = name
		}
	}
	for _, name := range globals {
		v := reflect.ValueOf(i.globals[name])
		g := bc.Global{Name: name, Type: e.reflectType(v.Type().Elem())}
		if binding, ok := i.exportHost.globalBindings[name]; ok {
			g.External, g.Binding = true, binding
		}
		if canonical := e.globals[bytecodeGlobalStorage(v)]; !g.External && v.Type().Elem().Size() != 0 && canonical != name {
			g.Alias = canonical
			e.usedGlobals[canonical] = true
		}
		p.Globals = append(p.Globals, g)
	}
	p.Packages = slices.Clone(i.exportPackages)
	for _, m := range i.exportMembers {
		p.Members = append(p.Members, bc.Member{Package: m.pkg, Name: m.name, Kind: m.kind, Type: e.types.Add(m.typ), Value: m.value})
	}
	sort.Slice(p.Members, func(a, b int) bool {
		if p.Members[a].Package == p.Members[b].Package {
			return p.Members[a].Name < p.Members[b].Name
		}
		return p.Members[a].Package < p.Members[b].Package
	})
	sort.Slice(p.Packages, func(a, b int) bool { return p.Packages[a].Path < p.Packages[b].Path })
	for _, f := range functions {
		desc := bc.Function{Name: f.metadata.shortName, Signature: e.types.Add(f.metadata.signature), Args: f.narg, Results: f.nres, Env: f.nenv, Blocks: f.Blocks, Recover: f.Recover != nil, RecoverPC: f.bytecodeRecoverOffset(), CacheRegs: bytecodeCloneRegisters(f.cacheRegs), LocalRefs: bytecodeCloneRegisters(f.localRefs), ChildFrame: f.childFrameReg, HasGC: f.hasGCRegs, NameMetadata: f.metadata.name, Entry: f.metadata.entry, EntryPos: f.metadata.entryPos, Positions: f.metadata.sourcePositions, InterfaceThunk: f.metadata.interfaceThunk}
		desc.Package, desc.Member = f.export.pkg, f.export.member
		desc.NamedResults = bytecodeCloneRegisters(f.export.namedResults)
		desc.InjectReturns = slices.Clone(f.export.injectReturns)
		for _, r := range f.clearRanges {
			desc.ClearRanges = append(desc.ClearRanges, [2]register{r.start, r.end})
		}
		symbols := e.staticSymbols(f)
		desc.Stack = make([]bc.Value, len(f.stack))
		for reg, v := range f.stack {
			if ref, ok := symbols[register(reg)]; ok {
				desc.Stack[reg] = ref
			} else {
				desc.Stack[reg] = e.value(v)
			}
		}
		for _, d := range f.Code {
			desc.Code = append(desc.Code, bc.Instruction{d.Source, d.Op, d.Result, bytecodeCloneRegisters(d.Args), d.ArgKinds, bc.PackAux(e.instructionAux(d.Aux, d.Args, symbols)), d.RuntimeResult, bytecodeCloneRegisters(d.RuntimeArgs), d.RuntimeBound})
		}
		if f.hasGCRegs && i.gcEnabled {
			if len(f.Code) > maxEagerGCLivenessPCs {
				desc.GCPlan = exportBytecodeGCPlan(f.gcPlan)
			} else {
				desc.GCRegs = make([][]register, len(f.Code))
				for pc := range f.Code {
					desc.GCRegs[pc] = bytecodeCloneRegisters(f.gcRegsForPC(pc))
				}
			}
		}
		if input := f.export.numeric; input != nil {
			n := &bc.NumericInput{Types: make(map[register]bc.TypeID), Results: make([]bc.TypeID, len(input.results)), Boundaries: make([]bc.Boundary, len(input.boundaries))}
			for r, t := range input.types {
				n.Types[register(r)] = e.reflectType(t)
			}
			for j, t := range input.results {
				n.Results[j] = e.reflectType(t)
			}
			for j, x := range input.boundaries {
				n.Boundaries[j] = bc.Boundary{bytecodeCloneRegisters(x.reads), bytecodeCloneRegisters(x.writes)}
			}
			desc.Numeric = n
		}
		desc.Memo, err = describeBytecodeMemo(f, e.functions)
		if err != nil {
			return nil, err
		}

		p.Functions = append(p.Functions, desc)
	}
	for typ, methods := range i.msets {
		for name, f := range methods {
			id := e.functions[f]
			if id == 0 {
				return nil, fmt.Errorf("ixgo bytecode: missing method body %s.%s", typ, name)
			}
			p.Methods = append(p.Methods, bc.Method{e.reflectType(typ), name, id})
		}
	}
	sort.Slice(p.Methods, func(a, b int) bool {
		if p.Methods[a].Type == p.Methods[b].Type {
			return p.Methods[a].Name < p.Methods[b].Name
		}
		return p.Methods[a].Type < p.Methods[b].Type
	})
	if p.FileSet, err = bc.EncodeFileSet(i.sourceFileSet()); err != nil {
		return nil, err
	}
	for name := range e.usedGlobals {
		if t := e.hostGlobals[name]; t != nil {
			if _, local := i.globals[name]; !local {
				p.Globals = append(p.Globals, bc.Global{Name: name, Type: e.reflectType(t), External: true, Host: true})
			}
		}
	}
	sort.Slice(p.Globals, func(a, b int) bool { return p.Globals[a].Name < p.Globals[b].Name })
	for _, x := range e.externals {
		p.Externals = append(p.Externals, x)
	}
	sort.Slice(p.Externals, func(a, b int) bool { return p.Externals[a].Symbol < p.Externals[b].Symbol })
	for _, n := range e.runtimeNames {
		p.RuntimeTypeNames = append(p.RuntimeTypeNames, n)
	}
	sort.Slice(p.RuntimeTypeNames, func(a, b int) bool { return p.RuntimeTypeNames[a].Type < p.RuntimeTypeNames[b].Type })
	p.Types = e.types.Table()
	if e.err != nil {
		return nil, e.err
	}
	if e.types.Err() != nil {
		return nil, e.types.Err()
	}
	return &Bytecode{program: p}, nil
}

// Static symbols distinguish registrations that share a body or address.
func (e *bytecodeEncoder) staticSymbols(f *function) map[register]bc.Value {
	var refs map[register]bc.Value
	for reg, sym := range f.export.statics {
		v := f.stack[reg]
		if v == nil {
			continue
		}
		rt := reflect.TypeOf(v)
		var ref bc.Value
		if sym.global {
			ref = e.globalValue(e.reflectType(rt), sym.symbol)
		} else {
			if rt.Kind() != reflect.Func || reflect.ValueOf(v).IsNil() || e.interp.getMakeFuncVal(v) != nil {
				continue
			}
			ext, ok := e.externals[sym.symbol]
			if !ok {
				ext = bc.External{Symbol: sym.symbol, Name: sym.name, Package: sym.pkg, Signature: e.reflectType(rt)}
				if sym.receiver != nil {
					ext.Receiver = e.types.Add(sym.receiver)
				}
				if target, ok := e.interp.exportHost.functionLinks[sym.symbol]; ok {
					ext.Package, ext.Name, ext.Link = target.PkgPath, target.Name, true
				}
				e.externals[sym.symbol] = ext
				rememberBytecodeSymbol(e.externalNames, sym.symbol, reflect.ValueOf(v))
			}
			ref = bc.Value{Kind: bc.ValueExternal, Type: ext.Signature, Text: sym.symbol}
		}
		if refs == nil {
			refs = make(map[register]bc.Value)
		}
		refs[reg] = ref
	}
	return refs
}

func exportBytecodeGCPlan(plan *gcLivenessPlan) *bc.GCPlan {
	out := &bc.GCPlan{
		Registers: bytecodeCloneRegisters(plan.registers),
		Uses:      bytecodeCloneRegisters(plan.uses),
		Recover:   bytecodeCloneRegisters(plan.recover),
		Blocks:    make([]bc.GCBlock, len(plan.blocks)),
		Points:    make([]bc.GCPoint, len(plan.points)),
		Captures:  make([]bc.GCCapture, len(plan.captures)),
	}
	for i, b := range plan.blocks {
		block := &out.Blocks[i]
		block.LiveOut = bytecodeCloneRegisters(b.liveOut)
		block.IsRecover = b.isRecover
		block.Transfers = make([]bc.GCTransfer, len(b.transfers))
		for j, tr := range b.transfers {
			block.Transfers[j] = bc.GCTransfer{Def: tr.def, UseStart: tr.useStart, UseEnd: tr.useEnd}
		}
	}
	for i, pt := range plan.points {
		out.Points[i] = bc.GCPoint{Block: pt.block, Instr: pt.instr}
	}
	for i, c := range plan.captures {
		out.Captures[i] = bc.GCCapture{Result: c.result, Binds: slices.Clone(c.binds)}
	}
	return out
}

func bytecodeRuntimeType(t types.Type) bool { return bc.RuntimeType(t) }

type bytecodeExportMember struct {
	pkg, name string
	kind      bc.MemberKind
	typ       types.Type
	value     string
}

// bytecodeExportHost captures source linker metadata for bytecode relocation.
// Only dispatch compilation needs this catalog.
type bytecodeExportHost struct {
	scopes         map[string]*types.Scope
	globals        map[bytecodeGlobalKey]string
	globalTypes    map[string]reflect.Type
	globalBindings map[string]string
	funcs          map[bytecodeFunctionKey]string
	functionLinks  map[string]load.Linkname
	adapters       map[bytecodeFunctionKey]string
}

func rememberBytecodeSymbol(symbols map[bytecodeFunctionKey]string, name string, v reflect.Value) {
	if key, ok := bytecodeFuncKey(v); ok {
		if old := symbols[key]; old == "" || name < old {
			symbols[key] = name
		}
	}
}

func (i *Interp) captureBytecodeOrigin(ctx *Context) {
	i.exportRestricted = i.config.Mode&EnableTracing != 0 || i.execution != nil ||
		ctx.evalMode || ctx.evalCallFn != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil
	if i.exportRestricted {
		return
	}
	h := &i.exportHost
	h.scopes = make(map[string]*types.Scope)
	h.globals = make(map[bytecodeGlobalKey]string)
	h.globalTypes = make(map[string]reflect.Type)
	h.globalBindings = make(map[string]string)
	h.funcs = make(map[bytecodeFunctionKey]string)
	for _, pkg := range ctx.Loader.Packages() {
		path := pkg.Path()
		h.scopes[path] = pkg.Scope()
		if host, ok := ctx.Loader.Installed(path); ok {
			for name, v := range host.Vars {
				if v.Kind() == reflect.Ptr {
					symbol := path + "." + name
					key := bytecodeGlobalStorage(v)
					if old := h.globals[key]; old == "" || symbol < old {
						h.globals[key] = symbol
					}
					h.globalTypes[symbol] = v.Type().Elem()
				}
			}
			for name, v := range host.Funcs {
				rememberBytecodeSymbol(h.funcs, path+"."+name, v)
			}
		}
	}
	recordExternal := func(k, v any) bool {
		if value, ok := v.(reflect.Value); ok {
			rememberBytecodeSymbol(h.funcs, k.(string), value)
		}
		return true
	}
	ctx.override.Range(recordExternal)
	externValues.Range(recordExternal)
	h.adapters = make(map[bytecodeFunctionKey]string)
	directCallBindings.Range(func(k, v any) bool {
		rememberBytecodeSymbol(h.adapters, k.(string), reflect.ValueOf(v))
		return true
	})
	for name, value := range i.globals {
		if ext, ok := findExternValue(&ctx.override, name); ok && ext.Kind() == reflect.Ptr && bytecodeGlobalStorage(ext) == bytecodeGlobalStorage(reflect.ValueOf(value)) {
			h.globalBindings[name] = ""
		}
	}
	for _, pkg := range ctx.pkgs {
		for _, link := range pkg.Links {
			name := link.PkgPath + "." + link.Name
			target := &link.Linkname
			switch link.Kind {
			case ast.Var:
				if value, ok := i.globals[name]; ok {
					if ext, ok := findExternVar(&ctx.override, ctx.Loader, target.PkgPath, target.Name); ok && ext.Kind() == reflect.Ptr && bytecodeGlobalStorage(ext) == bytecodeGlobalStorage(reflect.ValueOf(value)) {
						h.globalBindings[name] = target.PkgPath + "." + target.Name
					}
				}
			case ast.Fun:
				if bound, ok := findExternValue(&ctx.override, name); ok {
					if ext, ok := findExternLinkFunc(&ctx.override, ctx.Loader, target); ok {
						key, valid := bytecodeFuncKey(ext)
						actual, bound := bytecodeFuncKey(bound)
						if valid && bound && key.pointer == actual.pointer && key.env == actual.env {
							if h.functionLinks == nil {
								h.functionLinks = make(map[string]load.Linkname)
							}
							h.functionLinks[name] = *target
						}
					}
				}
			}
		}
	}
}

func (c *Compiler) bindBytecodeMembers(i *Interp, packages []*ssa.Package) {
	for fn, r := range c.funcs {
		if r != nil && fn.Pkg != nil {
			r.fn.export.pkg = fn.Pkg.Pkg.Path()
			if fn.Pkg.Func(fn.Name()) == fn {
				r.fn.export.member = fn.Name()
			}
		}
	}
	for _, pkg := range packages {
		init := pkg.Func("init")
		host := init == nil || init.Blocks == nil
		path := pkg.Pkg.Path()
		i.exportPackages = append(i.exportPackages, bc.Package{path, pkg.Pkg.Name(), host})
		if host {
			continue
		}
		for name, m := range pkg.Members {
			switch m := m.(type) {
			case *ssa.Global:
				i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberGlobal, deref(m.Type()), ""})
			case *ssa.NamedConst:
				i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberConstant, m.Type(), m.Value.Value.ExactString()})
			case *ssa.Type:
				if !hasTypeParam(m.Type()) && bytecodeRuntimeType(m.Type()) {
					i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberType, m.Type(), ""})
				}
			}
		}
	}
}

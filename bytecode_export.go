//go:build instruction

package ixgo

import (
	"encoding/json"
	"fmt"
	"go/types"
	"reflect"
	"runtime"
	"sort"

	"golang.org/x/tools/go/ssa"
)

func (e *bytecodeEncoder) runtimeSourceType(id bytecodeTypeID) types.Type {
	if t := e.types.reverse[id]; t != nil {
		return t
	}
	return types.Typ[types.Invalid]
}

// ExportBytecode captures executable descriptions and relocation recipes. Global
// values are initialized anew by RunInit after loading. Compile with
// EnableBytecodeDispatch; tracing and REPL evaluation require source compilation.
func (i *Interp) ExportBytecode() (b *Bytecode, err error) {
	defer func() {
		if v := recover(); v != nil {
			b = nil
			err = fmt.Errorf("ixgo bytecode export: %v", v)
		}
	}()
	if i.ctx.Mode&EnableBytecodeDispatch == 0 {
		return nil, fmt.Errorf("ixgo bytecode: export requires EnableBytecodeDispatch")
	}
	if i.ctx.Mode&EnableTracing != 0 || i.ctx.evalMode || i.ctx.evalCallFn != nil || i.ctx.entryFunc != nil || i.ctx.leaveFunc != nil || i.execution != nil {
		return nil, fmt.Errorf("ixgo bytecode: tracing, eval and execution hooks require source compilation")
	}
	e := &bytecodeEncoder{interp: i, types: newBytecodeTypeEncoder(), functions: make(map[*function]uint32), globals: make(map[uintptr]string), externals: make(map[string]bytecodeExternal), externalValues: make(map[string]reflect.Value), externalIndex: make(map[externalFunctionKey]string), hostGlobals: make(map[string]reflect.Type), usedGlobals: make(map[string]bool)}
	p := bytecodeProgram{Version: bytecodeVersion, GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: Compiler, Mode: i.ctx.Mode, Main: i.mainpkg.Pkg.Path(), GC: i.gcEnabled}
	var functions []*function
	for _, f := range i.funcs {
		if len(f.Code) > 0 {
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
	memberNames := make(map[*ssa.Function]string)
	memberPackages := make(map[*ssa.Package]bool)
	for _, f := range functions {
		if f.Fn.Pkg != nil && !memberPackages[f.Fn.Pkg] {
			memberPackages[f.Fn.Pkg] = true
			for name, member := range f.Fn.Pkg.Members {
				if sf, ok := member.(*ssa.Function); ok {
					memberNames[sf] = name
				}
			}
		}
	}
	for _, f := range functions {
		for v := range f.index {
			if sf, ok := v.(*ssa.Function); ok && sf.Blocks == nil {
				if ext, ok := findExternFunc(i, sf); ok {
					symbol := bytecodeExternal{Symbol: sf.String(), Name: sf.Name(), Signature: e.reflectType(ext.Type())}
					if sf.Pkg != nil {
						symbol.Package = sf.Pkg.Pkg.Path()
					}
					if recv := sf.Signature.Recv(); recv != nil {
						symbol.Receiver = e.types.add(recv.Type())
					}
					e.externals[symbol.Symbol] = symbol
					e.externalValues[symbol.Symbol] = ext
				}
			}
		}
	}
	var globals []string
	for name := range i.globals {
		globals = append(globals, name)
	}
	sort.Strings(globals)
	// Host variables are relocated to the runner's registered storage.
	for _, pkg := range i.ctx.Loader.Packages() {
		if host, ok := i.installed(pkg.Path()); ok {
			for name, v := range host.Vars {
				if v.IsValid() && v.Kind() == reflect.Ptr {
					if _, ok := e.globals[v.Pointer()]; !ok {
						e.globals[v.Pointer()] = pkg.Path() + "." + name
						e.hostGlobals[pkg.Path()+"."+name] = v.Type().Elem()
					}
				}
			}
		}
	}
	for _, name := range globals {
		v := reflect.ValueOf(i.globals[name])
		if v.Kind() != reflect.Ptr {
			return nil, fmt.Errorf("ixgo bytecode: global %s has invalid storage", name)
		}
		if _, ok := e.globals[v.Pointer()]; !ok {
			e.globals[v.Pointer()] = name
		}
	}
	for _, name := range globals {
		v := reflect.ValueOf(i.globals[name])
		g := bytecodeGlobal{Name: name, Type: e.reflectType(v.Type().Elem())}
		if canonical := e.globals[v.Pointer()]; canonical != name {
			g.Alias = canonical
		}
		if ext, ok := findExternValue(i, name); ok && ext.Kind() == reflect.Ptr && ext.Pointer() == v.Pointer() {
			g.External = true
		}
		p.Globals = append(p.Globals, g)
	}
	for _, pkg := range i.mainpkg.Prog.AllPackages() {
		host := pkg.Func("init") == nil || pkg.Func("init").Blocks == nil
		p.Packages = append(p.Packages, bytecodePackage{pkg.Pkg.Path(), pkg.Pkg.Name(), host})
	}
	for _, pkg := range i.mainpkg.Prog.AllPackages() {
		if pkg.Func("init") == nil || pkg.Func("init").Blocks == nil {
			continue
		}
		for name, m := range pkg.Members {
			switch m := m.(type) {
			case *ssa.Global:
				p.Members = append(p.Members, bytecodeMember{Package: pkg.Pkg.Path(), Name: name, Kind: "global", Type: e.types.add(deref(m.Type()))})
			case *ssa.NamedConst:
				p.Members = append(p.Members, bytecodeMember{Package: pkg.Pkg.Path(), Name: name, Kind: "constant", Type: e.types.add(m.Type()), Value: m.Value.Value.ExactString()})
			case *ssa.Type:
				if !hasTypeParam(m.Type()) && bytecodeRuntimeType(m.Type()) {
					p.Members = append(p.Members, bytecodeMember{Package: pkg.Pkg.Path(), Name: name, Kind: "type", Type: e.types.add(m.Type())})
				}
			}
		}
	}
	sort.Slice(p.Members, func(a, b int) bool {
		if p.Members[a].Package == p.Members[b].Package {
			return p.Members[a].Name < p.Members[b].Name
		}
		return p.Members[a].Package < p.Members[b].Package
	})
	sort.Slice(p.Packages, func(a, b int) bool { return p.Packages[a].Path < p.Packages[b].Path })
	for _, f := range functions {
		desc := bytecodeFunction{Name: f.Fn.Name(), Signature: e.types.add(f.Fn.Signature), Args: f.narg, Results: f.nres, Env: f.nenv, Blocks: f.Blocks, Recover: f.Recover != nil, RecoverPC: f.bytecodeRecoverOffset(), CacheRegs: f.cacheRegs, LocalRefs: f.localRefs, ChildFrame: f.childFrameReg, HasGC: f.hasGCRegs, NameMetadata: f.metadata.name, Entry: f.metadata.entry, Positions: f.metadata.sourcePositions, InterfaceThunk: f.metadata.interfaceThunk}
		if f.Fn.Pkg != nil {
			desc.Package = f.Fn.Pkg.Pkg.Path()
			desc.Member = memberNames[f.Fn]
		}
		if f.needInject && !f.hasRunDefers {
			desc.NamedResults = namedResultRegs(f)
			for pc, instr := range f.ssaInstrs {
				if ret, ok := instr.(*ssa.Return); ok && ret.Parent() != nil && ret.Block() != f.Fn.Recover {
					desc.InjectReturns = append(desc.InjectReturns, pc)
				}
			}
		}
		for _, r := range f.clearRanges {
			desc.ClearRanges = append(desc.ClearRanges, [2]register{r.start, r.end})
		}
		for _, v := range f.stack {
			desc.Stack = append(desc.Stack, e.value(v))
		}
		for _, d := range f.Code {
			desc.Code = append(desc.Code, bytecodeInstruction{d.Source, d.Op, d.Result, d.Args, d.ArgKinds, packBytecodeAux(e.aux(d.Aux)), d.RuntimeResult, d.RuntimeArgs, d.RuntimeBound})
		}
		if f.hasGCRegs && i.gcEnabled {
			desc.GCRegs = make([][]register, len(f.Code))
			plan := f.compileGCLiveness()
			for pc := range f.Code {
				desc.GCRegs[pc] = plan.regsAt(pc)
			}
		}
		if numericBindingEnabled(f) {
			input := describeNumericBinding(f)
			n := &bytecodeNumericInput{Types: make(map[register]bytecodeTypeID), Results: make([]bytecodeTypeID, len(input.results)), Boundaries: make([]bytecodeBoundary, len(input.boundaries))}
			for r, t := range input.types {
				n.Types[r] = e.reflectType(t)
			}
			for j, t := range input.results {
				n.Results[j] = e.reflectType(t)
			}
			for j, x := range input.boundaries {
				n.Boundaries[j] = bytecodeBoundary{x.reads, x.writes}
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
			p.Methods = append(p.Methods, bytecodeMethod{e.reflectType(typ), name, id})
		}
	}
	sort.Slice(p.Methods, func(a, b int) bool {
		if p.Methods[a].Type == p.Methods[b].Type {
			return p.Methods[a].Name < p.Methods[b].Name
		}
		return p.Methods[a].Type < p.Methods[b].Type
	})
	if err = i.ctx.FileSet.Write(func(v any) error { p.FileSet, err = json.Marshal(v); return err }); err != nil {
		return nil, err
	}
	for name := range e.usedGlobals {
		if t := e.hostGlobals[name]; t != nil {
			p.Globals = append(p.Globals, bytecodeGlobal{Name: name, Type: e.reflectType(t), External: true})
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
	p.Types = e.types.table()
	if e.err != nil {
		return nil, e.err
	}
	if e.types.err != nil {
		return nil, e.types.err
	}
	return &Bytecode{program: p}, nil
}

func bytecodeRuntimeType(t types.Type) bool {
	if it, ok := t.Underlying().(*types.Interface); ok {
		return it.IsMethodSet()
	}
	return true
}

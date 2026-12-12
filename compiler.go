package ixgo

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"strings"
	"sync/atomic"

	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// Compiler compiles an SSA package into the runtime-bound function backend.
// The compiled functions keep their existing Interp ownership so the stack
// backend does not add a runtime indirection to instruction execution.
type Compiler struct {
	ctx     *Context
	mainpkg *ssa.Package
	rctx    *reflectx.Context
	*functionIndex
	replFunctions      map[*ssa.Function]*function
	evalInit           *evalInitLayout
	used               atomic.Bool
	keepCompileRecords bool // for tests that inspect lowering
}

// functionIndex belongs to Compiler. The method finder borrows it during
// type conversion without retaining Compiler itself.
type functionIndex struct {
	funcs     map[*ssa.Function]*compileFunction // nil marks a visited external function
	freeFuncs []compileFunction
}

type compileFunction struct {
	functions     *functionIndex
	fn            *function
	Fn            *ssa.Function
	index         map[ssa.Value]uint32
	ssaInstrs     []ssa.Instruction
	started       bool
	hasRunDefers  bool
	needInject    bool
	elidedTuples  []register
	elidedExtract map[*ssa.Extract]struct{}
	// descriptionIndex caches registers when instruction metadata is enabled.
	descriptionIndex map[ssa.Value]register
	// fieldAddrCache reserves receiver cache slots during instruction planning.
	fieldAddrCache map[*ssa.FieldAddr]register
}

// functionRecord reserves one executable identity in the active compile index.
func (c *functionIndex) functionRecord(i *Interp, fn *ssa.Function) *compileFunction {
	f, seen := c.funcs[fn]
	if f != nil {
		return f
	}
	if len(c.freeFuncs) == 0 {
		c.freeFuncs = make([]compileFunction, 4)
	}
	f = &c.freeFuncs[0]
	c.freeFuncs = c.freeFuncs[1:]
	nres := fn.Signature.Results().Len()
	p := &function{Interp: i, functionCode: functionCode{narg: len(fn.Params), nenv: len(fn.FreeVars), nres: nres, stack: make([]value, nres)}}
	// An existing nil record marks an external function with no body to lower.
	*f = compileFunction{functions: c, fn: p, Fn: fn, started: seen}
	c.funcs[fn] = f
	i.funcs = append(i.funcs, p)
	return f
}

func (c *functionIndex) recordFor(fn *ssa.Function) *compileFunction {
	if c != nil {
		return c.funcs[fn]
	}
	return nil
}

func (c *functionIndex) functionBinding(fn *ssa.Function) *function {
	if f := c.recordFor(fn); f != nil {
		return f.fn
	}
	return nil
}

type compileMethodFinder struct {
	functions *functionIndex
	interp    *Interp
	prog      *ssa.Program
}

func (f compileMethodFinder) FindMethod(mtyp reflect.Type, method *types.Func) func([]reflect.Value) []reflect.Value {
	i := f.interp
	if i.methods[method] == nil {
		if recv := method.Signature().Recv(); recv != nil {
			if fn := f.prog.LookupMethod(recv.Type(), method.Pkg(), method.Name()); fn != nil {
				if i.methods == nil {
					i.methods = make(map[*types.Func]*function)
				}
				i.methods[method] = f.functions.functionRecord(i, fn).fn
			}
		}
	}
	return i.FindMethod(mtyp, method)
}

// NewCompiler creates a compiler for mainpkg. The compiler is single-use.
func NewCompiler(ctx *Context, mainpkg *ssa.Package, rctx *reflectx.Context) *Compiler {
	return &Compiler{ctx: ctx, mainpkg: mainpkg, rctx: rctx}
}

// NewCompiler creates a single-use compiler for mainpkg in this context.
func (ctx *Context) NewCompiler(mainpkg *ssa.Package) *Compiler {
	return NewCompiler(ctx, mainpkg, nil)
}

// NewInterp compiles the package and creates its runtime interpreter.
func (c *Compiler) NewInterp() (*Interp, error) {
	return c.newInterp(nil)
}

// MainPkg returns the source package being compiled.
func (c *Compiler) MainPkg() *ssa.Package {
	return c.mainpkg
}

// GetSymbol looks up an SSA member by name, optionally qualified by package
// name or import path. Use the full import path to disambiguate package names.
// It does not require a compiled interpreter.
func (c *Compiler) GetSymbol(key string) (ssa.Member, bool) {
	pkg := c.mainpkg
	if pkg == nil {
		return nil, false
	}
	if dot := strings.LastIndexByte(key, '.'); dot >= 0 {
		qualifier := key[:dot]
		key = key[dot+1:]
		pkg = c.symbolPackage(qualifier)
		if pkg == nil {
			return nil, false
		}
	}
	m, ok := pkg.Members[key]
	return m, ok
}

func (c *Compiler) symbolPackage(qualifier string) *ssa.Package {
	pkg := c.mainpkg
	if qualifier == pkg.Pkg.Path() || qualifier == pkg.Pkg.Name() {
		return pkg
	}
	var byName *ssa.Package
	ambiguous := false
	for _, p := range pkg.Prog.AllPackages() {
		if p.Pkg.Path() == qualifier {
			return p
		}
		if p.Pkg.Name() == qualifier {
			ambiguous = byName != nil
			byName = p
		}
	}
	if ambiguous {
		return nil
	}
	return byName
}

// CompileInto compiles SSA into interp and initializes its runtime globals.
// globals supplies existing values for REPL sessions when present.
func (c *Compiler) CompileInto(i *Interp, globals map[string]interface{}) error {
	if err := c.beginCompile(); err != nil {
		return err
	}
	return c.compileInto(i, globals)
}

func (c *Compiler) beginCompile() error {
	if !c.used.CompareAndSwap(false, true) {
		return fmt.Errorf("ixgo: compiler has already been used")
	}
	return nil
}

func (c *Compiler) compileInto(i *Interp, globals map[string]interface{}) error {
	ctx, mainpkg := c.ctx, c.mainpkg
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	i.beginSourceBytecodeCompile()
	dispatch := ctx.Mode&EnableBytecodeDispatch != 0
	c.functionIndex = &functionIndex{funcs: make(map[*ssa.Function]*compileFunction, len(mainpkg.Members))}
	defer func() {
		c.freeFuncs = nil
		c.rctx = nil
		if !c.keepCompileRecords {
			c.funcs = nil
		}
	}()

	prog := mainpkg.Prog
	i.fileSet = prog.Fset
	if ctx.MethodChecker != nil {
		check := ctx.MethodChecker(ctx, prog)
		i.rctx.SetHasImethod(func(typ reflect.Type, method reflectx.Method) bool {
			if method.Type == tyUnusedFunc || method.FuncId == -1 {
				return false
			}
			return check(typ, method)
		})
	}

	i.funcs = make([]*function, 0, len(mainpkg.Members)+8)
	i.methods = nil
	clear(i.msets)
	// Reuse the program's method-set cache for compilation and runtime.
	i.record = NewTypesRecord(i.rctx, &prog.MethodSets, ctx.Loader, compileMethodFinder{c.functionIndex, i, prog}, ctx.nestedMap, ctx.Mode&CheckGopOverloadFunc != 0)
	defer func() {
		i.record.finder = i
	}()
	c.loadPackageTypes(i.record)

	var pkgs []*ssa.Package
	var links []*load.LinkSym
	packages := prog.AllPackages()
	for _, pkg := range packages {
		if pkg.Func("init").Blocks == nil {
			continue
		}
		pkgs = append(pkgs, pkg)
		for _, m := range pkg.Members {
			v, ok := m.(*ssa.Global)
			if !ok {
				continue
			}
			typ := i.preToType(deref(v.Type()))
			key := v.String()
			if ext, ok := findExternValue(i, key); ok && ext.Kind() == reflect.Ptr && ext.Elem().Type() == typ {
				i.globals[key] = ext.Interface()
				i.chkinit[key] = true
			} else {
				i.globals[key] = reflect.New(typ).Interface()
			}
		}
	}
	for _, sp := range ctx.pkgs {
		for _, link := range sp.Links {
			if link.Kind != ast.Var {
				continue
			}
			localName := link.PkgPath + "." + link.Name
			targetName := link.Linkname.PkgPath + "." + link.Linkname.Name
			if _, ok := i.globals[localName]; !ok {
				continue
			}
			if ext, ok := findExternVar(i, link.Linkname.PkgPath, link.Linkname.Name); ok && ext.Kind() == reflect.Ptr {
				i.globals[localName] = ext.Interface()
				i.chkinit[targetName] = true
				links = append(links, link)
			} else if v, ok := i.globals[targetName]; ok {
				i.globals[localName] = v
				links = append(links, link)
			}
		}
	}
	if globals != nil {
		for k, v := range globals {
			if _, ok := i.globals[k]; ok {
				i.globals[k] = v
			}
		}
	}

	if err := c.checkPackages(i, prog, pkgs); err != nil {
		return err
	}
	for _, link := range links {
		localName := link.PkgPath + "." + link.Name
		targetName := link.Linkname.PkgPath + "." + link.Linkname.Name
		if i.chkinit[localName] && i.chkinit[targetName] {
			return fmt.Errorf("duplicated definition of symbol %v, from %v and %v", targetName, link.PkgPath, link.Linkname.PkgPath)
		}
	}
	c.bindMainMembers(i, mainpkg)
	if ctx.evalMode {
		c.replFunctions = make(map[*ssa.Function]*function, len(c.funcs))
		for fn, f := range c.funcs {
			if f != nil && f.started {
				c.replFunctions[fn] = f.fn
			}
		}
		if f := c.recordFor(mainpkg.Func("init")); f != nil && f.started {
			layout, err := buildEvalInitLayout(f)
			if err != nil {
				return err
			}
			c.evalInit = layout
		}
	}
	if dispatch {
		c.bindBytecodeMembers(i, packages)
	}
	i.finishSourceBytecodeCompile(mainpkg.Pkg.Path(), dispatch, ctx.Mode&bytecodeStructuralMode)
	return nil
}

// NewInterpWithPrevious compiles the next revision of a package in the same
// eval session and shares storage for matching globals. Those globals must
// retain their types. A nil previous starts with fresh storage.
func (c *Compiler) NewInterpWithPrevious(previous *Interp) (*Interp, error) {
	if previous == nil {
		return c.NewInterp()
	}
	return c.newInterp(previous.globals)
}

// CompiledFunc returns the callable binding of an SSA function in an evaluator.
// Use the interpreter produced by this compiler.
func (c *Compiler) CompiledFunc(i *Interp, fn *ssa.Function) (Value, bool) {
	if fn.Signature.TypeParams().Len() != 0 {
		return nil, false
	}
	if f := c.replFunctions[fn]; f != nil && f.Interp == i {
		return f.makeFunction(i.toType(fn.Type()), nil).Interface(), true
	}
	if ext, ok := findExternFunc(i, fn); ok {
		return ext.Interface(), true
	}
	return nil, false
}

// evalInitLayout describes the source boundary and declared init calls in a
// compiled package initializer. It stays on the compiler.
type evalInitLayout struct {
	start, block int
	calls        []evalInitCall
}

type evalInitCall struct {
	pc   int
	name string
}

func buildEvalInitLayout(f *compileFunction) (*evalInitLayout, error) {
	var layout *evalInitLayout
	var calls []evalInitCall
	for pc, instr := range f.ssaInstrs {
		call, ok := instr.(*ssa.Call)
		if !ok {
			continue
		}
		callee := call.Call.StaticCallee()
		if callee == nil || callee.Pkg != f.Fn.Pkg {
			continue
		}
		switch name := callee.Name(); {
		case name == "__ixgo_repl_init_boundary__":
			if layout != nil {
				return nil, fmt.Errorf("multiple incremental initialization boundaries")
			}
			layout = &evalInitLayout{start: pc + 1, block: instr.Block().Index}
		case strings.HasPrefix(name, "init#"):
			calls = append(calls, evalInitCall{pc: pc, name: name})
		}
	}
	if layout != nil {
		layout.calls = calls
	}
	return layout, nil
}

// RunIncrementalInit runs the package initializer for an append-only session
// compiled in eval mode. For incremental revisions, define a no-op function
// named __ixgo_repl_init_boundary__ returning int and call it once from a
// package-level blank variable initializer between the old and new declarations.
// Previous must be the last successful revision; share its global storage via
// NewInterpWithPrevious. A nil previous runs the complete initializer.
func (c *Compiler) RunIncrementalInit(previous *Compiler) error {
	if previous == nil {
		_, err := c.RunIncremental(c.mainpkg, "init", nil, 0)
		return err
	}
	if c.evalInit == nil {
		return fmt.Errorf("current revision is missing an incremental initialization boundary")
	}
	if previous.evalInit == nil {
		return fmt.Errorf("previous revision is missing an incremental initialization boundary")
	}
	layout := *c.evalInit
	n := len(previous.evalInit.calls)
	if len(layout.calls) < n {
		return fmt.Errorf("incremental init call count decreased from %d to %d", n, len(layout.calls))
	}
	layout.calls = layout.calls[:n]
	for j, call := range layout.calls {
		if call.name != previous.evalInit.calls[j].name || call.pc < layout.start {
			return fmt.Errorf("incremental init call %d changed or precedes the boundary", j+1)
		}
	}
	_, err := c.runIncremental(c.mainpkg, "init", nil, 0, &layout)
	return err
}

// FunctionState holds the execution state of an incremental package function.
type FunctionState struct {
	fr *frame
	pc int
}

// RunIncremental runs a compiled zero-argument, zero-result package function.
// Compile in eval mode. If previous is supplied, it must come from the prior
// version of the same function with a compatible frame layout. Execution
// resumes rewind instructions before that version’s final instruction.
func (c *Compiler) RunIncremental(pkg *ssa.Package, name string, previous *FunctionState, rewind int) (state *FunctionState, err error) {
	return c.runIncremental(pkg, name, previous, rewind, nil)
}

func (c *Compiler) runIncremental(pkg *ssa.Package, name string, previous *FunctionState, rewind int, initLayout *evalInitLayout) (state *FunctionState, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case exitPanic:
			err = ExitError(int(p))
		default:
			err = fmt.Errorf("%v", p)
		}
	}()
	fn := pkg.Func(name)
	if fn == nil {
		return nil, fmt.Errorf("no function %v", name)
	}
	pfn := c.replFunctions[fn]
	if pfn == nil || pfn.narg != 0 || pfn.nres != 0 || pfn.nenv != 0 {
		return nil, fmt.Errorf("no executable function %v", name)
	}
	i := pfn.Interp
	fr := pfn.allocFrame(rootFrame())
	var skip []evalInitCall
	if initLayout != nil {
		skip = initLayout.calls
		fr.ipc = int32(initLayout.start)
		fr.block = int32(initLayout.block)
	} else if previous != nil {
		if previous.fr == nil || rewind < 0 || rewind > previous.pc || previous.pc-rewind >= len(pfn.Instrs) {
			return nil, fmt.Errorf("invalid resume position for %v", name)
		}
		// Restore user registers after the optional execution-tracking slot.
		dst, src := fr.stack, previous.fr.stack
		if i.execution != nil {
			dst = dst[int(fr.pfn.executionReg())+1:]
		}
		if previous.fr.pfn.Interp.execution != nil {
			src = src[int(previous.fr.pfn.executionReg())+1:]
		}
		copy(dst, src)
		fr.ipc = int32(previous.pc - rewind)
	}
	if tracker := i.execution; tracker != nil {
		tracker.enter(fr)
		defer tracker.leave(fr)
	}
	var pc, skipped int
	for fr.ipc != -1 {
		if skipped < len(skip) && int(fr.ipc) == skip[skipped].pc {
			skipped++
			fr.ipc++
			continue
		}
		fn := fr.pfn.Instrs[fr.ipc]
		pc = int(fr.ipc)
		fr.ipc++
		fn(fr)
	}
	if skipped != len(skip) {
		return nil, fmt.Errorf("initializer layout changed: skipped %d of %d calls", skipped, len(skip))
	}
	return &FunctionState{fr: fr, pc: pc}, nil
}

// bindMainMembers records the executable package-level entry points.
func (c *Compiler) bindMainMembers(i *Interp, pkg *ssa.Package) {
	i.entries = make(map[string]namedEntry)
	i.mainTypes = pkg.Pkg
	for name, m := range pkg.Members {
		switch m := m.(type) {
		case *ssa.Function:
			if fn := c.functionBinding(m); fn != nil {
				i.entries[name] = namedEntry{fn, m.Type()}
			}
		}
	}
}

// loadPackageTypes converts concrete main-package types while the compile-time
// finder can reserve reflection targets. The visitor lowers those targets even
// for types first accessed through GetType after compilation.
func (c *Compiler) loadPackageTypes(r *TypesRecord) {
	checked := make(map[types.Type]bool)
	for _, v := range c.mainpkg.Members {
		typ := v.Type()
		if checked[typ] {
			continue
		}
		checked[typ] = true
		if hasTypeParam(typ) {
			continue
		}
		r.ToType(typ)
	}
}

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

// NewInterp compiles the SSA package and creates its runtime interpreter.
func NewInterp(ctx *Context, mainpkg *ssa.Package) (*Interp, error) {
	return NewCompiler(ctx, mainpkg).NewInterp()
}

func (c *Compiler) newInterp(globals map[string]interface{}) (*Interp, error) {
	return c.newInterpConfigured(globals, nil)
}

func (c *Compiler) newInterpConfigured(globals map[string]interface{}, settings *InterpConfig) (*Interp, error) {
	if err := c.beginCompile(); err != nil {
		return nil, err
	}
	config := c.ctx.runtimeConfig(settings)
	if c.mainpkg != nil && c.mainpkg.Prog.Fset != nil {
		config.FileSet = c.mainpkg.Prog.Fset
	}
	i := newRuntimeInterp(config)
	if err := c.compileInto(i, globals); err != nil {
		return i, err
	}
	return i, nil
}

func (ctx *Context) runtimeConfig(settings *InterpConfig) InterpConfig {
	config := InterpConfig{Mode: ctx.Mode, CallForPool: ctx.callForPool, Output: ctx.output, PanicFunc: ctx.panicFunc, ExecutionTracker: ctx.execution}
	if settings != nil {
		config = *settings
	}
	if config.FileSet == nil {
		config.FileSet = ctx.FileSet
	}
	if config.Externals == nil {
		config.Externals = &ctx.override
	}
	return config
}

// Compiler compiles an SSA package into the runtime-bound function backend.
// The compiled functions keep their existing Interp ownership so the stack
// backend does not add a runtime indirection to instruction execution.
type Compiler struct {
	ctx     *Context
	mainpkg *ssa.Package
	*functionIndex
	replFunctions      map[*ssa.Function]*function
	replInit           *replInitLayout
	used               atomic.Bool
	keepCompileRecords bool // for tests that inspect lowering
}

// functionIndex belongs to Compiler. The method finder borrows it during
// type conversion without retaining Compiler itself.
type functionIndex struct {
	source    *Context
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
	p := i.reserveFunction(len(fn.Params), len(fn.FreeVars), fn.Signature.Results().Len())
	// An existing nil record marks an external function with no body to lower.
	*f = compileFunction{functions: c, fn: p, Fn: fn, started: seen}
	c.funcs[fn] = f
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
	if !i.hasMethodBinding(method) {
		if recv := method.Signature().Recv(); recv != nil {
			if fn := f.prog.LookupMethod(recv.Type(), method.Pkg(), method.Name()); fn != nil {
				i.bindMethod(method, f.functions.functionRecord(i, fn).fn)
			}
		}
	}
	return i.FindMethod(mtyp, method)
}

// NewCompiler creates a compiler for mainpkg. The compiler is single-use.
func NewCompiler(ctx *Context, mainpkg *ssa.Package) *Compiler {
	return &Compiler{ctx: ctx, mainpkg: mainpkg}
}

// NewInterp compiles the package and creates its runtime interpreter.
func (c *Compiler) NewInterp() (*Interp, error) {
	return c.newInterp(nil)
}

// NewInterpWithConfig compiles with explicit execution settings.
func (c *Compiler) NewInterpWithConfig(config InterpConfig) (*Interp, error) {
	return c.newInterpConfigured(nil, &config)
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
	i.observable = ctx.debugFunc != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil || ctx.evalMode || ctx.evalCallFn != nil || i.config.Mode&EnableTracing != 0
	dispatch := i.config.Mode&EnableBytecodeDispatch != 0
	c.functionIndex = &functionIndex{source: ctx, funcs: make(map[*ssa.Function]*compileFunction, len(mainpkg.Members))}
	defer func() {
		c.freeFuncs = nil
		if !c.keepCompileRecords {
			c.funcs = nil
		}
	}()

	prog := mainpkg.Prog
	if prog.Fset != nil && i.config.FileSet != prog.Fset {
		// CompileInto can replace the program. Publish a new snapshot for its
		// positions while keeping the interpreter's execution settings.
		config := *i.config
		config.FileSet = prog.Fset
		i.config = &config
	}
	var rctx *reflectx.Context
	if i.record != nil && i.record.Context != nil {
		// Keep existing method slots alive across CompileInto.
		rctx = i.record.Context
	} else {
		rctx = newRuntimeReflectContext(i.config.Mode)
	}
	i.record = NewTypesRecord(
		rctx,
		&prog.MethodSets,
		ctx.Loader,
		compileMethodFinder{c.functionIndex, i, prog},
		ctx.nestedMap,
		ctx.Mode&CheckGopOverloadFunc != 0,
	)
	if ctx.MethodChecker != nil {
		check := ctx.MethodChecker(ctx, prog)
		i.record.Context.SetHasImethod(func(typ reflect.Type, method reflectx.Method) bool {
			if method.Type == tyUnusedFunc || method.FuncId == -1 {
				return false
			}
			return check(typ, method)
		})
	}

	i.beginFunctionBindings(len(mainpkg.Members) + 8)
	defer func() {
		i.record.Finder = i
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
			if ext, ok := findExternValue(&ctx.override, key); ok && ext.Kind() == reflect.Ptr && ext.Elem().Type() == typ {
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
			if ext, ok := findExternVar(&ctx.override, ctx.Loader, link.Linkname.PkgPath, link.Linkname.Name); ok && ext.Kind() == reflect.Ptr {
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
		if mainpkg.Func(replInitMarker) != nil {
			layout, err := describeReplInit(c.recordFor(mainpkg.Func("init")))
			if err != nil {
				return err
			}
			c.replInit = layout
		}
		c.replFunctions = make(map[*ssa.Function]*function, len(c.funcs))
		for fn, f := range c.funcs {
			if f != nil && f.started {
				c.replFunctions[fn] = f.fn
			}
		}
	}
	if dispatch {
		i.captureBytecodeOrigin(ctx)
		c.bindBytecodeMembers(i, packages)
	}
	i.finishSourceBytecodeCompile(mainpkg.Pkg.Path(), dispatch, i.config.Mode&bytecodeStructuralMode)
	return nil
}

// bindMainMembers records the executable package-level entry points.
func (c *Compiler) bindMainMembers(i *Interp, pkg *ssa.Package) {
	i.beginEntryBindings(pkg.Pkg)
	for name, m := range pkg.Members {
		switch m := m.(type) {
		case *ssa.Function:
			if fn := c.functionBinding(m); fn != nil {
				i.bindEntry(name, fn, m.Type())
			}
		}
	}
}

// loadPackageTypes converts concrete main-package types while the compile-time
// finder can reserve reflection targets. The visitor lowers those targets even
// for types first accessed through GetSymbol after compilation.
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

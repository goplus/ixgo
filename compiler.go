package ixgo

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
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
	config.Override = &ctx.override
	config.Overrides = &ctx.overrides
	config.OverrideVer = &ctx.overrideVer
	if config.FileSet == nil {
		config.FileSet = ctx.FileSet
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
	mode := i.beginSourceBuild(ctx.debugFunc != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil || ctx.evalMode || ctx.evalCallFn != nil)
	i.bytecodeSnapshot.beginSourceBytecodeCompile()
	dispatch := mode&EnableBytecodeDispatch != 0
	c.functionIndex = &functionIndex{source: ctx, funcs: make(map[*ssa.Function]*compileFunction, len(mainpkg.Members))}
	defer func() {
		c.freeFuncs = nil
		if !c.keepCompileRecords {
			c.funcs = nil
		}
	}()

	prog := mainpkg.Prog
	record := i.bindSourceTypes(prog.Fset, &prog.MethodSets, ctx.Loader,
		compileMethodFinder{c.functionIndex, i, prog}, ctx.nestedMap, ctx.Mode&CheckGopOverloadFunc != 0)
	if ctx.MethodChecker != nil {
		i.bindSourceMethodChecker(ctx.MethodChecker(ctx, prog))
	}

	i.beginFunctionBindings(len(mainpkg.Members) + 8)
	defer i.finishSourceTypeBindings()
	c.loadPackageTypes(record)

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
			ext, _ := findExternValue(&ctx.override, key)
			i.bindSourceGlobal(key, typ, ext)
		}
	}
	for _, sp := range ctx.pkgs {
		for _, link := range sp.Links {
			if link.Kind != ast.Var {
				continue
			}
			localName := link.PkgPath + "." + link.Name
			targetName := link.Linkname.PkgPath + "." + link.Linkname.Name
			if !i.hasGlobal(localName) {
				continue
			}
			ext, _ := findExternVar(&ctx.override, ctx.Loader, link.Linkname.PkgPath, link.Linkname.Name)
			if i.bindSourceGlobalLink(localName, targetName, ext) {
				links = append(links, link)
			}
		}
	}
	if globals != nil {
		i.restoreReplGlobals(globals)
	}

	if err := c.checkPackages(i, prog, pkgs); err != nil {
		return err
	}
	for _, link := range links {
		localName := link.PkgPath + "." + link.Name
		targetName := link.Linkname.PkgPath + "." + link.Linkname.Name
		if i.hasGlobalInitConflict(localName, targetName) {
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
		c.captureBytecodeSnapshot(i)
		c.bindBytecodeMembers(i, packages)
	}
	i.bytecodeSnapshot.finishSourceBytecodeCompile(mainpkg.Pkg.Path(), dispatch, mode&bytecodeStructuralMode)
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

// planCleanup selects slots to clear and reusable locals to zero.
// Templates are kept; callers copy results out before their slots are cleared.
// Slots that cannot hold pointers are left dirty: the next call overwrites
// them, and leftover basic values do not keep heap objects alive.
//
// Result slots [0, nres) are written by Return and are not in p.index.
// Params and free vars are registered in p.index before planning cleanup, so the
// index loop classifies them.
func (p *compileFunction) planCleanup() {
	f := p.fn
	var keepBuffer [64]bool
	var keep []bool
	if n := len(f.stack); n <= len(keepBuffer) {
		keep = keepBuffer[:n]
	} else {
		keep = make([]bool, n)
	}
	if f.Interp.config.ExecutionTracker != nil {
		// The tracker clears references on leave; retain its state for reuse.
		keep[f.executionReg()] = true
	}
	if res := p.Fn.Signature.Results(); res != nil {
		for i := 0; i < res.Len(); i++ {
			if !typesMayRef(res.At(i).Type()) {
				keep[i] = true
			}
		}
	}
	for v, encoded := range p.index {
		reg := register(encoded & 0xffffff)
		if kind(encoded >> 30).isStatic() {
			keep[reg] = true
			continue
		}
		if alloc, ok := v.(*ssa.Alloc); ok && !alloc.Heap {
			keep[reg] = true
			if hasRefs(f.Interp.preToType(alloc.Type()).Elem()) {
				f.addReusableLocal(reg)
			}
			continue
		}
		if !typesMayRef(v.Type()) {
			keep[reg] = true
		}
	}
	for _, reg := range p.elidedTuples {
		// Direct Extract writes bypass these tuple slots. The first slot may
		// additionally hold a cleaned child frame; later slots remain empty.
		keep[reg] = true
	}
	f.setClearRanges(keep)
}

// typesMayRef reports whether a SSA type can hold a heap reference.
// Nil and unhandled types are treated as references. Interpreter tuples
// are slices, so a Tuple always counts as a reference.
func typesMayRef(t types.Type) bool {
	if t == nil {
		return true
	}
	switch t := t.Underlying().(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.String, types.UnsafePointer:
			return true
		}
		return false
	case *types.Pointer, *types.Map, *types.Chan, *types.Slice, *types.Signature, *types.Interface:
		return true
	case *types.Array:
		return t.Len() != 0 && typesMayRef(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if typesMayRef(t.Field(i).Type()) {
				return true
			}
		}
		return false
	case *types.Tuple:
		return true
	default:
		return true
	}
}

// hasRefs reports whether typ transitively contains references.
func hasRefs(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Array:
		return typ.Len() != 0 && hasRefs(typ.Elem())
	case reflect.Struct:
		for i := 0; i < typ.NumField(); i++ {
			if hasRefs(typ.Field(i).Type) {
				return true
			}
		}
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr,
		reflect.Slice, reflect.String, reflect.UnsafePointer:
		return true
	}
	return false
}

// regIndex3 requires a non-nil SSA operand; use regIndex for optional operands.
func (p *compileFunction) regIndex3(v ssa.Value) (register, kind, value) {
	instr := p.regInstr(v)
	index := int(instr & 0xffffff)
	return register(index), kind(instr >> 30), p.fn.stack[index]
}

func (p *compileFunction) regIndex(v ssa.Value) register {
	if v == nil {
		// Omitted slice bounds are never read and need no register. Keeping nil
		// out of interface-keyed maps also avoids Go 1.26 wasm's hashing bug.
		return -1
	}
	instr := p.regInstr(v)
	return register(instr & 0xffffff)
}

func (p *compileFunction) regInstr(v ssa.Value) uint32 {
	f := p.fn
	if i, ok := p.index[v]; ok {
		return i
	}
	var vs interface{}
	var vk kind
	switch v := v.(type) {
	case *ssa.Const:
		vs = constToValue(f.Interp, v)
		vk = kindConst
	case *ssa.Global:
		vs, _ = globalToValue(f.Interp, p.functions.source.Loader, v)
		vk = kindGlobal
	case *ssa.Function:
		vk = kindFunction
		if v.Blocks != nil {
			typ := f.Interp.preToType(v.Type())
			pfn := p.functions.functionRecord(f.Interp, v).fn
			vs = pfn.makeFunction(typ, nil).Interface()
		} else {
			ext, ok := findExternFunc(f.Interp, &p.functions.source.override, p.functions.source.Loader, v)
			if !ok {
				if v.Name() != "init" {
					panic(fmt.Errorf("no code for function: %v", v))
				}
			} else {
				vs = ext.Interface()
			}
		}
	}
	kind := toKind(v.Type())
	if f.Interp.config.Mode&ExperimentalSupportGC != 0 &&
		!f.hasGCRegs && !vk.isStatic() && isGCRegisterKind(kind) {
		f.hasGCRegs = true
	}
	i := uint32(int(f.appendFrameSlot(vs)) | int(vk<<30) | int(kind<<24))
	p.index[v] = i
	return i
}

// MemoInstaller exposes the memoization installers available to an optional optimizer.
type MemoInstaller interface {
	InstallScalarMemo()
	InstallReceiverMemo(*MemoReceiverPlan)
	InstallAccumulatorMemo(output int, state bool)
}

// MemoPlugin is called for each eligible function when an optional memo package is registered.
type MemoPlugin func(MemoInstaller, *ssa.Function)

var memoPlugin MemoPlugin

// RegisterMemoPlugin enables an optional optimizer package.
// The stack and bytecode dispatch backends use memo plugins.
// EnableInstructionExecution alone bypasses memo plugins.
// The plugin API is experimental and may change without notice.
func RegisterMemoPlugin(plugin MemoPlugin) { memoPlugin = plugin }

// MemoReceiverPlan describes the receiver state needed by the interpreter.
type MemoReceiverPlan struct {
	Receiver  *MemoReceiverState
	Functions map[*ssa.Function]bool
	Updates   map[*ssa.Store]MemoReceiverUpdate
}

// MemoReceiverUpdate records an isolated store that updates one cached leaf.
type MemoReceiverUpdate struct {
	Field   int
	Op      token.Token
	Operand ssa.Value
}

func memoReturnPCs(p *compileFunction) []int {
	var pcs []int
	for pc, instr := range p.ssaInstrs {
		if _, ok := instr.(*ssa.Return); ok {
			pcs = append(pcs, pc)
		}
	}
	return pcs
}

// Wrap entry and Return handlers. Direct dispatch preserves these wrappers.
func installInterpreterMemo(p *compileFunction) {
	d := &memoDescription{Kind: interpreterMemoScalar, Returns: memoReturnPCs(p)}
	p.fn.memoDescription = d
	installInterpreterMemoPCs(p.fn, d.Returns)
}

func installInterpreterAccumulator(p *compileFunction, output int, state bool) {
	d := &memoDescription{Kind: interpreterMemoAccumulator, Returns: memoReturnPCs(p), Output: output, State: state}
	p.fn.memoDescription = d
	installInterpreterAccumulatorPCs(p.fn, output, state, d.Returns)
}

func installInterpreterReceiver(p *compileFunction, plan *MemoReceiverPlan) {
	runtimePlan := &memoReceiverPlan{Receiver: cloneMemoReceiverState(plan.Receiver), Functions: make(map[*function]bool, len(plan.Functions))}
	for fn := range plan.Functions {
		bound := p.functions.functionBinding(fn)
		if bound == nil {
			return
		}
		runtimePlan.Functions[bound] = true
	}
	d := &memoDescription{Kind: interpreterMemoReceiver, Returns: memoReturnPCs(p), Receiver: runtimePlan}
	updates := make(map[ssa.Instruction]MemoReceiverUpdate, len(plan.Updates))
	for store, update := range plan.Updates {
		updates[store.Val.(ssa.Instruction)] = update
	}
	for pc, instruction := range p.ssaInstrs {
		update, ok := updates[instruction]
		if !ok || plan.Receiver.Additive[update.Field] {
			continue
		}
		u := memoReceiverUpdate{PC: pc, Field: update.Field, Op: update.Op, HasOperand: update.Operand != nil}
		if u.HasOperand {
			u.Operand = p.regIndex(update.Operand)
		}
		d.Updates = append(d.Updates, u)
	}
	p.fn.memoDescription = d
	installInterpreterReceiverPCs(p.fn, runtimePlan, d.Updates, d.Returns)
}

// InstallScalarMemo installs scalar result memoization.
func (p *compileFunction) InstallScalarMemo() {
	if instructionSupported && p.fn.Interp.config.Mode&EnableBytecodeDispatch != 0 {
		// Dispatch conservatively skips functions with fewer than two static self-call sites;
		// loop-shaped recursive calls may still contain repeated subproblems.
		calls := 0
		for _, block := range p.Fn.Blocks {
			for _, instr := range block.Instrs {
				if call, ok := instr.(*ssa.Call); ok && call.Call.StaticCallee() == p.Fn {
					calls++
				}
			}
		}
		if calls < 2 {
			return
		}
	}
	installInterpreterMemo(p)
}

// InstallReceiverMemo installs receiver-state memoization for an analyzed plan.
// Plans with unresolved functions are skipped, leaving ordinary execution active.
func (p *compileFunction) InstallReceiverMemo(plan *MemoReceiverPlan) {
	installInterpreterReceiver(p, plan)
}

// InstallAccumulatorMemo installs accumulator or full-state memoization.
func (p *compileFunction) InstallAccumulatorMemo(output int, state bool) {
	installInterpreterAccumulator(p, output, state)
}

func applyMemoPlugin(p *compileFunction) {
	if memoPlugin != nil {
		memoPlugin(p, p.Fn)
	}
}

func staticDirectAdapter(fn *ssa.Function, source *Context) (DirectCallAdapter, bool) {
	if !directCallTypesCompatible(source, fn.Signature) {
		return nil, false
	}
	return lookupDirectCallBinding(&source.override, fn.String())
}

// direct calls use host Go values. A source-backed named type belongs to the
// interpreter's type universe, so crossing that boundary would produce two
// reflect types with the same printed name but different identities.
func directCallTypesCompatible(source *Context, sig *types.Signature) bool {
	if sig.Recv() != nil && !directCallTypeCompatible(source, sig.Recv().Type()) {
		return false
	}
	if !directCallTupleCompatible(source, sig.Params()) || !directCallTupleCompatible(source, sig.Results()) {
		return false
	}
	return true
}

func directCallTupleCompatible(source *Context, tuple *types.Tuple) bool {
	for i := 0; i < tuple.Len(); i++ {
		if !directCallTypeCompatible(source, tuple.At(i).Type()) {
			return false
		}
	}
	return true
}

func directCallTypeCompatible(source *Context, typ types.Type) bool {
	switch t := typ.(type) {
	case *types.Named:
		if obj := t.Obj(); obj.Pkg() != nil && source != nil && source.SourcePackage(obj.Pkg().Path()) != nil {
			return false
		}
		return true
	case *types.Pointer:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Slice:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Array:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Map:
		return directCallTypeCompatible(source, t.Key()) && directCallTypeCompatible(source, t.Elem())
	case *types.Chan:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Signature:
		return directCallTypesCompatible(source, t)
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if !directCallTypeCompatible(source, t.Field(i).Type()) {
				return false
			}
		}
	}
	return true
}

func findExternFunc(interp *Interp, externals *sync.Map, loader Loader, fn *ssa.Function) (ext reflect.Value, ok bool) {
	fnName := fn.String()
	ext, ok = findExternValue(externals, fnName)
	if ok {
		typ := interp.preToType(fn.Type())
		ftyp := ext.Type()
		if typ != ftyp && checkFuncCompatible(typ, ftyp) {
			ext = xtype.ConvertFuncValue(xtype.TypeOfType(typ), ext)
		}
		return
	}
	if fn.Pkg != nil {
		if recv := fn.Signature.Recv(); recv == nil {
			if pkg, found := loader.Installed(fn.Pkg.Pkg.Path()); found {
				ext, ok = pkg.Funcs[fn.Name()]
			}
		} else if typ, found := loader.LookupReflect(recv.Type()); found {
			if m, found := reflectx.MethodByName(typ, fn.Name()); found {
				ext, ok = m.Func, true
			}
		}
	}
	return
}

type installedHostPackages interface {
	Installed(string) (*Package, bool)
}

func lookupHostPackage(loader installedHostPackages, path string) (hostPackageBindings, bool) {
	pkg, ok := loader.Installed(path)
	if !ok {
		return hostPackageBindings{}, false
	}
	return hostPackageBindings{
		NamedTypes: pkg.NamedTypes,
		AliasTypes: pkg.AliasTypes,
		Interfaces: pkg.Interfaces,
		Funcs:      pkg.Funcs,
		Vars:       pkg.Vars,
	}, true
}

func findExternLinkFunc(externals *sync.Map, loader installedHostPackages, link *load.Linkname) (reflect.Value, bool) {
	if ext, ok := findExternValue(externals, link.PkgPath+"."+link.Name); ok {
		return ext, true
	}
	if pkg, ok := lookupHostPackage(loader, link.PkgPath); ok {
		return pkg.linkFunction(link.Name, link.Recv, link.Method)
	}
	return reflect.Value{}, false
}

func findExternVar(externals *sync.Map, loader installedHostPackages, pkgPath string, name string) (ext reflect.Value, ok bool) {
	fullName := pkgPath + "." + name
	if ext, ok = findExternValue(externals, fullName); ok {
		return
	}
	// check install pkg
	if pkg, found := loader.Installed(pkgPath); found {
		ext, ok = pkg.Vars[name]
	}
	return
}

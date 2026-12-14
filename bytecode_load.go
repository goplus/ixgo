//go:build instruction

package ixgo

import (
	"fmt"
	"github.com/goplus/ixgo/internal/typesrecord"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// LoadBytecode reads and links compiled code into a new interpreter. It does not
// run package initialization; call RunInit before calling program entry points.
// validate controls checksum, structural and execution-time validation as
// described by ReadBytecode. Compatibility is always checked on load.
// Pass false only for trusted artifacts.
func (ctx *Context) LoadBytecode(r io.Reader, validate bool) (*Interp, error) {
	b, err := ReadBytecode(r, validate)
	if err != nil {
		return nil, err
	}
	return b.Load(ctx)
}

// Load resolves all references and constructs fresh runtime execution plans.
// Source-specific tracing, REPL evaluation and entry/leave hooks are rejected.
func (b *Bytecode) Load(ctx *Context) (*Interp, error) { return b.load(ctx, nil) }

// LoadWithConfig loads bytecode with explicit interpreter execution settings.
func (b *Bytecode) LoadWithConfig(ctx *Context, config InterpConfig) (*Interp, error) {
	return b.load(ctx, &config)
}

func (b *Bytecode) load(ctx *Context, config *InterpConfig) (interp *Interp, err error) {
	defer func() {
		if v := recover(); v != nil {
			interp = nil
			err = fmt.Errorf("ixgo bytecode load: %v", v)
		}
	}()
	if b == nil || ctx == nil {
		return nil, fmt.Errorf("ixgo bytecode: nil program or context")
	}
	p := &b.program
	if !b.skipRuntimeChecks {
		if err = b.validate(); err != nil {
			return nil, err
		}
	}
	// Compatibility depends on the loading environment, even for trusted files.
	if err = bytecodeCompatibility(p); err != nil {
		return nil, err
	}
	settings := ctx.runtimeConfig(config)
	mode := settings.Mode
	if mode&EnableBytecodeDispatch == 0 {
		return nil, fmt.Errorf("ixgo bytecode: loading requires EnableBytecodeDispatch")
	}
	if mode&EnableTracing != 0 || ctx.evalMode || ctx.evalCallFn != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil || settings.ExecutionTracker != nil {
		return nil, fmt.Errorf("ixgo bytecode: tracing, eval and execution hooks require source compilation")
	}
	// These options change register layouts or recovery protocols at compilation.
	if mode&bytecodeStructuralMode != Mode(p.Mode)&bytecodeStructuralMode {
		return nil, fmt.Errorf("ixgo bytecode: incompatible execution mode")
	}
	if mode&OptionLoadRutimeImethod != 0 {
		return nil, fmt.Errorf("ixgo bytecode: runtime-only method filtering requires source compilation")
	}
	td, err := bc.NewTypeDecoder(p.Types)
	if err != nil {
		return nil, err
	}
	var fset *token.FileSet
	if len(p.FileSet) == 0 {
		return nil, fmt.Errorf("ixgo bytecode: missing source positions")
	}
	if fset, err = bc.DecodeFileSet(p.FileSet); err != nil {
		return nil, fmt.Errorf("ixgo bytecode: source positions: %w", err)
	}
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	for _, pkg := range p.Packages {
		td.EnsurePackage(pkg.Path, pkg.Name)
	}
	mainTypes := td.Package(p.Main)
	if mainTypes == nil {
		return nil, fmt.Errorf("ixgo bytecode: missing main package")
	}
	for _, m := range p.Members {
		pkg := td.Package(m.Package)
		if pkg == nil {
			return nil, fmt.Errorf("ixgo bytecode: invalid member package")
		}
		t, e := td.Type(m.Type)
		if e != nil {
			return nil, e
		}
		if pkg.Scope().Lookup(m.Name) != nil {
			continue
		}
		switch m.Kind {
		case bc.MemberGlobal:
			pkg.Scope().Insert(types.NewVar(0, pkg, m.Name, t))
		case bc.MemberType:
			pkg.Scope().Insert(types.NewTypeName(0, pkg, m.Name, t))
		case bc.MemberConstant:
			v, parseErr := bc.ParseConstant(m.Value)
			if parseErr != nil {
				return nil, fmt.Errorf("ixgo bytecode: invalid constant %s", m.Name)
			}
			// ExactString uses integer syntax for integral rational floats.
			if basic, ok := t.Underlying().(*types.Basic); ok && basic.Info()&types.IsFloat != 0 && v.Kind() == constant.Int {
				v = constant.ToFloat(v)
			}
			pkg.Scope().Insert(types.NewConst(0, pkg, m.Name, t, v))
		default:
			return nil, fmt.Errorf("ixgo bytecode: invalid member kind")
		}
	}
	settings.FileSet = fset
	i := newRuntimeInterp(nil, settings)
	i.gcEnabled = p.GC
	i.observable = ctx.debugFunc != nil
	d := &bytecodeDecoder{skipRuntimeChecks: b.skipRuntimeChecks, interp: i, types: td, externals: make(map[string]bc.External), externalsCache: make(map[string]reflect.Value)}
	for _, x := range p.Externals {
		d.externals[x.Symbol] = x
	}
	finder := &bytecodeMethodFinder{err: &d.err, methods: make(map[string]*function)}
	i.record = NewTypesRecord(i.rctx, nil, ctx.Loader, finder, nil, mode&CheckGopOverloadFunc != 0)
	finder.record = i.record
	for _, pkg := range p.Packages {
		if pkg.Host && registerPkgs[pkg.Path] != nil {
			if _, err = bytecodeHostLoader(i.record).Import(pkg.Path); err != nil {
				return nil, fmt.Errorf("ixgo bytecode: host package %s: %w", pkg.Path, err)
			}
		}
	}
	if err := bindBytecodeHostTypes(i, p, td); err != nil {
		return nil, err
	}
	for id, node := range p.Types.Types {
		t, e := td.Type(bc.TypeID(id + 1))
		if e != nil {
			return nil, e
		}
		var rt reflect.Type
		if node.Kind == bc.TypePointer {
			if ptr, ok := t.(*types.Pointer); ok {
				if ptr.Elem() == types.Typ[types.Invalid] {
					rt = reflect.TypeFor[*_defer]()
				} else if pp, ok := ptr.Elem().(*types.Pointer); ok && pp.Elem() == types.Typ[types.Invalid] {
					rt = reflect.TypeFor[**_defer]()
				} else if n, ok := ptr.Elem().(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "ixgo.bytecode.internal" && n.Obj().Name() == "Frame" {
					rt = reflect.TypeFor[*frame]()
				}
			}
		}
		if rt != nil {
			i.preloadTypes[t] = rt
			typesrecord.BindType(i.record, t, rt)
		}
	}
	if ctx.MethodChecker != nil {
		prog := ssa.NewProgram(fset, 0)
		// CreatePackage creates API shells without building executable SSA blocks.
		for _, pkg := range td.Packages() {
			prog.CreatePackage(pkg, nil, nil, true)
		}
		check := ctx.MethodChecker(ctx, prog)
		i.rctx.SetHasImethod(func(t reflect.Type, m reflectx.Method) bool {
			return m.Type != tyUnusedFunc && m.FuncId != -1 && check(t, m)
		})
	}
	i.mainTypes = mainTypes
	i.entries = make(map[string]namedEntry)
	base := fnBase
	for _, f := range p.Functions {
		t, e := td.Type(f.Signature)
		if e != nil {
			return nil, e
		}
		sig, ok := t.(*types.Signature)
		if !ok {
			return nil, fmt.Errorf("ixgo bytecode: invalid function signature")
		}
		if f.Args < 0 || f.Results != sig.Results().Len() || f.Env < 0 || f.Args+f.Results+f.Env > len(f.Stack) || len(f.Code) == 0 {
			return nil, fmt.Errorf("ixgo bytecode: invalid function layout %q", f.Name)
		}
		if f.EntryPos != token.NoPos && fset.File(f.EntryPos) == nil {
			return nil, fmt.Errorf("ixgo bytecode: invalid function position %q", f.Name)
		}
		if f.Member != "" && td.Package(f.Package) == nil {
			return nil, fmt.Errorf("ixgo bytecode: invalid member package")
		}
		fn := &function{Interp: i, functionCode: functionCode{narg: f.Args, nres: f.Results, nenv: f.Env, stack: make([]value, len(f.Stack)), Blocks: append([]int(nil), f.Blocks...), cacheRegs: d.registersFromWire(f.CacheRegs), localRefs: d.registersFromWire(f.LocalRefs), childFrameReg: f.ChildFrame, hasGCRegs: f.HasGC, base: base}}
		base += len(f.Code) + 2
		fn.metadata = functionMetadata{shortName: f.Name, signature: sig, name: f.NameMetadata, entry: f.Entry, entryPos: f.EntryPos, fileSet: fset, sourcePositions: append([]token.Pos(nil), f.Positions...), interfaceThunk: f.InterfaceThunk}
		for _, r := range f.ClearRanges {
			if r[0] < 0 || r[1] < r[0] || int(r[1]) > len(f.Stack) {
				return nil, fmt.Errorf("ixgo bytecode: invalid cleanup range")
			}
			fn.clearRanges = append(fn.clearRanges, stackRange{r[0], r[1]})
		}
		fn.frameCacheSafe = len(fn.clearRanges) == 0 && len(fn.localRefs) == 0
		if f.Recover {
			if f.RecoverPC < 0 || int(f.RecoverPC) >= len(f.Code) {
				return nil, fmt.Errorf("ixgo bytecode: invalid recover entry")
			}
			fn.Recover = make([]func(*frame), 0)
			fn.setBytecodeRecover(f.RecoverPC)
		}
		if f.Member != "" && f.Package == p.Main {
			i.entries[f.Member] = namedEntry{fn, sig}
		}
		d.functions = append(d.functions, fn)
		// Declaration methods and selection wrappers share a stable receiver key.
		if recv := sig.Recv(); recv != nil {
			finder.methods[bytecodeMethodKey(recv.Type(), f.Name)] = fn
		}
	}
	// Bind concrete method declarations before reflectx constructs their tables.
	for _, m := range p.Methods {
		t, e := td.Type(m.Type)
		if e != nil {
			return nil, e
		}
		fn := d.function(m.Function)
		if fn == nil {
			return nil, fmt.Errorf("ixgo bytecode: invalid method reference")
		}
		finder.methods[bytecodeMethodKey(t, m.Name)] = fn
	}
	for _, n := range p.RuntimeTypeNames {
		t, e := td.Type(n.Type)
		if e != nil {
			return nil, e
		}
		named, ok := t.(*types.Named)
		if !ok || n.Name == "" {
			return nil, fmt.Errorf("ixgo bytecode: invalid runtime type name")
		}
		rt := i.preToType(named)
		if rt.Name() == n.Name && rt.PkgPath() == n.Package {
			continue
		}
		if _, host := bytecodeHostLoader(i.record).LookupReflect(named); host || n.Package == "" {
			return nil, fmt.Errorf("ixgo bytecode: incompatible runtime type name")
		}
		// NamedTypeOf allocates writable descriptors for interpreted named types.
		reflectx.SetTypeName(rt, n.Package, n.Name)
	}
	for _, g := range p.Globals {
		if g.Alias != "" {
			continue
		}
		t := d.reflectType(g.Type)
		if d.err != nil {
			return nil, d.err
		}
		var v reflect.Value
		if g.External {
			var ok bool
			binding := g.Name
			if g.Binding != "" {
				binding = g.Binding
			}
			if !g.Host {
				v, ok = findExternValue(settings.Externals, binding)
			}
			if !ok {
				if path, name, found := splitBytecodeGlobal(binding); found {
					if pkg, found := bytecodeHostLoader(i.record).Installed(path); found {
						v, ok = pkg.Vars[name]
					}
				}
			}
			if !ok || v.Kind() != reflect.Ptr || v.Type().Elem() != t {
				return nil, fmt.Errorf("ixgo bytecode: unresolved global %s", g.Name)
			}
		} else {
			v = reflect.New(t)
		}
		i.globals[g.Name] = v.Interface()
	}
	for _, g := range p.Globals {
		if g.Alias != "" {
			v, ok := i.globals[g.Alias]
			if !ok {
				return nil, fmt.Errorf("ixgo bytecode: invalid global alias")
			}
			i.globals[g.Name] = v
		}
	}
	for j, f := range p.Functions {
		fn := d.functions[j]
		for n, v := range f.Stack {
			fn.stack[n] = d.value(v)
		}
		fn.Code = make([]typedInstruction, 0, len(f.Code))
		for _, x := range f.Code {
			fn.Code = append(fn.Code, typedInstruction{Source: x.Source, Op: x.Op, Result: x.Result, Args: d.registersFromWire(x.Args), ArgKinds: x.ArgKinds, Aux: d.packedAux(x.Aux), RuntimeResult: x.RuntimeResult, RuntimeArgs: d.registersFromWire(x.RuntimeArgs), RuntimeBound: x.RuntimeBound})
		}
		if d.err != nil {
			return nil, d.err
		}
		if !b.skipRuntimeChecks {
			if err = validateBytecodeFunction(fn); err != nil {
				return nil, err
			}
		}
		fn.Instrs = make([]func(*frame), len(fn.Code))
		for pc, x := range fn.Code {
			fn.Instrs[pc] = bindInstruction(i, x, ctx.debugFunc)
			if fn.Instrs[pc] == nil {
				return nil, fmt.Errorf("ixgo bytecode: unsupported instruction %s", x.Op)
			}
		}
		for _, pc := range f.InjectReturns {
			if pc < 0 || pc >= len(fn.Code) || fn.Code[pc].Op != obj.OpReturn {
				return nil, fmt.Errorf("ixgo bytecode: invalid injected return")
			}
			original := fn.Instrs[pc]
			regs := f.NamedResults
			fn.Instrs[pc] = func(fr *frame) {
				if fr._defer != nil {
					fr.runDefers()
				}
				original(fr)
				for n, r := range regs {
					if r >= 0 {
						if ptr := fr.reg(register(r)); ptr != nil {
							fr.stack[n] = reflect.ValueOf(ptr).Elem().Interface()
						}
					}
				}
			}
		}
		if f.Recover {
			fn.Recover = fn.Instrs[f.RecoverPC:]
		}
		if f.HasGC && p.GC {
			if b.skipRuntimeChecks {
				if err := f.ValidateGC(p.GC); err != nil {
					return nil, err
				}
			}
			fn.gcRegs = make([][]register, len(f.Code))
			fn.gcReady = make([]atomic.Bool, len(f.Code))
			if f.GCPlan != nil {
				fn.gcPlan = d.gcPlanFromWire(f.GCPlan)
			} else {
				for pc, regs := range f.GCRegs {
					fn.gcRegs[pc] = d.registersFromWire(regs)
					fn.gcReady[pc].Store(true)
				}
			}
		}
		fn.pool = &sync.Pool{New: func() any { return &frame{pfn: fn, stack: append([]value(nil), fn.stack...)} }}
	}
	for _, m := range p.Methods {
		rt := d.reflectType(m.Type)
		if d.err != nil {
			return nil, d.err
		}
		if i.msets[rt] == nil {
			i.msets[rt] = make(map[string]*function)
		}
		i.msets[rt][m.Name] = d.function(m.Function)
	}
	memoFunctions := make(map[uint32]*function, len(d.functions))
	for j, f := range d.functions {
		memoFunctions[uint32(j+1)] = f
	}
	for j, f := range p.Functions {
		if i.config.Mode&DisableMemo == 0 {
			if err = bindBytecodeMemo(d.functions[j], f.Memo, memoFunctions); err != nil {
				return nil, err
			}
		}
	}
	// All callee attributes are available before specialization. A first dispatch
	// pass supplies leaf bodies independent of file function order.
	for pass := 0; pass < 2; pass++ {
		for _, fn := range d.functions {
			bindDispatch(fn, ctx.debugFunc)
		}
	}
	for j, f := range p.Functions {
		if f.Numeric != nil {
			input := numericBindingInput{types: make(map[register]reflect.Type, len(f.Numeric.Types)), results: make([]reflect.Type, len(f.Numeric.Results)), boundaries: make([]numericBoundary, len(f.Numeric.Boundaries))}
			for r, t := range f.Numeric.Types {
				input.types[register(r)] = d.reflectType(t)
			}
			for n, t := range f.Numeric.Results {
				input.results[n] = d.reflectType(t)
			}
			for n, x := range f.Numeric.Boundaries {
				input.boundaries[n] = numericBoundary{d.registersFromWire(x.Reads), d.registersFromWire(x.Writes)}
			}
			bindNumericPlan(d.functions[j], input)
		}
	}
	if d.err != nil {
		return nil, d.err
	}
	i.loadedBytecode = &Bytecode{program: b.program, skipRuntimeChecks: b.skipRuntimeChecks}
	finder.err = nil
	i.loadedMethods = finder.methods
	i.funcs = d.functions
	return i, nil
}

func (d *bytecodeDecoder) gcPlanFromWire(plan *bc.GCPlan) *gcLivenessPlan {
	out := &gcLivenessPlan{
		registers: d.registersFromWire(plan.Registers),
		uses:      d.registersFromWire(plan.Uses),
		recover:   d.registersFromWire(plan.Recover),
		blocks:    make([]gcLivenessBlock, len(plan.Blocks)),
		points:    make([]gcLivenessPoint, len(plan.Points)),
		captures:  make([]closureCapture, len(plan.Captures)),
		byResult:  make(map[int]int, len(plan.Captures)),
	}
	for i, b := range plan.Blocks {
		block := &out.blocks[i]
		block.liveOut = d.registersFromWire(b.LiveOut)
		block.isRecover = b.IsRecover
		block.transfers = make([]gcLivenessTransfer, len(b.Transfers))
		for j, tr := range b.Transfers {
			block.transfers[j] = gcLivenessTransfer{def: tr.Def, useStart: tr.UseStart, useEnd: tr.UseEnd}
		}
	}
	for i, pt := range plan.Points {
		out.points[i] = gcLivenessPoint{block: pt.Block, instr: pt.Instr}
	}
	for i, c := range plan.Captures {
		out.captures[i] = closureCapture{result: c.Result, binds: slices.Clone(c.Binds)}
		out.byResult[c.Result] = i
	}
	return out
}

type bytecodeMethodFinder struct {
	record  *TypesRecord
	err     *error // during linking only
	methods map[string]*function
}

func bytecodeMethodKey(t types.Type, name string) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Path() }) + "." + name
}
func (o *bytecodeOrigin) lookupBytecodeMethod(method *types.Func) *function {
	if len(o.loadedMethods) != 0 {
		if recv := method.Signature().Recv(); recv != nil {
			return o.loadedMethods[bytecodeMethodKey(recv.Type(), method.Name())]
		}
	}
	return nil
}

func (f *bytecodeMethodFinder) FindMethod(rt reflect.Type, method *types.Func) func([]reflect.Value) []reflect.Value {
	recv := method.Type().(*types.Signature).Recv()
	if recv != nil {
		if fn := f.methods[bytecodeMethodKey(recv.Type(), method.Name())]; fn != nil {
			return func(args []reflect.Value) []reflect.Value { return fn.callFunctionByReflect(rt, args, nil) }
		}
	}
	// Host methods use registered runtime types; this path never invokes SSA.
	if recv != nil {
		if t, ok := typesrecord.HostLoader(f.record).LookupReflect(recv.Type()); ok {
			if m, ok := reflectx.MethodByName(t, method.Name()); ok {
				if rt.IsVariadic() {
					return m.Func.CallSlice
				}
				return m.Func.Call
			}
		}
	}
	// Registered host methods may belong to private receiver types that have no
	// public type registration. Use the same symbol fallback as source execution.
	if value, ok := externValues.Load(method.FullName()); ok {
		v := value.(reflect.Value)
		if v.Kind() == reflect.Func {
			if v.Type().IsVariadic() {
				return v.CallSlice
			}
			return v.Call
		}
	}
	err := fmt.Errorf("ixgo bytecode: unresolved method %s", method.FullName())
	if f.err != nil {
		*f.err = err
	}
	return func([]reflect.Value) []reflect.Value { panic(err) }
}

func validateBytecodeFunction(fn *function) error {
	size := len(fn.stack)
	reg := func(r register) bool { return r >= -1 && int(r) < size }
	for _, pc := range fn.Blocks {
		if pc < 0 || pc >= len(fn.Code) {
			return fmt.Errorf("ixgo bytecode: invalid block entry")
		}
	}
	if len(fn.Blocks) == 0 {
		return fmt.Errorf("ixgo bytecode: missing entry block")
	}
	for _, d := range fn.Code {
		if d.Op <= obj.OpInvalid || d.Op > obj.OpDebugRef || !reg(d.Result) || !reg(d.RuntimeResult) {
			return fmt.Errorf("ixgo bytecode: invalid opcode or result register")
		}
		for _, args := range [][]register{d.Args, d.RuntimeArgs} {
			for _, r := range args {
				if !reg(r) {
					return fmt.Errorf("ixgo bytecode: invalid operand register")
				}
			}
		}
		switch a := d.Aux.(type) {
		case jumpAux:
			if a.Target < 0 || int(a.Target) >= len(fn.Blocks) {
				return fmt.Errorf("ixgo bytecode: invalid jump")
			}
		case ifAux:
			for _, t := range a.Targets {
				if t < 0 || int(t) >= len(fn.Blocks) {
					return fmt.Errorf("ixgo bytecode: invalid branch")
				}
			}
		}
	}
	return nil
}

// Bytecode records are constructed with the loading Context's full loader.
func bytecodeHostLoader(r *TypesRecord) Loader {
	return typesrecord.HostLoader(r).(Loader)
}

// Private host types can be reachable through public host fields and signatures
// without having a registration entry of their own. Preserve their identities.
func bindBytecodeHostTypes(i *Interp, p *bc.Program, td *bc.TypeDecoder) error {
	sourcePackages := make(map[string]bool)
	for _, pkg := range p.Packages {
		if !pkg.Host {
			sourcePackages[pkg.Path] = true
		}
	}
	wanted := make(map[string]bool)
	for _, node := range p.Types.Types {
		if node.Kind == bc.TypeNamed && node.Scope == 0 && !sourcePackages[node.Package] {
			wanted[node.Package+"."+node.Name] = true
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	direct := make(map[string]bool)
	ambiguous := make(map[string]bool)
	named := make(map[string]reflect.Type)
	seen := make(map[reflect.Type]bool)
	var visit func(reflect.Type)
	visit = func(t reflect.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		if t.Name() != "" && t.PkgPath() != "" {
			key := t.PkgPath() + "." + t.Name()
			if wanted[key] && !direct[key] {
				if old := named[key]; old != nil && old != t {
					ambiguous[key] = true
				}
				named[key] = t
			}
		}
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Chan:
			visit(t.Elem())
		case reflect.Map:
			visit(t.Key())
			visit(t.Elem())
		case reflect.Struct:
			for n := 0; n < t.NumField(); n++ {
				visit(t.Field(n).Type)
			}
		case reflect.Func:
			for n := 0; n < t.NumIn(); n++ {
				visit(t.In(n))
			}
			for n := 0; n < t.NumOut(); n++ {
				visit(t.Out(n))
			}
		}
		if t.Kind() == reflect.Interface {
			for n := 0; n < t.NumMethod(); n++ {
				visit(t.Method(n).Type)
			}
		} else {
			// Match ToType, including private signatures, without allocating a method slice.
			for n, count := 0, reflectx.NumMethodX(t); n < count; n++ {
				visit(reflectx.MethodX(t, n).Type)
			}
		}
		if t.Name() != "" && t.Kind() != reflect.Pointer {
			visit(reflect.PointerTo(t))
		}
	}
	// Direct registrations are authoritative; walk the host graph only for
	// names the loader cannot resolve. Avoid retaining loader state across loads.
	missing := false
	for n, node := range p.Types.Types {
		if node.Kind != bc.TypeNamed || node.Scope != 0 || !wanted[node.Package+"."+node.Name] {
			continue
		}
		typ, err := td.Type(bc.TypeID(n + 1))
		if err != nil {
			return err
		}
		rt, ok := bytecodeHostLoader(i.record).LookupReflect(typ)
		if node.Package == reflect.TypeFor[_unused]().PkgPath() && node.Name == "_unused" {
			rt, ok = reflect.TypeFor[_unused](), true
		}
		if ok {
			key := node.Package + "." + node.Name
			named[key] = rt
			direct[key] = true
		} else {
			missing = true
		}
	}
	if missing {
		// Follow types referenced by this artifact before considering registration
		// roots. No cached graph survives changes to the loader's registrations.
		// Ambiguity is checked among visited roots; unrelated registrations are
		// deliberately excluded when the targeted walk resolves every name.
		for _, rt := range named {
			visit(rt)
		}
		for _, ext := range p.Externals {
			if host, ok := bytecodeHostLoader(i.record).Installed(ext.Package); ok {
				if v, ok := host.Funcs[ext.Name]; ok {
					visit(v.Type())
				}
				if v, ok := host.Vars[ext.Name]; ok {
					visit(v.Type())
				}
			}
		}
		// Artifacts can reference a private host type without retaining its public
		// root. Search remaining registrations only when the targeted walk misses.
		unresolved := false
		for key := range wanted {
			if named[key] == nil {
				unresolved = true
				break
			}
		}
		if unresolved {
			for _, pkg := range p.Packages {
				if !pkg.Host {
					continue
				}
				host, ok := bytecodeHostLoader(i.record).Installed(pkg.Path)
				if !ok {
					continue
				}
				for _, rt := range host.NamedTypes {
					visit(rt)
				}
				for _, rt := range host.AliasTypes {
					visit(rt)
				}
				for _, rt := range host.Interfaces {
					visit(rt)
				}
				for _, v := range host.Funcs {
					visit(v.Type())
				}
				for _, v := range host.Vars {
					visit(v.Type())
				}
			}
		}
	}
	compared := make(map[[2]types.Type]bool)

	for n, node := range p.Types.Types {
		if node.Kind != bc.TypeNamed || node.Scope != 0 || !wanted[node.Package+"."+node.Name] {
			continue
		}
		if ambiguous[node.Package+"."+node.Name] {
			return fmt.Errorf("bytecode: ambiguous host type %s.%s", node.Package, node.Name)
		}
		rt := named[node.Package+"."+node.Name]
		if rt == nil {
			continue
		}
		t, err := td.Type(bc.TypeID(n + 1))
		if err != nil {
			return err
		}
		host, ok := bytecodeHostLoader(i.record).LookupTypes(rt)
		if !ok {
			if converter, yes := bytecodeHostLoader(i.record).(interface{ ToType(reflect.Type) types.Type }); yes {
				host = converter.ToType(rt)
			} else {
				return fmt.Errorf("bytecode: host type metadata unavailable for %s.%s", node.Package, node.Name)
			}
		}
		if !bytecodeHostTypeEqual(t, host, compared) {
			return fmt.Errorf("bytecode: incompatible host type %s.%s", node.Package, node.Name)
		}
		typesrecord.BindType(i.record, t, rt)
	}
	return nil
}

// Compare decoded and installed types structurally across distinct go/types packages.
func bytecodeHostTypeEqual(a, b types.Type, seen map[[2]types.Type]bool) bool {
	a, b = types.Unalias(a), types.Unalias(b)
	if a == b {
		return true
	}
	key := [2]types.Type{a, b}
	if seen[key] {
		return true
	}
	seen[key] = true
	eq := func(x, y types.Type) bool { return bytecodeHostTypeEqual(x, y, seen) }
	pkg := func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Path()
	}
	switch x := a.(type) {
	case *types.Basic:
		y, ok := b.(*types.Basic)
		return ok && x.Kind() == y.Kind()
	case *types.Named:
		y, ok := b.(*types.Named)
		if !ok || x.Obj().Name() != y.Obj().Name() || pkg(x.Obj().Pkg()) != pkg(y.Obj().Pkg()) || x.NumMethods() != y.NumMethods() {
			return false
		}
		if p := x.Obj().Pkg(); p != nil && x.Obj().Parent() != p.Scope() {
			return false
		}
		if !eq(x.Underlying(), y.Underlying()) {
			return false
		}
		for n := 0; n < x.NumMethods(); n++ {
			m := x.Method(n)
			var found bool
			for k := 0; k < y.NumMethods(); k++ {
				h := y.Method(k)
				if m.Name() == h.Name() && pkg(m.Pkg()) == pkg(h.Pkg()) {
					if (m.Exported() || (!bytecodeUnusedSignature(m.Type()) && !bytecodeUnusedSignature(h.Type()))) && !eq(m.Type(), h.Type()) {
						return false
					}
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	case *types.Pointer:
		y, ok := b.(*types.Pointer)
		return ok && eq(x.Elem(), y.Elem())
	case *types.Slice:
		y, ok := b.(*types.Slice)
		return ok && eq(x.Elem(), y.Elem())
	case *types.Array:
		y, ok := b.(*types.Array)
		return ok && x.Len() == y.Len() && eq(x.Elem(), y.Elem())
	case *types.Map:
		y, ok := b.(*types.Map)
		return ok && eq(x.Key(), y.Key()) && eq(x.Elem(), y.Elem())
	case *types.Chan:
		y, ok := b.(*types.Chan)
		return ok && x.Dir() == y.Dir() && eq(x.Elem(), y.Elem())
	case *types.Struct:
		y, ok := b.(*types.Struct)
		if !ok || x.NumFields() != y.NumFields() {
			return false
		}
		for n := 0; n < x.NumFields(); n++ {
			f, g := x.Field(n), y.Field(n)
			if f.Name() != g.Name() || f.Embedded() != g.Embedded() || x.Tag(n) != y.Tag(n) || (!f.Exported() && pkg(f.Pkg()) != pkg(g.Pkg())) || !eq(f.Type(), g.Type()) {
				return false
			}
		}
		return true
	case *types.Tuple:
		y, ok := b.(*types.Tuple)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for n := 0; n < x.Len(); n++ {
			if !eq(x.At(n).Type(), y.At(n).Type()) {
				return false
			}
		}
		return true
	case *types.Signature:
		y, ok := b.(*types.Signature)
		if !ok || x.Variadic() != y.Variadic() || (x.Recv() == nil) != (y.Recv() == nil) {
			return false
		}
		if x.Recv() != nil && !eq(x.Recv().Type(), y.Recv().Type()) {
			return false
		}
		return eq(x.Params(), y.Params()) && eq(x.Results(), y.Results())
	case *types.Interface:
		y, ok := b.(*types.Interface)
		if !ok || x.NumMethods() != y.NumMethods() {
			return false
		}
		for n := 0; n < x.NumMethods(); n++ {
			m, h := x.Method(n), y.Method(n)
			if m.Name() != h.Name() || (!m.Exported() && pkg(m.Pkg()) != pkg(h.Pkg())) || !eq(m.Type(), h.Type()) {
				return false
			}
		}
		return true
	}
	return false
}

// Linker-pruned private methods retain a name but have no runtime signature.
func bytecodeUnusedSignature(t types.Type) bool {
	sig, ok := t.(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return false
	}
	n, ok := sig.Params().At(0).Type().(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == reflect.TypeFor[_unused]().PkgPath() && n.Obj().Name() == "_unused"
}

func splitBytecodeGlobal(symbol string) (path, name string, ok bool) {
	if n := strings.LastIndexByte(symbol, '.'); n > 0 {
		return symbol[:n], symbol[n+1:], true
	}
	return "", "", false
}

// Package bytecode compiles SSA and loads bytecode into the shared interpreter.
package bytecode

import (
	"bytes"
	"fmt"
	"go/constant"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode/file"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodebind"
	"github.com/goplus/ixgo/internal/bytecodegen"
	"github.com/goplus/ixgo/internal/bytecodelink"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/internal/ssalink"
	"github.com/goplus/ixgo/internal/ssarules"
	"github.com/goplus/ixgo/internal/ssatrace"
	"github.com/goplus/ixgo/internal/typesutil"
	"github.com/goplus/ixgo/load"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/types/typeutil"
)

// Program is a portable bytecode artifact.
type Program = file.Program

// MarshalBytecode encodes a bytecode artifact with its file envelope.
func MarshalBytecode(p *Program) ([]byte, error) { return file.Marshal(p) }

// WriteBytecode encodes a bytecode artifact to w.
func WriteBytecode(w io.Writer, p *Program) error {
	return file.Write(w, p)
}

// Compiler compiles or loads bytecode using a context's host packages.
type Compiler struct {
	ctx        *ixgo.Context
	funcHook   func(*ssa.Function) (interp.Instruction, interp.Instruction)
	recordType func(ssa.Member, bc.TypeID)
	// Config controls execution in the resulting interpreter. Config.EnableTracing
	// is also the sole switch for whether ExportBytecode embeds trace metadata in
	// the artifact and takes precedence over Context.EnableTracing.
	Config interp.Config
	// ResolveHost optionally supplies host function values by artifact symbol.
	ResolveHost func(string) (reflect.Value, bool)
}

// NewCompiler creates a bytecode compiler for ctx.
func NewCompiler(ctx *ixgo.Context) *Compiler {
	return &Compiler{ctx: ctx, Config: interp.Config{CallForPool: 64,
		DisableRecover:                 ctx.Mode&ixgo.DisableRecover != 0,
		DisableDynamicFuncCallAnalysis: ctx.Mode&ixgo.DisableDynamicFuncCallAnalysis != 0,
		EnablePrintAny:                 ctx.Mode&ixgo.EnablePrintAny != 0,
		EnableTracing:                  ctx.Mode&ixgo.EnableTracing != 0,
	}}
}

// ReadBytecode reads a bytecode artifact with structural validation.
func ReadBytecode(r io.Reader, validate bool) (*Program, error) {
	p, err := bc.Read(r, validate)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ExportBytecode lowers a source package into a portable bytecode artifact.
func ExportBytecode(c *Compiler, pkg *ssa.Package) (*Program, error) {
	if c == nil {
		return nil, fmt.Errorf("bytecode: nil compiler")
	}
	p, err := c.lower(pkg)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Load reads and links a trusted artifact. Call RunInit before running package code.
func (c *Compiler) Load(r io.Reader, validate bool) (*interp.Interp, error) {
	if c == nil || c.ctx == nil {
		return nil, fmt.Errorf("bytecode: nil compiler")
	}
	p, err := bc.Read(r, validate)
	if err != nil {
		return nil, err
	}
	return c.Link(&p)
}

// Link binds a decoded bytecode program to the compiler context.
// Call RunInit before running package code.
func (c *Compiler) Link(p *Program) (*interp.Interp, error) { return c.linkWithOptions(p, nil, nil) }

func (c *Compiler) linkWithOptions(p *Program, enc *bc.TypeEncoder, configure func(*bytecodebind.Options)) (*interp.Interp, error) {
	dec, err := bc.ValidateTypes(p)
	if err != nil {
		return nil, err
	}
	return c.linkTypes(p, &dec.TypeIndex, enc, configure)
}

func (c *Compiler) linkTypes(p *Program, dec *bc.TypeIndex, enc *bc.TypeEncoder, configure func(*bytecodebind.Options)) (*interp.Interp, error) {
	mode := ixgo.Mode(p.Mode)
	if mode&ixgo.DisableRecover != c.ctx.Mode&ixgo.DisableRecover || p.GC != (c.ctx.Mode&ixgo.ExperimentalSupportGC != 0) {
		return nil, fmt.Errorf("bytecode: incompatible structural mode")
	}
	ctx := c.ctx
	loader := ctx.Loader
	lookup := loader.LookupReflect
	if enc != nil {
		// Normalization replaces source types but preserves their bytecode IDs.
		native := make(map[types.Type]reflect.Type)
		for index, node := range p.Types.Types {
			if node.Kind != bc.TypeNamed {
				continue
			}
			id := bc.TypeID(index + 1)
			src := enc.Type(id)
			rt, ok := loader.LookupReflect(src)
			if !ok {
				continue
			}
			// LookupReflect can match by name alone. Only transfer a binding
			// that maps back to this source type.
			if original, ok := loader.LookupTypes(rt); !ok || !types.Identical(original, src) {
				continue
			}
			decoded, err := dec.Type(id)
			if err != nil {
				return nil, err
			}
			native[decoded] = rt
		}
		lookup = func(t types.Type) (reflect.Type, bool) {
			if rt := native[t]; rt != nil {
				return rt, true
			}
			if ptr, ok := t.(*types.Pointer); ok {
				if rt := native[ptr.Elem()]; rt != nil {
					return reflect.PointerTo(rt), true
				}
			}
			return loader.LookupReflect(t)
		}
	}
	return bytecodelink.Bind(p, dec, bytecodelink.Host{
		Config:    c.Config,
		Import:    func(path string) error { _, err := loader.Import(path); return err },
		Installed: loader.Installed, ReflectType: lookup,
		External: func(name string) (reflect.Value, bool) {
			if c.ResolveHost != nil {
				if v, ok := c.ResolveHost(name); ok {
					return v, true
				}
			}
			return ctx.LookupExternal(name)
		},
		LookupExternal: ctx.LookupExternal, ExternalMethod: ctx.LookupExternalMethod, ExternalVersion: ctx.ExternalVersion,
	}, configure)
}

// Compile lowers SSA into bytecode and links it with the current host bindings.
// A registered memo optimizer applies only to source compilation, not artifacts.
// Call RunInit before running package code. Compilation requires exclusive
// access to the source context and SSA program.
func (c *Compiler) Compile(pkg *ssa.Package) (*interp.Interp, error) {
	linked, err := c.compileLinked(pkg, nil, false)
	if err != nil {
		return nil, err
	}
	return linked.Interp, nil
}

type sourceCompiler struct {
	links          ssalink.Links
	linkErr        error
	compiler       *Compiler
	pkg            *ssa.Package
	program        bc.Program
	types          *bc.TypeEncoder
	pending        []*ssa.Function
	bodies         map[*ssa.Function]uint32
	globals        map[*ssa.Global]string
	externals      map[*ssa.Function]string
	methodTypes    typeutil.Map
	lastMethodType bc.TypeID
	trace          bool
}

func (c *Compiler) lower(pkg *ssa.Package) (*bc.Program, error) {
	return c.lowerWithLayout(pkg, bc.NewTypeEncoder(), nil)
}

func (c *Compiler) lowerWithLayout(pkg *ssa.Package, enc *bc.TypeEncoder, layout func(int, *functionCompiler)) (*bc.Program, error) {
	p, err := c.lowerSource(pkg, enc, layout, nil, nil)
	if err != nil {
		return nil, err
	}
	return withFileSet(p, pkg.Prog.Fset)
}

func (c *Compiler) lowerSource(pkg *ssa.Package, enc *bc.TypeEncoder, layout func(int, *functionCompiler), collect func(*ssa.Function), callbacks *callbackSources) (_ *bc.Program, err error) {
	if pkg == nil || pkg.Prog == nil || pkg.Pkg == nil {
		return nil, fmt.Errorf("bytecode: missing SSA package")
	}
	s := &sourceCompiler{compiler: c, pkg: pkg, types: enc, bodies: make(map[*ssa.Function]uint32), globals: make(map[*ssa.Global]string), externals: make(map[*ssa.Function]string), trace: c.Config.EnableTracing}
	names := newScopedNames(c.ctx.NestedMap())
	s.types.ScopedName = func(id bc.TypeID, t *types.Named) {
		name := names.name(t)
		if name != t.Obj().Name() {
			p := t.Obj().Pkg()
			s.program.RuntimeTypeNames = append(s.program.RuntimeTypeNames, bc.RuntimeName{Type: id, Package: p.Path(), Name: name})
		}
	}
	s.links, err = ssalink.IndexLinks(pkg.Prog, func(p *ssa.Package) []*load.LinkSym {
		if src := c.ctx.SourcePackage(p.Pkg.Path()); src != nil && src.Package == p.Pkg {
			return src.Links
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	p := &s.program
	mode := c.ctx.Mode & (ixgo.DisableRecover | ixgo.EnableCachedReg | ixgo.ExperimentalSupportGC)
	*p = bc.Program{Version: bc.Version, GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler, Mode: bc.Mode(mode), GC: mode&ixgo.ExperimentalSupportGC != 0, Main: pkg.Pkg.Path()}
	pkgs := pkg.Prog.AllPackages()
	slices.SortFunc(pkgs, func(a, b *ssa.Package) int {
		aPath, bPath := a.Pkg.Path(), b.Pkg.Path()
		if aPath < bPath {
			return -1
		}
		if aPath > bPath {
			return 1
		}
		return 0
	})
	for _, dep := range pkgs {
		if dep.Pkg.Path() == "" {
			continue
		}
		init := dep.Func("init")
		_, installed := c.ctx.Loader.Installed(dep.Pkg.Path())
		p.Packages = append(p.Packages, bc.Package{Path: dep.Pkg.Path(), Name: dep.Pkg.Name(), Host: installed && (init == nil || len(init.Blocks) == 0)})
	}
	s.lowerMainMembers()
	if layout != nil {
		for _, im := range pkg.Pkg.Imports() {
			if c.ctx.SourcePackage(im.Path()) == nil {
				continue
			}
			if sp := pkg.Prog.ImportedPackage(im.Path()); sp != nil {
				s.lowerPackageMembers(sp, false)
			}
		}
	}
	s.lowerNewTypeMethods()
	p.Functions = make([]bc.Function, 0, len(s.pending))
	// Callbacks may use &f only during the call; it is reused for the next function.
	var f functionCompiler
	for i := 0; i < len(s.pending); i++ {
		fn := s.pending[i]
		collectSource := mode&ixgo.ExperimentalSupportGC != 0 || c.Config.Debug != nil || (layout != nil && fn.Pkg == pkg && (fn.Name() == "main" || fn.Name() == "init"))
		f = functionCompiler{sourceCompiler: s, fn: fn, replMain: layout != nil && fn == pkg.Func("main"), collectSource: collectSource}
		names.fn = fn
		if err := f.compile(); err != nil {
			return nil, fmt.Errorf("bytecode: %s: %w", fn, err)
		}
		if layout != nil {
			layout(i, &f)
		}
		if callbacks != nil {
			callbacks.collect(i, &f)
		}
		s.lowerNewTypeMethods()
		p.Functions = append(p.Functions, f.code)
		if collect != nil {
			collect(fn)
		}
	}
	if s.linkErr != nil {
		return nil, s.linkErr
	}
	if err := s.types.Err(); err != nil {
		return nil, err
	}
	p.Types = s.types.Table()
	return p, nil
}

func withFileSet(p *bc.Program, fs *token.FileSet) (*bc.Program, error) {
	data, err := bc.EncodeFileSet(fs)
	if err != nil {
		return nil, err
	}
	p.FileSet = data
	return p, nil
}

func (s *sourceCompiler) body(fn *ssa.Function) uint32 {
	if id := s.bodies[fn]; id != 0 {
		return id
	}
	s.pending = append(s.pending, fn)
	id := uint32(len(s.pending))
	s.bodies[fn] = id
	return id
}

func (s *sourceCompiler) external(fn *ssa.Function) string {
	if sym, ok := s.externals[fn]; ok {
		return sym
	}
	sym := fn.String()
	e := bc.External{Symbol: sym, Name: fn.Name(), Signature: s.types.Add(fn.Signature)}
	if fn.Pkg != nil {
		e.Package = fn.Pkg.Pkg.Path()
	}
	// A host method can lack an SSA package when its declaring package was never imported.
	if obj := fn.Object(); e.Package == "" && obj != nil && obj.Pkg() != nil {
		e.Package = obj.Pkg().Path()
	}
	if recv := fn.Signature.Recv(); recv != nil {
		e.Receiver = s.types.Add(recv.Type())
	}
	s.externals[fn] = sym
	if link := s.links.Function(fn); link != nil {
		e.Link, e.Package, e.Name = true, link.Linkname.PkgPath, link.Linkname.Name
		if target := s.links.SourceFunction(link.Linkname); target != nil {
			if len(target.Blocks) != 0 {
				id := s.body(target)
				if recv := target.Signature.Recv(); recv != nil {
					s.addMethod(recv.Type(), target.Name(), id)
				}
			} else if s.links.Function(target) != nil {
				s.external(target)
			}
		}
	}
	s.program.Externals = append(s.program.Externals, e)
	return sym
}

func uninstantiated(fn *ssa.Function) bool {
	return fn.TypeParams().Len() != 0 && len(fn.TypeArgs()) == 0
}

func (s *sourceCompiler) methods(t types.Type) {
	if types.IsInterface(t) || s.methodTypes.At(t) != nil {
		return
	}
	s.methodTypes.Set(t, true)
	if _, ok := s.compiler.ctx.Loader.LookupReflect(t); ok {
		return
	}
	set := s.pkg.Prog.MethodSets.MethodSet(t)
	for n := 0; n < set.Len(); n++ {
		sel := set.At(n)
		obj := sel.Obj().(*types.Func)
		if obj.Signature().TypeParams().Len() != 0 || typesutil.IsXGoOverloadFunc(obj.Signature()) {
			continue
		}
		if !obj.Exported() && len(sel.Index()) > 1 {
			// Installed packages export no binding for private implementation methods.
			if _, native := s.compiler.ctx.Loader.LookupReflect(obj.Signature().Recv().Type()); native {
				continue
			}
		}
		fn := s.pkg.Prog.MethodValue(sel)
		if fn == nil || len(fn.Blocks) == 0 || uninstantiated(fn) {
			continue
		}
		s.addMethod(t, sel.Obj().Name(), s.body(fn))
	}
}

func (s *sourceCompiler) global(g *ssa.Global) string {
	if sym, ok := s.globals[g]; ok {
		return sym
	}
	path := g.Pkg.Pkg.Path()
	sym := path + "." + g.Name()
	_, host := s.compiler.ctx.Loader.Installed(path)
	init := g.Pkg.Func("init")
	host = host && (init == nil || len(init.Blocks) == 0)
	s.globals[g] = sym
	out := bc.Global{Name: sym, Type: s.types.Add(g.Type().Underlying().(*types.Pointer).Elem()), External: host, Host: host}
	if link := s.links.Global(g); link != nil {
		t := link.Linkname
		if target := s.links.SourceGlobal(t); target != nil {
			if ssalink.GlobalInitialized(g) && ssalink.GlobalInitialized(target) {
				s.linkErr = fmt.Errorf("duplicated definition of symbol %s.%s, from %s and %s", t.PkgPath, t.Name, link.PkgPath, t.PkgPath)
			}
			out.External, out.Host, out.Alias = false, false, s.global(target)
		} else {
			out.External, out.Host, out.Binding = true, false, t.PkgPath+"."+t.Name
		}
	}
	s.program.Globals = append(s.program.Globals, out)
	return sym
}

type functionCompiler struct {
	replMain bool
	*sourceCompiler
	fn              *ssa.Function
	code            bc.Function
	regs            map[ssa.Value]obj.Register
	extracts        map[*ssa.Extract]bool
	sourceInstrs    []ssa.Instruction
	collectSource   bool
	recoverToken    obj.Register
	deferredResults []*ssa.Alloc
	err             error
}

func (f *functionCompiler) typ(t types.Type) bc.TypeID {
	return f.types.Add(types.Default(t))
}

func (f *functionCompiler) compile() error {
	fn := f.fn
	name := fn.String()
	runtimeName, autogenerated := interp.FormatRuntimeName(name, fn.Signature.Recv() == nil && fn.Signature.Params().Len() > 0 && types.IsInterface(fn.Signature.Params().At(0).Type()))
	entry := interp.DeclarationPos(nil, fn.Name(), fn.Pos())
	if autogenerated || strings.Contains(runtimeName, "struct{") {
		entry = token.NoPos
	}
	if syntax := fn.Syntax(); fn.Synthetic == "" && syntax != nil {
		entry = syntax.Pos()
	}
	f.code = bc.Function{Name: name, NameMetadata: runtimeName, Signature: f.typ(fn.Signature), Args: len(fn.Params), Env: len(fn.FreeVars), Results: fn.Signature.Results().Len(), ChildFrame: -1, EntryPos: entry}
	if fn.Pkg != nil {
		f.code.Package = fn.Pkg.Pkg.Path()
		if fn.Pkg.Members[fn.Name()] == fn {
			f.code.Member = fn.Name()
		}
	}
	if fn.Signature.Recv() == nil && fn.Synthetic == "thunk" && len(fn.Params) != 0 && types.IsInterface(fn.Params[0].Type()) {
		f.code.InterfaceThunk = true
	}
	var instructions, values int
	outerDefers, hasRunDefers := false, false
	for _, b := range fn.Blocks {
		instructions += len(b.Instrs)
		for _, in := range b.Instrs {
			if _, ok := in.(ssa.Value); ok {
				values++
			}
			switch x := in.(type) {
			case *ssa.Call:
				if builtin, ok := x.Call.Value.(*ssa.Builtin); ok && builtin.Name() == "ssa:deferstack" {
					outerDefers = true
				}
			case *ssa.RunDefers:
				hasRunDefers = true
			}
		}
	}
	f.code.Code = make([]bc.Instruction, 0, instructions)
	f.code.Positions = make([]token.Pos, 0, instructions)
	f.code.Blocks = make([]int, 0, len(fn.Blocks))
	if f.trace {
		f.code.Trace = make([]bc.TracePoint, 0, instructions)
	}
	// Leave room for a couple of constants or globals discovered during lowering.
	values += f.code.Args + f.code.Env
	f.regs = make(map[ssa.Value]obj.Register, values)
	f.code.Stack = make([]bc.Value, f.code.Results, f.code.Results+values+2)
	for j := range f.code.Stack {
		f.code.Stack[j].Kind = bc.ValueNil
	}
	for _, p := range fn.Params {
		f.reg(p)
	}
	for _, v := range fn.FreeVars {
		f.reg(v)
	}
	f.recoverToken = -1
	if ssarules.YieldNeedsRecover(fn) {
		f.recoverToken = obj.Register(len(f.code.Stack))
		f.code.Env++
		f.code.Stack = append(f.code.Stack, bc.Value{Kind: bc.ValueNil})
	}
	if outerDefers && !hasRunDefers && f.code.Results != 0 {
		// Synthetic RunDefers must reload named results that user defers can change.
		f.deferredResults = make([]*ssa.Alloc, f.code.Results)
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				if alloc, ok := instr.(*ssa.Alloc); ok {
					for j := range f.deferredResults {
						result := fn.Signature.Results().At(j)
						if result.Name() != "" && alloc.Comment == result.Name() && alloc.Pos() == result.Pos() {
							f.deferredResults[j] = alloc
						}
					}
				}
			}
		}
	}
	for _, b := range fn.Blocks {
		f.code.Blocks = append(f.code.Blocks, len(f.code.Code))
		if b == fn.Recover {
			f.code.Recover = true
			f.code.RecoverPC = int32(len(f.code.Code))
		}
		blockStart := true
		for i, in := range b.Instrs {
			switch in := in.(type) {
			case *ssa.Extract:
				if f.extracts[in] {
					continue
				}
			case *ssa.UnOp:
				if ssarules.SkipArrayRangeDeref(in) {
					continue
				}
			case *ssa.DebugRef:
				if c := f.compiler.Config; c.Debug == nil && c.ExecutionTracker == nil && f.compiler.ctx.BuilderMode&ssa.GlobalDebug == 0 {
					continue
				}
			case *ssa.Phi:
				if i != 0 {
					continue
				}
			}
			desc := bytecodegen.DescribeInstruction(in, nil, name, f.reg)
			d := bc.Instruction{Op: desc.Op, Source: desc.Source, Result: -1, RuntimeResult: -1, RuntimeBound: true}
			d.RuntimeResult = desc.Result
			switch v := in.(type) {
			case *ssa.Jump:
				d.Aux = bc.PackedAux{Kind: bc.AuxJump, Data: &bc.PackedJump{JumpTarget: int32(v.Block().Succs[0].Index)}}
			case *ssa.If:
				targets, _, _, _ := bytecodegen.Branch(v)
				d.Aux = bc.PackedAux{Kind: bc.AuxIf, Data: &bc.PackedIf{Targets: targets}}
				d.RuntimeArgs = []obj.Register{f.reg(v.Cond)}
			case *ssa.Extract:
				d.Aux = bc.PackedAux{Kind: bc.AuxExtract, Data: &bc.PackedExtract{Index: v.Index}}
				d.RuntimeArgs = []obj.Register{f.reg(v.Tuple)}
			default:
				var a bc.Aux
				if !f.lowerControl(in, &d, &a) && !f.lowerCall(in, &d, &a) && !f.lowerObject(in, &d, &a) {
					return fmt.Errorf("unsupported instruction %T (%s)", in, in)
				}
				d.Aux = bc.PackAux(a)
			}
			if f.err != nil {
				return f.err
			}
			d.Result = d.RuntimeResult
			if _, ok := in.(*ssa.Return); ok && outerDefers && !hasRunDefers && in.Block() != fn.Recover {
				f.appendSynthetic(bc.Instruction{Op: obj.OpRunDefers, Result: -1, RuntimeResult: -1, RuntimeBound: true, Source: d.Source}, in.Pos())
				for j, alloc := range f.deferredResults {
					if alloc == nil {
						continue
					}
					dst := obj.Register(len(f.code.Stack))
					f.code.Stack = append(f.code.Stack, bc.Value{Kind: bc.ValueNil})
					f.appendSynthetic(bc.Instruction{Op: obj.OpUnOp, Result: dst, RuntimeResult: dst, RuntimeBound: true, Source: d.Source,
						RuntimeArgs: []obj.Register{f.reg(alloc)}, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxUnaryOp, Op: token.MUL})}, in.Pos())
					d.RuntimeArgs[j] = dst
				}
			}
			f.code.Code = append(f.code.Code, d)
			if f.trace {
				_, isReturn := in.(*ssa.Return)
				point := bc.TracePoint{Block: -1, Text: ssatrace.Text(in), Instruction: in.String(), Returns: isReturn}
				if blockStart {
					point.Block = int32(b.Index)
					point.Comment = b.Comment
					blockStart = false
				}
				f.code.Trace = append(f.code.Trace, point)
			}
			if f.collectSource {
				f.sourceInstrs = append(f.sourceInstrs, in)
			}
			pos := in.Pos()
			if _, ok := in.(*ssa.RunDefers); ok && fn.Syntax() != nil {
				pos = fn.Syntax().End()
			}
			f.code.Positions = append(f.code.Positions, pos)
		}
	}
	if f.sourceCompiler.compiler.ctx.Mode&ixgo.ExperimentalSupportGC != 0 {
		f.code.HasGC = true
		f.code.GCPlan, f.code.CallRoots = f.buildGCPlan()
	}
	f.numeric()
	return nil
}

func (f *functionCompiler) appendSynthetic(d bc.Instruction, pos token.Pos) {
	f.code.Code = append(f.code.Code, d)
	f.code.Positions = append(f.code.Positions, pos)
	if f.trace {
		f.code.Trace = append(f.code.Trace, bc.TracePoint{Block: -1, Text: fmt.Sprintf("\t%-20s %v\n", "synthetic", d.Op), Instruction: d.Op.String()})
	}
	if f.collectSource {
		f.sourceInstrs = append(f.sourceInstrs, nil)
	}
}

func (f *functionCompiler) numeric() {
	if f.fn.Signature.Results() == nil || f.code.Env != 0 || f.code.Recover {
		return
	}
	n := &bc.NumericInput{Types: make(map[obj.Register]bc.TypeID), Results: make([]bc.TypeID, f.code.Results)}
	for v, r := range f.regs {
		if isNumericType(v.Type()) {
			n.Types[r] = f.typ(v.Type())
		}
	}
	for i := 0; i < f.code.Results; i++ {
		t := f.fn.Signature.Results().At(i).Type()
		if !isNumericType(t) {
			continue
		}
		id := f.typ(t)
		n.Results[i] = id
		// Result slots precede the registers assigned to SSA values.
		n.Types[obj.Register(i)] = id
	}
	if len(n.Types) != 0 {
		f.code.Numeric = n
	}
}

func isNumericType(t types.Type) bool {
	b, ok := types.Default(t).Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch b.Kind() {
	case types.Bool, types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr,
		types.Float32, types.Float64, types.Complex64, types.Complex128:
		return true
	}
	return false
}

func (f *functionCompiler) lowerControl(in ssa.Instruction, d *bc.Instruction, a *bc.Aux) bool {
	switch in := in.(type) {
	case *ssa.Phi:
		a.Kind = bc.AuxPhi
		a.Preds, a.RuntimeResults, a.RuntimeEdges = bytecodegen.Phi(in, f.reg)
	case *ssa.Return:
		a.Kind, a.Results = bc.AuxReturn, len(in.Results)
		for _, v := range in.Results {
			d.RuntimeArgs = append(d.RuntimeArgs, f.reg(v))
		}
	case *ssa.Panic:
		a.Kind, a.RuntimeValue = bc.AuxPanic, f.reg(in.X)
	case *ssa.RunDefers:
	case *ssa.BinOp:
		left, right := in.X.Type(), in.Y.Type()
		if left == types.Typ[types.UntypedNil] {
			left = right
		}
		if right == types.Typ[types.UntypedNil] {
			right = left
		}
		if left == types.Typ[types.UntypedNil] {
			left, right = types.NewInterfaceType(nil, nil).Complete(), types.NewInterfaceType(nil, nil).Complete()
		}
		a.Kind, a.Op, a.Type, a.RightType = bc.AuxBinaryOp, in.Op, f.typ(left), f.typ(right)
		d.RuntimeArgs = []obj.Register{f.reg(in.X), f.reg(in.Y)}
	case *ssa.UnOp:
		if in.Op == token.ARROW {
			return false
		}
		a.Kind, a.Op, a.Type = bc.AuxUnaryOp, in.Op, f.typ(in.X.Type())
		d.RuntimeArgs = []obj.Register{f.reg(in.X)}
	default:
		return false
	}
	return true
}

func (f *functionCompiler) reg(v ssa.Value) obj.Register {
	if v == nil {
		return -1
	}
	if r, ok := f.regs[v]; ok {
		return r
	}
	value := bc.Value{Kind: bc.ValueNil}
	switch v := v.(type) {
	case *ssa.Const:
		value = f.encodeConst(v)
	case *ssa.Global:
		value = bc.Value{Kind: bc.ValueGlobal, Text: f.global(v)}
	case *ssa.Function:
		if len(v.Blocks) == 0 {
			value = bc.Value{Kind: bc.ValueExternal, Text: f.external(v), Type: f.typ(v.Type())}
		} else {
			value = bc.Value{Kind: bc.ValueFunction, Body: f.body(v), Type: f.typ(v.Type())}
		}
	}
	r := obj.Register(len(f.code.Stack))
	f.regs[v] = r
	f.code.Stack = append(f.code.Stack, value)
	return r
}

func (f *functionCompiler) encodeConst(v *ssa.Const) bc.Value {
	t := types.Default(v.Type())
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.UntypedNil {
		return bc.Value{Kind: bc.ValueNil}
	}
	out := bc.Value{Type: f.typ(t), Kind: bc.ValueZero}
	if v.Value == nil {
		return out
	}
	k := t.Underlying().(*types.Basic).Kind()
	switch k {
	case types.Bool:
		out.Kind = bc.ValueBool
		if constant.BoolVal(v.Value) {
			out.Bits = 1
		}
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
		n, ok := constant.Int64Val(constant.ToInt(v.Value))
		if !ok {
			f.err = fmt.Errorf("unsupported constant %s", v)
			return out
		}
		out.Kind, out.Bits = bc.ValueInt, uint64(n)
	case types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr:
		n, ok := constant.Uint64Val(constant.ToInt(v.Value))
		if !ok {
			f.err = fmt.Errorf("unsupported constant %s", v)
			return out
		}
		out.Kind, out.Bits = bc.ValueUint, n
	case types.Float32:
		// Float32Val and Float64Val round to the target precision; exactness is optional.
		n, _ := constant.Float32Val(constant.ToFloat(v.Value))
		out.Kind, out.Bits = bc.ValueFloat32, uint64(math.Float32bits(n))
	case types.Float64:
		n, _ := constant.Float64Val(constant.ToFloat(v.Value))
		out.Kind, out.Bits = bc.ValueFloat64, math.Float64bits(n)
	case types.Complex64:
		r, _ := constant.Float32Val(constant.ToFloat(constant.Real(v.Value)))
		i, _ := constant.Float32Val(constant.ToFloat(constant.Imag(v.Value)))
		out.Kind, out.Bits, out.Imag = bc.ValueComplex64, uint64(math.Float32bits(r)), uint64(math.Float32bits(i))
	case types.Complex128:
		r, _ := constant.Float64Val(constant.ToFloat(constant.Real(v.Value)))
		i, _ := constant.Float64Val(constant.ToFloat(constant.Imag(v.Value)))
		out.Kind, out.Bits, out.Imag = bc.ValueComplex128, math.Float64bits(r), math.Float64bits(i)
	case types.String:
		out.Kind, out.Text = bc.ValueString, constant.StringVal(v.Value)
	case types.UnsafePointer:
		n, ok := constant.Uint64Val(constant.ToInt(v.Value))
		if !ok {
			f.err = fmt.Errorf("unsupported constant %s", v)
			return out
		}
		out.Kind = bc.ValueReflect
		out.Type = f.typ(t)
		out.Env = []bc.Value{{Kind: bc.ValueUint, Type: f.typ(types.Typ[types.Uintptr]), Bits: n}}
	default:
		f.err = fmt.Errorf("unsupported constant %s", v)
	}
	return out
}

// lowerCall lowers calls and function-value construction. Call metadata is kept
// in Aux so the linked interpreter can choose its execution path.
func (f *functionCompiler) lowerCall(in ssa.Instruction, d *bc.Instruction, a *bc.Aux) bool {
	var call *ssa.CallCommon
	var op obj.Opcode
	var dests []obj.Register
	switch v := in.(type) {
	case *ssa.MakeClosure:
		a.Kind = bc.AuxClosure
		a.Signature = f.typ(v.Type())
		a.Body = f.body(v.Fn.(*ssa.Function))
		for _, b := range v.Bindings {
			a.Registers = append(a.Registers, f.reg(b))
		}
		if ssarules.YieldNeedsRecover(v.Fn.(*ssa.Function)) {
			token := f.recoverToken
			if token < 0 {
				token = obj.Register(len(f.code.Stack))
				f.code.Stack = append(f.code.Stack, bc.Value{Kind: bc.ValueNil})
				call := bc.CallAux{Kind: obj.CallKind(2), Name: "ixgo:recoverToken", Target: -1, DeferStack: -1}
				f.appendSynthetic(bc.Instruction{Op: obj.OpCall, Result: token, RuntimeResult: token, RuntimeBound: true, Source: d.Source, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxBuiltinCall, Call: call})}, v.Pos())
			}
			a.Registers = append(a.Registers, token)
		}
		return true
	case *ssa.Call:
		call, op = &v.Call, obj.OpCall
		dests = f.callDests(v)
		if dests != nil {
			d.RuntimeResult = -1
		}
	case *ssa.Go:
		call, op = &v.Call, obj.OpGo
	case *ssa.Defer:
		call, op = &v.Call, obj.OpDefer
	default:
		return false
	}
	d.Op = op
	ca := bc.CallAux{DeferStack: -1, Target: -1}
	if b, ok := call.Value.(*ssa.Builtin); ok && len(call.Args) > 0 {
		// Layout operands describe types and field paths. Only the computed
		// constant is needed by the linked builtin, not registers or a signature.
		switch b.Name() {
		case "Offsetof", "Sizeof", "Alignof":
			ca.Kind, ca.Name = obj.CallKind(2), b.Name()
			a.Kind, a.Call = bc.AuxBuiltinCall, ca
			a.BuiltinConstant = layoutConstant(ca.Name, call.Args)
			return true
		}
	}
	ca.Signature = f.typ(call.Signature())
	ca.Arguments = make([]obj.Register, 0, len(call.Args))
	for _, arg := range call.Args {
		ca.Arguments = append(ca.Arguments, f.reg(arg))
	}
	if in, ok := in.(*ssa.Defer); ok {
		ca.DeferStack = f.reg(in.DeferStack)
	}

	if call.IsInvoke() {
		ca.Kind = obj.CallKind(3)
		ca.Target = f.reg(call.Value)
		ca.Runtime = bc.CallRegisters{Target: ca.Target, DeferStack: ca.DeferStack, Arguments: ca.Arguments, ExtractResults: dests}
		a.Kind, a.Call, a.Method = bc.AuxInvokeCall, ca, call.Method.Name()
		return true
	}
	if b, ok := call.Value.(*ssa.Builtin); ok {
		ca.Kind = obj.CallKind(2)
		ca.Name = b.Name()
		if op == obj.OpCall && ca.Name == "recover" && f.recoverToken >= 0 {
			ca.Name = "ixgo:recoverAt"
			ca.Arguments = []obj.Register{f.recoverToken}
		}
		a.Kind, a.Call = bc.AuxBuiltinCall, ca
		a.InterfaceArgs = builtinInterfaceArgs(b.Name(), call.Args)
		return true
	}
	fn, ok := call.Value.(*ssa.Function)
	if !ok {
		ca.Kind = obj.CallKind(0)
		ca.Target = f.reg(call.Value)
		ca.Runtime = bc.CallRegisters{Target: ca.Target, DeferStack: ca.DeferStack, Arguments: ca.Arguments, ExtractResults: dests}
		a.Kind, a.Call = bc.AuxDynamicCall, ca
		return true
	}
	ca.Kind = obj.CallKind(1)
	ca.Runtime = bc.CallRegisters{Target: ca.Target, DeferStack: ca.DeferStack, Arguments: ca.Arguments, ExtractResults: dests}
	if len(fn.Blocks) != 0 {
		a.Kind, a.Call, a.Body = bc.AuxBodyCall, ca, f.body(fn)
	} else {
		a.Kind, a.Call, a.Symbol = bc.AuxExternalCall, ca, f.external(fn)
	}
	return true
}

// layoutConstant uses the instantiated SSA operand type. Rewritten calls
// carry a pointer to the operand type followed by a marker or a field path.
func layoutConstant(name string, args []ssa.Value) uintptr {
	t := args[0].Type()
	if len(args) > 1 {
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	switch name {
	case "Sizeof":
		return uintptr(sizes.Sizeof(t))
	case "Alignof":
		return uintptr(sizes.Alignof(t))
	}
	var offset int64
	for _, arg := range args[1:] {
		c, ok := arg.(*ssa.Const)
		if !ok || c.Value == nil {
			break
		}
		index, ok := constant.Int64Val(c.Value)
		st, isStruct := t.Underlying().(*types.Struct)
		if !ok || !isStruct || index < 0 || index >= int64(st.NumFields()) {
			break
		}
		fields := make([]*types.Var, index+1)
		for i := range fields {
			fields[i] = st.Field(i)
		}
		offset += sizes.Offsetsof(fields)[index]
		t = st.Field(int(index)).Type()
	}
	return uintptr(offset)
}

// A call can write results directly when every use is a distinct extraction
// in its block. Keep the tuple path for all other uses.
func (f *functionCompiler) callDests(call *ssa.Call) []obj.Register {
	n := call.Call.Signature().Results().Len()
	refs := *call.Referrers()
	if f.replMain || n < 2 || len(refs) == 0 {
		return nil
	}
	dests := make([]obj.Register, n)
	for i := range dests {
		dests[i] = -1
	}
	for _, ref := range refs {
		ex, ok := ref.(*ssa.Extract)
		if !ok || ex.Block() != call.Block() || dests[ex.Index] >= 0 {
			return nil
		}
		dests[ex.Index] = f.reg(ex)
	}
	if f.extracts == nil {
		f.extracts = make(map[*ssa.Extract]bool)
	}
	for _, ref := range refs {
		f.extracts[ref.(*ssa.Extract)] = true
	}
	return dests
}

func builtinInterfaceArgs(name string, args []ssa.Value) []bool {
	if name != "print" && name != "println" {
		return nil
	}
	out := make([]bool, len(args))
	for i, arg := range args {
		out[i] = types.IsInterface(arg.Type())
	}
	return out
}

// lowerObject lowers SSA instructions whose operands or results are represented
// by runtime objects rather than scalar operators.
func (f *functionCompiler) lowerObject(in ssa.Instruction, d *bc.Instruction, a *bc.Aux) bool {
	reg := func(v ssa.Value) obj.Register { return f.reg(v) }
	typ := func(t types.Type) bc.TypeID { return f.typ(t) }
	args := func(values ...ssa.Value) {
		for _, v := range values {
			d.RuntimeArgs = append(d.RuntimeArgs, reg(v))
		}
	}
	switch v := in.(type) {
	case *ssa.DebugRef:
		a.Kind, a.Pos = bc.AuxInstructionDebugRef, v.Pos()
		a.SetIsAddr(v.IsAddr)
		if f.compiler.ctx.BuilderMode&ssa.GlobalDebug != 0 || f.compiler.Config.Debug != nil {
			var text bytes.Buffer
			if v.Expr != nil && printer.Fprint(&text, f.fn.Prog.Fset, v.Expr) == nil {
				a.Expr = text.String()
			}
			switch object := v.Object().(type) {
			case *types.Var:
				t := v.X.Type()
				if v.IsAddr {
					if ptr, ok := t.Underlying().(*types.Pointer); ok {
						t = ptr.Elem()
					}
				}
				a.Object, _ = bc.EncodeDebugObject(object, typ(t))
				args(v.X)
			case *types.Builtin:
				a.Object, _ = bc.EncodeDebugObject(object, 0)
			}
		}
	case *ssa.ChangeType:
		a.Kind, a.Source, a.Target = bc.AuxConversion, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.Convert:
		a.Kind, a.Source, a.Target = bc.AuxConversion, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.ChangeInterface:
		a.Kind, a.Source, a.Target = bc.AuxConversion, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.MakeInterface:
		// The dynamic receiver may be an unnamed struct with promoted methods.
		f.methods(v.X.Type())
		a.Kind, a.Source, a.Target = bc.AuxConversion, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.SliceToArrayPointer:
		a.Kind, a.Source, a.Target = bc.AuxConversion, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.Alloc:
		a.Kind, a.Target, a.Flags = bc.AuxCreation, typ(v.Type()), bc.AuxFlag(v.Heap, bc.AuxHeap)
		d.RuntimeResult = reg(v)
	case *ssa.MakeSlice:
		a.Kind, a.Target = bc.AuxCreation, typ(v.Type())
		args(v.Len, v.Cap)
		d.RuntimeResult = reg(v)
	case *ssa.MakeMap:
		a.Kind, a.Target = bc.AuxCreation, typ(v.Type())
		if v.Reserve != nil {
			args(v.Reserve)
		}
		d.RuntimeResult = reg(v)
	case *ssa.MakeChan:
		a.Kind, a.Target = bc.AuxCreation, typ(v.Type())
		args(v.Size)
		d.RuntimeResult = reg(v)
	case *ssa.Field:
		return f.lowerField(v.X, v.Type(), v.Field, false, d, a)
	case *ssa.FieldAddr:
		return f.lowerField(v.X, v.Type(), v.Field, true, d, a)
	case *ssa.Lookup:
		a.Kind, a.Source, a.Key, a.Element = bc.AuxLookup, typ(v.X.Type()), typ(v.Index.Type()), typ(v.Type())
		a.Flags = bc.AuxFlag(v.CommaOk, bc.AuxCommaOk)
		a.RuntimeSource, a.RuntimeKey = reg(v.X), reg(v.Index)
		d.RuntimeResult = reg(v)
	case *ssa.Index:
		a.Kind, a.Source, a.Target = bc.AuxIndex, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource, a.RuntimeIndex = reg(v.X), reg(v.Index)
		d.RuntimeResult = reg(v)
	case *ssa.IndexAddr:
		a.Kind, a.Source, a.Target = bc.AuxIndex, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource, a.RuntimeIndex = reg(v.X), reg(v.Index)
		d.RuntimeResult = reg(v)
	case *ssa.Slice:
		a.Kind, a.Source, a.Target = bc.AuxSlice, typ(v.X.Type()), typ(v.Type())
		a.RuntimeSource = reg(v.X)
		// SSA lowers make([]T, n, constCap) to a slice of a fresh array.
		alloc, ok := v.X.(*ssa.Alloc)
		a.SetMakeSliceCheck(ok && alloc.Comment == "makeslice" && v.Low == nil && v.High != nil && v.Max == nil)
		if v.Low != nil {
			a.RuntimeLow = reg(v.Low)
			d.RuntimeArgs = append(d.RuntimeArgs, a.RuntimeLow)
		} else {
			a.RuntimeLow = -1
		}
		if v.High != nil {
			a.RuntimeHigh = reg(v.High)
			d.RuntimeArgs = append(d.RuntimeArgs, a.RuntimeHigh)
		} else {
			a.RuntimeHigh = -1
		}
		if v.Max != nil {
			a.RuntimeMax = reg(v.Max)
			d.RuntimeArgs = append(d.RuntimeArgs, a.RuntimeMax)
		} else {
			a.RuntimeMax = -1
		}
		d.RuntimeArgs = append([]obj.Register{a.RuntimeSource}, d.RuntimeArgs...)
		d.RuntimeResult = reg(v)
	case *ssa.Range:
		a.Kind, a.Source = bc.AuxRange, typ(v.X.Type())
		if _, ok := v.X.Type().Underlying().(*types.Basic); ok {
			a.Key, a.Element = typ(types.Typ[types.Int]), typ(types.Typ[types.Rune])
		} else {
			mt := v.X.Type().Underlying().(*types.Map)
			a.Key, a.Element = typ(mt.Key()), typ(mt.Elem())
		}
		args(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.Next:
		a.Kind = bc.AuxNext
		a.Flags = bc.AuxFlag(v.IsString, bc.AuxIsString)
		args(v.Iter)
		d.RuntimeResult = reg(v)
	case *ssa.Select:
		a.Kind, a.Flags = bc.AuxSelect, bc.AuxFlag(v.Blocking, bc.AuxBlocking)
		a.States = make([]bc.SelectState, len(v.States))
		for i, s := range v.States {
			dir := reflect.SelectRecv
			if s.Dir == types.SendOnly {
				dir = reflect.SelectSend
			}
			a.States[i] = bc.SelectState{Chan: typ(s.Chan.Type()), Dir: dir}
			args(s.Chan)
			if s.Send != nil {
				a.States[i].Send = typ(s.Send.Type())
				args(s.Send)
			} else {
				d.RuntimeArgs = append(d.RuntimeArgs, -1)
			}
		}
		d.RuntimeResult = reg(v)
	case *ssa.Send:
		a.Kind, a.Chan, a.Type = bc.AuxSend, typ(v.Chan.Type()), typ(v.X.Type())
		a.RuntimeChan, a.RuntimeValue = reg(v.Chan), reg(v.X)
		d.RuntimeArgs = []obj.Register{a.RuntimeChan, a.RuntimeValue}
	case *ssa.Store:
		a.Kind, a.Address, a.Type = bc.AuxStore, typ(v.Addr.Type()), typ(v.Val.Type())
		a.RuntimeAddress, a.RuntimeValue = reg(v.Addr), reg(v.Val)
		d.RuntimeArgs = []obj.Register{a.RuntimeAddress, a.RuntimeValue}
	case *ssa.MapUpdate:
		a.Kind, a.Map, a.Key, a.Type = bc.AuxMapUpdate, typ(v.Map.Type()), typ(v.Key.Type()), typ(v.Value.Type())
		args(v.Map, v.Key, v.Value)
	case *ssa.TypeAssert:
		a.Kind, a.Source, a.Target, a.GoType = bc.AuxTypeAssert, typ(v.X.Type()), typ(v.AssertedType), typ(v.AssertedType)
		a.Flags = bc.AuxFlag(v.CommaOk, bc.AuxCommaOk)
		a.RuntimeSource = reg(v.X)
		d.RuntimeResult = reg(v)
	case *ssa.UnOp:
		if v.Op != token.ARROW {
			return false
		}
		a.Kind, a.Type = bc.AuxUnaryOp, typ(v.X.Type())
		a.Op = v.Op
		a.Flags = bc.AuxFlag(v.CommaOk, bc.AuxCommaOk)
		args(v.X)
		d.RuntimeResult = reg(v)
	default:
		return false
	}
	return true
}

func (f *functionCompiler) lowerField(x ssa.Value, result types.Type, index int, address bool, d *bc.Instruction, a *bc.Aux) bool {
	t := x.Type()
	st := t
	if address {
		st = t.Underlying().(*types.Pointer).Elem()
	}
	str, ok := st.Underlying().(*types.Struct)
	if !ok || index < 0 || index >= str.NumFields() {
		return false
	}
	field := str.Field(index)
	a.Kind, a.Source, a.Field, a.Target, a.Index = bc.AuxField, f.typ(t), f.typ(field.Type()), f.typ(result), index
	a.SetBasicBool(field.Name() == "_")
	a.RuntimeSource = f.reg(x)
	d.RuntimeArgs = []obj.Register{a.RuntimeSource}
	return true
}

func (s *sourceCompiler) addMethod(t types.Type, name string, id uint32) {
	if id == 0 || s.types.Err() != nil {
		return
	}
	m := bc.Method{Type: s.types.Add(t), Name: name, Function: id}
	if !slices.Contains(s.program.Methods, m) {
		s.program.Methods = append(s.program.Methods, m)
	}
}

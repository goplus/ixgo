package ixgo

import (
	"fmt"
	"go/ast"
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
	ctx                *Context
	mainpkg            *ssa.Package
	rctx               *reflectx.Context
	funcs              map[*ssa.Function]*compileFunction // nil records mark visited functions without a body to lower
	freeFuncs          []compileFunction
	used               atomic.Bool
	keepCompileRecords bool // for tests that inspect lowering
}

type compileFunction struct {
	fn            *function
	Fn            *ssa.Function
	index         map[ssa.Value]uint32
	ssaInstrs     []ssa.Instruction
	hasRunDefers  bool
	needInject    bool
	elidedTuples  []register
	elidedExtract map[*ssa.Extract]struct{}
	// descriptionIndex caches registers when instruction metadata is enabled.
	descriptionIndex map[ssa.Value]register
	// fieldAddrCache reserves receiver cache slots during instruction planning.
	fieldAddrCache map[*ssa.FieldAddr]register
}

func (c *Compiler) beginFunction(i *Interp, fn *ssa.Function) *compileFunction {
	if len(c.freeFuncs) == 0 {
		c.freeFuncs = make([]compileFunction, 4)
	}
	f := &c.freeFuncs[0]
	c.freeFuncs = c.freeFuncs[1:]
	*f = compileFunction{fn: i.loadFunction(fn), Fn: fn, index: make(map[ssa.Value]uint32)}
	c.funcs[fn] = f
	return f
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
	c.funcs = make(map[*ssa.Function]*compileFunction, len(mainpkg.Members))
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

	i.record = NewTypesRecord(ctx, i.rctx, mainpkg.Prog, ctx.Loader, i, ctx.nestedMap)
	i.record.Load(mainpkg)

	var pkgs []*ssa.Package
	var links []*load.LinkSym
	for _, pkg := range prog.AllPackages() {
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
	i.bindMainMembers(mainpkg)
	i.finishSourceBytecodeCompile(mainpkg.Pkg.Path(), dispatch, ctx.Mode&(DisableRecover|EnableCachedReg|ExperimentalSupportGC))
	return nil
}

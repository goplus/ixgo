//go:build instruction

package ixgo

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"reflect"
	"sync"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

func bytecodeHostFromLoader(loader Loader) bytecodeHost {
	host := bytecodeHost{
		lookup:    loader,
		installed: func(path string) (hostPackageBindings, bool) { return lookupHostPackage(loader, path) },
	}
	if converter, ok := loader.(interface{ ToType(reflect.Type) types.Type }); ok {
		host.toType = converter.ToType
	}
	return host
}

// BytecodeLoadOptions overrides the Context defaults when linking a program.
type BytecodeLoadOptions struct {
	// Config supplies execution settings. Nil uses the Context defaults.
	Config *InterpConfig
	// Externals maps qualified symbol names to reflect.Value overrides.
	// Nil uses the Context's external registry.
	Externals *sync.Map
}

// LoadBytecode reads and links a program. Call RunInit before running its entry
// points. Set validate to false only for trusted artifacts.
func (ctx *Context) LoadBytecode(r io.Reader, validate bool) (*Interp, error) {
	b, err := ReadBytecode(r, validate)
	if err != nil {
		return nil, err
	}
	return ctx.LinkBytecode(b, nil)
}

// LinkBytecode links a decoded program without running package initialization.
// Source tracing, evaluation and function hooks require source compilation.
// A nil options pointer uses the Context defaults.
func (ctx *Context) LinkBytecode(b *Bytecode, options *BytecodeLoadOptions) (*Interp, error) {
	if ctx == nil {
		return nil, fmt.Errorf("ixgo bytecode: nil context")
	}
	if ctx.evalMode || ctx.evalCallFn != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil {
		return nil, fmt.Errorf("ixgo bytecode: tracing, eval and execution hooks require source compilation")
	}
	var config *InterpConfig
	overrides := &ctx.override
	if options != nil {
		config = options.Config
		if options.Externals != nil {
			overrides = options.Externals
		}
	}
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	loader := ctx.Loader
	opts := bytecodeLinkOptions{
		settings:  ctx.runtimeConfig(config),
		host:      bytecodeHostFromLoader(loader),
		overrides: overrides,
		debug:     ctx.debugFunc,
		importHostPackage: func(path string) error {
			if registerPkgs[path] == nil {
				return nil
			}
			_, err := loader.Import(path)
			return err
		},
	}
	if checker := ctx.MethodChecker; checker != nil {
		opts.methodChecker = func(fset *token.FileSet, packages map[string]*types.Package) func(reflect.Type, reflectx.Method) bool {
			prog := ssa.NewProgram(fset, 0)
			// API shells supply method metadata without building executable SSA blocks.
			for _, pkg := range packages {
				prog.CreatePackage(pkg, nil, nil, true)
			}
			return checker(ctx, prog)
		}
	}
	return linkBytecode(b, opts)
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

func (c *Compiler) captureBytecodeSnapshot(i *Interp) {
	ctx := c.ctx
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
	rangeRegisteredExternals(func(name string, v reflect.Value) {
		rememberBytecodeSymbol(h.funcs, name, v)
	})
	h.adapters = make(map[bytecodeFunctionKey]string)
	rangeDirectCallBindings(func(name string, adapter DirectCallAdapter) {
		rememberBytecodeSymbol(h.adapters, name, reflect.ValueOf(adapter))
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
				if !hasTypeParam(m.Type()) && bc.RuntimeType(m.Type()) {
					i.exportMembers = append(i.exportMembers, bytecodeExportMember{path, name, bc.MemberType, m.Type(), ""})
				}
			}
		}
	}
}

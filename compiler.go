package ixgo

import (
	"fmt"
	"go/ast"
	"reflect"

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
}

// NewCompiler creates a compiler for mainpkg. The compiler is single-use.
func NewCompiler(ctx *Context, mainpkg *ssa.Package, rctx *reflectx.Context) *Compiler {
	return &Compiler{ctx: ctx, mainpkg: mainpkg, rctx: rctx}
}

// CompileInto compiles SSA into interp and initializes its runtime globals.
// globals supplies existing values for REPL sessions when present.
func (c *Compiler) CompileInto(i *Interp, globals map[string]interface{}) error {
	ctx, mainpkg := c.ctx, c.mainpkg
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()

	prog := mainpkg.Prog
	if ctx.MethodChecker != nil {
		check := ctx.MethodChecker(ctx, prog)
		c.rctx.SetHasImethod(func(typ reflect.Type, method reflectx.Method) bool {
			if method.Type == tyUnusedFunc || method.FuncId == -1 {
				return false
			}
			return check(typ, method)
		})
	}

	i.record = NewTypesRecord(ctx, c.rctx, mainpkg.Prog, ctx.Loader, i, ctx.nestedMap)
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

	if err := checkPackages(i, pkgs); err != nil {
		return err
	}
	for _, link := range links {
		localName := link.PkgPath + "." + link.Name
		targetName := link.Linkname.PkgPath + "." + link.Linkname.Name
		if i.chkinit[localName] && i.chkinit[targetName] {
			return fmt.Errorf("duplicated definition of symbol %v, from %v and %v", targetName, link.PkgPath, link.Linkname.PkgPath)
		}
	}
	return nil
}

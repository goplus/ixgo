//go:build !ixgo_legacy_stack

package ixgo

import (
	"strings"

	"golang.org/x/tools/go/ssa"
)

// Compiler is the common facade for the interpreter backend selected by Context.Backend.
type Compiler interface {
	MainPkg() *ssa.Package
	GetSymbol(string) (ssa.Member, bool)
	NewInterp() (*Interp, error)
	NewInterpWithConfig(InterpConfig) (*Interp, error)
}

type compilerFacade struct {
	ctx *Context
	pkg *ssa.Package
}

func NewCompiler(ctx *Context, pkg *ssa.Package) Compiler { return &compilerFacade{ctx: ctx, pkg: pkg} }
func (c *compilerFacade) MainPkg() *ssa.Package           { return c.pkg }
func (c *compilerFacade) GetSymbol(key string) (ssa.Member, bool) {
	pkg := c.pkg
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

func (c *compilerFacade) symbolPackage(qualifier string) *ssa.Package {
	pkg := c.pkg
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

func (c *compilerFacade) NewInterp() (*Interp, error) { return newInterp(c.ctx, c.pkg, nil) }
func (c *compilerFacade) NewInterpWithConfig(cfg InterpConfig) (*Interp, error) {
	return newInterp(c.ctx, c.pkg, &cfg)
}

type replContinuation struct{}
type compileFunction struct{}
type replInitLayout struct{}

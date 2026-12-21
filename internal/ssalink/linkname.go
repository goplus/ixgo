package ssalink

import (
	"fmt"
	"github.com/goplus/ixgo/load"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/ssa"
	"strings"
)

type Links struct {
	prog     *ssa.Program
	packages map[string]*ssa.Package
	symbols  map[string]*load.LinkSym
}

func IndexLinks(prog *ssa.Program, source func(*ssa.Package) []*load.LinkSym) (Links, error) {
	b := Links{prog, make(map[string]*ssa.Package), make(map[string]*load.LinkSym)}
	for _, pkg := range b.prog.AllPackages() {
		path := pkg.Pkg.Path()
		b.packages[path] = pkg
		for _, link := range source(pkg) {
			key := path + "." + link.Name
			if b.symbols[key] != nil {
				return Links{}, fmt.Errorf("duplicate //go:linkname for %s", key)
			}
			b.symbols[key] = link
		}
	}
	return b, nil
}

func (b Links) Function(fn *ssa.Function) *load.LinkSym {
	if len(fn.Blocks) != 0 || fn.Pkg == nil || fn.Signature.Recv() != nil {
		return nil
	}
	if link := b.symbols[fn.String()]; link != nil && link.Kind == ast.Fun {
		return link
	}
	return nil
}

func (b Links) Global(g *ssa.Global) *load.LinkSym {
	if link := b.symbols[g.String()]; link != nil && link.Kind == ast.Var {
		return link
	}
	return nil
}
func (b Links) SourceGlobal(name load.Linkname) *ssa.Global {
	if pkg := b.packages[name.PkgPath]; pkg != nil {
		return pkg.Var(name.Name)
	}
	return nil
}
func (b Links) SourceFunction(name load.Linkname) *ssa.Function {
	recv, pointer := strings.CutPrefix(name.Recv, "*")
	if pkg := b.packages[name.PkgPath]; pkg != nil {
		if recv == "" {
			return pkg.Func(name.Name)
		} else if obj, ok := pkg.Pkg.Scope().Lookup(recv).(*types.TypeName); ok {
			typ := obj.Type()
			if pointer {
				typ = types.NewPointer(typ)
			}
			if sel := b.prog.MethodSets.MethodSet(typ).Lookup(pkg.Pkg, name.Method); sel != nil {
				return b.prog.MethodValue(sel)
			}
		}
	}
	return nil
}

func GlobalInitialized(g *ssa.Global) bool {
	if g != nil {
		if init := g.Pkg.Func("init"); init != nil {
			for _, block := range init.Blocks {
				for _, instr := range block.Instrs {
					if store, ok := instr.(*ssa.Store); ok && store.Addr == g {
						return true
					}
				}
			}
		}
	}
	return false
}

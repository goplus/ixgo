//go:build !ixgo_legacy_stack

package ixgo

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/ssa"
)

const markReplMain = true

type replBackend struct {
	compiler Compiler
	session  REPLSession
}

func (r *Repl) initBackend() {}

func (r *Repl) Compiler() Compiler { return r.compiler }

// InspectSymbol returns the source member even when its runtime value is unavailable.
func (r *Repl) InspectSymbol(key string) (ssa.Member, any, bool) {
	if r.compiler == nil {
		return nil, nil, false
	}
	// A REPL import alias lives in the input file scope. Resolve it before
	// falling back to the compiler's package-name and import-path lookup.
	if alias, name, qualified := strings.Cut(key, "."); qualified && alias != "_" && !strings.Contains(name, ".") {
		scope := r.compiler.MainPkg().Pkg.Scope()
		for j := 0; j < scope.NumChildren(); j++ {
			if imported, ok := scope.Child(j).Lookup(alias).(*types.PkgName); ok {
				key = imported.Imported().Path() + "." + name
				break
			}
		}
	}
	m, ok := r.compiler.GetSymbol(key)
	if !ok {
		return nil, nil, false
	}
	if m.Package() == r.compiler.MainPkg() {
		v, ok := r.interp.GetSymbol(m.Name())
		return m, v, ok
	}
	if r.session != nil {
		v, ok := r.session.LookupSymbol(m)
		return m, v, ok
	}
	return m, nil, false
}

func (r *Repl) executeRevision(pkg *ssa.Package, _, evalConst bool) error {
	if evalConst {
		// An exact constant needs no runtime revision and must not become a declaration.
		c := pkg.Members["__ixgo_repl_const__"].(*ssa.NamedConst)
		record := NewTypesRecord(nil, nil, r.ctx.Loader, nil, nil, false)
		rt, _ := record.ToType(c.Type().Underlying())
		r.lastEval = []*Eval{{c.Value.Value, rt}}
		return nil
	}
	c, i, err := r.runRevision(pkg)
	if err != nil {
		return err
	}
	r.compiler, r.interp = c, i
	return nil
}

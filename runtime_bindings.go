package ixgo

import (
	"go/constant"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/ssa"
)

type namedEntry struct {
	fn        *function
	signature types.Type
}

type namedBindings struct {
	entries   map[string]namedEntry
	mainTypes *types.Package
	fileSet   *token.FileSet
}

// Keep type conversion lazy: not every declaration (e.g. a generic type)
// has a concrete runtime type when the package is linked.
func (i *Interp) bindMainMembers(pkg *ssa.Package) {
	i.entries = make(map[string]namedEntry)
	i.mainTypes = pkg.Pkg
	for name, m := range pkg.Members {
		switch m := m.(type) {
		case *ssa.Function:
			if fn := i.funcs[m]; fn != nil {
				i.entries[name] = namedEntry{fn, m.Type()}
			}

		}
	}
}

func (i *Interp) GetFunc(key string) (interface{}, bool) {
	e, ok := i.entries[key]
	if !ok {
		return nil, false
	}
	return e.fn.makeFunction(i.toType(e.signature), nil).Interface(), true
}

func (i *Interp) GetVarAddr(key string) (interface{}, bool) {
	p, ok := i.globals[i.mainTypes.Path()+"."+key]
	return p, ok
}

func (i *Interp) GetConst(key string) (constant.Value, bool) {
	c, ok := i.mainTypes.Scope().Lookup(key).(*types.Const)
	if !ok {
		return nil, false
	}
	return c.Val(), true
}

func (i *Interp) GetType(key string) (reflect.Type, bool) {
	t, ok := i.mainTypes.Scope().Lookup(key).(*types.TypeName)
	if !ok {
		return nil, false
	}
	return i.toType(t.Type()), true
}

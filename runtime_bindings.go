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
func (c *Compiler) bindMainMembers(i *Interp, pkg *ssa.Package) {
	i.entries = make(map[string]namedEntry)
	i.mainTypes = pkg.Pkg
	for name, m := range pkg.Members {
		switch m := m.(type) {
		case *ssa.Function:
			if fn := c.functionBinding(m); fn != nil {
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
	if i.mainTypes == nil {
		return nil, false
	}
	p, ok := i.globals[i.mainTypes.Path()+"."+key]
	return p, ok
}

func (i *Interp) GetConst(key string) (constant.Value, bool) {
	if i.mainTypes == nil {
		return nil, false
	}
	c, ok := i.mainTypes.Scope().Lookup(key).(*types.Const)
	if !ok {
		return nil, false
	}
	return c.Val(), true
}

func (i *Interp) GetType(key string) (reflect.Type, bool) {
	if i.mainTypes == nil {
		return nil, false
	}
	t, ok := i.mainTypes.Scope().Lookup(key).(*types.TypeName)
	if !ok || uninstantiatedType(t.Type()) {
		return nil, false
	}
	return i.toType(t.Type()), true
}

func uninstantiatedType(t types.Type) bool {
	generic, ok := t.(interface {
		TypeParams() *types.TypeParamList
		TypeArgs() *types.TypeList
	})
	return ok && generic.TypeParams().Len() > generic.TypeArgs().Len()
}

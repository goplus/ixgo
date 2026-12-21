//go:build !ixgo_legacy_stack

package ixgo

import (
	"go/ast"
	"go/token"
	"go/types"
)

type DebugInfo struct {
	function string
	pos      token.Pos
	object   types.Object
	Expr     ast.Expr
	IsAddr   bool
	fset     *token.FileSet
	toValue  func() (*types.Var, interface{}, bool)
}

func (i *DebugInfo) FunctionName() string {
	if i == nil {
		return ""
	}
	return i.function
}
func (i *DebugInfo) Pos() token.Pos {
	if i == nil {
		return token.NoPos
	}
	return i.pos
}
func (i *DebugInfo) Object() types.Object {
	if i == nil {
		return nil
	}
	return i.object
}
func (i *DebugInfo) Position() token.Position {
	if i == nil || i.fset == nil {
		return token.Position{}
	}
	return i.fset.Position(i.Pos())
}
func (i *DebugInfo) AsVar() (*types.Var, interface{}, bool) {
	if i != nil && i.toValue != nil {
		return i.toValue()
	}
	return nil, nil, false
}
func (i *DebugInfo) AsFunc() (*types.Func, bool) { v, ok := i.Object().(*types.Func); return v, ok }
func (i *DebugInfo) Name() string {
	if o := i.Object(); o != nil {
		return o.Name()
	}
	return ""
}
func (i *DebugInfo) String() string {
	if o := i.Object(); o != nil {
		return o.String()
	}
	return ""
}

package ssaliveness

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// UintptrCallRoots finds pointer conversions in arguments to a function that
// requires its uintptr operands to remain live, including packed varargs.
func UintptrCallRoots(call *ssa.CallCommon) []ssa.Value {
	callee := call.StaticCallee()
	if callee == nil {
		return nil
	}
	decl, ok := callee.Syntax().(*ast.FuncDecl)
	if !ok || decl.Doc == nil || !slices.ContainsFunc(decl.Doc.List, func(c *ast.Comment) bool {
		return c.Text == "//go:uintptrescapes"
	}) {
		return nil
	}
	var roots []ssa.Value
	add := func(v ssa.Value) {
		if cvt, ok := v.(*ssa.Convert); ok && basicKind(cvt.Type()) == types.Uintptr && basicKind(cvt.X.Type()) == types.UnsafePointer {
			roots = append(roots, cvt.X)
		}
	}
	for _, arg := range call.Args {
		add(arg)
	}
	if !call.Signature().Variadic() || len(call.Args) == 0 {
		return roots
	}
	packed, ok := call.Args[len(call.Args)-1].(*ssa.Slice)
	if !ok {
		return roots
	}
	alloc, ok := packed.X.(*ssa.Alloc)
	if !ok || alloc.Comment != "varargs" || alloc.Referrers() == nil {
		return roots
	}
	for _, use := range *alloc.Referrers() {
		if addr, ok := use.(*ssa.IndexAddr); ok {
			for _, ref := range *addr.Referrers() {
				if store, ok := ref.(*ssa.Store); ok && store.Addr == addr {
					add(store.Val)
				}
			}
		}
	}
	return roots
}

func basicKind(t types.Type) types.BasicKind {
	if b, ok := t.Underlying().(*types.Basic); ok {
		return b.Kind()
	}
	return types.Invalid
}

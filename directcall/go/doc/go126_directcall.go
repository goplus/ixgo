// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package doc

import (
	q "go/doc"

	"github.com/goplus/ixgo/reg"
	ast "go/ast"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("go/doc", map[string]reg.DirectCallAdapter{
		"(*Package).Filter":   method_ptr_Package_Filter,
		"(*Package).HTML":     method_ptr_Package_HTML,
		"(*Package).Markdown": method_ptr_Package_Markdown,
		"(*Package).Parser":   method_ptr_Package_Parser,
		"(*Package).Printer":  method_ptr_Package_Printer,
		"(*Package).Synopsis": method_ptr_Package_Synopsis,
		"(*Package).Text":     method_ptr_Package_Text,
		"Examples":            func_Examples,
		"IsPredeclared":       func_IsPredeclared,
		"New":                 func_New,
		"Synopsis":            func_Synopsis,
		"ToHTML":              func_ToHTML,
		"ToText":              func_ToText,
	})
}

func func_Examples(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Examples(reg.DirectCallArg[[]*ast.File](ctx, 0)...))
}

func func_IsPredeclared(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPredeclared(reg.DirectCallArg[string](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[*ast.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.Mode](ctx, 2)))
}

func method_ptr_Package_Filter(ctx reg.DirectCallContext) {
	(*q.Package).Filter(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[q.Filter](ctx, 1))
}

func method_ptr_Package_HTML(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).HTML(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Package_Markdown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Markdown(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Package_Parser(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Parser(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Printer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Printer(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Synopsis(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Synopsis(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Package_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Text(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Synopsis(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Synopsis(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToHTML(ctx reg.DirectCallContext) {
	q.ToHTML(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[map[string]string](ctx, 2))
}

func func_ToText(ctx reg.DirectCallContext) {
	q.ToText(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3), reg.DirectCallArg[int](ctx, 4))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package template

import (
	q "text/template"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("text/template", map[string]reg.DirectCallAdapter{
		"(*ExecError).Error":           method_ptr_ExecError_Error,
		"(*ExecError).Unwrap":          method_ptr_ExecError_Unwrap,
		"(*Template).DefinedTemplates": method_ptr_Template_DefinedTemplates,
		"(*Template).Delims":           method_ptr_Template_Delims,
		"(*Template).Execute":          method_ptr_Template_Execute,
		"(*Template).ExecuteTemplate":  method_ptr_Template_ExecuteTemplate,
		"(*Template).Funcs":            method_ptr_Template_Funcs,
		"(*Template).Lookup":           method_ptr_Template_Lookup,
		"(*Template).Name":             method_ptr_Template_Name,
		"(*Template).New":              method_ptr_Template_New,
		"(*Template).Option":           method_ptr_Template_Option,
		"(*Template).Templates":        method_ptr_Template_Templates,
		"(ExecError).Error":            method_ExecError_Error,
		"(ExecError).Unwrap":           method_ExecError_Unwrap,
		"HTMLEscape":                   func_HTMLEscape,
		"HTMLEscapeString":             func_HTMLEscapeString,
		"HTMLEscaper":                  func_HTMLEscaper,
		"JSEscape":                     func_JSEscape,
		"JSEscapeString":               func_JSEscapeString,
		"JSEscaper":                    func_JSEscaper,
		"Must":                         func_Must,
		"New":                          func_New,
		"URLQueryEscaper":              func_URLQueryEscaper,
	})
}

func method_ExecError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExecError.Error(reg.DirectCallArg[q.ExecError](ctx, 0)))
}

func method_ptr_ExecError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExecError).Error(reg.DirectCallArg[*q.ExecError](ctx, 0)))
}

func method_ExecError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExecError.Unwrap(reg.DirectCallArg[q.ExecError](ctx, 0)))
}

func method_ptr_ExecError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExecError).Unwrap(reg.DirectCallArg[*q.ExecError](ctx, 0)))
}

func func_HTMLEscape(ctx reg.DirectCallContext) {
	q.HTMLEscape(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func func_HTMLEscapeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HTMLEscapeString(reg.DirectCallArg[string](ctx, 0)))
}

func func_HTMLEscaper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HTMLEscaper(reg.DirectCallArg[[]any](ctx, 0)...))
}

func func_JSEscape(ctx reg.DirectCallContext) {
	q.JSEscape(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func func_JSEscapeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.JSEscapeString(reg.DirectCallArg[string](ctx, 0)))
}

func func_JSEscaper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.JSEscaper(reg.DirectCallArg[[]any](ctx, 0)...))
}

func func_Must(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Must(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Template_DefinedTemplates(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).DefinedTemplates(reg.DirectCallArg[*q.Template](ctx, 0)))
}

func method_ptr_Template_Delims(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Delims(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Template_Execute(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Execute(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func method_ptr_Template_ExecuteTemplate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).ExecuteTemplate(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[interface{}](ctx, 3)))
}

func method_ptr_Template_Funcs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Funcs(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[q.FuncMap](ctx, 1)))
}

func method_ptr_Template_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Lookup(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Template_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Name(reg.DirectCallArg[*q.Template](ctx, 0)))
}

func method_ptr_Template_New(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).New(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Template_Option(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Option(reg.DirectCallArg[*q.Template](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)...))
}

func method_ptr_Template_Templates(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Template).Templates(reg.DirectCallArg[*q.Template](ctx, 0)))
}

func func_URLQueryEscaper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.URLQueryEscaper(reg.DirectCallArg[[]any](ctx, 0)...))
}

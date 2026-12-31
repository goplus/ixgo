// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package analysis

import (
	q "go/analysis"

	"github.com/goplus/ixgo/reg"
	token "go/token"
)

func init() {
	reg.RegisterDirectCalls("go/analysis", map[string]reg.DirectCallAdapter{
		"(*Analyzer).String":   method_ptr_Analyzer_String,
		"(*Pass).ReportRangef": method_ptr_Pass_ReportRangef,
		"(*Pass).Reportf":      method_ptr_Pass_Reportf,
		"(*Pass).String":       method_ptr_Pass_String,
	})
}

func method_ptr_Analyzer_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Analyzer).String(reg.DirectCallArg[*q.Analyzer](ctx, 0)))
}

func method_ptr_Pass_ReportRangef(ctx reg.DirectCallContext) {
	(*q.Pass).ReportRangef(reg.DirectCallArg[*q.Pass](ctx, 0), reg.DirectCallArg[q.Range](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...)
}

func method_ptr_Pass_Reportf(ctx reg.DirectCallContext) {
	(*q.Pass).Reportf(reg.DirectCallArg[*q.Pass](ctx, 0), reg.DirectCallArg[token.Pos](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...)
}

func method_ptr_Pass_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pass).String(reg.DirectCallArg[*q.Pass](ctx, 0)))
}

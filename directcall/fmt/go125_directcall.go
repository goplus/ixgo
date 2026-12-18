// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package fmt

import (
	q "fmt"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("fmt", map[string]reg.DirectCallAdapter{
		"Append":       func_Append,
		"Appendf":      func_Appendf,
		"Appendln":     func_Appendln,
		"Errorf":       func_Errorf,
		"FormatString": func_FormatString,
		"Sprint":       func_Sprint,
		"Sprintf":      func_Sprintf,
		"Sprintln":     func_Sprintln,
	})
}

func func_Append(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Append(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func func_Appendf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Appendf(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]any](ctx, 2)...))
}

func func_Appendln(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Appendln(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func func_Errorf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Errorf(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func func_FormatString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatString(reg.DirectCallArg[q.State](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Sprint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sprint(reg.DirectCallArg[[]any](ctx, 0)...))
}

func func_Sprintf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sprintf(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]any](ctx, 1)...))
}

func func_Sprintln(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sprintln(reg.DirectCallArg[[]any](ctx, 0)...))
}

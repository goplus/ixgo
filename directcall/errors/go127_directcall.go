// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package errors

import (
	q "errors"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("errors", map[string]reg.DirectCallAdapter{
		"As":     func_As,
		"Is":     func_Is,
		"Join":   func_Join,
		"New":    func_New,
		"Unwrap": func_Unwrap,
	})
}

func func_As(ctx reg.DirectCallContext) {
	ctx.SetResult(q.As(reg.DirectCallArg[error](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func func_Is(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Is(reg.DirectCallArg[error](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func func_Join(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Join(reg.DirectCallArg[[]error](ctx, 0)...))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[string](ctx, 0)))
}

func func_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unwrap(reg.DirectCallArg[error](ctx, 0)))
}

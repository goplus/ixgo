// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package context

import (
	q "context"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("context", map[string]reg.DirectCallAdapter{
		"AfterFunc":     func_AfterFunc,
		"Background":    func_Background,
		"Cause":         func_Cause,
		"TODO":          func_TODO,
		"WithValue":     func_WithValue,
		"WithoutCancel": func_WithoutCancel,
	})
}

func func_AfterFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AfterFunc(reg.DirectCallArg[q.Context](ctx, 0), reg.DirectCallArg[func()](ctx, 1)))
}

func func_Background(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Background())
}

func func_Cause(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cause(reg.DirectCallArg[q.Context](ctx, 0)))
}

func func_TODO(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TODO())
}

func func_WithValue(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithValue(reg.DirectCallArg[q.Context](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func func_WithoutCancel(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithoutCancel(reg.DirectCallArg[q.Context](ctx, 0)))
}

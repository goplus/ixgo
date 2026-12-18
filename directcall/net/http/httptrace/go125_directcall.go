// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package httptrace

import (
	q "net/http/httptrace"

	context "context"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("net/http/httptrace", map[string]reg.DirectCallAdapter{
		"ContextClientTrace": func_ContextClientTrace,
		"WithClientTrace":    func_WithClientTrace,
	})
}

func func_ContextClientTrace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContextClientTrace(reg.DirectCallArg[context.Context](ctx, 0)))
}

func func_WithClientTrace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithClientTrace(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[*q.ClientTrace](ctx, 1)))
}

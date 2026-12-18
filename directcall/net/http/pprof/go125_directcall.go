// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package pprof

import (
	q "net/http/pprof"

	"github.com/goplus/ixgo/reg"
	http "net/http"
)

func init() {
	reg.RegisterDirectCalls("net/http/pprof", map[string]reg.DirectCallAdapter{
		"Cmdline": func_Cmdline,
		"Handler": func_Handler,
		"Index":   func_Index,
		"Profile": func_Profile,
		"Symbol":  func_Symbol,
		"Trace":   func_Trace,
	})
}

func func_Cmdline(ctx reg.DirectCallContext) {
	q.Cmdline(reg.DirectCallArg[http.ResponseWriter](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1))
}

func func_Handler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Handler(reg.DirectCallArg[string](ctx, 0)))
}

func func_Index(ctx reg.DirectCallContext) {
	q.Index(reg.DirectCallArg[http.ResponseWriter](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1))
}

func func_Profile(ctx reg.DirectCallContext) {
	q.Profile(reg.DirectCallArg[http.ResponseWriter](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1))
}

func func_Symbol(ctx reg.DirectCallContext) {
	q.Symbol(reg.DirectCallArg[http.ResponseWriter](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1))
}

func func_Trace(ctx reg.DirectCallContext) {
	q.Trace(reg.DirectCallArg[http.ResponseWriter](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1))
}

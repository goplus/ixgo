// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package cgi

import (
	q "net/http/cgi"

	"github.com/goplus/ixgo/reg"
	http "net/http"
)

func init() {
	reg.RegisterDirectCalls("net/http/cgi", map[string]reg.DirectCallAdapter{
		"(*Handler).ServeHTTP": method_ptr_Handler_ServeHTTP,
		"Serve":                func_Serve,
	})
}

func method_ptr_Handler_ServeHTTP(ctx reg.DirectCallContext) {
	(*q.Handler).ServeHTTP(reg.DirectCallArg[*q.Handler](ctx, 0), reg.DirectCallArg[http.ResponseWriter](ctx, 1), reg.DirectCallArg[*http.Request](ctx, 2))
}

func func_Serve(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Serve(reg.DirectCallArg[http.Handler](ctx, 0)))
}

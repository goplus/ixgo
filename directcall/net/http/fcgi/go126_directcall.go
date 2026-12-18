// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package fcgi

import (
	q "net/http/fcgi"

	"github.com/goplus/ixgo/reg"
	net "net"
	http "net/http"
)

func init() {
	reg.RegisterDirectCalls("net/http/fcgi", map[string]reg.DirectCallAdapter{
		"ProcessEnv": func_ProcessEnv,
		"Serve":      func_Serve,
	})
}

func func_ProcessEnv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ProcessEnv(reg.DirectCallArg[*http.Request](ctx, 0)))
}

func func_Serve(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Serve(reg.DirectCallArg[net.Listener](ctx, 0), reg.DirectCallArg[http.Handler](ctx, 1)))
}

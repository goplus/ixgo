// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package jsonrpc

import (
	q "net/rpc/jsonrpc"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("net/rpc/jsonrpc", map[string]reg.DirectCallAdapter{
		"NewClient":      func_NewClient,
		"NewClientCodec": func_NewClientCodec,
		"NewServerCodec": func_NewServerCodec,
		"ServeConn":      func_ServeConn,
	})
}

func func_NewClient(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewClient(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0)))
}

func func_NewClientCodec(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewClientCodec(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0)))
}

func func_NewServerCodec(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewServerCodec(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0)))
}

func func_ServeConn(ctx reg.DirectCallContext) {
	q.ServeConn(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0))
}

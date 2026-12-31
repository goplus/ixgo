// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package rpc

import (
	q "net/rpc"

	"github.com/goplus/ixgo/reg"
	io "io"
	net "net"
	http "net/http"
)

func init() {
	reg.RegisterDirectCalls("net/rpc", map[string]reg.DirectCallAdapter{
		"(*Client).Call":         method_ptr_Client_Call,
		"(*Client).Close":        method_ptr_Client_Close,
		"(*Client).Go":           method_ptr_Client_Go,
		"(*Server).Accept":       method_ptr_Server_Accept,
		"(*Server).HandleHTTP":   method_ptr_Server_HandleHTTP,
		"(*Server).Register":     method_ptr_Server_Register,
		"(*Server).RegisterName": method_ptr_Server_RegisterName,
		"(*Server).ServeCodec":   method_ptr_Server_ServeCodec,
		"(*Server).ServeConn":    method_ptr_Server_ServeConn,
		"(*Server).ServeHTTP":    method_ptr_Server_ServeHTTP,
		"(*Server).ServeRequest": method_ptr_Server_ServeRequest,
		"(*ServerError).Error":   method_ptr_ServerError_Error,
		"(ServerError).Error":    method_ServerError_Error,
		"Accept":                 func_Accept,
		"HandleHTTP":             func_HandleHTTP,
		"NewClient":              func_NewClient,
		"NewClientWithCodec":     func_NewClientWithCodec,
		"NewServer":              func_NewServer,
		"Register":               func_Register,
		"RegisterName":           func_RegisterName,
		"ServeCodec":             func_ServeCodec,
		"ServeConn":              func_ServeConn,
		"ServeRequest":           func_ServeRequest,
	})
}

func func_Accept(ctx reg.DirectCallContext) {
	q.Accept(reg.DirectCallArg[net.Listener](ctx, 0))
}

func method_ptr_Client_Call(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Call(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2), reg.DirectCallArg[interface{}](ctx, 3)))
}

func method_ptr_Client_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Close(reg.DirectCallArg[*q.Client](ctx, 0)))
}

func method_ptr_Client_Go(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Go(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2), reg.DirectCallArg[interface{}](ctx, 3), reg.DirectCallArg[chan *q.Call](ctx, 4)))
}

func func_HandleHTTP(ctx reg.DirectCallContext) {
	q.HandleHTTP()
}

func func_NewClient(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewClient(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0)))
}

func func_NewClientWithCodec(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewClientWithCodec(reg.DirectCallArg[q.ClientCodec](ctx, 0)))
}

func func_NewServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewServer())
}

func func_Register(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Register(reg.DirectCallArg[interface{}](ctx, 0)))
}

func func_RegisterName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RegisterName(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func func_ServeCodec(ctx reg.DirectCallContext) {
	q.ServeCodec(reg.DirectCallArg[q.ServerCodec](ctx, 0))
}

func func_ServeConn(ctx reg.DirectCallContext) {
	q.ServeConn(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0))
}

func func_ServeRequest(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ServeRequest(reg.DirectCallArg[q.ServerCodec](ctx, 0)))
}

func method_ptr_Server_Accept(ctx reg.DirectCallContext) {
	(*q.Server).Accept(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[net.Listener](ctx, 1))
}

func method_ptr_Server_HandleHTTP(ctx reg.DirectCallContext) {
	(*q.Server).HandleHTTP(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Server_Register(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Register(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Server_RegisterName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).RegisterName(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func method_ptr_Server_ServeCodec(ctx reg.DirectCallContext) {
	(*q.Server).ServeCodec(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[q.ServerCodec](ctx, 1))
}

func method_ptr_Server_ServeConn(ctx reg.DirectCallContext) {
	(*q.Server).ServeConn(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[io.ReadWriteCloser](ctx, 1))
}

func method_ptr_Server_ServeHTTP(ctx reg.DirectCallContext) {
	(*q.Server).ServeHTTP(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[http.ResponseWriter](ctx, 1), reg.DirectCallArg[*http.Request](ctx, 2))
}

func method_ptr_Server_ServeRequest(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).ServeRequest(reg.DirectCallArg[*q.Server](ctx, 0), reg.DirectCallArg[q.ServerCodec](ctx, 1)))
}

func method_ServerError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ServerError.Error(reg.DirectCallArg[q.ServerError](ctx, 0)))
}

func method_ptr_ServerError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ServerError).Error(reg.DirectCallArg[*q.ServerError](ctx, 0)))
}

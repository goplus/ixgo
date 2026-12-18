// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package httputil

import (
	q "net/http/httputil"

	bufio "bufio"
	"github.com/goplus/ixgo/reg"
	io "io"
	net "net"
	http "net/http"
	url "net/url"
)

func init() {
	reg.RegisterDirectCalls("net/http/httputil", map[string]reg.DirectCallAdapter{
		"(*ClientConn).Close":           method_ptr_ClientConn_Close,
		"(*ClientConn).Pending":         method_ptr_ClientConn_Pending,
		"(*ClientConn).Write":           method_ptr_ClientConn_Write,
		"(*ProxyRequest).SetURL":        method_ptr_ProxyRequest_SetURL,
		"(*ProxyRequest).SetXForwarded": method_ptr_ProxyRequest_SetXForwarded,
		"(*ReverseProxy).ServeHTTP":     method_ptr_ReverseProxy_ServeHTTP,
		"(*ServerConn).Close":           method_ptr_ServerConn_Close,
		"(*ServerConn).Pending":         method_ptr_ServerConn_Pending,
		"(*ServerConn).Write":           method_ptr_ServerConn_Write,
		"NewChunkedReader":              func_NewChunkedReader,
		"NewChunkedWriter":              func_NewChunkedWriter,
		"NewClientConn":                 func_NewClientConn,
		"NewProxyClientConn":            func_NewProxyClientConn,
		"NewServerConn":                 func_NewServerConn,
		"NewSingleHostReverseProxy":     func_NewSingleHostReverseProxy,
	})
}

func method_ptr_ClientConn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Close(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_Pending(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Pending(reg.DirectCallArg[*q.ClientConn](ctx, 0)))
}

func method_ptr_ClientConn_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ClientConn).Write(reg.DirectCallArg[*q.ClientConn](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1)))
}

func func_NewChunkedReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewChunkedReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewChunkedWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewChunkedWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_NewClientConn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewClientConn(reg.DirectCallArg[net.Conn](ctx, 0), reg.DirectCallArg[*bufio.Reader](ctx, 1)))
}

func func_NewProxyClientConn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewProxyClientConn(reg.DirectCallArg[net.Conn](ctx, 0), reg.DirectCallArg[*bufio.Reader](ctx, 1)))
}

func func_NewServerConn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewServerConn(reg.DirectCallArg[net.Conn](ctx, 0), reg.DirectCallArg[*bufio.Reader](ctx, 1)))
}

func func_NewSingleHostReverseProxy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSingleHostReverseProxy(reg.DirectCallArg[*url.URL](ctx, 0)))
}

func method_ptr_ProxyRequest_SetURL(ctx reg.DirectCallContext) {
	(*q.ProxyRequest).SetURL(reg.DirectCallArg[*q.ProxyRequest](ctx, 0), reg.DirectCallArg[*url.URL](ctx, 1))
}

func method_ptr_ProxyRequest_SetXForwarded(ctx reg.DirectCallContext) {
	(*q.ProxyRequest).SetXForwarded(reg.DirectCallArg[*q.ProxyRequest](ctx, 0))
}

func method_ptr_ReverseProxy_ServeHTTP(ctx reg.DirectCallContext) {
	(*q.ReverseProxy).ServeHTTP(reg.DirectCallArg[*q.ReverseProxy](ctx, 0), reg.DirectCallArg[http.ResponseWriter](ctx, 1), reg.DirectCallArg[*http.Request](ctx, 2))
}

func method_ptr_ServerConn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ServerConn).Close(reg.DirectCallArg[*q.ServerConn](ctx, 0)))
}

func method_ptr_ServerConn_Pending(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ServerConn).Pending(reg.DirectCallArg[*q.ServerConn](ctx, 0)))
}

func method_ptr_ServerConn_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ServerConn).Write(reg.DirectCallArg[*q.ServerConn](ctx, 0), reg.DirectCallArg[*http.Request](ctx, 1), reg.DirectCallArg[*http.Response](ctx, 2)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package httptest

import (
	q "net/http/httptest"

	context "context"
	"github.com/goplus/ixgo/reg"
	io "io"
	http "net/http"
	testing "testing"
)

func init() {
	reg.RegisterDirectCalls("net/http/httptest", map[string]reg.DirectCallAdapter{
		"(*ResponseRecorder).Flush":        method_ptr_ResponseRecorder_Flush,
		"(*ResponseRecorder).Header":       method_ptr_ResponseRecorder_Header,
		"(*ResponseRecorder).Result":       method_ptr_ResponseRecorder_Result,
		"(*ResponseRecorder).WriteHeader":  method_ptr_ResponseRecorder_WriteHeader,
		"(*Server).Certificate":            method_ptr_Server_Certificate,
		"(*Server).Client":                 method_ptr_Server_Client,
		"(*Server).Close":                  method_ptr_Server_Close,
		"(*Server).CloseClientConnections": method_ptr_Server_CloseClientConnections,
		"(*Server).Start":                  method_ptr_Server_Start,
		"(*Server).StartTLS":               method_ptr_Server_StartTLS,
		"NewRecorder":                      func_NewRecorder,
		"NewRequest":                       func_NewRequest,
		"NewRequestWithContext":            func_NewRequestWithContext,
		"NewServer":                        func_NewServer,
		"NewTLSServer":                     func_NewTLSServer,
		"NewTestServer":                    func_NewTestServer,
		"NewUnstartedServer":               func_NewUnstartedServer,
	})
}

func func_NewRecorder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRecorder())
}

func func_NewRequest(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRequest(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[io.Reader](ctx, 2)))
}

func func_NewRequestWithContext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRequestWithContext(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[io.Reader](ctx, 3)))
}

func func_NewServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewServer(reg.DirectCallArg[http.Handler](ctx, 0)))
}

func func_NewTLSServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTLSServer(reg.DirectCallArg[http.Handler](ctx, 0)))
}

func func_NewTestServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTestServer(reg.DirectCallArg[testing.TB](ctx, 0), reg.DirectCallArg[http.Handler](ctx, 1)))
}

func func_NewUnstartedServer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewUnstartedServer(reg.DirectCallArg[http.Handler](ctx, 0)))
}

func method_ptr_ResponseRecorder_Flush(ctx reg.DirectCallContext) {
	(*q.ResponseRecorder).Flush(reg.DirectCallArg[*q.ResponseRecorder](ctx, 0))
}

func method_ptr_ResponseRecorder_Header(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseRecorder).Header(reg.DirectCallArg[*q.ResponseRecorder](ctx, 0)))
}

func method_ptr_ResponseRecorder_Result(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ResponseRecorder).Result(reg.DirectCallArg[*q.ResponseRecorder](ctx, 0)))
}

func method_ptr_ResponseRecorder_WriteHeader(ctx reg.DirectCallContext) {
	(*q.ResponseRecorder).WriteHeader(reg.DirectCallArg[*q.ResponseRecorder](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Server_Certificate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Certificate(reg.DirectCallArg[*q.Server](ctx, 0)))
}

func method_ptr_Server_Client(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Server).Client(reg.DirectCallArg[*q.Server](ctx, 0)))
}

func method_ptr_Server_Close(ctx reg.DirectCallContext) {
	(*q.Server).Close(reg.DirectCallArg[*q.Server](ctx, 0))
}

func method_ptr_Server_CloseClientConnections(ctx reg.DirectCallContext) {
	(*q.Server).CloseClientConnections(reg.DirectCallArg[*q.Server](ctx, 0))
}

func method_ptr_Server_Start(ctx reg.DirectCallContext) {
	(*q.Server).Start(reg.DirectCallArg[*q.Server](ctx, 0))
}

func method_ptr_Server_StartTLS(ctx reg.DirectCallContext) {
	(*q.Server).StartTLS(reg.DirectCallArg[*q.Server](ctx, 0))
}

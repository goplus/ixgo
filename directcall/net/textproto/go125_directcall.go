// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package textproto

import (
	q "net/textproto"

	bufio "bufio"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("net/textproto", map[string]reg.DirectCallAdapter{
		"(*Conn).Close":             method_ptr_Conn_Close,
		"(*Error).Error":            method_ptr_Error_Error,
		"(*MIMEHeader).Add":         method_ptr_MIMEHeader_Add,
		"(*MIMEHeader).Del":         method_ptr_MIMEHeader_Del,
		"(*MIMEHeader).Get":         method_ptr_MIMEHeader_Get,
		"(*MIMEHeader).Set":         method_ptr_MIMEHeader_Set,
		"(*MIMEHeader).Values":      method_ptr_MIMEHeader_Values,
		"(*Pipeline).EndRequest":    method_ptr_Pipeline_EndRequest,
		"(*Pipeline).EndResponse":   method_ptr_Pipeline_EndResponse,
		"(*Pipeline).Next":          method_ptr_Pipeline_Next,
		"(*Pipeline).StartRequest":  method_ptr_Pipeline_StartRequest,
		"(*Pipeline).StartResponse": method_ptr_Pipeline_StartResponse,
		"(*ProtocolError).Error":    method_ptr_ProtocolError_Error,
		"(*Reader).DotReader":       method_ptr_Reader_DotReader,
		"(*Writer).DotWriter":       method_ptr_Writer_DotWriter,
		"(*Writer).PrintfLine":      method_ptr_Writer_PrintfLine,
		"(MIMEHeader).Add":          method_MIMEHeader_Add,
		"(MIMEHeader).Del":          method_MIMEHeader_Del,
		"(MIMEHeader).Get":          method_MIMEHeader_Get,
		"(MIMEHeader).Set":          method_MIMEHeader_Set,
		"(MIMEHeader).Values":       method_MIMEHeader_Values,
		"(ProtocolError).Error":     method_ProtocolError_Error,
		"CanonicalMIMEHeaderKey":    func_CanonicalMIMEHeaderKey,
		"NewConn":                   func_NewConn,
		"NewReader":                 func_NewReader,
		"NewWriter":                 func_NewWriter,
		"TrimBytes":                 func_TrimBytes,
		"TrimString":                func_TrimString,
	})
}

func func_CanonicalMIMEHeaderKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CanonicalMIMEHeaderKey(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Conn_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Conn).Close(reg.DirectCallArg[*q.Conn](ctx, 0)))
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_MIMEHeader_Add(ctx reg.DirectCallContext) {
	q.MIMEHeader.Add(reg.DirectCallArg[q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_MIMEHeader_Add(ctx reg.DirectCallContext) {
	(*q.MIMEHeader).Add(reg.DirectCallArg[*q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_MIMEHeader_Del(ctx reg.DirectCallContext) {
	q.MIMEHeader.Del(reg.DirectCallArg[q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_MIMEHeader_Del(ctx reg.DirectCallContext) {
	(*q.MIMEHeader).Del(reg.DirectCallArg[*q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_MIMEHeader_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MIMEHeader.Get(reg.DirectCallArg[q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_MIMEHeader_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MIMEHeader).Get(reg.DirectCallArg[*q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_MIMEHeader_Set(ctx reg.DirectCallContext) {
	q.MIMEHeader.Set(reg.DirectCallArg[q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_MIMEHeader_Set(ctx reg.DirectCallContext) {
	(*q.MIMEHeader).Set(reg.DirectCallArg[*q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_MIMEHeader_Values(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MIMEHeader.Values(reg.DirectCallArg[q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_MIMEHeader_Values(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MIMEHeader).Values(reg.DirectCallArg[*q.MIMEHeader](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewConn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewConn(reg.DirectCallArg[io.ReadWriteCloser](ctx, 0)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[*bufio.Reader](ctx, 0)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[*bufio.Writer](ctx, 0)))
}

func method_ptr_Pipeline_EndRequest(ctx reg.DirectCallContext) {
	(*q.Pipeline).EndRequest(reg.DirectCallArg[*q.Pipeline](ctx, 0), reg.DirectCallArg[uint](ctx, 1))
}

func method_ptr_Pipeline_EndResponse(ctx reg.DirectCallContext) {
	(*q.Pipeline).EndResponse(reg.DirectCallArg[*q.Pipeline](ctx, 0), reg.DirectCallArg[uint](ctx, 1))
}

func method_ptr_Pipeline_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pipeline).Next(reg.DirectCallArg[*q.Pipeline](ctx, 0)))
}

func method_ptr_Pipeline_StartRequest(ctx reg.DirectCallContext) {
	(*q.Pipeline).StartRequest(reg.DirectCallArg[*q.Pipeline](ctx, 0), reg.DirectCallArg[uint](ctx, 1))
}

func method_ptr_Pipeline_StartResponse(ctx reg.DirectCallContext) {
	(*q.Pipeline).StartResponse(reg.DirectCallArg[*q.Pipeline](ctx, 0), reg.DirectCallArg[uint](ctx, 1))
}

func method_ProtocolError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ProtocolError.Error(reg.DirectCallArg[q.ProtocolError](ctx, 0)))
}

func method_ptr_ProtocolError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProtocolError).Error(reg.DirectCallArg[*q.ProtocolError](ctx, 0)))
}

func method_ptr_Reader_DotReader(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).DotReader(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func func_TrimBytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimBytes(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_TrimString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimString(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Writer_DotWriter(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).DotWriter(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_PrintfLine(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).PrintfLine(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]any](ctx, 2)...))
}

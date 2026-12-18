// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package csv

import (
	q "encoding/csv"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/csv", map[string]reg.DirectCallAdapter{
		"(*ParseError).Error":   method_ptr_ParseError_Error,
		"(*ParseError).Unwrap":  method_ptr_ParseError_Unwrap,
		"(*Reader).InputOffset": method_ptr_Reader_InputOffset,
		"(*Writer).Error":       method_ptr_Writer_Error,
		"(*Writer).Flush":       method_ptr_Writer_Flush,
		"(*Writer).Write":       method_ptr_Writer_Write,
		"(*Writer).WriteAll":    method_ptr_Writer_WriteAll,
		"NewReader":             func_NewReader,
		"NewWriter":             func_NewWriter,
	})
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_ptr_ParseError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Error(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func method_ptr_ParseError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParseError).Unwrap(reg.DirectCallArg[*q.ParseError](ctx, 0)))
}

func method_ptr_Reader_InputOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).InputOffset(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Writer_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Error(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	(*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0))
}

func method_ptr_Writer_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Write(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)))
}

func method_ptr_Writer_WriteAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).WriteAll(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[[][]string](ctx, 1)))
}

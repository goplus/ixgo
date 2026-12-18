// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package gzip

import (
	q "compress/gzip"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("compress/gzip", map[string]reg.DirectCallAdapter{
		"(*Reader).Close":       method_ptr_Reader_Close,
		"(*Reader).Multistream": method_ptr_Reader_Multistream,
		"(*Reader).Reset":       method_ptr_Reader_Reset,
		"(*Writer).Close":       method_ptr_Writer_Close,
		"(*Writer).Flush":       method_ptr_Writer_Flush,
		"(*Writer).Reset":       method_ptr_Writer_Reset,
		"NewWriter":             func_NewWriter,
	})
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_ptr_Reader_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Close(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Multistream(ctx reg.DirectCallContext) {
	(*q.Reader).Multistream(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Reader_Reset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Reset(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Reset(ctx reg.DirectCallContext) {
	(*q.Writer).Reset(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1))
}

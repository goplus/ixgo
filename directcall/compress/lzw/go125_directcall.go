// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package lzw

import (
	q "compress/lzw"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("compress/lzw", map[string]reg.DirectCallAdapter{
		"(*Reader).Close": method_ptr_Reader_Close,
		"(*Reader).Reset": method_ptr_Reader_Reset,
		"(*Writer).Close": method_ptr_Writer_Close,
		"(*Writer).Reset": method_ptr_Writer_Reset,
		"NewReader":       func_NewReader,
		"NewWriter":       func_NewWriter,
	})
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[q.Order](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[q.Order](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Reader_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Close(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Reset(ctx reg.DirectCallContext) {
	(*q.Reader).Reset(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1), reg.DirectCallArg[q.Order](ctx, 2), reg.DirectCallArg[int](ctx, 3))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Reset(ctx reg.DirectCallContext) {
	(*q.Writer).Reset(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[q.Order](ctx, 2), reg.DirectCallArg[int](ctx, 3))
}

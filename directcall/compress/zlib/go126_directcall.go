// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package zlib

import (
	q "compress/zlib"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("compress/zlib", map[string]reg.DirectCallAdapter{
		"(*Writer).Close": method_ptr_Writer_Close,
		"(*Writer).Flush": method_ptr_Writer_Flush,
		"(*Writer).Reset": method_ptr_Writer_Reset,
		"NewWriter":       func_NewWriter,
	})
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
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

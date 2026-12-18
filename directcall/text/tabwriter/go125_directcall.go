// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package tabwriter

import (
	q "text/tabwriter"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("text/tabwriter", map[string]reg.DirectCallAdapter{
		"(*Writer).Flush": method_ptr_Writer_Flush,
		"(*Writer).Init":  method_ptr_Writer_Init,
		"NewWriter":       func_NewWriter,
	})
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[byte](ctx, 4), reg.DirectCallArg[uint](ctx, 5)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Init(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Init(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[int](ctx, 4), reg.DirectCallArg[byte](ctx, 5), reg.DirectCallArg[uint](ctx, 6)))
}

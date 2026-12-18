// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package suffixarray

import (
	q "index/suffixarray"

	"github.com/goplus/ixgo/reg"
	io "io"
	regexp "regexp"
)

func init() {
	reg.RegisterDirectCalls("index/suffixarray", map[string]reg.DirectCallAdapter{
		"(*Index).Bytes":        method_ptr_Index_Bytes,
		"(*Index).FindAllIndex": method_ptr_Index_FindAllIndex,
		"(*Index).Lookup":       method_ptr_Index_Lookup,
		"(*Index).Read":         method_ptr_Index_Read,
		"(*Index).Write":        method_ptr_Index_Write,
		"New":                   func_New,
	})
}

func method_ptr_Index_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Index).Bytes(reg.DirectCallArg[*q.Index](ctx, 0)))
}

func method_ptr_Index_FindAllIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Index).FindAllIndex(reg.DirectCallArg[*q.Index](ctx, 0), reg.DirectCallArg[*regexp.Regexp](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Index_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Index).Lookup(reg.DirectCallArg[*q.Index](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Index_Read(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Index).Read(reg.DirectCallArg[*q.Index](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func method_ptr_Index_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Index).Write(reg.DirectCallArg[*q.Index](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[[]byte](ctx, 0)))
}

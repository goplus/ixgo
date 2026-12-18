// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package bzip2

import (
	q "compress/bzip2"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("compress/bzip2", map[string]reg.DirectCallAdapter{
		"(*StructuralError).Error": method_ptr_StructuralError_Error,
		"(StructuralError).Error":  method_StructuralError_Error,
		"NewReader":                func_NewReader,
	})
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func method_StructuralError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StructuralError.Error(reg.DirectCallArg[q.StructuralError](ctx, 0)))
}

func method_ptr_StructuralError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructuralError).Error(reg.DirectCallArg[*q.StructuralError](ctx, 0)))
}

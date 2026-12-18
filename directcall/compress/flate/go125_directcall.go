// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package flate

import (
	q "compress/flate"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("compress/flate", map[string]reg.DirectCallAdapter{
		"(*CorruptInputError).Error": method_ptr_CorruptInputError_Error,
		"(*InternalError).Error":     method_ptr_InternalError_Error,
		"(*ReadError).Error":         method_ptr_ReadError_Error,
		"(*WriteError).Error":        method_ptr_WriteError_Error,
		"(*Writer).Close":            method_ptr_Writer_Close,
		"(*Writer).Flush":            method_ptr_Writer_Flush,
		"(*Writer).Reset":            method_ptr_Writer_Reset,
		"(CorruptInputError).Error":  method_CorruptInputError_Error,
		"(InternalError).Error":      method_InternalError_Error,
		"NewReader":                  func_NewReader,
		"NewReaderDict":              func_NewReaderDict,
	})
}

func method_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CorruptInputError.Error(reg.DirectCallArg[q.CorruptInputError](ctx, 0)))
}

func method_ptr_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CorruptInputError).Error(reg.DirectCallArg[*q.CorruptInputError](ctx, 0)))
}

func method_InternalError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InternalError.Error(reg.DirectCallArg[q.InternalError](ctx, 0)))
}

func method_ptr_InternalError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InternalError).Error(reg.DirectCallArg[*q.InternalError](ctx, 0)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewReaderDict(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReaderDict(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_ReadError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ReadError).Error(reg.DirectCallArg[*q.ReadError](ctx, 0)))
}

func method_ptr_WriteError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.WriteError).Error(reg.DirectCallArg[*q.WriteError](ctx, 0)))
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

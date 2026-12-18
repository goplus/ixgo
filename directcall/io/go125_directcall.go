// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package io

import (
	q "io"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("io", map[string]reg.DirectCallAdapter{
		"(*PipeReader).Close":          method_ptr_PipeReader_Close,
		"(*PipeReader).CloseWithError": method_ptr_PipeReader_CloseWithError,
		"(*PipeWriter).Close":          method_ptr_PipeWriter_Close,
		"(*PipeWriter).CloseWithError": method_ptr_PipeWriter_CloseWithError,
		"(*SectionReader).Size":        method_ptr_SectionReader_Size,
		"LimitReader":                  func_LimitReader,
		"MultiReader":                  func_MultiReader,
		"MultiWriter":                  func_MultiWriter,
		"NewOffsetWriter":              func_NewOffsetWriter,
		"NewSectionReader":             func_NewSectionReader,
		"NopCloser":                    func_NopCloser,
		"TeeReader":                    func_TeeReader,
	})
}

func func_LimitReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LimitReader(reg.DirectCallArg[q.Reader](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_MultiReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MultiReader(reg.DirectCallArg[[]q.Reader](ctx, 0)...))
}

func func_MultiWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MultiWriter(reg.DirectCallArg[[]q.Writer](ctx, 0)...))
}

func func_NewOffsetWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewOffsetWriter(reg.DirectCallArg[q.WriterAt](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_NewSectionReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSectionReader(reg.DirectCallArg[q.ReaderAt](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func func_NopCloser(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NopCloser(reg.DirectCallArg[q.Reader](ctx, 0)))
}

func method_ptr_PipeReader_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeReader).Close(reg.DirectCallArg[*q.PipeReader](ctx, 0)))
}

func method_ptr_PipeReader_CloseWithError(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeReader).CloseWithError(reg.DirectCallArg[*q.PipeReader](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func method_ptr_PipeWriter_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeWriter).Close(reg.DirectCallArg[*q.PipeWriter](ctx, 0)))
}

func method_ptr_PipeWriter_CloseWithError(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PipeWriter).CloseWithError(reg.DirectCallArg[*q.PipeWriter](ctx, 0), reg.DirectCallArg[error](ctx, 1)))
}

func method_ptr_SectionReader_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SectionReader).Size(reg.DirectCallArg[*q.SectionReader](ctx, 0)))
}

func func_TeeReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TeeReader(reg.DirectCallArg[q.Reader](ctx, 0), reg.DirectCallArg[q.Writer](ctx, 1)))
}

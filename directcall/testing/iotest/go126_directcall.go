// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package iotest

import (
	q "testing/iotest"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("testing/iotest", map[string]reg.DirectCallAdapter{
		"DataErrReader":  func_DataErrReader,
		"ErrReader":      func_ErrReader,
		"HalfReader":     func_HalfReader,
		"NewReadLogger":  func_NewReadLogger,
		"NewWriteLogger": func_NewWriteLogger,
		"OneByteReader":  func_OneByteReader,
		"TestReader":     func_TestReader,
		"TimeoutReader":  func_TimeoutReader,
		"TruncateWriter": func_TruncateWriter,
	})
}

func func_DataErrReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DataErrReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_ErrReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrReader(reg.DirectCallArg[error](ctx, 0)))
}

func func_HalfReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HalfReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewReadLogger(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReadLogger(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func func_NewWriteLogger(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriteLogger(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func func_OneByteReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OneByteReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_TestReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TestReader(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_TimeoutReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TimeoutReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_TruncateWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TruncateWriter(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

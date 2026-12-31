// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package binary

import (
	q "encoding/binary"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/binary", map[string]reg.DirectCallAdapter{
		"AppendUvarint": func_AppendUvarint,
		"AppendVarint":  func_AppendVarint,
		"PutUvarint":    func_PutUvarint,
		"PutVarint":     func_PutVarint,
		"Read":          func_Read,
		"Size":          func_Size,
		"Write":         func_Write,
	})
}

func func_AppendUvarint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendUvarint(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_AppendVarint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendVarint(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_PutUvarint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PutUvarint(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_PutVarint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PutVarint(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_Read(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Read(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[q.ByteOrder](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func func_Size(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Size(reg.DirectCallArg[interface{}](ctx, 0)))
}

func func_Write(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Write(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[q.ByteOrder](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

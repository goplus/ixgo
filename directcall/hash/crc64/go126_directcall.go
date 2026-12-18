// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package crc64

import (
	q "hash/crc64"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("hash/crc64", map[string]reg.DirectCallAdapter{
		"Checksum":  func_Checksum,
		"MakeTable": func_MakeTable,
		"New":       func_New,
		"Update":    func_Update,
	})
}

func func_Checksum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Checksum(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[*q.Table](ctx, 1)))
}

func func_MakeTable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeTable(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[*q.Table](ctx, 0)))
}

func func_Update(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Update(reg.DirectCallArg[uint64](ctx, 0), reg.DirectCallArg[*q.Table](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

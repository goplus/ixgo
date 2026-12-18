// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package pem

import (
	q "encoding/pem"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/pem", map[string]reg.DirectCallAdapter{
		"Encode":         func_Encode,
		"EncodeToMemory": func_EncodeToMemory,
	})
}

func func_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encode(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[*q.Block](ctx, 1)))
}

func func_EncodeToMemory(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EncodeToMemory(reg.DirectCallArg[*q.Block](ctx, 0)))
}

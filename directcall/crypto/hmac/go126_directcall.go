// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package hmac

import (
	q "crypto/hmac"

	"github.com/goplus/ixgo/reg"
	hash "hash"
)

func init() {
	reg.RegisterDirectCalls("crypto/hmac", map[string]reg.DirectCallAdapter{
		"Equal": func_Equal,
		"New":   func_New,
	})
}

func func_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Equal(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[func() hash.Hash](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

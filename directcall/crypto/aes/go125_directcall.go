// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package aes

import (
	q "crypto/aes"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/aes", map[string]reg.DirectCallAdapter{
		"(*KeySizeError).Error": method_ptr_KeySizeError_Error,
		"(KeySizeError).Error":  method_KeySizeError_Error,
	})
}

func method_KeySizeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.KeySizeError.Error(reg.DirectCallArg[q.KeySizeError](ctx, 0)))
}

func method_ptr_KeySizeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.KeySizeError).Error(reg.DirectCallArg[*q.KeySizeError](ctx, 0)))
}

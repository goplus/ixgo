// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package rc4

import (
	q "crypto/rc4"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/rc4", map[string]reg.DirectCallAdapter{
		"(*Cipher).Reset":        method_ptr_Cipher_Reset,
		"(*Cipher).XORKeyStream": method_ptr_Cipher_XORKeyStream,
		"(*KeySizeError).Error":  method_ptr_KeySizeError_Error,
		"(KeySizeError).Error":   method_KeySizeError_Error,
	})
}

func method_ptr_Cipher_Reset(ctx reg.DirectCallContext) {
	(*q.Cipher).Reset(reg.DirectCallArg[*q.Cipher](ctx, 0))
}

func method_ptr_Cipher_XORKeyStream(ctx reg.DirectCallContext) {
	(*q.Cipher).XORKeyStream(reg.DirectCallArg[*q.Cipher](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2))
}

func method_KeySizeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.KeySizeError.Error(reg.DirectCallArg[q.KeySizeError](ctx, 0)))
}

func method_ptr_KeySizeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.KeySizeError).Error(reg.DirectCallArg[*q.KeySizeError](ctx, 0)))
}

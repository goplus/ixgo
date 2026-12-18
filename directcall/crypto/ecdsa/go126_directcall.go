// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package ecdsa

import (
	q "crypto/ecdsa"

	crypto "crypto"
	"github.com/goplus/ixgo/reg"
	big "math/big"
)

func init() {
	reg.RegisterDirectCalls("crypto/ecdsa", map[string]reg.DirectCallAdapter{
		"(*PrivateKey).Equal":  method_ptr_PrivateKey_Equal,
		"(*PrivateKey).Public": method_ptr_PrivateKey_Public,
		"(*PublicKey).Equal":   method_ptr_PublicKey_Equal,
		"Verify":               func_Verify,
		"VerifyASN1":           func_VerifyASN1,
	})
}

func method_ptr_PrivateKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Equal(reg.DirectCallArg[*q.PrivateKey](ctx, 0), reg.DirectCallArg[crypto.PrivateKey](ctx, 1)))
}

func method_ptr_PrivateKey_Public(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Public(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Equal(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func func_Verify(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Verify(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[*big.Int](ctx, 2), reg.DirectCallArg[*big.Int](ctx, 3)))
}

func func_VerifyASN1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VerifyASN1(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

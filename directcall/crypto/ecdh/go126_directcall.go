// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package ecdh

import (
	q "crypto/ecdh"

	crypto "crypto"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/ecdh", map[string]reg.DirectCallAdapter{
		"(*PrivateKey).Bytes":     method_ptr_PrivateKey_Bytes,
		"(*PrivateKey).Curve":     method_ptr_PrivateKey_Curve,
		"(*PrivateKey).Equal":     method_ptr_PrivateKey_Equal,
		"(*PrivateKey).Public":    method_ptr_PrivateKey_Public,
		"(*PrivateKey).PublicKey": method_ptr_PrivateKey_PublicKey,
		"(*PublicKey).Bytes":      method_ptr_PublicKey_Bytes,
		"(*PublicKey).Curve":      method_ptr_PublicKey_Curve,
		"(*PublicKey).Equal":      method_ptr_PublicKey_Equal,
		"P256":                    func_P256,
		"P384":                    func_P384,
		"P521":                    func_P521,
		"X25519":                  func_X25519,
	})
}

func func_P256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.P256())
}

func func_P384(ctx reg.DirectCallContext) {
	ctx.SetResult(q.P384())
}

func func_P521(ctx reg.DirectCallContext) {
	ctx.SetResult(q.P521())
}

func method_ptr_PrivateKey_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Bytes(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_Curve(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Curve(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Equal(reg.DirectCallArg[*q.PrivateKey](ctx, 0), reg.DirectCallArg[crypto.PrivateKey](ctx, 1)))
}

func method_ptr_PrivateKey_Public(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Public(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_PublicKey(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).PublicKey(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PublicKey_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Bytes(reg.DirectCallArg[*q.PublicKey](ctx, 0)))
}

func method_ptr_PublicKey_Curve(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Curve(reg.DirectCallArg[*q.PublicKey](ctx, 0)))
}

func method_ptr_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Equal(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func func_X25519(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X25519())
}

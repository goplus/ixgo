// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package rsa

import (
	q "crypto/rsa"

	crypto "crypto"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("crypto/rsa", map[string]reg.DirectCallAdapter{
		"(*PSSOptions).HashFunc":    method_ptr_PSSOptions_HashFunc,
		"(*PrivateKey).Equal":       method_ptr_PrivateKey_Equal,
		"(*PrivateKey).Precompute":  method_ptr_PrivateKey_Precompute,
		"(*PrivateKey).Public":      method_ptr_PrivateKey_Public,
		"(*PrivateKey).Validate":    method_ptr_PrivateKey_Validate,
		"(*PublicKey).Equal":        method_ptr_PublicKey_Equal,
		"(*PublicKey).Size":         method_ptr_PublicKey_Size,
		"DecryptPKCS1v15SessionKey": func_DecryptPKCS1v15SessionKey,
		"VerifyPKCS1v15":            func_VerifyPKCS1v15,
		"VerifyPSS":                 func_VerifyPSS,
	})
}

func func_DecryptPKCS1v15SessionKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DecryptPKCS1v15SessionKey(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[*q.PrivateKey](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[[]byte](ctx, 3)))
}

func method_ptr_PSSOptions_HashFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PSSOptions).HashFunc(reg.DirectCallArg[*q.PSSOptions](ctx, 0)))
}

func method_ptr_PrivateKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Equal(reg.DirectCallArg[*q.PrivateKey](ctx, 0), reg.DirectCallArg[crypto.PrivateKey](ctx, 1)))
}

func method_ptr_PrivateKey_Precompute(ctx reg.DirectCallContext) {
	(*q.PrivateKey).Precompute(reg.DirectCallArg[*q.PrivateKey](ctx, 0))
}

func method_ptr_PrivateKey_Public(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Public(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_Validate(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Validate(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_ptr_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Equal(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func method_ptr_PublicKey_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Size(reg.DirectCallArg[*q.PublicKey](ctx, 0)))
}

func func_VerifyPKCS1v15(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VerifyPKCS1v15(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.Hash](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[[]byte](ctx, 3)))
}

func func_VerifyPSS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VerifyPSS(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.Hash](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[[]byte](ctx, 3), reg.DirectCallArg[*q.PSSOptions](ctx, 4)))
}

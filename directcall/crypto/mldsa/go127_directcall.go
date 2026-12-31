// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package mldsa

import (
	q "crypto/mldsa"

	crypto "crypto"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/mldsa", map[string]reg.DirectCallAdapter{
		"(*Options).HashFunc":         method_ptr_Options_HashFunc,
		"(*Parameters).PublicKeySize": method_ptr_Parameters_PublicKeySize,
		"(*Parameters).SignatureSize": method_ptr_Parameters_SignatureSize,
		"(*Parameters).String":        method_ptr_Parameters_String,
		"(*PrivateKey).Bytes":         method_ptr_PrivateKey_Bytes,
		"(*PrivateKey).Equal":         method_ptr_PrivateKey_Equal,
		"(*PrivateKey).Public":        method_ptr_PrivateKey_Public,
		"(*PrivateKey).PublicKey":     method_ptr_PrivateKey_PublicKey,
		"(*PublicKey).Bytes":          method_ptr_PublicKey_Bytes,
		"(*PublicKey).Equal":          method_ptr_PublicKey_Equal,
		"(*PublicKey).Parameters":     method_ptr_PublicKey_Parameters,
		"(Parameters).PublicKeySize":  method_Parameters_PublicKeySize,
		"(Parameters).SignatureSize":  method_Parameters_SignatureSize,
		"(Parameters).String":         method_Parameters_String,
		"MLDSA44":                     func_MLDSA44,
		"MLDSA65":                     func_MLDSA65,
		"MLDSA87":                     func_MLDSA87,
		"Verify":                      func_Verify,
	})
}

func func_MLDSA44(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MLDSA44())
}

func func_MLDSA65(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MLDSA65())
}

func func_MLDSA87(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MLDSA87())
}

func method_ptr_Options_HashFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Options).HashFunc(reg.DirectCallArg[*q.Options](ctx, 0)))
}

func method_Parameters_PublicKeySize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Parameters.PublicKeySize(reg.DirectCallArg[q.Parameters](ctx, 0)))
}

func method_ptr_Parameters_PublicKeySize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Parameters).PublicKeySize(reg.DirectCallArg[*q.Parameters](ctx, 0)))
}

func method_Parameters_SignatureSize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Parameters.SignatureSize(reg.DirectCallArg[q.Parameters](ctx, 0)))
}

func method_ptr_Parameters_SignatureSize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Parameters).SignatureSize(reg.DirectCallArg[*q.Parameters](ctx, 0)))
}

func method_Parameters_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Parameters.String(reg.DirectCallArg[q.Parameters](ctx, 0)))
}

func method_ptr_Parameters_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Parameters).String(reg.DirectCallArg[*q.Parameters](ctx, 0)))
}

func method_ptr_PrivateKey_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Bytes(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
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

func method_ptr_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Equal(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func method_ptr_PublicKey_Parameters(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Parameters(reg.DirectCallArg[*q.PublicKey](ctx, 0)))
}

func func_Verify(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Verify(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[*q.Options](ctx, 3)))
}

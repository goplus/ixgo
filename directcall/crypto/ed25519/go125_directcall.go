// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package ed25519

import (
	q "crypto/ed25519"

	crypto "crypto"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/ed25519", map[string]reg.DirectCallAdapter{
		"(*Options).HashFunc":  method_ptr_Options_HashFunc,
		"(*PrivateKey).Equal":  method_ptr_PrivateKey_Equal,
		"(*PrivateKey).Public": method_ptr_PrivateKey_Public,
		"(*PrivateKey).Seed":   method_ptr_PrivateKey_Seed,
		"(*PublicKey).Equal":   method_ptr_PublicKey_Equal,
		"(PrivateKey).Equal":   method_PrivateKey_Equal,
		"(PrivateKey).Public":  method_PrivateKey_Public,
		"(PrivateKey).Seed":    method_PrivateKey_Seed,
		"(PublicKey).Equal":    method_PublicKey_Equal,
		"NewKeyFromSeed":       func_NewKeyFromSeed,
		"Sign":                 func_Sign,
		"Verify":               func_Verify,
		"VerifyWithOptions":    func_VerifyWithOptions,
	})
}

func func_NewKeyFromSeed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewKeyFromSeed(reg.DirectCallArg[[]byte](ctx, 0)))
}

func method_ptr_Options_HashFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Options).HashFunc(reg.DirectCallArg[*q.Options](ctx, 0)))
}

func method_PrivateKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PrivateKey.Equal(reg.DirectCallArg[q.PrivateKey](ctx, 0), reg.DirectCallArg[crypto.PrivateKey](ctx, 1)))
}

func method_ptr_PrivateKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Equal(reg.DirectCallArg[*q.PrivateKey](ctx, 0), reg.DirectCallArg[crypto.PrivateKey](ctx, 1)))
}

func method_PrivateKey_Public(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PrivateKey.Public(reg.DirectCallArg[q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_Public(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Public(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_PrivateKey_Seed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PrivateKey.Seed(reg.DirectCallArg[q.PrivateKey](ctx, 0)))
}

func method_ptr_PrivateKey_Seed(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PrivateKey).Seed(reg.DirectCallArg[*q.PrivateKey](ctx, 0)))
}

func method_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PublicKey.Equal(reg.DirectCallArg[q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func method_ptr_PublicKey_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PublicKey).Equal(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[crypto.PublicKey](ctx, 1)))
}

func func_Sign(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sign(reg.DirectCallArg[q.PrivateKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Verify(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Verify(reg.DirectCallArg[q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func func_VerifyWithOptions(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VerifyWithOptions(reg.DirectCallArg[q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[*q.Options](ctx, 3)))
}

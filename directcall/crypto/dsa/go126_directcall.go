// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package dsa

import (
	q "crypto/dsa"

	"github.com/goplus/ixgo/reg"
	io "io"
	big "math/big"
)

func init() {
	reg.RegisterDirectCalls("crypto/dsa", map[string]reg.DirectCallAdapter{
		"GenerateKey":        func_GenerateKey,
		"GenerateParameters": func_GenerateParameters,
		"Verify":             func_Verify,
	})
}

func func_GenerateKey(ctx reg.DirectCallContext) {
	ctx.SetResult(q.GenerateKey(reg.DirectCallArg[*q.PrivateKey](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func func_GenerateParameters(ctx reg.DirectCallContext) {
	ctx.SetResult(q.GenerateParameters(reg.DirectCallArg[*q.Parameters](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1), reg.DirectCallArg[q.ParameterSizes](ctx, 2)))
}

func func_Verify(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Verify(reg.DirectCallArg[*q.PublicKey](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[*big.Int](ctx, 2), reg.DirectCallArg[*big.Int](ctx, 3)))
}

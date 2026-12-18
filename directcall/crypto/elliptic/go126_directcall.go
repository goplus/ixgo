// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package elliptic

import (
	q "crypto/elliptic"

	"github.com/goplus/ixgo/reg"
	big "math/big"
)

func init() {
	reg.RegisterDirectCalls("crypto/elliptic", map[string]reg.DirectCallAdapter{
		"(*CurveParams).IsOnCurve": method_ptr_CurveParams_IsOnCurve,
		"(*CurveParams).Params":    method_ptr_CurveParams_Params,
		"Marshal":                  func_Marshal,
		"MarshalCompressed":        func_MarshalCompressed,
		"P224":                     func_P224,
		"P256":                     func_P256,
		"P384":                     func_P384,
		"P521":                     func_P521,
	})
}

func method_ptr_CurveParams_IsOnCurve(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CurveParams).IsOnCurve(reg.DirectCallArg[*q.CurveParams](ctx, 0), reg.DirectCallArg[*big.Int](ctx, 1), reg.DirectCallArg[*big.Int](ctx, 2)))
}

func method_ptr_CurveParams_Params(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CurveParams).Params(reg.DirectCallArg[*q.CurveParams](ctx, 0)))
}

func func_Marshal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Marshal(reg.DirectCallArg[q.Curve](ctx, 0), reg.DirectCallArg[*big.Int](ctx, 1), reg.DirectCallArg[*big.Int](ctx, 2)))
}

func func_MarshalCompressed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MarshalCompressed(reg.DirectCallArg[q.Curve](ctx, 0), reg.DirectCallArg[*big.Int](ctx, 1), reg.DirectCallArg[*big.Int](ctx, 2)))
}

func func_P224(ctx reg.DirectCallContext) {
	ctx.SetResult(q.P224())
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

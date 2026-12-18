// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package subtle

import (
	q "crypto/subtle"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/subtle", map[string]reg.DirectCallAdapter{
		"ConstantTimeByteEq":        func_ConstantTimeByteEq,
		"ConstantTimeCompare":       func_ConstantTimeCompare,
		"ConstantTimeCopy":          func_ConstantTimeCopy,
		"ConstantTimeEq":            func_ConstantTimeEq,
		"ConstantTimeLessOrEq":      func_ConstantTimeLessOrEq,
		"ConstantTimeSelect":        func_ConstantTimeSelect,
		"WithDataIndependentTiming": func_WithDataIndependentTiming,
		"XORBytes":                  func_XORBytes,
	})
}

func func_ConstantTimeByteEq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstantTimeByteEq(reg.DirectCallArg[uint8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func func_ConstantTimeCompare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstantTimeCompare(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ConstantTimeCopy(ctx reg.DirectCallContext) {
	q.ConstantTimeCopy(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2))
}

func func_ConstantTimeEq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstantTimeEq(reg.DirectCallArg[int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func func_ConstantTimeLessOrEq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstantTimeLessOrEq(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_ConstantTimeSelect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConstantTimeSelect(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_WithDataIndependentTiming(ctx reg.DirectCallContext) {
	q.WithDataIndependentTiming(reg.DirectCallArg[func()](ctx, 0))
}

func func_XORBytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.XORBytes(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

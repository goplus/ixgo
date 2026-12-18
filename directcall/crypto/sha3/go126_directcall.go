// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package sha3

import (
	q "crypto/sha3"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/sha3", map[string]reg.DirectCallAdapter{
		"(*SHA3).BlockSize":        method_ptr_SHA3_BlockSize,
		"(*SHA3).Reset":            method_ptr_SHA3_Reset,
		"(*SHA3).Size":             method_ptr_SHA3_Size,
		"(*SHA3).Sum":              method_ptr_SHA3_Sum,
		"(*SHA3).UnmarshalBinary":  method_ptr_SHA3_UnmarshalBinary,
		"(*SHAKE).BlockSize":       method_ptr_SHAKE_BlockSize,
		"(*SHAKE).Reset":           method_ptr_SHAKE_Reset,
		"(*SHAKE).UnmarshalBinary": method_ptr_SHAKE_UnmarshalBinary,
		"New224":                   func_New224,
		"New256":                   func_New256,
		"New384":                   func_New384,
		"New512":                   func_New512,
		"NewCSHAKE128":             func_NewCSHAKE128,
		"NewCSHAKE256":             func_NewCSHAKE256,
		"NewSHAKE128":              func_NewSHAKE128,
		"NewSHAKE256":              func_NewSHAKE256,
		"Sum224":                   func_Sum224,
		"Sum256":                   func_Sum256,
		"Sum384":                   func_Sum384,
		"Sum512":                   func_Sum512,
		"SumSHAKE128":              func_SumSHAKE128,
		"SumSHAKE256":              func_SumSHAKE256,
	})
}

func func_New224(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New224())
}

func func_New256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New256())
}

func func_New384(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New384())
}

func func_New512(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New512())
}

func func_NewCSHAKE128(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCSHAKE128(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewCSHAKE256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCSHAKE256(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewSHAKE128(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSHAKE128())
}

func func_NewSHAKE256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSHAKE256())
}

func method_ptr_SHA3_BlockSize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHA3).BlockSize(reg.DirectCallArg[*q.SHA3](ctx, 0)))
}

func method_ptr_SHA3_Reset(ctx reg.DirectCallContext) {
	(*q.SHA3).Reset(reg.DirectCallArg[*q.SHA3](ctx, 0))
}

func method_ptr_SHA3_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHA3).Size(reg.DirectCallArg[*q.SHA3](ctx, 0)))
}

func method_ptr_SHA3_Sum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHA3).Sum(reg.DirectCallArg[*q.SHA3](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_SHA3_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHA3).UnmarshalBinary(reg.DirectCallArg[*q.SHA3](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_SHAKE_BlockSize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHAKE).BlockSize(reg.DirectCallArg[*q.SHAKE](ctx, 0)))
}

func method_ptr_SHAKE_Reset(ctx reg.DirectCallContext) {
	(*q.SHAKE).Reset(reg.DirectCallArg[*q.SHAKE](ctx, 0))
}

func method_ptr_SHAKE_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SHAKE).UnmarshalBinary(reg.DirectCallArg[*q.SHAKE](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Sum224(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sum224(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Sum256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sum256(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Sum384(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sum384(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Sum512(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sum512(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_SumSHAKE128(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SumSHAKE128(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_SumSHAKE256(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SumSHAKE256(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

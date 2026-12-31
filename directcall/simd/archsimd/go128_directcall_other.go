// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28 && !amd64 && !arm64 && !wasm && !wasm32
// +build go1.28,!amd64,!arm64,!wasm,!wasm32

package archsimd

import (
	q "simd/archsimd"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("simd/archsimd", map[string]reg.DirectCallAdapter{
		"(*ARM64Features).PMULL":         method_ptr_ARM64Features_PMULL,
		"(*X86Features).AVX":             method_ptr_X86Features_AVX,
		"(*X86Features).AVX2":            method_ptr_X86Features_AVX2,
		"(*X86Features).AVX2CLMUL":       method_ptr_X86Features_AVX2CLMUL,
		"(*X86Features).AVX512":          method_ptr_X86Features_AVX512,
		"(*X86Features).AVX512BITALG":    method_ptr_X86Features_AVX512BITALG,
		"(*X86Features).AVX512CLMUL":     method_ptr_X86Features_AVX512CLMUL,
		"(*X86Features).AVX512VBMI":      method_ptr_X86Features_AVX512VBMI,
		"(*X86Features).AVX512VBMI2":     method_ptr_X86Features_AVX512VBMI2,
		"(*X86Features).AVX512VPOPCNTDQ": method_ptr_X86Features_AVX512VPOPCNTDQ,
		"(*X86Features).AVXCLMUL":        method_ptr_X86Features_AVXCLMUL,
		"(*X86Features).FMA":             method_ptr_X86Features_FMA,
		"(ARM64Features).PMULL":          method_ARM64Features_PMULL,
		"(X86Features).AVX":              method_X86Features_AVX,
		"(X86Features).AVX2":             method_X86Features_AVX2,
		"(X86Features).AVX2CLMUL":        method_X86Features_AVX2CLMUL,
		"(X86Features).AVX512":           method_X86Features_AVX512,
		"(X86Features).AVX512BITALG":     method_X86Features_AVX512BITALG,
		"(X86Features).AVX512CLMUL":      method_X86Features_AVX512CLMUL,
		"(X86Features).AVX512VBMI":       method_X86Features_AVX512VBMI,
		"(X86Features).AVX512VBMI2":      method_X86Features_AVX512VBMI2,
		"(X86Features).AVX512VPOPCNTDQ":  method_X86Features_AVX512VPOPCNTDQ,
		"(X86Features).AVXCLMUL":         method_X86Features_AVXCLMUL,
		"(X86Features).FMA":              method_X86Features_FMA,
	})
}

func method_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ARM64Features.PMULL(reg.DirectCallArg[q.ARM64Features](ctx, 0)))
}

func method_ptr_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ARM64Features).PMULL(reg.DirectCallArg[*q.ARM64Features](ctx, 0)))
}

func method_X86Features_AVX(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX2(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX2(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX2CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX2CLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX2CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX2CLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512BITALG(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512BITALG(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512BITALG(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512BITALG(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512CLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512CLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VBMI(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VBMI(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VBMI(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VBMI(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VBMI2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VBMI2(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VBMI2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VBMI2(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VPOPCNTDQ(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VPOPCNTDQ(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VPOPCNTDQ(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VPOPCNTDQ(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVXCLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVXCLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVXCLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVXCLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_FMA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.FMA(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_FMA(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).FMA(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

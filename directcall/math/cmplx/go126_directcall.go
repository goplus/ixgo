// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package cmplx

import (
	q "math/cmplx"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("math/cmplx", map[string]reg.DirectCallAdapter{
		"Abs":   func_Abs,
		"Acos":  func_Acos,
		"Acosh": func_Acosh,
		"Asin":  func_Asin,
		"Asinh": func_Asinh,
		"Atan":  func_Atan,
		"Atanh": func_Atanh,
		"Conj":  func_Conj,
		"Cos":   func_Cos,
		"Cosh":  func_Cosh,
		"Cot":   func_Cot,
		"Exp":   func_Exp,
		"Inf":   func_Inf,
		"IsInf": func_IsInf,
		"IsNaN": func_IsNaN,
		"Log":   func_Log,
		"Log10": func_Log10,
		"NaN":   func_NaN,
		"Phase": func_Phase,
		"Pow":   func_Pow,
		"Rect":  func_Rect,
		"Sin":   func_Sin,
		"Sinh":  func_Sinh,
		"Sqrt":  func_Sqrt,
		"Tan":   func_Tan,
		"Tanh":  func_Tanh,
	})
}

func func_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Abs(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Acos(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Acos(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Acosh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Acosh(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Asin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Asin(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Asinh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Asinh(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Atan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Atan(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Atanh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Atanh(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Conj(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Conj(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Cos(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cos(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Cosh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cosh(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Cot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cot(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Exp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Exp(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Inf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Inf())
}

func func_IsInf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsInf(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsNaN(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Log(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Log10(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log10(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_NaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NaN())
}

func func_Phase(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Phase(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Pow(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pow(reg.DirectCallArg[complex128](ctx, 0), reg.DirectCallArg[complex128](ctx, 1)))
}

func func_Rect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Rect(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Sin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sin(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Sinh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sinh(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sqrt(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Tan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tan(reg.DirectCallArg[complex128](ctx, 0)))
}

func func_Tanh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tanh(reg.DirectCallArg[complex128](ctx, 0)))
}

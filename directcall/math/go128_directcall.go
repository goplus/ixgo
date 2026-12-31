// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package math

import (
	q "math"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("math", map[string]reg.DirectCallAdapter{
		"Abs":             func_Abs,
		"Acos":            func_Acos,
		"Acosh":           func_Acosh,
		"Asin":            func_Asin,
		"Asinh":           func_Asinh,
		"Atan":            func_Atan,
		"Atan2":           func_Atan2,
		"Atanh":           func_Atanh,
		"Cbrt":            func_Cbrt,
		"Ceil":            func_Ceil,
		"Copysign":        func_Copysign,
		"Cos":             func_Cos,
		"Cosh":            func_Cosh,
		"Dim":             func_Dim,
		"Erf":             func_Erf,
		"Erfc":            func_Erfc,
		"Erfcinv":         func_Erfcinv,
		"Erfinv":          func_Erfinv,
		"Exp":             func_Exp,
		"Exp2":            func_Exp2,
		"Expm1":           func_Expm1,
		"FMA":             func_FMA,
		"FMA32":           func_FMA32,
		"Float32bits":     func_Float32bits,
		"Float32frombits": func_Float32frombits,
		"Float64bits":     func_Float64bits,
		"Float64frombits": func_Float64frombits,
		"Floor":           func_Floor,
		"Gamma":           func_Gamma,
		"Hypot":           func_Hypot,
		"Ilogb":           func_Ilogb,
		"Inf":             func_Inf,
		"IsInf":           func_IsInf,
		"IsNaN":           func_IsNaN,
		"J0":              func_J0,
		"J1":              func_J1,
		"Jn":              func_Jn,
		"Ldexp":           func_Ldexp,
		"Log":             func_Log,
		"Log10":           func_Log10,
		"Log1p":           func_Log1p,
		"Log2":            func_Log2,
		"Logb":            func_Logb,
		"Max":             func_Max,
		"Min":             func_Min,
		"Mod":             func_Mod,
		"NaN":             func_NaN,
		"Nextafter":       func_Nextafter,
		"Nextafter32":     func_Nextafter32,
		"Pow":             func_Pow,
		"Pow10":           func_Pow10,
		"Remainder":       func_Remainder,
		"Round":           func_Round,
		"RoundToEven":     func_RoundToEven,
		"Signbit":         func_Signbit,
		"Sin":             func_Sin,
		"Sinh":            func_Sinh,
		"Sqrt":            func_Sqrt,
		"Tan":             func_Tan,
		"Tanh":            func_Tanh,
		"Trunc":           func_Trunc,
		"Y0":              func_Y0,
		"Y1":              func_Y1,
		"Yn":              func_Yn,
	})
}

func func_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Abs(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Acos(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Acos(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Acosh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Acosh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Asin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Asin(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Asinh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Asinh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Atan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Atan(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Atan2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Atan2(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Atanh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Atanh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Cbrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cbrt(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ceil(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Copysign(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Copysign(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Cos(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cos(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Cosh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cosh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Dim(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Dim(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Erf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Erf(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Erfc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Erfc(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Erfcinv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Erfcinv(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Erfinv(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Erfinv(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Exp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Exp(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Exp2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Exp2(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Expm1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Expm1(reg.DirectCallArg[float64](ctx, 0)))
}

func func_FMA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FMA(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[float64](ctx, 2)))
}

func func_FMA32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FMA32(reg.DirectCallArg[float32](ctx, 0), reg.DirectCallArg[float32](ctx, 1), reg.DirectCallArg[float32](ctx, 2)))
}

func func_Float32bits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32bits(reg.DirectCallArg[float32](ctx, 0)))
}

func func_Float32frombits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32frombits(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_Float64bits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64bits(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Float64frombits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64frombits(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Floor(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Gamma(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Gamma(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Hypot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hypot(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Ilogb(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ilogb(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Inf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Inf(reg.DirectCallArg[int](ctx, 0)))
}

func func_IsInf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsInf(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsNaN(reg.DirectCallArg[float64](ctx, 0)))
}

func func_J0(ctx reg.DirectCallContext) {
	ctx.SetResult(q.J0(reg.DirectCallArg[float64](ctx, 0)))
}

func func_J1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.J1(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Jn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Jn(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Ldexp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ldexp(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_Log(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Log10(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log10(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Log1p(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log1p(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Log2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Log2(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Logb(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Logb(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Max(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Min(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Mod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mod(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_NaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NaN())
}

func func_Nextafter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Nextafter(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Nextafter32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Nextafter32(reg.DirectCallArg[float32](ctx, 0), reg.DirectCallArg[float32](ctx, 1)))
}

func func_Pow(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pow(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Pow10(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pow10(reg.DirectCallArg[int](ctx, 0)))
}

func func_Remainder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Remainder(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Round(reg.DirectCallArg[float64](ctx, 0)))
}

func func_RoundToEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RoundToEven(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Signbit(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Signbit(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Sin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sin(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Sinh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sinh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sqrt(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Tan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tan(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Tanh(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tanh(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Trunc(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Y0(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Y0(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Y1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Y1(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Yn(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Yn(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

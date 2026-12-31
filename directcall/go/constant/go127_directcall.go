// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package constant

import (
	q "go/constant"

	"github.com/goplus/ixgo/reg"
	token "go/token"
)

func init() {
	reg.RegisterDirectCalls("go/constant", map[string]reg.DirectCallAdapter{
		"(*Kind).String":  method_ptr_Kind_String,
		"(Kind).String":   method_Kind_String,
		"BinaryOp":        func_BinaryOp,
		"BitLen":          func_BitLen,
		"BoolVal":         func_BoolVal,
		"Bytes":           func_Bytes,
		"Compare":         func_Compare,
		"Denom":           func_Denom,
		"Imag":            func_Imag,
		"Make":            func_Make,
		"MakeBool":        func_MakeBool,
		"MakeFloat64":     func_MakeFloat64,
		"MakeFromBytes":   func_MakeFromBytes,
		"MakeFromLiteral": func_MakeFromLiteral,
		"MakeImag":        func_MakeImag,
		"MakeInt64":       func_MakeInt64,
		"MakeString":      func_MakeString,
		"MakeUint64":      func_MakeUint64,
		"MakeUnknown":     func_MakeUnknown,
		"Num":             func_Num,
		"Real":            func_Real,
		"Shift":           func_Shift,
		"Sign":            func_Sign,
		"StringLen":       func_StringLen,
		"StringVal":       func_StringVal,
		"ToComplex":       func_ToComplex,
		"ToFloat":         func_ToFloat,
		"ToInt":           func_ToInt,
		"UnaryOp":         func_UnaryOp,
		"Val":             func_Val,
	})
}

func func_BinaryOp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BinaryOp(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[token.Token](ctx, 1), reg.DirectCallArg[q.Value](ctx, 2)))
}

func func_BitLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BitLen(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_BoolVal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BoolVal(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Bytes(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Compare(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[token.Token](ctx, 1), reg.DirectCallArg[q.Value](ctx, 2)))
}

func func_Denom(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Denom(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_Imag(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Imag(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Kind.String(reg.DirectCallArg[q.Kind](ctx, 0)))
}

func method_ptr_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Kind).String(reg.DirectCallArg[*q.Kind](ctx, 0)))
}

func func_Make(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Make(reg.DirectCallArg[interface{}](ctx, 0)))
}

func func_MakeBool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeBool(reg.DirectCallArg[bool](ctx, 0)))
}

func func_MakeFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeFloat64(reg.DirectCallArg[float64](ctx, 0)))
}

func func_MakeFromBytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeFromBytes(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_MakeFromLiteral(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeFromLiteral(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[token.Token](ctx, 1), reg.DirectCallArg[uint](ctx, 2)))
}

func func_MakeImag(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeImag(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_MakeInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeInt64(reg.DirectCallArg[int64](ctx, 0)))
}

func func_MakeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeString(reg.DirectCallArg[string](ctx, 0)))
}

func func_MakeUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeUint64(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_MakeUnknown(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeUnknown())
}

func func_Num(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Num(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_Real(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Real(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_Shift(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Shift(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[token.Token](ctx, 1), reg.DirectCallArg[uint](ctx, 2)))
}

func func_Sign(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sign(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_StringLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringLen(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_StringVal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringVal(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_ToComplex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToComplex(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_ToFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToFloat(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_ToInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToInt(reg.DirectCallArg[q.Value](ctx, 0)))
}

func func_UnaryOp(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnaryOp(reg.DirectCallArg[token.Token](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1), reg.DirectCallArg[uint](ctx, 2)))
}

func func_Val(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Val(reg.DirectCallArg[q.Value](ctx, 0)))
}

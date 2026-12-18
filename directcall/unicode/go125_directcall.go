// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package unicode

import (
	q "unicode"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("unicode", map[string]reg.DirectCallAdapter{
		"(*SpecialCase).ToLower": method_ptr_SpecialCase_ToLower,
		"(*SpecialCase).ToTitle": method_ptr_SpecialCase_ToTitle,
		"(*SpecialCase).ToUpper": method_ptr_SpecialCase_ToUpper,
		"(SpecialCase).ToLower":  method_SpecialCase_ToLower,
		"(SpecialCase).ToTitle":  method_SpecialCase_ToTitle,
		"(SpecialCase).ToUpper":  method_SpecialCase_ToUpper,
		"In":                     func_In,
		"Is":                     func_Is,
		"IsControl":              func_IsControl,
		"IsDigit":                func_IsDigit,
		"IsGraphic":              func_IsGraphic,
		"IsLetter":               func_IsLetter,
		"IsLower":                func_IsLower,
		"IsMark":                 func_IsMark,
		"IsNumber":               func_IsNumber,
		"IsOneOf":                func_IsOneOf,
		"IsPrint":                func_IsPrint,
		"IsPunct":                func_IsPunct,
		"IsSpace":                func_IsSpace,
		"IsSymbol":               func_IsSymbol,
		"IsTitle":                func_IsTitle,
		"IsUpper":                func_IsUpper,
		"SimpleFold":             func_SimpleFold,
		"To":                     func_To,
		"ToLower":                func_ToLower,
		"ToTitle":                func_ToTitle,
		"ToUpper":                func_ToUpper,
	})
}

func func_In(ctx reg.DirectCallContext) {
	ctx.SetResult(q.In(reg.DirectCallArg[rune](ctx, 0), reg.DirectCallArg[[]*q.RangeTable](ctx, 1)...))
}

func func_Is(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Is(reg.DirectCallArg[*q.RangeTable](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_IsControl(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsControl(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsDigit(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsDigit(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsGraphic(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsLetter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsLetter(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsLower(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsLower(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsMark(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsMark(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsNumber(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsNumber(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsOneOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsOneOf(reg.DirectCallArg[[]*q.RangeTable](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_IsPrint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPrint(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsPunct(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPunct(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsSpace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsSpace(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsSymbol(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsSymbol(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsTitle(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsTitle(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsUpper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsUpper(reg.DirectCallArg[rune](ctx, 0)))
}

func func_SimpleFold(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SimpleFold(reg.DirectCallArg[rune](ctx, 0)))
}

func method_SpecialCase_ToLower(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SpecialCase.ToLower(reg.DirectCallArg[q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_SpecialCase_ToLower(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SpecialCase).ToLower(reg.DirectCallArg[*q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_SpecialCase_ToTitle(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SpecialCase.ToTitle(reg.DirectCallArg[q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_SpecialCase_ToTitle(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SpecialCase).ToTitle(reg.DirectCallArg[*q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_SpecialCase_ToUpper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SpecialCase.ToUpper(reg.DirectCallArg[q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_SpecialCase_ToUpper(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SpecialCase).ToUpper(reg.DirectCallArg[*q.SpecialCase](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_To(ctx reg.DirectCallContext) {
	ctx.SetResult(q.To(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_ToLower(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToLower(reg.DirectCallArg[rune](ctx, 0)))
}

func func_ToTitle(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToTitle(reg.DirectCallArg[rune](ctx, 0)))
}

func func_ToUpper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToUpper(reg.DirectCallArg[rune](ctx, 0)))
}

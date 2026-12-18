// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package strconv

import (
	q "strconv"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("strconv", map[string]reg.DirectCallAdapter{
		"(*NumError).Error":        method_ptr_NumError_Error,
		"(*NumError).Unwrap":       method_ptr_NumError_Unwrap,
		"AppendBool":               func_AppendBool,
		"AppendFloat":              func_AppendFloat,
		"AppendInt":                func_AppendInt,
		"AppendQuote":              func_AppendQuote,
		"AppendQuoteRune":          func_AppendQuoteRune,
		"AppendQuoteRuneToASCII":   func_AppendQuoteRuneToASCII,
		"AppendQuoteRuneToGraphic": func_AppendQuoteRuneToGraphic,
		"AppendQuoteToASCII":       func_AppendQuoteToASCII,
		"AppendQuoteToGraphic":     func_AppendQuoteToGraphic,
		"AppendUint":               func_AppendUint,
		"CanBackquote":             func_CanBackquote,
		"FormatBool":               func_FormatBool,
		"FormatComplex":            func_FormatComplex,
		"FormatFloat":              func_FormatFloat,
		"FormatInt":                func_FormatInt,
		"FormatUint":               func_FormatUint,
		"IsGraphic":                func_IsGraphic,
		"IsPrint":                  func_IsPrint,
		"Itoa":                     func_Itoa,
		"Quote":                    func_Quote,
		"QuoteRune":                func_QuoteRune,
		"QuoteRuneToASCII":         func_QuoteRuneToASCII,
		"QuoteRuneToGraphic":       func_QuoteRuneToGraphic,
		"QuoteToASCII":             func_QuoteToASCII,
		"QuoteToGraphic":           func_QuoteToGraphic,
	})
}

func func_AppendBool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendBool(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func func_AppendFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendFloat(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[byte](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[int](ctx, 4)))
}

func func_AppendInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendInt(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_AppendQuote(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuote(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_AppendQuoteRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuoteRune(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_AppendQuoteRuneToASCII(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuoteRuneToASCII(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_AppendQuoteRuneToGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuoteRuneToGraphic(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_AppendQuoteToASCII(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuoteToASCII(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_AppendQuoteToGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendQuoteToGraphic(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_AppendUint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendUint(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_CanBackquote(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CanBackquote(reg.DirectCallArg[string](ctx, 0)))
}

func func_FormatBool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatBool(reg.DirectCallArg[bool](ctx, 0)))
}

func func_FormatComplex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatComplex(reg.DirectCallArg[complex128](ctx, 0), reg.DirectCallArg[byte](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func func_FormatFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatFloat(reg.DirectCallArg[float64](ctx, 0), reg.DirectCallArg[byte](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func func_FormatInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatInt(reg.DirectCallArg[int64](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_FormatUint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatUint(reg.DirectCallArg[uint64](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_IsGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsGraphic(reg.DirectCallArg[rune](ctx, 0)))
}

func func_IsPrint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPrint(reg.DirectCallArg[rune](ctx, 0)))
}

func func_Itoa(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Itoa(reg.DirectCallArg[int](ctx, 0)))
}

func method_ptr_NumError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NumError).Error(reg.DirectCallArg[*q.NumError](ctx, 0)))
}

func method_ptr_NumError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NumError).Unwrap(reg.DirectCallArg[*q.NumError](ctx, 0)))
}

func func_Quote(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Quote(reg.DirectCallArg[string](ctx, 0)))
}

func func_QuoteRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteRune(reg.DirectCallArg[rune](ctx, 0)))
}

func func_QuoteRuneToASCII(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteRuneToASCII(reg.DirectCallArg[rune](ctx, 0)))
}

func func_QuoteRuneToGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteRuneToGraphic(reg.DirectCallArg[rune](ctx, 0)))
}

func func_QuoteToASCII(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteToASCII(reg.DirectCallArg[string](ctx, 0)))
}

func func_QuoteToGraphic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteToGraphic(reg.DirectCallArg[string](ctx, 0)))
}

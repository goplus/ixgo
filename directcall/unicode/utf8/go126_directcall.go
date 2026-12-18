// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package utf8

import (
	q "unicode/utf8"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("unicode/utf8", map[string]reg.DirectCallAdapter{
		"AppendRune":        func_AppendRune,
		"EncodeRune":        func_EncodeRune,
		"FullRune":          func_FullRune,
		"FullRuneInString":  func_FullRuneInString,
		"RuneCount":         func_RuneCount,
		"RuneCountInString": func_RuneCountInString,
		"RuneLen":           func_RuneLen,
		"RuneStart":         func_RuneStart,
		"Valid":             func_Valid,
		"ValidRune":         func_ValidRune,
		"ValidString":       func_ValidString,
	})
}

func func_AppendRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendRune(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_EncodeRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EncodeRune(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_FullRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FullRune(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_FullRuneInString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FullRuneInString(reg.DirectCallArg[string](ctx, 0)))
}

func func_RuneCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RuneCount(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_RuneCountInString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RuneCountInString(reg.DirectCallArg[string](ctx, 0)))
}

func func_RuneLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RuneLen(reg.DirectCallArg[rune](ctx, 0)))
}

func func_RuneStart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RuneStart(reg.DirectCallArg[byte](ctx, 0)))
}

func func_Valid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Valid(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_ValidRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ValidRune(reg.DirectCallArg[rune](ctx, 0)))
}

func func_ValidString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ValidString(reg.DirectCallArg[string](ctx, 0)))
}

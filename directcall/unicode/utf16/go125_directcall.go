// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package utf16

import (
	q "unicode/utf16"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("unicode/utf16", map[string]reg.DirectCallAdapter{
		"AppendRune":  func_AppendRune,
		"Decode":      func_Decode,
		"DecodeRune":  func_DecodeRune,
		"Encode":      func_Encode,
		"IsSurrogate": func_IsSurrogate,
		"RuneLen":     func_RuneLen,
	})
}

func func_AppendRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendRune(reg.DirectCallArg[[]uint16](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Decode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Decode(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_DecodeRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DecodeRune(reg.DirectCallArg[rune](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encode(reg.DirectCallArg[[]rune](ctx, 0)))
}

func func_IsSurrogate(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsSurrogate(reg.DirectCallArg[rune](ctx, 0)))
}

func func_RuneLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RuneLen(reg.DirectCallArg[rune](ctx, 0)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package mime

import (
	q "mime"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("mime", map[string]reg.DirectCallAdapter{
		"(*WordEncoder).Encode": method_ptr_WordEncoder_Encode,
		"(WordEncoder).Encode":  method_WordEncoder_Encode,
		"AddExtensionType":      func_AddExtensionType,
		"FormatMediaType":       func_FormatMediaType,
		"TypeByExtension":       func_TypeByExtension,
	})
}

func func_AddExtensionType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddExtensionType(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_FormatMediaType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatMediaType(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[map[string]string](ctx, 1)))
}

func func_TypeByExtension(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeByExtension(reg.DirectCallArg[string](ctx, 0)))
}

func method_WordEncoder_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WordEncoder.Encode(reg.DirectCallArg[q.WordEncoder](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_WordEncoder_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.WordEncoder).Encode(reg.DirectCallArg[*q.WordEncoder](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

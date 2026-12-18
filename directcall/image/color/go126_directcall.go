// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package color

import (
	q "image/color"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("image/color", map[string]reg.DirectCallAdapter{
		"(*Palette).Convert": method_ptr_Palette_Convert,
		"(*Palette).Index":   method_ptr_Palette_Index,
		"(Palette).Convert":  method_Palette_Convert,
		"(Palette).Index":    method_Palette_Index,
		"ModelFunc":          func_ModelFunc,
	})
}

func func_ModelFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ModelFunc(reg.DirectCallArg[func(q.Color) q.Color](ctx, 0)))
}

func method_Palette_Convert(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Palette.Convert(reg.DirectCallArg[q.Palette](ctx, 0), reg.DirectCallArg[q.Color](ctx, 1)))
}

func method_ptr_Palette_Convert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Palette).Convert(reg.DirectCallArg[*q.Palette](ctx, 0), reg.DirectCallArg[q.Color](ctx, 1)))
}

func method_Palette_Index(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Palette.Index(reg.DirectCallArg[q.Palette](ctx, 0), reg.DirectCallArg[q.Color](ctx, 1)))
}

func method_ptr_Palette_Index(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Palette).Index(reg.DirectCallArg[*q.Palette](ctx, 0), reg.DirectCallArg[q.Color](ctx, 1)))
}

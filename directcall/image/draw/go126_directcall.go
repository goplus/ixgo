// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package draw

import (
	q "image/draw"

	"github.com/goplus/ixgo/reg"
	image "image"
)

func init() {
	reg.RegisterDirectCalls("image/draw", map[string]reg.DirectCallAdapter{
		"(*Op).Draw": method_ptr_Op_Draw,
		"(Op).Draw":  method_Op_Draw,
		"Draw":       func_Draw,
		"DrawMask":   func_DrawMask,
	})
}

func func_Draw(ctx reg.DirectCallContext) {
	q.Draw(reg.DirectCallArg[q.Image](ctx, 0), reg.DirectCallArg[image.Rectangle](ctx, 1), reg.DirectCallArg[image.Image](ctx, 2), reg.DirectCallArg[image.Point](ctx, 3), reg.DirectCallArg[q.Op](ctx, 4))
}

func func_DrawMask(ctx reg.DirectCallContext) {
	q.DrawMask(reg.DirectCallArg[q.Image](ctx, 0), reg.DirectCallArg[image.Rectangle](ctx, 1), reg.DirectCallArg[image.Image](ctx, 2), reg.DirectCallArg[image.Point](ctx, 3), reg.DirectCallArg[image.Image](ctx, 4), reg.DirectCallArg[image.Point](ctx, 5), reg.DirectCallArg[q.Op](ctx, 6))
}

func method_Op_Draw(ctx reg.DirectCallContext) {
	q.Op.Draw(reg.DirectCallArg[q.Op](ctx, 0), reg.DirectCallArg[q.Image](ctx, 1), reg.DirectCallArg[image.Rectangle](ctx, 2), reg.DirectCallArg[image.Image](ctx, 3), reg.DirectCallArg[image.Point](ctx, 4))
}

func method_ptr_Op_Draw(ctx reg.DirectCallContext) {
	(*q.Op).Draw(reg.DirectCallArg[*q.Op](ctx, 0), reg.DirectCallArg[q.Image](ctx, 1), reg.DirectCallArg[image.Rectangle](ctx, 2), reg.DirectCallArg[image.Image](ctx, 3), reg.DirectCallArg[image.Point](ctx, 4))
}

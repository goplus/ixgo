// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package gif

import (
	q "image/gif"

	"github.com/goplus/ixgo/reg"
	image "image"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("image/gif", map[string]reg.DirectCallAdapter{
		"Encode":    func_Encode,
		"EncodeAll": func_EncodeAll,
	})
}

func func_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encode(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[image.Image](ctx, 1), reg.DirectCallArg[*q.Options](ctx, 2)))
}

func func_EncodeAll(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EncodeAll(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[*q.GIF](ctx, 1)))
}

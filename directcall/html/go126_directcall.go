// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package html

import (
	q "html"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("html", map[string]reg.DirectCallAdapter{
		"EscapeString":   func_EscapeString,
		"UnescapeString": func_UnescapeString,
	})
}

func func_EscapeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EscapeString(reg.DirectCallArg[string](ctx, 0)))
}

func func_UnescapeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnescapeString(reg.DirectCallArg[string](ctx, 0)))
}

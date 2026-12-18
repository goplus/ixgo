// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package path

import (
	q "path"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("path", map[string]reg.DirectCallAdapter{
		"Base":  func_Base,
		"Clean": func_Clean,
		"Dir":   func_Dir,
		"Ext":   func_Ext,
		"IsAbs": func_IsAbs,
		"Join":  func_Join,
	})
}

func func_Base(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Base(reg.DirectCallArg[string](ctx, 0)))
}

func func_Clean(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Clean(reg.DirectCallArg[string](ctx, 0)))
}

func func_Dir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Dir(reg.DirectCallArg[string](ctx, 0)))
}

func func_Ext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ext(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsAbs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsAbs(reg.DirectCallArg[string](ctx, 0)))
}

func func_Join(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Join(reg.DirectCallArg[[]string](ctx, 0)...))
}

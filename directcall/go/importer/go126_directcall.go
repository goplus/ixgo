// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package importer

import (
	q "go/importer"

	"github.com/goplus/ixgo/reg"
	token "go/token"
)

func init() {
	reg.RegisterDirectCalls("go/importer", map[string]reg.DirectCallAdapter{
		"Default":     func_Default,
		"For":         func_For,
		"ForCompiler": func_ForCompiler,
	})
}

func func_Default(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Default())
}

func func_For(ctx reg.DirectCallContext) {
	ctx.SetResult(q.For(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Lookup](ctx, 1)))
}

func func_ForCompiler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ForCompiler(reg.DirectCallArg[*token.FileSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.Lookup](ctx, 2)))
}

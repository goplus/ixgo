// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package coverage

import (
	q "runtime/coverage"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("runtime/coverage", map[string]reg.DirectCallAdapter{
		"ClearCounters":    func_ClearCounters,
		"WriteCounters":    func_WriteCounters,
		"WriteCountersDir": func_WriteCountersDir,
		"WriteMeta":        func_WriteMeta,
		"WriteMetaDir":     func_WriteMetaDir,
	})
}

func func_ClearCounters(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ClearCounters())
}

func func_WriteCounters(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteCounters(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_WriteCountersDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteCountersDir(reg.DirectCallArg[string](ctx, 0)))
}

func func_WriteMeta(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteMeta(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_WriteMetaDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteMetaDir(reg.DirectCallArg[string](ctx, 0)))
}

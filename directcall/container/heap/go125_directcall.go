// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package heap

import (
	q "container/heap"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("container/heap", map[string]reg.DirectCallAdapter{
		"Fix":    func_Fix,
		"Init":   func_Init,
		"Pop":    func_Pop,
		"Push":   func_Push,
		"Remove": func_Remove,
	})
}

func func_Fix(ctx reg.DirectCallContext) {
	q.Fix(reg.DirectCallArg[q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func func_Init(ctx reg.DirectCallContext) {
	q.Init(reg.DirectCallArg[q.Interface](ctx, 0))
}

func func_Pop(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pop(reg.DirectCallArg[q.Interface](ctx, 0)))
}

func func_Push(ctx reg.DirectCallContext) {
	q.Push(reg.DirectCallArg[q.Interface](ctx, 0), reg.DirectCallArg[any](ctx, 1))
}

func func_Remove(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Remove(reg.DirectCallArg[q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

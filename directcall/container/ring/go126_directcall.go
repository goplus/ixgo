// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package ring

import (
	q "container/ring"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("container/ring", map[string]reg.DirectCallAdapter{
		"(*Ring).Do":     method_ptr_Ring_Do,
		"(*Ring).Len":    method_ptr_Ring_Len,
		"(*Ring).Link":   method_ptr_Ring_Link,
		"(*Ring).Move":   method_ptr_Ring_Move,
		"(*Ring).Next":   method_ptr_Ring_Next,
		"(*Ring).Prev":   method_ptr_Ring_Prev,
		"(*Ring).Unlink": method_ptr_Ring_Unlink,
		"New":            func_New,
	})
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[int](ctx, 0)))
}

func method_ptr_Ring_Do(ctx reg.DirectCallContext) {
	(*q.Ring).Do(reg.DirectCallArg[*q.Ring](ctx, 0), reg.DirectCallArg[func(any)](ctx, 1))
}

func method_ptr_Ring_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Len(reg.DirectCallArg[*q.Ring](ctx, 0)))
}

func method_ptr_Ring_Link(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Link(reg.DirectCallArg[*q.Ring](ctx, 0), reg.DirectCallArg[*q.Ring](ctx, 1)))
}

func method_ptr_Ring_Move(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Move(reg.DirectCallArg[*q.Ring](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Ring_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Next(reg.DirectCallArg[*q.Ring](ctx, 0)))
}

func method_ptr_Ring_Prev(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Prev(reg.DirectCallArg[*q.Ring](ctx, 0)))
}

func method_ptr_Ring_Unlink(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ring).Unlink(reg.DirectCallArg[*q.Ring](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

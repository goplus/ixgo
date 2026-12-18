// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package version

import (
	q "go/version"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("go/version", map[string]reg.DirectCallAdapter{
		"Compare": func_Compare,
		"IsValid": func_IsValid,
		"Lang":    func_Lang,
	})
}

func func_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Compare(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsValid(reg.DirectCallArg[string](ctx, 0)))
}

func func_Lang(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lang(reg.DirectCallArg[string](ctx, 0)))
}

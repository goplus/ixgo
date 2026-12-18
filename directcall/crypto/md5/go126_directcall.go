// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package md5

import (
	q "crypto/md5"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/md5", map[string]reg.DirectCallAdapter{
		"New": func_New,
		"Sum": func_Sum,
	})
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New())
}

func func_Sum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Sum(reg.DirectCallArg[[]byte](ctx, 0)))
}

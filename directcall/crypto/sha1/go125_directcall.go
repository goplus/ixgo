// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package sha1

import (
	q "crypto/sha1"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/sha1", map[string]reg.DirectCallAdapter{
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

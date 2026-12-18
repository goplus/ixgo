// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package fstest

import (
	q "testing/fstest"

	"github.com/goplus/ixgo/reg"
	fs "io/fs"
)

func init() {
	reg.RegisterDirectCalls("testing/fstest", map[string]reg.DirectCallAdapter{
		"TestFS": func_TestFS,
	})
}

func func_TestFS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TestFS(reg.DirectCallArg[fs.FS](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)...))
}

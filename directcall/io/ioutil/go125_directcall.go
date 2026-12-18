// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package ioutil

import (
	q "io/ioutil"

	"github.com/goplus/ixgo/reg"
	io "io"
	fs "io/fs"
)

func init() {
	reg.RegisterDirectCalls("io/ioutil", map[string]reg.DirectCallAdapter{
		"NopCloser": func_NopCloser,
		"WriteFile": func_WriteFile,
	})
}

func func_NopCloser(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NopCloser(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_WriteFile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteFile(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[fs.FileMode](ctx, 2)))
}

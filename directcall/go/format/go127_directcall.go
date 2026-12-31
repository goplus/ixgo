// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package format

import (
	q "go/format"

	"github.com/goplus/ixgo/reg"
	token "go/token"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("go/format", map[string]reg.DirectCallAdapter{
		"Node": func_Node,
	})
}

func func_Node(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Node(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[*token.FileSet](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

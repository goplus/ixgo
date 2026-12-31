// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package printer

import (
	q "go/printer"

	"github.com/goplus/ixgo/reg"
	token "go/token"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("go/printer", map[string]reg.DirectCallAdapter{
		"(*Config).Fprint": method_ptr_Config_Fprint,
		"Fprint":           func_Fprint,
	})
}

func method_ptr_Config_Fprint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Config).Fprint(reg.DirectCallArg[*q.Config](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[*token.FileSet](ctx, 2), reg.DirectCallArg[interface{}](ctx, 3)))
}

func func_Fprint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Fprint(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[*token.FileSet](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

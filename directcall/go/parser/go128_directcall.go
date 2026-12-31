// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package parser

import (
	q "go/parser"

	"github.com/goplus/ixgo/reg"
	ast "go/ast"
)

func init() {
	reg.RegisterDirectCalls("go/parser", map[string]reg.DirectCallAdapter{
		"ResolveFile": func_ResolveFile,
	})
}

func func_ResolveFile(ctx reg.DirectCallContext) {
	q.ResolveFile(reg.DirectCallArg[*ast.File](ctx, 0))
}

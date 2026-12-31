// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package exportdata

import (
	q "go/types/exportdata"

	"github.com/goplus/ixgo/reg"
	types "go/types"
)

func init() {
	reg.RegisterDirectCalls("go/types/exportdata", map[string]reg.DirectCallAdapter{
		"PackagesFromMap": func_PackagesFromMap,
	})
}

func func_PackagesFromMap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PackagesFromMap(reg.DirectCallArg[map[string]*types.Package](ctx, 0)))
}

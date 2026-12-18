// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package driver

import (
	q "database/sql/driver"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("database/sql/driver", map[string]reg.DirectCallAdapter{
		"IsScanValue": func_IsScanValue,
		"IsValue":     func_IsValue,
	})
}

func func_IsScanValue(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsScanValue(reg.DirectCallArg[any](ctx, 0)))
}

func func_IsValue(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsValue(reg.DirectCallArg[any](ctx, 0)))
}

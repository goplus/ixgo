// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package quick

import (
	q "testing/quick"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("testing/quick", map[string]reg.DirectCallAdapter{
		"(*CheckEqualError).Error": method_ptr_CheckEqualError_Error,
		"(*CheckError).Error":      method_ptr_CheckError_Error,
		"(*SetupError).Error":      method_ptr_SetupError_Error,
		"(SetupError).Error":       method_SetupError_Error,
		"Check":                    func_Check,
		"CheckEqual":               func_CheckEqual,
	})
}

func func_Check(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Check(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[*q.Config](ctx, 1)))
}

func func_CheckEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CheckEqual(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[*q.Config](ctx, 2)))
}

func method_ptr_CheckEqualError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CheckEqualError).Error(reg.DirectCallArg[*q.CheckEqualError](ctx, 0)))
}

func method_ptr_CheckError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CheckError).Error(reg.DirectCallArg[*q.CheckError](ctx, 0)))
}

func method_SetupError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetupError.Error(reg.DirectCallArg[q.SetupError](ctx, 0)))
}

func method_ptr_SetupError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SetupError).Error(reg.DirectCallArg[*q.SetupError](ctx, 0)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package build

import (
	q "go/build"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("go/build", map[string]reg.DirectCallAdapter{
		"(*Context).SrcDirs":            method_ptr_Context_SrcDirs,
		"(*MultiplePackageError).Error": method_ptr_MultiplePackageError_Error,
		"(*NoGoError).Error":            method_ptr_NoGoError_Error,
		"(*Package).IsCommand":          method_ptr_Package_IsCommand,
		"IsLocalImport":                 func_IsLocalImport,
	})
}

func method_ptr_Context_SrcDirs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Context).SrcDirs(reg.DirectCallArg[*q.Context](ctx, 0)))
}

func func_IsLocalImport(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsLocalImport(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_MultiplePackageError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MultiplePackageError).Error(reg.DirectCallArg[*q.MultiplePackageError](ctx, 0)))
}

func method_ptr_NoGoError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NoGoError).Error(reg.DirectCallArg[*q.NoGoError](ctx, 0)))
}

func method_ptr_Package_IsCommand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).IsCommand(reg.DirectCallArg[*q.Package](ctx, 0)))
}

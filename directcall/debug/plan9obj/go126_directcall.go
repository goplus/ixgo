// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package plan9obj

import (
	q "debug/plan9obj"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("debug/plan9obj", map[string]reg.DirectCallAdapter{
		"(*File).Close":   method_ptr_File_Close,
		"(*File).Section": method_ptr_File_Section,
		"(*Section).Open": method_ptr_Section_Open,
	})
}

func method_ptr_File_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Close(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Section(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Section(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Section_Open(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Section).Open(reg.DirectCallArg[*q.Section](ctx, 0)))
}

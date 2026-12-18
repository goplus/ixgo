// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package mail

import (
	q "net/mail"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("net/mail", map[string]reg.DirectCallAdapter{
		"(*Address).String": method_ptr_Address_String,
		"(*Header).Get":     method_ptr_Header_Get,
		"(Header).Get":      method_Header_Get,
	})
}

func method_ptr_Address_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Address).String(reg.DirectCallArg[*q.Address](ctx, 0)))
}

func method_Header_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Header.Get(reg.DirectCallArg[q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Header_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).Get(reg.DirectCallArg[*q.Header](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package uuid

import (
	q "uuid"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("uuid", map[string]reg.DirectCallAdapter{
		"(*UUID).Compare":       method_ptr_UUID_Compare,
		"(*UUID).String":        method_ptr_UUID_String,
		"(*UUID).UnmarshalText": method_ptr_UUID_UnmarshalText,
		"(UUID).Compare":        method_UUID_Compare,
		"(UUID).String":         method_UUID_String,
		"Max":                   func_Max,
		"MustParse":             func_MustParse,
		"New":                   func_New,
		"NewV4":                 func_NewV4,
		"NewV7":                 func_NewV7,
		"Nil":                   func_Nil,
	})
}

func func_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Max())
}

func func_MustParse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustParse(reg.DirectCallArg[string](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New())
}

func func_NewV4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewV4())
}

func func_NewV7(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewV7())
}

func func_Nil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Nil())
}

func method_UUID_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UUID.Compare(reg.DirectCallArg[q.UUID](ctx, 0), reg.DirectCallArg[q.UUID](ctx, 1)))
}

func method_ptr_UUID_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UUID).Compare(reg.DirectCallArg[*q.UUID](ctx, 0), reg.DirectCallArg[q.UUID](ctx, 1)))
}

func method_UUID_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UUID.String(reg.DirectCallArg[q.UUID](ctx, 0)))
}

func method_ptr_UUID_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UUID).String(reg.DirectCallArg[*q.UUID](ctx, 0)))
}

func method_ptr_UUID_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UUID).UnmarshalText(reg.DirectCallArg[*q.UUID](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package mlkem

import (
	q "crypto/mlkem"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/mlkem", map[string]reg.DirectCallAdapter{
		"(*DecapsulationKey1024).Bytes":            method_ptr_DecapsulationKey1024_Bytes,
		"(*DecapsulationKey1024).EncapsulationKey": method_ptr_DecapsulationKey1024_EncapsulationKey,
		"(*DecapsulationKey1024).Encapsulator":     method_ptr_DecapsulationKey1024_Encapsulator,
		"(*DecapsulationKey768).Bytes":             method_ptr_DecapsulationKey768_Bytes,
		"(*DecapsulationKey768).EncapsulationKey":  method_ptr_DecapsulationKey768_EncapsulationKey,
		"(*DecapsulationKey768).Encapsulator":      method_ptr_DecapsulationKey768_Encapsulator,
		"(*EncapsulationKey1024).Bytes":            method_ptr_EncapsulationKey1024_Bytes,
		"(*EncapsulationKey768).Bytes":             method_ptr_EncapsulationKey768_Bytes,
	})
}

func method_ptr_DecapsulationKey1024_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey1024).Bytes(reg.DirectCallArg[*q.DecapsulationKey1024](ctx, 0)))
}

func method_ptr_DecapsulationKey1024_EncapsulationKey(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey1024).EncapsulationKey(reg.DirectCallArg[*q.DecapsulationKey1024](ctx, 0)))
}

func method_ptr_DecapsulationKey1024_Encapsulator(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey1024).Encapsulator(reg.DirectCallArg[*q.DecapsulationKey1024](ctx, 0)))
}

func method_ptr_DecapsulationKey768_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey768).Bytes(reg.DirectCallArg[*q.DecapsulationKey768](ctx, 0)))
}

func method_ptr_DecapsulationKey768_EncapsulationKey(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey768).EncapsulationKey(reg.DirectCallArg[*q.DecapsulationKey768](ctx, 0)))
}

func method_ptr_DecapsulationKey768_Encapsulator(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecapsulationKey768).Encapsulator(reg.DirectCallArg[*q.DecapsulationKey768](ctx, 0)))
}

func method_ptr_EncapsulationKey1024_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EncapsulationKey1024).Bytes(reg.DirectCallArg[*q.EncapsulationKey1024](ctx, 0)))
}

func method_ptr_EncapsulationKey768_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EncapsulationKey768).Bytes(reg.DirectCallArg[*q.EncapsulationKey768](ctx, 0)))
}

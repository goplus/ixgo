// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package maphash

import (
	q "hash/maphash"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("hash/maphash", map[string]reg.DirectCallAdapter{
		"(*Hash).BlockSize": method_ptr_Hash_BlockSize,
		"(*Hash).Reset":     method_ptr_Hash_Reset,
		"(*Hash).Seed":      method_ptr_Hash_Seed,
		"(*Hash).SetSeed":   method_ptr_Hash_SetSeed,
		"(*Hash).Size":      method_ptr_Hash_Size,
		"(*Hash).Sum":       method_ptr_Hash_Sum,
		"(*Hash).Sum64":     method_ptr_Hash_Sum64,
		"(*Hash).WriteByte": method_ptr_Hash_WriteByte,
		"Bytes":             func_Bytes,
		"MakeSeed":          func_MakeSeed,
		"String":            func_String,
	})
}

func func_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Bytes(reg.DirectCallArg[q.Seed](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Hash_BlockSize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).BlockSize(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_ptr_Hash_Reset(ctx reg.DirectCallContext) {
	(*q.Hash).Reset(reg.DirectCallArg[*q.Hash](ctx, 0))
}

func method_ptr_Hash_Seed(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Seed(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_ptr_Hash_SetSeed(ctx reg.DirectCallContext) {
	(*q.Hash).SetSeed(reg.DirectCallArg[*q.Hash](ctx, 0), reg.DirectCallArg[q.Seed](ctx, 1))
}

func method_ptr_Hash_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Size(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_ptr_Hash_Sum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Sum(reg.DirectCallArg[*q.Hash](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Hash_Sum64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Sum64(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_ptr_Hash_WriteByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).WriteByte(reg.DirectCallArg[*q.Hash](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_MakeSeed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeSeed())
}

func func_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.String(reg.DirectCallArg[q.Seed](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

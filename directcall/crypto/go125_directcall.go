// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package crypto

import (
	q "crypto"

	"github.com/goplus/ixgo/reg"
	hash "hash"
)

func init() {
	reg.RegisterDirectCalls("crypto", map[string]reg.DirectCallAdapter{
		"(*Hash).Available": method_ptr_Hash_Available,
		"(*Hash).HashFunc":  method_ptr_Hash_HashFunc,
		"(*Hash).New":       method_ptr_Hash_New,
		"(*Hash).Size":      method_ptr_Hash_Size,
		"(*Hash).String":    method_ptr_Hash_String,
		"(Hash).Available":  method_Hash_Available,
		"(Hash).HashFunc":   method_Hash_HashFunc,
		"(Hash).New":        method_Hash_New,
		"(Hash).Size":       method_Hash_Size,
		"(Hash).String":     method_Hash_String,
		"RegisterHash":      func_RegisterHash,
	})
}

func method_Hash_Available(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hash.Available(reg.DirectCallArg[q.Hash](ctx, 0)))
}

func method_ptr_Hash_Available(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Available(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_Hash_HashFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hash.HashFunc(reg.DirectCallArg[q.Hash](ctx, 0)))
}

func method_ptr_Hash_HashFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).HashFunc(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_Hash_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hash.New(reg.DirectCallArg[q.Hash](ctx, 0)))
}

func method_ptr_Hash_New(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).New(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_Hash_Size(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hash.Size(reg.DirectCallArg[q.Hash](ctx, 0)))
}

func method_ptr_Hash_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).Size(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func method_Hash_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hash.String(reg.DirectCallArg[q.Hash](ctx, 0)))
}

func method_ptr_Hash_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hash).String(reg.DirectCallArg[*q.Hash](ctx, 0)))
}

func func_RegisterHash(ctx reg.DirectCallContext) {
	q.RegisterHash(reg.DirectCallArg[q.Hash](ctx, 0), reg.DirectCallArg[func() hash.Hash](ctx, 1))
}

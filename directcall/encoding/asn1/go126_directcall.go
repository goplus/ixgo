// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package asn1

import (
	q "encoding/asn1"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("encoding/asn1", map[string]reg.DirectCallAdapter{
		"(*BitString).At":            method_ptr_BitString_At,
		"(*BitString).RightAlign":    method_ptr_BitString_RightAlign,
		"(*ObjectIdentifier).Equal":  method_ptr_ObjectIdentifier_Equal,
		"(*ObjectIdentifier).String": method_ptr_ObjectIdentifier_String,
		"(*StructuralError).Error":   method_ptr_StructuralError_Error,
		"(*SyntaxError).Error":       method_ptr_SyntaxError_Error,
		"(BitString).At":             method_BitString_At,
		"(BitString).RightAlign":     method_BitString_RightAlign,
		"(ObjectIdentifier).Equal":   method_ObjectIdentifier_Equal,
		"(ObjectIdentifier).String":  method_ObjectIdentifier_String,
		"(StructuralError).Error":    method_StructuralError_Error,
		"(SyntaxError).Error":        method_SyntaxError_Error,
	})
}

func method_BitString_At(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BitString.At(reg.DirectCallArg[q.BitString](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_BitString_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BitString).At(reg.DirectCallArg[*q.BitString](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_BitString_RightAlign(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BitString.RightAlign(reg.DirectCallArg[q.BitString](ctx, 0)))
}

func method_ptr_BitString_RightAlign(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BitString).RightAlign(reg.DirectCallArg[*q.BitString](ctx, 0)))
}

func method_ObjectIdentifier_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ObjectIdentifier.Equal(reg.DirectCallArg[q.ObjectIdentifier](ctx, 0), reg.DirectCallArg[q.ObjectIdentifier](ctx, 1)))
}

func method_ptr_ObjectIdentifier_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ObjectIdentifier).Equal(reg.DirectCallArg[*q.ObjectIdentifier](ctx, 0), reg.DirectCallArg[q.ObjectIdentifier](ctx, 1)))
}

func method_ObjectIdentifier_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ObjectIdentifier.String(reg.DirectCallArg[q.ObjectIdentifier](ctx, 0)))
}

func method_ptr_ObjectIdentifier_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ObjectIdentifier).String(reg.DirectCallArg[*q.ObjectIdentifier](ctx, 0)))
}

func method_StructuralError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StructuralError.Error(reg.DirectCallArg[q.StructuralError](ctx, 0)))
}

func method_ptr_StructuralError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructuralError).Error(reg.DirectCallArg[*q.StructuralError](ctx, 0)))
}

func method_SyntaxError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SyntaxError.Error(reg.DirectCallArg[q.SyntaxError](ctx, 0)))
}

func method_ptr_SyntaxError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntaxError).Error(reg.DirectCallArg[*q.SyntaxError](ctx, 0)))
}

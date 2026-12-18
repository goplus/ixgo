// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package base64

import (
	q "encoding/base64"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/base64", map[string]reg.DirectCallAdapter{
		"(*CorruptInputError).Error": method_ptr_CorruptInputError_Error,
		"(*Encoding).AppendEncode":   method_ptr_Encoding_AppendEncode,
		"(*Encoding).DecodedLen":     method_ptr_Encoding_DecodedLen,
		"(*Encoding).Encode":         method_ptr_Encoding_Encode,
		"(*Encoding).EncodeToString": method_ptr_Encoding_EncodeToString,
		"(*Encoding).EncodedLen":     method_ptr_Encoding_EncodedLen,
		"(*Encoding).Strict":         method_ptr_Encoding_Strict,
		"(*Encoding).WithPadding":    method_ptr_Encoding_WithPadding,
		"(CorruptInputError).Error":  method_CorruptInputError_Error,
		"(Encoding).Strict":          method_Encoding_Strict,
		"(Encoding).WithPadding":     method_Encoding_WithPadding,
		"NewDecoder":                 func_NewDecoder,
		"NewEncoder":                 func_NewEncoder,
		"NewEncoding":                func_NewEncoding,
	})
}

func method_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CorruptInputError.Error(reg.DirectCallArg[q.CorruptInputError](ctx, 0)))
}

func method_ptr_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CorruptInputError).Error(reg.DirectCallArg[*q.CorruptInputError](ctx, 0)))
}

func method_ptr_Encoding_AppendEncode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).AppendEncode(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_Encoding_DecodedLen(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).DecodedLen(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Encoding_Encode(ctx reg.DirectCallContext) {
	(*q.Encoding).Encode(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2))
}

func method_ptr_Encoding_EncodeToString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).EncodeToString(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Encoding_EncodedLen(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).EncodedLen(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Encoding_Strict(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encoding.Strict(reg.DirectCallArg[q.Encoding](ctx, 0)))
}

func method_ptr_Encoding_Strict(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).Strict(reg.DirectCallArg[*q.Encoding](ctx, 0)))
}

func method_Encoding_WithPadding(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encoding.WithPadding(reg.DirectCallArg[q.Encoding](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_Encoding_WithPadding(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoding).WithPadding(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[*q.Encoding](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1)))
}

func func_NewEncoding(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoding(reg.DirectCallArg[string](ctx, 0)))
}

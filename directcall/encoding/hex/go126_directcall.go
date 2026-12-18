// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package hex

import (
	q "encoding/hex"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/hex", map[string]reg.DirectCallAdapter{
		"(*InvalidByteError).Error": method_ptr_InvalidByteError_Error,
		"(InvalidByteError).Error":  method_InvalidByteError_Error,
		"AppendEncode":              func_AppendEncode,
		"DecodedLen":                func_DecodedLen,
		"Dump":                      func_Dump,
		"Dumper":                    func_Dumper,
		"Encode":                    func_Encode,
		"EncodeToString":            func_EncodeToString,
		"EncodedLen":                func_EncodedLen,
		"NewDecoder":                func_NewDecoder,
		"NewEncoder":                func_NewEncoder,
	})
}

func func_AppendEncode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendEncode(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_DecodedLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DecodedLen(reg.DirectCallArg[int](ctx, 0)))
}

func func_Dump(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Dump(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Dumper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Dumper(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encode(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_EncodeToString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EncodeToString(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_EncodedLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EncodedLen(reg.DirectCallArg[int](ctx, 0)))
}

func method_InvalidByteError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InvalidByteError.Error(reg.DirectCallArg[q.InvalidByteError](ctx, 0)))
}

func method_ptr_InvalidByteError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidByteError).Error(reg.DirectCallArg[*q.InvalidByteError](ctx, 0)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0)))
}

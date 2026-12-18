// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package ascii85

import (
	q "encoding/ascii85"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/ascii85", map[string]reg.DirectCallAdapter{
		"(*CorruptInputError).Error": method_ptr_CorruptInputError_Error,
		"(CorruptInputError).Error":  method_CorruptInputError_Error,
		"Encode":                     func_Encode,
		"MaxEncodedLen":              func_MaxEncodedLen,
		"NewDecoder":                 func_NewDecoder,
		"NewEncoder":                 func_NewEncoder,
	})
}

func method_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CorruptInputError.Error(reg.DirectCallArg[q.CorruptInputError](ctx, 0)))
}

func method_ptr_CorruptInputError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CorruptInputError).Error(reg.DirectCallArg[*q.CorruptInputError](ctx, 0)))
}

func func_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Encode(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_MaxEncodedLen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MaxEncodedLen(reg.DirectCallArg[int](ctx, 0)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0)))
}

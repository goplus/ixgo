// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package cipher

import (
	q "crypto/cipher"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/cipher", map[string]reg.DirectCallAdapter{
		"(*StreamWriter).Close": method_ptr_StreamWriter_Close,
		"(StreamWriter).Close":  method_StreamWriter_Close,
		"NewCBCDecrypter":       func_NewCBCDecrypter,
		"NewCBCEncrypter":       func_NewCBCEncrypter,
		"NewCFBDecrypter":       func_NewCFBDecrypter,
		"NewCFBEncrypter":       func_NewCFBEncrypter,
		"NewCTR":                func_NewCTR,
		"NewOFB":                func_NewOFB,
	})
}

func func_NewCBCDecrypter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCBCDecrypter(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewCBCEncrypter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCBCEncrypter(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewCFBDecrypter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCFBDecrypter(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewCFBEncrypter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCFBEncrypter(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewCTR(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCTR(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewOFB(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewOFB(reg.DirectCallArg[q.Block](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_StreamWriter_Close(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StreamWriter.Close(reg.DirectCallArg[q.StreamWriter](ctx, 0)))
}

func method_ptr_StreamWriter_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StreamWriter).Close(reg.DirectCallArg[*q.StreamWriter](ctx, 0)))
}

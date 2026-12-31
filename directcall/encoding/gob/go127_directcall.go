// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package gob

import (
	q "encoding/gob"

	"github.com/goplus/ixgo/reg"
	io "io"
	reflect "reflect"
)

func init() {
	reg.RegisterDirectCalls("encoding/gob", map[string]reg.DirectCallAdapter{
		"(*Decoder).Decode":      method_ptr_Decoder_Decode,
		"(*Decoder).DecodeValue": method_ptr_Decoder_DecodeValue,
		"(*Encoder).Encode":      method_ptr_Encoder_Encode,
		"(*Encoder).EncodeValue": method_ptr_Encoder_EncodeValue,
		"NewDecoder":             func_NewDecoder,
		"NewEncoder":             func_NewEncoder,
		"Register":               func_Register,
		"RegisterName":           func_RegisterName,
	})
}

func method_ptr_Decoder_Decode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Decode(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Decoder_DecodeValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).DecodeValue(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[reflect.Value](ctx, 1)))
}

func method_ptr_Encoder_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Encode(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Encoder_EncodeValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).EncodeValue(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[reflect.Value](ctx, 1)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_Register(ctx reg.DirectCallContext) {
	q.Register(reg.DirectCallArg[interface{}](ctx, 0))
}

func func_RegisterName(ctx reg.DirectCallContext) {
	q.RegisterName(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

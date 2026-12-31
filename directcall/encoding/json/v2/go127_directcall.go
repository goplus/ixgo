// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package json

import (
	q "encoding/json/v2"

	jsontext "encoding/json/jsontext"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/json/v2", map[string]reg.DirectCallAdapter{
		"(*SemanticError).Error":    method_ptr_SemanticError_Error,
		"(*SemanticError).Unwrap":   method_ptr_SemanticError_Unwrap,
		"DefaultOptionsV2":          func_DefaultOptionsV2,
		"Deterministic":             func_Deterministic,
		"FormatNilMapAsNull":        func_FormatNilMapAsNull,
		"FormatNilSliceAsNull":      func_FormatNilSliceAsNull,
		"JoinOptions":               func_JoinOptions,
		"MarshalEncode":             func_MarshalEncode,
		"MarshalWrite":              func_MarshalWrite,
		"MatchCaseInsensitiveNames": func_MatchCaseInsensitiveNames,
		"OmitZeroStructFields":      func_OmitZeroStructFields,
		"RejectUnknownMembers":      func_RejectUnknownMembers,
		"StringifyNumbers":          func_StringifyNumbers,
		"Unmarshal":                 func_Unmarshal,
		"UnmarshalDecode":           func_UnmarshalDecode,
		"UnmarshalRead":             func_UnmarshalRead,
	})
}

func func_DefaultOptionsV2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DefaultOptionsV2())
}

func func_Deterministic(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Deterministic(reg.DirectCallArg[bool](ctx, 0)))
}

func func_FormatNilMapAsNull(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatNilMapAsNull(reg.DirectCallArg[bool](ctx, 0)))
}

func func_FormatNilSliceAsNull(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatNilSliceAsNull(reg.DirectCallArg[bool](ctx, 0)))
}

func func_JoinOptions(ctx reg.DirectCallContext) {
	ctx.SetResult(q.JoinOptions(reg.DirectCallArg[[]q.Options](ctx, 0)...))
}

func func_MarshalEncode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MarshalEncode(reg.DirectCallArg[*jsontext.Encoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...))
}

func func_MarshalWrite(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MarshalWrite(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...))
}

func func_MatchCaseInsensitiveNames(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MatchCaseInsensitiveNames(reg.DirectCallArg[bool](ctx, 0)))
}

func func_OmitZeroStructFields(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OmitZeroStructFields(reg.DirectCallArg[bool](ctx, 0)))
}

func func_RejectUnknownMembers(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RejectUnknownMembers(reg.DirectCallArg[bool](ctx, 0)))
}

func method_ptr_SemanticError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SemanticError).Error(reg.DirectCallArg[*q.SemanticError](ctx, 0)))
}

func method_ptr_SemanticError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SemanticError).Unwrap(reg.DirectCallArg[*q.SemanticError](ctx, 0)))
}

func func_StringifyNumbers(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringifyNumbers(reg.DirectCallArg[bool](ctx, 0)))
}

func func_Unmarshal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unmarshal(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...))
}

func func_UnmarshalDecode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnmarshalDecode(reg.DirectCallArg[*jsontext.Decoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...))
}

func func_UnmarshalRead(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnmarshalRead(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package json

import (
	q "encoding/json"

	bytes "bytes"
	jsontext "encoding/json/jsontext"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/json", map[string]reg.DirectCallAdapter{
		"(*Decoder).Buffered":              method_ptr_Decoder_Buffered,
		"(*Decoder).Decode":                method_ptr_Decoder_Decode,
		"(*Decoder).DisallowUnknownFields": method_ptr_Decoder_DisallowUnknownFields,
		"(*Decoder).InputOffset":           method_ptr_Decoder_InputOffset,
		"(*Decoder).More":                  method_ptr_Decoder_More,
		"(*Decoder).UseNumber":             method_ptr_Decoder_UseNumber,
		"(*Delim).String":                  method_ptr_Delim_String,
		"(*Encoder).Encode":                method_ptr_Encoder_Encode,
		"(*Encoder).SetEscapeHTML":         method_ptr_Encoder_SetEscapeHTML,
		"(*Encoder).SetIndent":             method_ptr_Encoder_SetIndent,
		"(*InvalidUTF8Error).Error":        method_ptr_InvalidUTF8Error_Error,
		"(*InvalidUnmarshalError).Error":   method_ptr_InvalidUnmarshalError_Error,
		"(*MarshalerError).Error":          method_ptr_MarshalerError_Error,
		"(*MarshalerError).Unwrap":         method_ptr_MarshalerError_Unwrap,
		"(*Number).MarshalJSONTo":          method_ptr_Number_MarshalJSONTo,
		"(*Number).String":                 method_ptr_Number_String,
		"(*Number).UnmarshalJSONFrom":      method_ptr_Number_UnmarshalJSONFrom,
		"(*SyntaxError).Error":             method_ptr_SyntaxError_Error,
		"(*UnmarshalFieldError).Error":     method_ptr_UnmarshalFieldError_Error,
		"(*UnmarshalTypeError).Error":      method_ptr_UnmarshalTypeError_Error,
		"(*UnmarshalTypeError).Unwrap":     method_ptr_UnmarshalTypeError_Unwrap,
		"(*UnsupportedTypeError).Error":    method_ptr_UnsupportedTypeError_Error,
		"(*UnsupportedValueError).Error":   method_ptr_UnsupportedValueError_Error,
		"(Delim).String":                   method_Delim_String,
		"(Number).MarshalJSONTo":           method_Number_MarshalJSONTo,
		"(Number).String":                  method_Number_String,
		"CallMethodsWithLegacySemantics":   func_CallMethodsWithLegacySemantics,
		"Compact":                          func_Compact,
		"DefaultOptionsV1":                 func_DefaultOptionsV1,
		"FormatByteArrayAsArray":           func_FormatByteArrayAsArray,
		"FormatBytesWithLegacySemantics":   func_FormatBytesWithLegacySemantics,
		"FormatDurationAsNano":             func_FormatDurationAsNano,
		"HTMLEscape":                       func_HTMLEscape,
		"Indent":                           func_Indent,
		"MatchCaseSensitiveDelimiter":      func_MatchCaseSensitiveDelimiter,
		"MergeWithLegacySemantics":         func_MergeWithLegacySemantics,
		"NewDecoder":                       func_NewDecoder,
		"NewEncoder":                       func_NewEncoder,
		"OmitEmptyWithLegacySemantics":     func_OmitEmptyWithLegacySemantics,
		"ParseBytesWithLooseRFC4648":       func_ParseBytesWithLooseRFC4648,
		"ParseTimeWithLooseRFC3339":        func_ParseTimeWithLooseRFC3339,
		"ReportErrorsWithLegacySemantics":  func_ReportErrorsWithLegacySemantics,
		"StringifyWithLegacySemantics":     func_StringifyWithLegacySemantics,
		"Unmarshal":                        func_Unmarshal,
		"UnmarshalArrayFromAnyLength":      func_UnmarshalArrayFromAnyLength,
		"Valid":                            func_Valid,
	})
}

func func_CallMethodsWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CallMethodsWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func func_Compact(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Compact(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Decoder_Buffered(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Buffered(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_Decode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Decode(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Decoder_DisallowUnknownFields(ctx reg.DirectCallContext) {
	(*q.Decoder).DisallowUnknownFields(reg.DirectCallArg[*q.Decoder](ctx, 0))
}

func method_ptr_Decoder_InputOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).InputOffset(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_More(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).More(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_UseNumber(ctx reg.DirectCallContext) {
	(*q.Decoder).UseNumber(reg.DirectCallArg[*q.Decoder](ctx, 0))
}

func func_DefaultOptionsV1(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DefaultOptionsV1())
}

func method_Delim_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Delim.String(reg.DirectCallArg[q.Delim](ctx, 0)))
}

func method_ptr_Delim_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Delim).String(reg.DirectCallArg[*q.Delim](ctx, 0)))
}

func method_ptr_Encoder_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Encode(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Encoder_SetEscapeHTML(ctx reg.DirectCallContext) {
	(*q.Encoder).SetEscapeHTML(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Encoder_SetIndent(ctx reg.DirectCallContext) {
	(*q.Encoder).SetIndent(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_FormatByteArrayAsArray(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatByteArrayAsArray(reg.DirectCallArg[bool](ctx, 0)))
}

func func_FormatBytesWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatBytesWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func func_FormatDurationAsNano(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatDurationAsNano(reg.DirectCallArg[bool](ctx, 0)))
}

func func_HTMLEscape(ctx reg.DirectCallContext) {
	q.HTMLEscape(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func func_Indent(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Indent(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_InvalidUTF8Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidUTF8Error).Error(reg.DirectCallArg[*q.InvalidUTF8Error](ctx, 0)))
}

func method_ptr_InvalidUnmarshalError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidUnmarshalError).Error(reg.DirectCallArg[*q.InvalidUnmarshalError](ctx, 0)))
}

func method_ptr_MarshalerError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MarshalerError).Error(reg.DirectCallArg[*q.MarshalerError](ctx, 0)))
}

func method_ptr_MarshalerError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MarshalerError).Unwrap(reg.DirectCallArg[*q.MarshalerError](ctx, 0)))
}

func func_MatchCaseSensitiveDelimiter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MatchCaseSensitiveDelimiter(reg.DirectCallArg[bool](ctx, 0)))
}

func func_MergeWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MergeWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_Number_MarshalJSONTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Number.MarshalJSONTo(reg.DirectCallArg[q.Number](ctx, 0), reg.DirectCallArg[*jsontext.Encoder](ctx, 1)))
}

func method_ptr_Number_MarshalJSONTo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Number).MarshalJSONTo(reg.DirectCallArg[*q.Number](ctx, 0), reg.DirectCallArg[*jsontext.Encoder](ctx, 1)))
}

func method_Number_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Number.String(reg.DirectCallArg[q.Number](ctx, 0)))
}

func method_ptr_Number_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Number).String(reg.DirectCallArg[*q.Number](ctx, 0)))
}

func method_ptr_Number_UnmarshalJSONFrom(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Number).UnmarshalJSONFrom(reg.DirectCallArg[*q.Number](ctx, 0), reg.DirectCallArg[*jsontext.Decoder](ctx, 1)))
}

func func_OmitEmptyWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OmitEmptyWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func func_ParseBytesWithLooseRFC4648(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ParseBytesWithLooseRFC4648(reg.DirectCallArg[bool](ctx, 0)))
}

func func_ParseTimeWithLooseRFC3339(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ParseTimeWithLooseRFC3339(reg.DirectCallArg[bool](ctx, 0)))
}

func func_ReportErrorsWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ReportErrorsWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func func_StringifyWithLegacySemantics(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringifyWithLegacySemantics(reg.DirectCallArg[bool](ctx, 0)))
}

func method_ptr_SyntaxError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntaxError).Error(reg.DirectCallArg[*q.SyntaxError](ctx, 0)))
}

func func_Unmarshal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unmarshal(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func func_UnmarshalArrayFromAnyLength(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnmarshalArrayFromAnyLength(reg.DirectCallArg[bool](ctx, 0)))
}

func method_ptr_UnmarshalFieldError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnmarshalFieldError).Error(reg.DirectCallArg[*q.UnmarshalFieldError](ctx, 0)))
}

func method_ptr_UnmarshalTypeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnmarshalTypeError).Error(reg.DirectCallArg[*q.UnmarshalTypeError](ctx, 0)))
}

func method_ptr_UnmarshalTypeError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnmarshalTypeError).Unwrap(reg.DirectCallArg[*q.UnmarshalTypeError](ctx, 0)))
}

func method_ptr_UnsupportedTypeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnsupportedTypeError).Error(reg.DirectCallArg[*q.UnsupportedTypeError](ctx, 0)))
}

func method_ptr_UnsupportedValueError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnsupportedValueError).Error(reg.DirectCallArg[*q.UnsupportedValueError](ctx, 0)))
}

func func_Valid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Valid(reg.DirectCallArg[[]byte](ctx, 0)))
}

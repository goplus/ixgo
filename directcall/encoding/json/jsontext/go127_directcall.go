// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package jsontext

import (
	q "encoding/json/jsontext"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/json/jsontext", map[string]reg.DirectCallAdapter{
		"(*Decoder).InputOffset":     method_ptr_Decoder_InputOffset,
		"(*Decoder).Options":         method_ptr_Decoder_Options,
		"(*Decoder).PeekKind":        method_ptr_Decoder_PeekKind,
		"(*Decoder).Reset":           method_ptr_Decoder_Reset,
		"(*Decoder).SkipValue":       method_ptr_Decoder_SkipValue,
		"(*Decoder).StackDepth":      method_ptr_Decoder_StackDepth,
		"(*Decoder).StackPointer":    method_ptr_Decoder_StackPointer,
		"(*Decoder).UnreadBuffer":    method_ptr_Decoder_UnreadBuffer,
		"(*Encoder).AvailableBuffer": method_ptr_Encoder_AvailableBuffer,
		"(*Encoder).Options":         method_ptr_Encoder_Options,
		"(*Encoder).OutputOffset":    method_ptr_Encoder_OutputOffset,
		"(*Encoder).Reset":           method_ptr_Encoder_Reset,
		"(*Encoder).StackDepth":      method_ptr_Encoder_StackDepth,
		"(*Encoder).StackPointer":    method_ptr_Encoder_StackPointer,
		"(*Encoder).WriteToken":      method_ptr_Encoder_WriteToken,
		"(*Encoder).WriteValue":      method_ptr_Encoder_WriteValue,
		"(*Kind).String":             method_ptr_Kind_String,
		"(*Pointer).AppendToken":     method_ptr_Pointer_AppendToken,
		"(*Pointer).Contains":        method_ptr_Pointer_Contains,
		"(*Pointer).IsValid":         method_ptr_Pointer_IsValid,
		"(*Pointer).LastToken":       method_ptr_Pointer_LastToken,
		"(*Pointer).Parent":          method_ptr_Pointer_Parent,
		"(*Pointer).Tokens":          method_ptr_Pointer_Tokens,
		"(*SyntacticError).Error":    method_ptr_SyntacticError_Error,
		"(*SyntacticError).Unwrap":   method_ptr_SyntacticError_Unwrap,
		"(*Token).Bool":              method_ptr_Token_Bool,
		"(*Token).Clone":             method_ptr_Token_Clone,
		"(*Token).Kind":              method_ptr_Token_Kind,
		"(*Token).String":            method_ptr_Token_String,
		"(*Value).Canonicalize":      method_ptr_Value_Canonicalize,
		"(*Value).Clone":             method_ptr_Value_Clone,
		"(*Value).Compact":           method_ptr_Value_Compact,
		"(*Value).Format":            method_ptr_Value_Format,
		"(*Value).Indent":            method_ptr_Value_Indent,
		"(*Value).IsValid":           method_ptr_Value_IsValid,
		"(*Value).Kind":              method_ptr_Value_Kind,
		"(*Value).String":            method_ptr_Value_String,
		"(*Value).UnmarshalJSON":     method_ptr_Value_UnmarshalJSON,
		"(Kind).String":              method_Kind_String,
		"(Pointer).AppendToken":      method_Pointer_AppendToken,
		"(Pointer).Contains":         method_Pointer_Contains,
		"(Pointer).IsValid":          method_Pointer_IsValid,
		"(Pointer).LastToken":        method_Pointer_LastToken,
		"(Pointer).Parent":           method_Pointer_Parent,
		"(Pointer).Tokens":           method_Pointer_Tokens,
		"(Token).Bool":               method_Token_Bool,
		"(Token).Clone":              method_Token_Clone,
		"(Token).Kind":               method_Token_Kind,
		"(Token).String":             method_Token_String,
		"(Value).Clone":              method_Value_Clone,
		"(Value).IsValid":            method_Value_IsValid,
		"(Value).Kind":               method_Value_Kind,
		"(Value).String":             method_Value_String,
		"AllowDuplicateNames":        func_AllowDuplicateNames,
		"AllowInvalidUTF8":           func_AllowInvalidUTF8,
		"AppendFloat":                func_AppendFloat,
		"Bool":                       func_Bool,
		"CanonicalizeRawFloats":      func_CanonicalizeRawFloats,
		"CanonicalizeRawInts":        func_CanonicalizeRawInts,
		"EscapeForHTML":              func_EscapeForHTML,
		"EscapeForJS":                func_EscapeForJS,
		"Float":                      func_Float,
		"Float32":                    func_Float32,
		"Int":                        func_Int,
		"Multiline":                  func_Multiline,
		"NewDecoder":                 func_NewDecoder,
		"NewEncoder":                 func_NewEncoder,
		"PreserveRawStrings":         func_PreserveRawStrings,
		"ReorderRawObjects":          func_ReorderRawObjects,
		"SpaceAfterColon":            func_SpaceAfterColon,
		"SpaceAfterComma":            func_SpaceAfterComma,
		"String":                     func_String,
		"Uint":                       func_Uint,
		"WithIndent":                 func_WithIndent,
		"WithIndentPrefix":           func_WithIndentPrefix,
	})
}

func func_AllowDuplicateNames(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AllowDuplicateNames(reg.DirectCallArg[bool](ctx, 0)))
}

func func_AllowInvalidUTF8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AllowInvalidUTF8(reg.DirectCallArg[bool](ctx, 0)))
}

func func_AppendFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendFloat(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Bool(reg.DirectCallArg[bool](ctx, 0)))
}

func func_CanonicalizeRawFloats(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CanonicalizeRawFloats(reg.DirectCallArg[bool](ctx, 0)))
}

func func_CanonicalizeRawInts(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CanonicalizeRawInts(reg.DirectCallArg[bool](ctx, 0)))
}

func method_ptr_Decoder_InputOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).InputOffset(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_Options(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Options(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_PeekKind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).PeekKind(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_Reset(ctx reg.DirectCallContext) {
	(*q.Decoder).Reset(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...)
}

func method_ptr_Decoder_SkipValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).SkipValue(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_StackDepth(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).StackDepth(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_StackPointer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).StackPointer(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_UnreadBuffer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).UnreadBuffer(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Encoder_AvailableBuffer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).AvailableBuffer(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_Options(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Options(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_OutputOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).OutputOffset(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_Reset(ctx reg.DirectCallContext) {
	(*q.Encoder).Reset(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[[]q.Options](ctx, 2)...)
}

func method_ptr_Encoder_StackDepth(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).StackDepth(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_StackPointer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).StackPointer(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_WriteToken(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).WriteToken(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[q.Token](ctx, 1)))
}

func method_ptr_Encoder_WriteValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).WriteValue(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func func_EscapeForHTML(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EscapeForHTML(reg.DirectCallArg[bool](ctx, 0)))
}

func func_EscapeForJS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EscapeForJS(reg.DirectCallArg[bool](ctx, 0)))
}

func func_Float(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float(reg.DirectCallArg[float64](ctx, 0)))
}

func func_Float32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32(reg.DirectCallArg[float32](ctx, 0)))
}

func func_Int(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int(reg.DirectCallArg[int64](ctx, 0)))
}

func method_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Kind.String(reg.DirectCallArg[q.Kind](ctx, 0)))
}

func method_ptr_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Kind).String(reg.DirectCallArg[*q.Kind](ctx, 0)))
}

func func_Multiline(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Multiline(reg.DirectCallArg[bool](ctx, 0)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_Pointer_AppendToken(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.AppendToken(reg.DirectCallArg[q.Pointer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Pointer_AppendToken(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).AppendToken(reg.DirectCallArg[*q.Pointer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Pointer_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.Contains(reg.DirectCallArg[q.Pointer](ctx, 0), reg.DirectCallArg[q.Pointer](ctx, 1)))
}

func method_ptr_Pointer_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).Contains(reg.DirectCallArg[*q.Pointer](ctx, 0), reg.DirectCallArg[q.Pointer](ctx, 1)))
}

func method_Pointer_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.IsValid(reg.DirectCallArg[q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).IsValid(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func method_Pointer_LastToken(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.LastToken(reg.DirectCallArg[q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_LastToken(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).LastToken(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func method_Pointer_Parent(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.Parent(reg.DirectCallArg[q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_Parent(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).Parent(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func method_Pointer_Tokens(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pointer.Tokens(reg.DirectCallArg[q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_Tokens(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).Tokens(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func func_PreserveRawStrings(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PreserveRawStrings(reg.DirectCallArg[bool](ctx, 0)))
}

func func_ReorderRawObjects(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ReorderRawObjects(reg.DirectCallArg[bool](ctx, 0)))
}

func func_SpaceAfterColon(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SpaceAfterColon(reg.DirectCallArg[bool](ctx, 0)))
}

func func_SpaceAfterComma(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SpaceAfterComma(reg.DirectCallArg[bool](ctx, 0)))
}

func func_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.String(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_SyntacticError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntacticError).Error(reg.DirectCallArg[*q.SyntacticError](ctx, 0)))
}

func method_ptr_SyntacticError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntacticError).Unwrap(reg.DirectCallArg[*q.SyntacticError](ctx, 0)))
}

func method_Token_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.Bool(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).Bool(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.Clone(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).Clone(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.Kind(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).Kind(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.String(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).String(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func func_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint(reg.DirectCallArg[uint64](ctx, 0)))
}

func method_ptr_Value_Canonicalize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Canonicalize(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_Value_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Clone(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Clone(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_ptr_Value_Compact(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Compact(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_ptr_Value_Format(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Format(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_ptr_Value_Indent(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Indent(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_Value_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.IsValid(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_ptr_Value_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).IsValid(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Options](ctx, 1)...))
}

func method_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Kind(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Kind(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.String(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).String(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_ptr_Value_UnmarshalJSON(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).UnmarshalJSON(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_WithIndent(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithIndent(reg.DirectCallArg[string](ctx, 0)))
}

func func_WithIndentPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithIndentPrefix(reg.DirectCallArg[string](ctx, 0)))
}

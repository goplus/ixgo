// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package xml

import (
	q "encoding/xml"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("encoding/xml", map[string]reg.DirectCallAdapter{
		"(*CharData).Copy":              method_ptr_CharData_Copy,
		"(*Comment).Copy":               method_ptr_Comment_Copy,
		"(*Decoder).Decode":             method_ptr_Decoder_Decode,
		"(*Decoder).DecodeElement":      method_ptr_Decoder_DecodeElement,
		"(*Decoder).InputOffset":        method_ptr_Decoder_InputOffset,
		"(*Decoder).Skip":               method_ptr_Decoder_Skip,
		"(*Directive).Copy":             method_ptr_Directive_Copy,
		"(*Encoder).Close":              method_ptr_Encoder_Close,
		"(*Encoder).Encode":             method_ptr_Encoder_Encode,
		"(*Encoder).EncodeElement":      method_ptr_Encoder_EncodeElement,
		"(*Encoder).EncodeToken":        method_ptr_Encoder_EncodeToken,
		"(*Encoder).Flush":              method_ptr_Encoder_Flush,
		"(*Encoder).Indent":             method_ptr_Encoder_Indent,
		"(*ProcInst).Copy":              method_ptr_ProcInst_Copy,
		"(*StartElement).Copy":          method_ptr_StartElement_Copy,
		"(*StartElement).End":           method_ptr_StartElement_End,
		"(*SyntaxError).Error":          method_ptr_SyntaxError_Error,
		"(*TagPathError).Error":         method_ptr_TagPathError_Error,
		"(*UnmarshalError).Error":       method_ptr_UnmarshalError_Error,
		"(*UnsupportedTypeError).Error": method_ptr_UnsupportedTypeError_Error,
		"(CharData).Copy":               method_CharData_Copy,
		"(Comment).Copy":                method_Comment_Copy,
		"(Directive).Copy":              method_Directive_Copy,
		"(ProcInst).Copy":               method_ProcInst_Copy,
		"(StartElement).Copy":           method_StartElement_Copy,
		"(StartElement).End":            method_StartElement_End,
		"(UnmarshalError).Error":        method_UnmarshalError_Error,
		"CopyToken":                     func_CopyToken,
		"Escape":                        func_Escape,
		"EscapeText":                    func_EscapeText,
		"NewDecoder":                    func_NewDecoder,
		"NewEncoder":                    func_NewEncoder,
		"NewTokenDecoder":               func_NewTokenDecoder,
		"Unmarshal":                     func_Unmarshal,
	})
}

func method_CharData_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CharData.Copy(reg.DirectCallArg[q.CharData](ctx, 0)))
}

func method_ptr_CharData_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CharData).Copy(reg.DirectCallArg[*q.CharData](ctx, 0)))
}

func method_Comment_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Comment.Copy(reg.DirectCallArg[q.Comment](ctx, 0)))
}

func method_ptr_Comment_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Comment).Copy(reg.DirectCallArg[*q.Comment](ctx, 0)))
}

func func_CopyToken(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CopyToken(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Decoder_Decode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Decode(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Decoder_DecodeElement(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).DecodeElement(reg.DirectCallArg[*q.Decoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[*q.StartElement](ctx, 2)))
}

func method_ptr_Decoder_InputOffset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).InputOffset(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_ptr_Decoder_Skip(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Decoder).Skip(reg.DirectCallArg[*q.Decoder](ctx, 0)))
}

func method_Directive_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Directive.Copy(reg.DirectCallArg[q.Directive](ctx, 0)))
}

func method_ptr_Directive_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Directive).Copy(reg.DirectCallArg[*q.Directive](ctx, 0)))
}

func method_ptr_Encoder_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Close(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Encode(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_Encoder_EncodeElement(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).EncodeElement(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[q.StartElement](ctx, 2)))
}

func method_ptr_Encoder_EncodeToken(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).EncodeToken(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[q.Token](ctx, 1)))
}

func method_ptr_Encoder_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Encoder).Flush(reg.DirectCallArg[*q.Encoder](ctx, 0)))
}

func method_ptr_Encoder_Indent(ctx reg.DirectCallContext) {
	(*q.Encoder).Indent(reg.DirectCallArg[*q.Encoder](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_Escape(ctx reg.DirectCallContext) {
	q.Escape(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func func_EscapeText(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EscapeText(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewDecoder(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewEncoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewEncoder(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_NewTokenDecoder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTokenDecoder(reg.DirectCallArg[q.TokenReader](ctx, 0)))
}

func method_ProcInst_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ProcInst.Copy(reg.DirectCallArg[q.ProcInst](ctx, 0)))
}

func method_ptr_ProcInst_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ProcInst).Copy(reg.DirectCallArg[*q.ProcInst](ctx, 0)))
}

func method_StartElement_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StartElement.Copy(reg.DirectCallArg[q.StartElement](ctx, 0)))
}

func method_ptr_StartElement_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StartElement).Copy(reg.DirectCallArg[*q.StartElement](ctx, 0)))
}

func method_StartElement_End(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StartElement.End(reg.DirectCallArg[q.StartElement](ctx, 0)))
}

func method_ptr_StartElement_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StartElement).End(reg.DirectCallArg[*q.StartElement](ctx, 0)))
}

func method_ptr_SyntaxError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntaxError).Error(reg.DirectCallArg[*q.SyntaxError](ctx, 0)))
}

func method_ptr_TagPathError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TagPathError).Error(reg.DirectCallArg[*q.TagPathError](ctx, 0)))
}

func func_Unmarshal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unmarshal(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_UnmarshalError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnmarshalError.Error(reg.DirectCallArg[q.UnmarshalError](ctx, 0)))
}

func method_ptr_UnmarshalError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnmarshalError).Error(reg.DirectCallArg[*q.UnmarshalError](ctx, 0)))
}

func method_ptr_UnsupportedTypeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnsupportedTypeError).Error(reg.DirectCallArg[*q.UnsupportedTypeError](ctx, 0)))
}

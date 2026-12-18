// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package multipart

import (
	q "mime/multipart"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("mime/multipart", map[string]reg.DirectCallAdapter{
		"(*Form).RemoveAll":             method_ptr_Form_RemoveAll,
		"(*Part).Close":                 method_ptr_Part_Close,
		"(*Part).FileName":              method_ptr_Part_FileName,
		"(*Part).FormName":              method_ptr_Part_FormName,
		"(*Writer).Boundary":            method_ptr_Writer_Boundary,
		"(*Writer).Close":               method_ptr_Writer_Close,
		"(*Writer).FormDataContentType": method_ptr_Writer_FormDataContentType,
		"(*Writer).SetBoundary":         method_ptr_Writer_SetBoundary,
		"(*Writer).WriteField":          method_ptr_Writer_WriteField,
		"FileContentDisposition":        func_FileContentDisposition,
		"NewReader":                     func_NewReader,
		"NewWriter":                     func_NewWriter,
	})
}

func func_FileContentDisposition(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileContentDisposition(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Form_RemoveAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Form).RemoveAll(reg.DirectCallArg[*q.Form](ctx, 0)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_ptr_Part_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Part).Close(reg.DirectCallArg[*q.Part](ctx, 0)))
}

func method_ptr_Part_FileName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Part).FileName(reg.DirectCallArg[*q.Part](ctx, 0)))
}

func method_ptr_Part_FormName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Part).FormName(reg.DirectCallArg[*q.Part](ctx, 0)))
}

func method_ptr_Writer_Boundary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Boundary(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_FormDataContentType(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).FormDataContentType(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_SetBoundary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).SetBoundary(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_WriteField(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).WriteField(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

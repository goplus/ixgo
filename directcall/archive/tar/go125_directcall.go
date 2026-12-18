// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package tar

import (
	q "archive/tar"

	"github.com/goplus/ixgo/reg"
	io "io"
	fs "io/fs"
)

func init() {
	reg.RegisterDirectCalls("archive/tar", map[string]reg.DirectCallAdapter{
		"(*Format).String":      method_ptr_Format_String,
		"(*Header).FileInfo":    method_ptr_Header_FileInfo,
		"(*Writer).AddFS":       method_ptr_Writer_AddFS,
		"(*Writer).Close":       method_ptr_Writer_Close,
		"(*Writer).Flush":       method_ptr_Writer_Flush,
		"(*Writer).WriteHeader": method_ptr_Writer_WriteHeader,
		"(Format).String":       method_Format_String,
		"NewReader":             func_NewReader,
		"NewWriter":             func_NewWriter,
	})
}

func method_Format_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Format.String(reg.DirectCallArg[q.Format](ctx, 0)))
}

func method_ptr_Format_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Format).String(reg.DirectCallArg[*q.Format](ctx, 0)))
}

func method_ptr_Header_FileInfo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Header).FileInfo(reg.DirectCallArg[*q.Header](ctx, 0)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_ptr_Writer_AddFS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).AddFS(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[fs.FS](ctx, 1)))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_WriteHeader(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).WriteHeader(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[*q.Header](ctx, 1)))
}

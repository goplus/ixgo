// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package zip

import (
	q "archive/zip"

	"github.com/goplus/ixgo/reg"
	io "io"
	fs "io/fs"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("archive/zip", map[string]reg.DirectCallAdapter{
		"(*FileHeader).FileInfo":         method_ptr_FileHeader_FileInfo,
		"(*FileHeader).ModTime":          method_ptr_FileHeader_ModTime,
		"(*FileHeader).Mode":             method_ptr_FileHeader_Mode,
		"(*FileHeader).SetModTime":       method_ptr_FileHeader_SetModTime,
		"(*FileHeader).SetMode":          method_ptr_FileHeader_SetMode,
		"(*ReadCloser).Close":            method_ptr_ReadCloser_Close,
		"(*Reader).RegisterDecompressor": method_ptr_Reader_RegisterDecompressor,
		"(*Writer).AddFS":                method_ptr_Writer_AddFS,
		"(*Writer).Close":                method_ptr_Writer_Close,
		"(*Writer).Copy":                 method_ptr_Writer_Copy,
		"(*Writer).Flush":                method_ptr_Writer_Flush,
		"(*Writer).RegisterCompressor":   method_ptr_Writer_RegisterCompressor,
		"(*Writer).SetComment":           method_ptr_Writer_SetComment,
		"(*Writer).SetOffset":            method_ptr_Writer_SetOffset,
		"NewWriter":                      func_NewWriter,
		"RegisterCompressor":             func_RegisterCompressor,
		"RegisterDecompressor":           func_RegisterDecompressor,
	})
}

func method_ptr_FileHeader_FileInfo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileHeader).FileInfo(reg.DirectCallArg[*q.FileHeader](ctx, 0)))
}

func method_ptr_FileHeader_ModTime(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileHeader).ModTime(reg.DirectCallArg[*q.FileHeader](ctx, 0)))
}

func method_ptr_FileHeader_Mode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileHeader).Mode(reg.DirectCallArg[*q.FileHeader](ctx, 0)))
}

func method_ptr_FileHeader_SetModTime(ctx reg.DirectCallContext) {
	(*q.FileHeader).SetModTime(reg.DirectCallArg[*q.FileHeader](ctx, 0), reg.DirectCallArg[time.Time](ctx, 1))
}

func method_ptr_FileHeader_SetMode(ctx reg.DirectCallContext) {
	(*q.FileHeader).SetMode(reg.DirectCallArg[*q.FileHeader](ctx, 0), reg.DirectCallArg[fs.FileMode](ctx, 1))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func method_ptr_ReadCloser_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ReadCloser).Close(reg.DirectCallArg[*q.ReadCloser](ctx, 0)))
}

func method_ptr_Reader_RegisterDecompressor(ctx reg.DirectCallContext) {
	(*q.Reader).RegisterDecompressor(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[uint16](ctx, 1), reg.DirectCallArg[q.Decompressor](ctx, 2))
}

func func_RegisterCompressor(ctx reg.DirectCallContext) {
	q.RegisterCompressor(reg.DirectCallArg[uint16](ctx, 0), reg.DirectCallArg[q.Compressor](ctx, 1))
}

func func_RegisterDecompressor(ctx reg.DirectCallContext) {
	q.RegisterDecompressor(reg.DirectCallArg[uint16](ctx, 0), reg.DirectCallArg[q.Decompressor](ctx, 1))
}

func method_ptr_Writer_AddFS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).AddFS(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[fs.FS](ctx, 1)))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Copy(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[*q.File](ctx, 1)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_RegisterCompressor(ctx reg.DirectCallContext) {
	(*q.Writer).RegisterCompressor(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[uint16](ctx, 1), reg.DirectCallArg[q.Compressor](ctx, 2))
}

func method_ptr_Writer_SetComment(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).SetComment(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_SetOffset(ctx reg.DirectCallContext) {
	(*q.Writer).SetOffset(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

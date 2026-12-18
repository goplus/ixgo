// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package fs

import (
	q "io/fs"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("io/fs", map[string]reg.DirectCallAdapter{
		"(*FileMode).IsDir":     method_ptr_FileMode_IsDir,
		"(*FileMode).IsRegular": method_ptr_FileMode_IsRegular,
		"(*FileMode).Perm":      method_ptr_FileMode_Perm,
		"(*FileMode).String":    method_ptr_FileMode_String,
		"(*FileMode).Type":      method_ptr_FileMode_Type,
		"(*PathError).Error":    method_ptr_PathError_Error,
		"(*PathError).Timeout":  method_ptr_PathError_Timeout,
		"(*PathError).Unwrap":   method_ptr_PathError_Unwrap,
		"(FileMode).IsDir":      method_FileMode_IsDir,
		"(FileMode).IsRegular":  method_FileMode_IsRegular,
		"(FileMode).Perm":       method_FileMode_Perm,
		"(FileMode).String":     method_FileMode_String,
		"(FileMode).Type":       method_FileMode_Type,
		"FileInfoToDirEntry":    func_FileInfoToDirEntry,
		"FormatDirEntry":        func_FormatDirEntry,
		"FormatFileInfo":        func_FormatFileInfo,
		"ValidPath":             func_ValidPath,
		"WalkDir":               func_WalkDir,
	})
}

func func_FileInfoToDirEntry(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileInfoToDirEntry(reg.DirectCallArg[q.FileInfo](ctx, 0)))
}

func method_FileMode_IsDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileMode.IsDir(reg.DirectCallArg[q.FileMode](ctx, 0)))
}

func method_ptr_FileMode_IsDir(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileMode).IsDir(reg.DirectCallArg[*q.FileMode](ctx, 0)))
}

func method_FileMode_IsRegular(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileMode.IsRegular(reg.DirectCallArg[q.FileMode](ctx, 0)))
}

func method_ptr_FileMode_IsRegular(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileMode).IsRegular(reg.DirectCallArg[*q.FileMode](ctx, 0)))
}

func method_FileMode_Perm(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileMode.Perm(reg.DirectCallArg[q.FileMode](ctx, 0)))
}

func method_ptr_FileMode_Perm(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileMode).Perm(reg.DirectCallArg[*q.FileMode](ctx, 0)))
}

func method_FileMode_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileMode.String(reg.DirectCallArg[q.FileMode](ctx, 0)))
}

func method_ptr_FileMode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileMode).String(reg.DirectCallArg[*q.FileMode](ctx, 0)))
}

func method_FileMode_Type(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileMode.Type(reg.DirectCallArg[q.FileMode](ctx, 0)))
}

func method_ptr_FileMode_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileMode).Type(reg.DirectCallArg[*q.FileMode](ctx, 0)))
}

func func_FormatDirEntry(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatDirEntry(reg.DirectCallArg[q.DirEntry](ctx, 0)))
}

func func_FormatFileInfo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FormatFileInfo(reg.DirectCallArg[q.FileInfo](ctx, 0)))
}

func method_ptr_PathError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PathError).Error(reg.DirectCallArg[*q.PathError](ctx, 0)))
}

func method_ptr_PathError_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PathError).Timeout(reg.DirectCallArg[*q.PathError](ctx, 0)))
}

func method_ptr_PathError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PathError).Unwrap(reg.DirectCallArg[*q.PathError](ctx, 0)))
}

func func_ValidPath(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ValidPath(reg.DirectCallArg[string](ctx, 0)))
}

func func_WalkDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WalkDir(reg.DirectCallArg[q.FS](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.WalkDirFunc](ctx, 2)))
}

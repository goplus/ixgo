// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package filepath

import (
	q "path/filepath"

	"github.com/goplus/ixgo/reg"
	fs "io/fs"
)

func init() {
	reg.RegisterDirectCalls("path/filepath", map[string]reg.DirectCallAdapter{
		"Base":       func_Base,
		"Clean":      func_Clean,
		"Dir":        func_Dir,
		"Ext":        func_Ext,
		"FromSlash":  func_FromSlash,
		"HasPrefix":  func_HasPrefix,
		"IsAbs":      func_IsAbs,
		"IsLocal":    func_IsLocal,
		"Join":       func_Join,
		"SplitList":  func_SplitList,
		"ToSlash":    func_ToSlash,
		"VolumeName": func_VolumeName,
		"Walk":       func_Walk,
		"WalkDir":    func_WalkDir,
	})
}

func func_Base(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Base(reg.DirectCallArg[string](ctx, 0)))
}

func func_Clean(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Clean(reg.DirectCallArg[string](ctx, 0)))
}

func func_Dir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Dir(reg.DirectCallArg[string](ctx, 0)))
}

func func_Ext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ext(reg.DirectCallArg[string](ctx, 0)))
}

func func_FromSlash(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FromSlash(reg.DirectCallArg[string](ctx, 0)))
}

func func_HasPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasPrefix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_IsAbs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsAbs(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsLocal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsLocal(reg.DirectCallArg[string](ctx, 0)))
}

func func_Join(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Join(reg.DirectCallArg[[]string](ctx, 0)...))
}

func func_SplitList(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitList(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToSlash(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToSlash(reg.DirectCallArg[string](ctx, 0)))
}

func func_VolumeName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VolumeName(reg.DirectCallArg[string](ctx, 0)))
}

func func_Walk(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Walk(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.WalkFunc](ctx, 1)))
}

func func_WalkDir(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WalkDir(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[fs.WalkDirFunc](ctx, 1)))
}

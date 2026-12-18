// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package constraint

import (
	q "go/build/constraint"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("go/build/constraint", map[string]reg.DirectCallAdapter{
		"(*AndExpr).Eval":      method_ptr_AndExpr_Eval,
		"(*AndExpr).String":    method_ptr_AndExpr_String,
		"(*NotExpr).Eval":      method_ptr_NotExpr_Eval,
		"(*NotExpr).String":    method_ptr_NotExpr_String,
		"(*OrExpr).Eval":       method_ptr_OrExpr_Eval,
		"(*OrExpr).String":     method_ptr_OrExpr_String,
		"(*SyntaxError).Error": method_ptr_SyntaxError_Error,
		"(*TagExpr).Eval":      method_ptr_TagExpr_Eval,
		"(*TagExpr).String":    method_ptr_TagExpr_String,
		"GoVersion":            func_GoVersion,
		"IsGoBuild":            func_IsGoBuild,
		"IsPlusBuild":          func_IsPlusBuild,
	})
}

func method_ptr_AndExpr_Eval(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AndExpr).Eval(reg.DirectCallArg[*q.AndExpr](ctx, 0), reg.DirectCallArg[func(tag string) bool](ctx, 1)))
}

func method_ptr_AndExpr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AndExpr).String(reg.DirectCallArg[*q.AndExpr](ctx, 0)))
}

func func_GoVersion(ctx reg.DirectCallContext) {
	ctx.SetResult(q.GoVersion(reg.DirectCallArg[q.Expr](ctx, 0)))
}

func func_IsGoBuild(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsGoBuild(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsPlusBuild(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsPlusBuild(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_NotExpr_Eval(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NotExpr).Eval(reg.DirectCallArg[*q.NotExpr](ctx, 0), reg.DirectCallArg[func(tag string) bool](ctx, 1)))
}

func method_ptr_NotExpr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.NotExpr).String(reg.DirectCallArg[*q.NotExpr](ctx, 0)))
}

func method_ptr_OrExpr_Eval(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OrExpr).Eval(reg.DirectCallArg[*q.OrExpr](ctx, 0), reg.DirectCallArg[func(tag string) bool](ctx, 1)))
}

func method_ptr_OrExpr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.OrExpr).String(reg.DirectCallArg[*q.OrExpr](ctx, 0)))
}

func method_ptr_SyntaxError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SyntaxError).Error(reg.DirectCallArg[*q.SyntaxError](ctx, 0)))
}

func method_ptr_TagExpr_Eval(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TagExpr).Eval(reg.DirectCallArg[*q.TagExpr](ctx, 0), reg.DirectCallArg[func(tag string) bool](ctx, 1)))
}

func method_ptr_TagExpr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TagExpr).String(reg.DirectCallArg[*q.TagExpr](ctx, 0)))
}

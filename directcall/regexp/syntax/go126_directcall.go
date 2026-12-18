// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package syntax

import (
	q "regexp/syntax"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("regexp/syntax", map[string]reg.DirectCallAdapter{
		"(*Error).Error":          method_ptr_Error_Error,
		"(*ErrorCode).String":     method_ptr_ErrorCode_String,
		"(*Inst).MatchEmptyWidth": method_ptr_Inst_MatchEmptyWidth,
		"(*Inst).MatchRune":       method_ptr_Inst_MatchRune,
		"(*Inst).MatchRunePos":    method_ptr_Inst_MatchRunePos,
		"(*Inst).String":          method_ptr_Inst_String,
		"(*InstOp).String":        method_ptr_InstOp_String,
		"(*Op).String":            method_ptr_Op_String,
		"(*Prog).StartCond":       method_ptr_Prog_StartCond,
		"(*Prog).String":          method_ptr_Prog_String,
		"(*Regexp).CapNames":      method_ptr_Regexp_CapNames,
		"(*Regexp).Equal":         method_ptr_Regexp_Equal,
		"(*Regexp).MaxCap":        method_ptr_Regexp_MaxCap,
		"(*Regexp).Simplify":      method_ptr_Regexp_Simplify,
		"(*Regexp).String":        method_ptr_Regexp_String,
		"(ErrorCode).String":      method_ErrorCode_String,
		"(InstOp).String":         method_InstOp_String,
		"(Op).String":             method_Op_String,
		"EmptyOpContext":          func_EmptyOpContext,
		"IsWordChar":              func_IsWordChar,
	})
}

func func_EmptyOpContext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EmptyOpContext(reg.DirectCallArg[rune](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ErrorCode_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrorCode.String(reg.DirectCallArg[q.ErrorCode](ctx, 0)))
}

func method_ptr_ErrorCode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrorCode).String(reg.DirectCallArg[*q.ErrorCode](ctx, 0)))
}

func method_ptr_Inst_MatchEmptyWidth(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Inst).MatchEmptyWidth(reg.DirectCallArg[*q.Inst](ctx, 0), reg.DirectCallArg[rune](ctx, 1), reg.DirectCallArg[rune](ctx, 2)))
}

func method_ptr_Inst_MatchRune(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Inst).MatchRune(reg.DirectCallArg[*q.Inst](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_Inst_MatchRunePos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Inst).MatchRunePos(reg.DirectCallArg[*q.Inst](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func method_ptr_Inst_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Inst).String(reg.DirectCallArg[*q.Inst](ctx, 0)))
}

func method_InstOp_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InstOp.String(reg.DirectCallArg[q.InstOp](ctx, 0)))
}

func method_ptr_InstOp_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InstOp).String(reg.DirectCallArg[*q.InstOp](ctx, 0)))
}

func func_IsWordChar(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsWordChar(reg.DirectCallArg[rune](ctx, 0)))
}

func method_Op_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Op.String(reg.DirectCallArg[q.Op](ctx, 0)))
}

func method_ptr_Op_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Op).String(reg.DirectCallArg[*q.Op](ctx, 0)))
}

func method_ptr_Prog_StartCond(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prog).StartCond(reg.DirectCallArg[*q.Prog](ctx, 0)))
}

func method_ptr_Prog_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Prog).String(reg.DirectCallArg[*q.Prog](ctx, 0)))
}

func method_ptr_Regexp_CapNames(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).CapNames(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Equal(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[*q.Regexp](ctx, 1)))
}

func method_ptr_Regexp_MaxCap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).MaxCap(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_Simplify(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Simplify(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).String(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package gosym

import (
	q "debug/gosym"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("debug/gosym", map[string]reg.DirectCallAdapter{
		"(*DecodingError).Error":    method_ptr_DecodingError_Error,
		"(*LineTable).LineToPC":     method_ptr_LineTable_LineToPC,
		"(*LineTable).PCToLine":     method_ptr_LineTable_PCToLine,
		"(*Sym).BaseName":           method_ptr_Sym_BaseName,
		"(*Sym).PackageName":        method_ptr_Sym_PackageName,
		"(*Sym).ReceiverName":       method_ptr_Sym_ReceiverName,
		"(*Sym).Static":             method_ptr_Sym_Static,
		"(*Table).LookupFunc":       method_ptr_Table_LookupFunc,
		"(*Table).LookupSym":        method_ptr_Table_LookupSym,
		"(*Table).PCToFunc":         method_ptr_Table_PCToFunc,
		"(*Table).SymByAddr":        method_ptr_Table_SymByAddr,
		"(*UnknownFileError).Error": method_ptr_UnknownFileError_Error,
		"(*UnknownLineError).Error": method_ptr_UnknownLineError_Error,
		"(UnknownFileError).Error":  method_UnknownFileError_Error,
		"NewLineTable":              func_NewLineTable,
	})
}

func method_ptr_DecodingError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecodingError).Error(reg.DirectCallArg[*q.DecodingError](ctx, 0)))
}

func method_ptr_LineTable_LineToPC(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineTable).LineToPC(reg.DirectCallArg[*q.LineTable](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[uint64](ctx, 2)))
}

func method_ptr_LineTable_PCToLine(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineTable).PCToLine(reg.DirectCallArg[*q.LineTable](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_NewLineTable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewLineTable(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Sym_BaseName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Sym).BaseName(reg.DirectCallArg[*q.Sym](ctx, 0)))
}

func method_ptr_Sym_PackageName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Sym).PackageName(reg.DirectCallArg[*q.Sym](ctx, 0)))
}

func method_ptr_Sym_ReceiverName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Sym).ReceiverName(reg.DirectCallArg[*q.Sym](ctx, 0)))
}

func method_ptr_Sym_Static(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Sym).Static(reg.DirectCallArg[*q.Sym](ctx, 0)))
}

func method_ptr_Table_LookupFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Table).LookupFunc(reg.DirectCallArg[*q.Table](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Table_LookupSym(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Table).LookupSym(reg.DirectCallArg[*q.Table](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Table_PCToFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Table).PCToFunc(reg.DirectCallArg[*q.Table](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Table_SymByAddr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Table).SymByAddr(reg.DirectCallArg[*q.Table](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_UnknownFileError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UnknownFileError.Error(reg.DirectCallArg[q.UnknownFileError](ctx, 0)))
}

func method_ptr_UnknownFileError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownFileError).Error(reg.DirectCallArg[*q.UnknownFileError](ctx, 0)))
}

func method_ptr_UnknownLineError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnknownLineError).Error(reg.DirectCallArg[*q.UnknownLineError](ctx, 0)))
}

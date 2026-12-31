// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package scanner

import (
	q "go/scanner"

	"github.com/goplus/ixgo/reg"
	token "go/token"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("go/scanner", map[string]reg.DirectCallAdapter{
		"(*Error).Error":               method_ptr_Error_Error,
		"(*ErrorList).Add":             method_ptr_ErrorList_Add,
		"(*ErrorList).Err":             method_ptr_ErrorList_Err,
		"(*ErrorList).Error":           method_ptr_ErrorList_Error,
		"(*ErrorList).Len":             method_ptr_ErrorList_Len,
		"(*ErrorList).Less":            method_ptr_ErrorList_Less,
		"(*ErrorList).RemoveMultiples": method_ptr_ErrorList_RemoveMultiples,
		"(*ErrorList).Reset":           method_ptr_ErrorList_Reset,
		"(*ErrorList).Sort":            method_ptr_ErrorList_Sort,
		"(*ErrorList).Swap":            method_ptr_ErrorList_Swap,
		"(*Scanner).End":               method_ptr_Scanner_End,
		"(*Scanner).Init":              method_ptr_Scanner_Init,
		"(Error).Error":                method_Error_Error,
		"(ErrorList).Err":              method_ErrorList_Err,
		"(ErrorList).Error":            method_ErrorList_Error,
		"(ErrorList).Len":              method_ErrorList_Len,
		"(ErrorList).Less":             method_ErrorList_Less,
		"(ErrorList).Sort":             method_ErrorList_Sort,
		"(ErrorList).Swap":             method_ErrorList_Swap,
		"PrintError":                   func_PrintError,
	})
}

func method_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Error.Error(reg.DirectCallArg[q.Error](ctx, 0)))
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_ErrorList_Add(ctx reg.DirectCallContext) {
	(*q.ErrorList).Add(reg.DirectCallArg[*q.ErrorList](ctx, 0), reg.DirectCallArg[token.Position](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ErrorList_Err(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrorList.Err(reg.DirectCallArg[q.ErrorList](ctx, 0)))
}

func method_ptr_ErrorList_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrorList).Err(reg.DirectCallArg[*q.ErrorList](ctx, 0)))
}

func method_ErrorList_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrorList.Error(reg.DirectCallArg[q.ErrorList](ctx, 0)))
}

func method_ptr_ErrorList_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrorList).Error(reg.DirectCallArg[*q.ErrorList](ctx, 0)))
}

func method_ErrorList_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrorList.Len(reg.DirectCallArg[q.ErrorList](ctx, 0)))
}

func method_ptr_ErrorList_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrorList).Len(reg.DirectCallArg[*q.ErrorList](ctx, 0)))
}

func method_ErrorList_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrorList.Less(reg.DirectCallArg[q.ErrorList](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_ErrorList_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrorList).Less(reg.DirectCallArg[*q.ErrorList](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_ErrorList_RemoveMultiples(ctx reg.DirectCallContext) {
	(*q.ErrorList).RemoveMultiples(reg.DirectCallArg[*q.ErrorList](ctx, 0))
}

func method_ptr_ErrorList_Reset(ctx reg.DirectCallContext) {
	(*q.ErrorList).Reset(reg.DirectCallArg[*q.ErrorList](ctx, 0))
}

func method_ErrorList_Sort(ctx reg.DirectCallContext) {
	q.ErrorList.Sort(reg.DirectCallArg[q.ErrorList](ctx, 0))
}

func method_ptr_ErrorList_Sort(ctx reg.DirectCallContext) {
	(*q.ErrorList).Sort(reg.DirectCallArg[*q.ErrorList](ctx, 0))
}

func method_ErrorList_Swap(ctx reg.DirectCallContext) {
	q.ErrorList.Swap(reg.DirectCallArg[q.ErrorList](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_ErrorList_Swap(ctx reg.DirectCallContext) {
	(*q.ErrorList).Swap(reg.DirectCallArg[*q.ErrorList](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func func_PrintError(ctx reg.DirectCallContext) {
	q.PrintError(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[error](ctx, 1))
}

func method_ptr_Scanner_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).End(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Init(ctx reg.DirectCallContext) {
	(*q.Scanner).Init(reg.DirectCallArg[*q.Scanner](ctx, 0), reg.DirectCallArg[*token.File](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[q.ErrorHandler](ctx, 3), reg.DirectCallArg[q.Mode](ctx, 4))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package list

import (
	q "container/list"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("container/list", map[string]reg.DirectCallAdapter{
		"(*Element).Next":       method_ptr_Element_Next,
		"(*Element).Prev":       method_ptr_Element_Prev,
		"(*List).Back":          method_ptr_List_Back,
		"(*List).Front":         method_ptr_List_Front,
		"(*List).Init":          method_ptr_List_Init,
		"(*List).InsertAfter":   method_ptr_List_InsertAfter,
		"(*List).InsertBefore":  method_ptr_List_InsertBefore,
		"(*List).Len":           method_ptr_List_Len,
		"(*List).MoveAfter":     method_ptr_List_MoveAfter,
		"(*List).MoveBefore":    method_ptr_List_MoveBefore,
		"(*List).MoveToBack":    method_ptr_List_MoveToBack,
		"(*List).MoveToFront":   method_ptr_List_MoveToFront,
		"(*List).PushBack":      method_ptr_List_PushBack,
		"(*List).PushBackList":  method_ptr_List_PushBackList,
		"(*List).PushFront":     method_ptr_List_PushFront,
		"(*List).PushFrontList": method_ptr_List_PushFrontList,
		"(*List).Remove":        method_ptr_List_Remove,
		"New":                   func_New,
	})
}

func method_ptr_Element_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Element).Next(reg.DirectCallArg[*q.Element](ctx, 0)))
}

func method_ptr_Element_Prev(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Element).Prev(reg.DirectCallArg[*q.Element](ctx, 0)))
}

func method_ptr_List_Back(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).Back(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_List_Front(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).Front(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_List_Init(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).Init(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_List_InsertAfter(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).InsertAfter(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[*q.Element](ctx, 2)))
}

func method_ptr_List_InsertBefore(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).InsertBefore(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[*q.Element](ctx, 2)))
}

func method_ptr_List_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).Len(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_List_MoveAfter(ctx reg.DirectCallContext) {
	(*q.List).MoveAfter(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.Element](ctx, 1), reg.DirectCallArg[*q.Element](ctx, 2))
}

func method_ptr_List_MoveBefore(ctx reg.DirectCallContext) {
	(*q.List).MoveBefore(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.Element](ctx, 1), reg.DirectCallArg[*q.Element](ctx, 2))
}

func method_ptr_List_MoveToBack(ctx reg.DirectCallContext) {
	(*q.List).MoveToBack(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.Element](ctx, 1))
}

func method_ptr_List_MoveToFront(ctx reg.DirectCallContext) {
	(*q.List).MoveToFront(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.Element](ctx, 1))
}

func method_ptr_List_PushBack(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).PushBack(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_List_PushBackList(ctx reg.DirectCallContext) {
	(*q.List).PushBackList(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.List](ctx, 1))
}

func method_ptr_List_PushFront(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).PushFront(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_List_PushFrontList(ctx reg.DirectCallContext) {
	(*q.List).PushFrontList(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.List](ctx, 1))
}

func method_ptr_List_Remove(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).Remove(reg.DirectCallArg[*q.List](ctx, 0), reg.DirectCallArg[*q.Element](ctx, 1)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New())
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package pprof

import (
	q "runtime/pprof"

	context "context"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("runtime/pprof", map[string]reg.DirectCallAdapter{
		"(*Profile).Add":     method_ptr_Profile_Add,
		"(*Profile).Count":   method_ptr_Profile_Count,
		"(*Profile).Name":    method_ptr_Profile_Name,
		"(*Profile).Remove":  method_ptr_Profile_Remove,
		"(*Profile).WriteTo": method_ptr_Profile_WriteTo,
		"Do":                 func_Do,
		"ForLabels":          func_ForLabels,
		"Labels":             func_Labels,
		"Lookup":             func_Lookup,
		"NewProfile":         func_NewProfile,
		"Profiles":           func_Profiles,
		"SetGoroutineLabels": func_SetGoroutineLabels,
		"StartCPUProfile":    func_StartCPUProfile,
		"StopCPUProfile":     func_StopCPUProfile,
		"WithLabels":         func_WithLabels,
		"WriteHeapProfile":   func_WriteHeapProfile,
	})
}

func func_Do(ctx reg.DirectCallContext) {
	q.Do(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[q.LabelSet](ctx, 1), reg.DirectCallArg[func(context.Context)](ctx, 2))
}

func func_ForLabels(ctx reg.DirectCallContext) {
	q.ForLabels(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[func(key string, value string) bool](ctx, 1))
}

func func_Labels(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Labels(reg.DirectCallArg[[]string](ctx, 0)...))
}

func func_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lookup(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewProfile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewProfile(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Profile_Add(ctx reg.DirectCallContext) {
	(*q.Profile).Add(reg.DirectCallArg[*q.Profile](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_Profile_Count(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Profile).Count(reg.DirectCallArg[*q.Profile](ctx, 0)))
}

func method_ptr_Profile_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Profile).Name(reg.DirectCallArg[*q.Profile](ctx, 0)))
}

func method_ptr_Profile_Remove(ctx reg.DirectCallContext) {
	(*q.Profile).Remove(reg.DirectCallArg[*q.Profile](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_Profile_WriteTo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Profile).WriteTo(reg.DirectCallArg[*q.Profile](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_Profiles(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Profiles())
}

func func_SetGoroutineLabels(ctx reg.DirectCallContext) {
	q.SetGoroutineLabels(reg.DirectCallArg[context.Context](ctx, 0))
}

func func_StartCPUProfile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StartCPUProfile(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_StopCPUProfile(ctx reg.DirectCallContext) {
	q.StopCPUProfile()
}

func func_WithLabels(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WithLabels(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[q.LabelSet](ctx, 1)))
}

func func_WriteHeapProfile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.WriteHeapProfile(reg.DirectCallArg[io.Writer](ctx, 0)))
}

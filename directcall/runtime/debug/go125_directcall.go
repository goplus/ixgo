// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package debug

import (
	q "runtime/debug"

	"github.com/goplus/ixgo/reg"
	os "os"
)

func init() {
	reg.RegisterDirectCalls("runtime/debug", map[string]reg.DirectCallAdapter{
		"(*BuildInfo).String": method_ptr_BuildInfo_String,
		"FreeOSMemory":        func_FreeOSMemory,
		"PrintStack":          func_PrintStack,
		"ReadGCStats":         func_ReadGCStats,
		"SetCrashOutput":      func_SetCrashOutput,
		"SetGCPercent":        func_SetGCPercent,
		"SetMaxStack":         func_SetMaxStack,
		"SetMaxThreads":       func_SetMaxThreads,
		"SetMemoryLimit":      func_SetMemoryLimit,
		"SetPanicOnFault":     func_SetPanicOnFault,
		"SetTraceback":        func_SetTraceback,
		"Stack":               func_Stack,
		"WriteHeapDump":       func_WriteHeapDump,
	})
}

func method_ptr_BuildInfo_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BuildInfo).String(reg.DirectCallArg[*q.BuildInfo](ctx, 0)))
}

func func_FreeOSMemory(ctx reg.DirectCallContext) {
	q.FreeOSMemory()
}

func func_PrintStack(ctx reg.DirectCallContext) {
	q.PrintStack()
}

func func_ReadGCStats(ctx reg.DirectCallContext) {
	q.ReadGCStats(reg.DirectCallArg[*q.GCStats](ctx, 0))
}

func func_SetCrashOutput(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetCrashOutput(reg.DirectCallArg[*os.File](ctx, 0), reg.DirectCallArg[q.CrashOptions](ctx, 1)))
}

func func_SetGCPercent(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetGCPercent(reg.DirectCallArg[int](ctx, 0)))
}

func func_SetMaxStack(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetMaxStack(reg.DirectCallArg[int](ctx, 0)))
}

func func_SetMaxThreads(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetMaxThreads(reg.DirectCallArg[int](ctx, 0)))
}

func func_SetMemoryLimit(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetMemoryLimit(reg.DirectCallArg[int64](ctx, 0)))
}

func func_SetPanicOnFault(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetPanicOnFault(reg.DirectCallArg[bool](ctx, 0)))
}

func func_SetTraceback(ctx reg.DirectCallContext) {
	q.SetTraceback(reg.DirectCallArg[string](ctx, 0))
}

func func_Stack(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Stack())
}

func func_WriteHeapDump(ctx reg.DirectCallContext) {
	q.WriteHeapDump(reg.DirectCallArg[uintptr](ctx, 0))
}

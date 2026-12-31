// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package runtime

import (
	q "runtime"

	"github.com/goplus/ixgo/reg"
	unsafe "unsafe"
)

func init() {
	reg.RegisterDirectCalls("runtime", map[string]reg.DirectCallAdapter{
		"(*Cleanup).Stop":                    method_ptr_Cleanup_Stop,
		"(*Func).Entry":                      method_ptr_Func_Entry,
		"(*Func).Name":                       method_ptr_Func_Name,
		"(*MemProfileRecord).InUseBytes":     method_ptr_MemProfileRecord_InUseBytes,
		"(*MemProfileRecord).InUseObjects":   method_ptr_MemProfileRecord_InUseObjects,
		"(*MemProfileRecord).Stack":          method_ptr_MemProfileRecord_Stack,
		"(*PanicNilError).Error":             method_ptr_PanicNilError_Error,
		"(*PanicNilError).RuntimeError":      method_ptr_PanicNilError_RuntimeError,
		"(*Pinner).Pin":                      method_ptr_Pinner_Pin,
		"(*Pinner).Unpin":                    method_ptr_Pinner_Unpin,
		"(*StackRecord).Stack":               method_ptr_StackRecord_Stack,
		"(*TypeAssertionError).Error":        method_ptr_TypeAssertionError_Error,
		"(*TypeAssertionError).RuntimeError": method_ptr_TypeAssertionError_RuntimeError,
		"(Cleanup).Stop":                     method_Cleanup_Stop,
		"Breakpoint":                         func_Breakpoint,
		"CPUProfile":                         func_CPUProfile,
		"Callers":                            func_Callers,
		"CallersFrames":                      func_CallersFrames,
		"FuncForPC":                          func_FuncForPC,
		"GC":                                 func_GC,
		"GOMAXPROCS":                         func_GOMAXPROCS,
		"GOROOT":                             func_GOROOT,
		"Goexit":                             func_Goexit,
		"Gosched":                            func_Gosched,
		"KeepAlive":                          func_KeepAlive,
		"LockOSThread":                       func_LockOSThread,
		"NumCPU":                             func_NumCPU,
		"NumCgoCall":                         func_NumCgoCall,
		"NumGoroutine":                       func_NumGoroutine,
		"ReadMemStats":                       func_ReadMemStats,
		"ReadTrace":                          func_ReadTrace,
		"SetBlockProfileRate":                func_SetBlockProfileRate,
		"SetCPUProfileRate":                  func_SetCPUProfileRate,
		"SetCgoTraceback":                    func_SetCgoTraceback,
		"SetDefaultGOMAXPROCS":               func_SetDefaultGOMAXPROCS,
		"SetFinalizer":                       func_SetFinalizer,
		"SetMutexProfileFraction":            func_SetMutexProfileFraction,
		"Stack":                              func_Stack,
		"StartTrace":                         func_StartTrace,
		"StopTrace":                          func_StopTrace,
		"UnlockOSThread":                     func_UnlockOSThread,
		"Version":                            func_Version,
	})
}

func func_Breakpoint(ctx reg.DirectCallContext) {
	q.Breakpoint()
}

func func_CPUProfile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CPUProfile())
}

func func_Callers(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Callers(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[[]uintptr](ctx, 1)))
}

func func_CallersFrames(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CallersFrames(reg.DirectCallArg[[]uintptr](ctx, 0)))
}

func method_Cleanup_Stop(ctx reg.DirectCallContext) {
	q.Cleanup.Stop(reg.DirectCallArg[q.Cleanup](ctx, 0))
}

func method_ptr_Cleanup_Stop(ctx reg.DirectCallContext) {
	(*q.Cleanup).Stop(reg.DirectCallArg[*q.Cleanup](ctx, 0))
}

func method_ptr_Func_Entry(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Entry(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Name(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func func_FuncForPC(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FuncForPC(reg.DirectCallArg[uintptr](ctx, 0)))
}

func func_GC(ctx reg.DirectCallContext) {
	q.GC()
}

func func_GOMAXPROCS(ctx reg.DirectCallContext) {
	ctx.SetResult(q.GOMAXPROCS(reg.DirectCallArg[int](ctx, 0)))
}

func func_GOROOT(ctx reg.DirectCallContext) {
	ctx.SetResult(q.GOROOT())
}

func func_Goexit(ctx reg.DirectCallContext) {
	q.Goexit()
}

func func_Gosched(ctx reg.DirectCallContext) {
	q.Gosched()
}

func func_KeepAlive(ctx reg.DirectCallContext) {
	q.KeepAlive(reg.DirectCallArg[interface{}](ctx, 0))
}

func func_LockOSThread(ctx reg.DirectCallContext) {
	q.LockOSThread()
}

func method_ptr_MemProfileRecord_InUseBytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MemProfileRecord).InUseBytes(reg.DirectCallArg[*q.MemProfileRecord](ctx, 0)))
}

func method_ptr_MemProfileRecord_InUseObjects(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MemProfileRecord).InUseObjects(reg.DirectCallArg[*q.MemProfileRecord](ctx, 0)))
}

func method_ptr_MemProfileRecord_Stack(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MemProfileRecord).Stack(reg.DirectCallArg[*q.MemProfileRecord](ctx, 0)))
}

func func_NumCPU(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NumCPU())
}

func func_NumCgoCall(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NumCgoCall())
}

func func_NumGoroutine(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NumGoroutine())
}

func method_ptr_PanicNilError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PanicNilError).Error(reg.DirectCallArg[*q.PanicNilError](ctx, 0)))
}

func method_ptr_PanicNilError_RuntimeError(ctx reg.DirectCallContext) {
	(*q.PanicNilError).RuntimeError(reg.DirectCallArg[*q.PanicNilError](ctx, 0))
}

func method_ptr_Pinner_Pin(ctx reg.DirectCallContext) {
	(*q.Pinner).Pin(reg.DirectCallArg[*q.Pinner](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_Pinner_Unpin(ctx reg.DirectCallContext) {
	(*q.Pinner).Unpin(reg.DirectCallArg[*q.Pinner](ctx, 0))
}

func func_ReadMemStats(ctx reg.DirectCallContext) {
	q.ReadMemStats(reg.DirectCallArg[*q.MemStats](ctx, 0))
}

func func_ReadTrace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ReadTrace())
}

func func_SetBlockProfileRate(ctx reg.DirectCallContext) {
	q.SetBlockProfileRate(reg.DirectCallArg[int](ctx, 0))
}

func func_SetCPUProfileRate(ctx reg.DirectCallContext) {
	q.SetCPUProfileRate(reg.DirectCallArg[int](ctx, 0))
}

func func_SetCgoTraceback(ctx reg.DirectCallContext) {
	q.SetCgoTraceback(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1), reg.DirectCallArg[unsafe.Pointer](ctx, 2), reg.DirectCallArg[unsafe.Pointer](ctx, 3))
}

func func_SetDefaultGOMAXPROCS(ctx reg.DirectCallContext) {
	q.SetDefaultGOMAXPROCS()
}

func func_SetFinalizer(ctx reg.DirectCallContext) {
	q.SetFinalizer(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func func_SetMutexProfileFraction(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SetMutexProfileFraction(reg.DirectCallArg[int](ctx, 0)))
}

func func_Stack(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Stack(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func method_ptr_StackRecord_Stack(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StackRecord).Stack(reg.DirectCallArg[*q.StackRecord](ctx, 0)))
}

func func_StartTrace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StartTrace())
}

func func_StopTrace(ctx reg.DirectCallContext) {
	q.StopTrace()
}

func method_ptr_TypeAssertionError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAssertionError).Error(reg.DirectCallArg[*q.TypeAssertionError](ctx, 0)))
}

func method_ptr_TypeAssertionError_RuntimeError(ctx reg.DirectCallContext) {
	(*q.TypeAssertionError).RuntimeError(reg.DirectCallArg[*q.TypeAssertionError](ctx, 0))
}

func func_UnlockOSThread(ctx reg.DirectCallContext) {
	q.UnlockOSThread()
}

func func_Version(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Version())
}

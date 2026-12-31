// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package sync

import (
	q "sync"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("sync", map[string]reg.DirectCallAdapter{
		"(*Cond).Broadcast":       method_ptr_Cond_Broadcast,
		"(*Cond).Signal":          method_ptr_Cond_Signal,
		"(*Cond).Wait":            method_ptr_Cond_Wait,
		"(*Map).Clear":            method_ptr_Map_Clear,
		"(*Map).CompareAndDelete": method_ptr_Map_CompareAndDelete,
		"(*Map).CompareAndSwap":   method_ptr_Map_CompareAndSwap,
		"(*Map).Delete":           method_ptr_Map_Delete,
		"(*Map).Range":            method_ptr_Map_Range,
		"(*Map).Store":            method_ptr_Map_Store,
		"(*Mutex).Lock":           method_ptr_Mutex_Lock,
		"(*Mutex).TryLock":        method_ptr_Mutex_TryLock,
		"(*Mutex).Unlock":         method_ptr_Mutex_Unlock,
		"(*Once).Do":              method_ptr_Once_Do,
		"(*Pool).Get":             method_ptr_Pool_Get,
		"(*Pool).Put":             method_ptr_Pool_Put,
		"(*RWMutex).Lock":         method_ptr_RWMutex_Lock,
		"(*RWMutex).RLock":        method_ptr_RWMutex_RLock,
		"(*RWMutex).RLocker":      method_ptr_RWMutex_RLocker,
		"(*RWMutex).RUnlock":      method_ptr_RWMutex_RUnlock,
		"(*RWMutex).TryLock":      method_ptr_RWMutex_TryLock,
		"(*RWMutex).TryRLock":     method_ptr_RWMutex_TryRLock,
		"(*RWMutex).Unlock":       method_ptr_RWMutex_Unlock,
		"(*WaitGroup).Add":        method_ptr_WaitGroup_Add,
		"(*WaitGroup).Done":       method_ptr_WaitGroup_Done,
		"(*WaitGroup).Go":         method_ptr_WaitGroup_Go,
		"(*WaitGroup).Wait":       method_ptr_WaitGroup_Wait,
		"NewCond":                 func_NewCond,
		"OnceFunc":                func_OnceFunc,
	})
}

func method_ptr_Cond_Broadcast(ctx reg.DirectCallContext) {
	(*q.Cond).Broadcast(reg.DirectCallArg[*q.Cond](ctx, 0))
}

func method_ptr_Cond_Signal(ctx reg.DirectCallContext) {
	(*q.Cond).Signal(reg.DirectCallArg[*q.Cond](ctx, 0))
}

func method_ptr_Cond_Wait(ctx reg.DirectCallContext) {
	(*q.Cond).Wait(reg.DirectCallArg[*q.Cond](ctx, 0))
}

func method_ptr_Map_Clear(ctx reg.DirectCallContext) {
	(*q.Map).Clear(reg.DirectCallArg[*q.Map](ctx, 0))
}

func method_ptr_Map_CompareAndDelete(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).CompareAndDelete(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func method_ptr_Map_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).CompareAndSwap(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2), reg.DirectCallArg[interface{}](ctx, 3)))
}

func method_ptr_Map_Delete(ctx reg.DirectCallContext) {
	(*q.Map).Delete(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_Map_Range(ctx reg.DirectCallContext) {
	(*q.Map).Range(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[func(key any, value any) bool](ctx, 1))
}

func method_ptr_Map_Store(ctx reg.DirectCallContext) {
	(*q.Map).Store(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2))
}

func method_ptr_Mutex_Lock(ctx reg.DirectCallContext) {
	(*q.Mutex).Lock(reg.DirectCallArg[*q.Mutex](ctx, 0))
}

func method_ptr_Mutex_TryLock(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mutex).TryLock(reg.DirectCallArg[*q.Mutex](ctx, 0)))
}

func method_ptr_Mutex_Unlock(ctx reg.DirectCallContext) {
	(*q.Mutex).Unlock(reg.DirectCallArg[*q.Mutex](ctx, 0))
}

func func_NewCond(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCond(reg.DirectCallArg[q.Locker](ctx, 0)))
}

func method_ptr_Once_Do(ctx reg.DirectCallContext) {
	(*q.Once).Do(reg.DirectCallArg[*q.Once](ctx, 0), reg.DirectCallArg[func()](ctx, 1))
}

func func_OnceFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OnceFunc(reg.DirectCallArg[func()](ctx, 0)))
}

func method_ptr_Pool_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pool).Get(reg.DirectCallArg[*q.Pool](ctx, 0)))
}

func method_ptr_Pool_Put(ctx reg.DirectCallContext) {
	(*q.Pool).Put(reg.DirectCallArg[*q.Pool](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_RWMutex_Lock(ctx reg.DirectCallContext) {
	(*q.RWMutex).Lock(reg.DirectCallArg[*q.RWMutex](ctx, 0))
}

func method_ptr_RWMutex_RLock(ctx reg.DirectCallContext) {
	(*q.RWMutex).RLock(reg.DirectCallArg[*q.RWMutex](ctx, 0))
}

func method_ptr_RWMutex_RLocker(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RWMutex).RLocker(reg.DirectCallArg[*q.RWMutex](ctx, 0)))
}

func method_ptr_RWMutex_RUnlock(ctx reg.DirectCallContext) {
	(*q.RWMutex).RUnlock(reg.DirectCallArg[*q.RWMutex](ctx, 0))
}

func method_ptr_RWMutex_TryLock(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RWMutex).TryLock(reg.DirectCallArg[*q.RWMutex](ctx, 0)))
}

func method_ptr_RWMutex_TryRLock(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RWMutex).TryRLock(reg.DirectCallArg[*q.RWMutex](ctx, 0)))
}

func method_ptr_RWMutex_Unlock(ctx reg.DirectCallContext) {
	(*q.RWMutex).Unlock(reg.DirectCallArg[*q.RWMutex](ctx, 0))
}

func method_ptr_WaitGroup_Add(ctx reg.DirectCallContext) {
	(*q.WaitGroup).Add(reg.DirectCallArg[*q.WaitGroup](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_WaitGroup_Done(ctx reg.DirectCallContext) {
	(*q.WaitGroup).Done(reg.DirectCallArg[*q.WaitGroup](ctx, 0))
}

func method_ptr_WaitGroup_Go(ctx reg.DirectCallContext) {
	(*q.WaitGroup).Go(reg.DirectCallArg[*q.WaitGroup](ctx, 0), reg.DirectCallArg[func()](ctx, 1))
}

func method_ptr_WaitGroup_Wait(ctx reg.DirectCallContext) {
	(*q.WaitGroup).Wait(reg.DirectCallArg[*q.WaitGroup](ctx, 0))
}

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package atomic

import (
	q "sync/atomic"

	"github.com/goplus/ixgo/reg"
	unsafe "unsafe"
)

func init() {
	reg.RegisterDirectCalls("sync/atomic", map[string]reg.DirectCallAdapter{
		"(*Bool).CompareAndSwap":    method_ptr_Bool_CompareAndSwap,
		"(*Bool).Load":              method_ptr_Bool_Load,
		"(*Bool).Store":             method_ptr_Bool_Store,
		"(*Bool).Swap":              method_ptr_Bool_Swap,
		"(*Int32).Add":              method_ptr_Int32_Add,
		"(*Int32).And":              method_ptr_Int32_And,
		"(*Int32).CompareAndSwap":   method_ptr_Int32_CompareAndSwap,
		"(*Int32).Load":             method_ptr_Int32_Load,
		"(*Int32).Or":               method_ptr_Int32_Or,
		"(*Int32).Store":            method_ptr_Int32_Store,
		"(*Int32).Swap":             method_ptr_Int32_Swap,
		"(*Int64).Add":              method_ptr_Int64_Add,
		"(*Int64).And":              method_ptr_Int64_And,
		"(*Int64).CompareAndSwap":   method_ptr_Int64_CompareAndSwap,
		"(*Int64).Load":             method_ptr_Int64_Load,
		"(*Int64).Or":               method_ptr_Int64_Or,
		"(*Int64).Store":            method_ptr_Int64_Store,
		"(*Int64).Swap":             method_ptr_Int64_Swap,
		"(*Uint32).Add":             method_ptr_Uint32_Add,
		"(*Uint32).And":             method_ptr_Uint32_And,
		"(*Uint32).CompareAndSwap":  method_ptr_Uint32_CompareAndSwap,
		"(*Uint32).Load":            method_ptr_Uint32_Load,
		"(*Uint32).Or":              method_ptr_Uint32_Or,
		"(*Uint32).Store":           method_ptr_Uint32_Store,
		"(*Uint32).Swap":            method_ptr_Uint32_Swap,
		"(*Uint64).Add":             method_ptr_Uint64_Add,
		"(*Uint64).And":             method_ptr_Uint64_And,
		"(*Uint64).CompareAndSwap":  method_ptr_Uint64_CompareAndSwap,
		"(*Uint64).Load":            method_ptr_Uint64_Load,
		"(*Uint64).Or":              method_ptr_Uint64_Or,
		"(*Uint64).Store":           method_ptr_Uint64_Store,
		"(*Uint64).Swap":            method_ptr_Uint64_Swap,
		"(*Uintptr).Add":            method_ptr_Uintptr_Add,
		"(*Uintptr).And":            method_ptr_Uintptr_And,
		"(*Uintptr).CompareAndSwap": method_ptr_Uintptr_CompareAndSwap,
		"(*Uintptr).Load":           method_ptr_Uintptr_Load,
		"(*Uintptr).Or":             method_ptr_Uintptr_Or,
		"(*Uintptr).Store":          method_ptr_Uintptr_Store,
		"(*Uintptr).Swap":           method_ptr_Uintptr_Swap,
		"(*Value).CompareAndSwap":   method_ptr_Value_CompareAndSwap,
		"(*Value).Load":             method_ptr_Value_Load,
		"(*Value).Store":            method_ptr_Value_Store,
		"(*Value).Swap":             method_ptr_Value_Swap,
		"AddInt32":                  func_AddInt32,
		"AddInt64":                  func_AddInt64,
		"AddUint32":                 func_AddUint32,
		"AddUint64":                 func_AddUint64,
		"AddUintptr":                func_AddUintptr,
		"AndInt32":                  func_AndInt32,
		"AndInt64":                  func_AndInt64,
		"AndUint32":                 func_AndUint32,
		"AndUint64":                 func_AndUint64,
		"AndUintptr":                func_AndUintptr,
		"CompareAndSwapInt32":       func_CompareAndSwapInt32,
		"CompareAndSwapInt64":       func_CompareAndSwapInt64,
		"CompareAndSwapPointer":     func_CompareAndSwapPointer,
		"CompareAndSwapUint32":      func_CompareAndSwapUint32,
		"CompareAndSwapUint64":      func_CompareAndSwapUint64,
		"CompareAndSwapUintptr":     func_CompareAndSwapUintptr,
		"LoadInt32":                 func_LoadInt32,
		"LoadInt64":                 func_LoadInt64,
		"LoadPointer":               func_LoadPointer,
		"LoadUint32":                func_LoadUint32,
		"LoadUint64":                func_LoadUint64,
		"LoadUintptr":               func_LoadUintptr,
		"OrInt32":                   func_OrInt32,
		"OrInt64":                   func_OrInt64,
		"OrUint32":                  func_OrUint32,
		"OrUint64":                  func_OrUint64,
		"OrUintptr":                 func_OrUintptr,
		"StoreInt32":                func_StoreInt32,
		"StoreInt64":                func_StoreInt64,
		"StorePointer":              func_StorePointer,
		"StoreUint32":               func_StoreUint32,
		"StoreUint64":               func_StoreUint64,
		"StoreUintptr":              func_StoreUintptr,
		"SwapInt32":                 func_SwapInt32,
		"SwapInt64":                 func_SwapInt64,
		"SwapPointer":               func_SwapPointer,
		"SwapUint32":                func_SwapUint32,
		"SwapUint64":                func_SwapUint64,
		"SwapUintptr":               func_SwapUintptr,
	})
}

func func_AddInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func func_AddInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_AddUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func func_AddUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_AddUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AddUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func func_AndInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AndInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func func_AndInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AndInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_AndUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AndUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func func_AndUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AndUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_AndUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AndUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Bool_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Bool).CompareAndSwap(reg.DirectCallArg[*q.Bool](ctx, 0), reg.DirectCallArg[bool](ctx, 1), reg.DirectCallArg[bool](ctx, 2)))
}

func method_ptr_Bool_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Bool).Load(reg.DirectCallArg[*q.Bool](ctx, 0)))
}

func method_ptr_Bool_Store(ctx reg.DirectCallContext) {
	(*q.Bool).Store(reg.DirectCallArg[*q.Bool](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Bool_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Bool).Swap(reg.DirectCallArg[*q.Bool](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func func_CompareAndSwapInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1), reg.DirectCallArg[int32](ctx, 2)))
}

func func_CompareAndSwapInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func func_CompareAndSwapPointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapPointer(reg.DirectCallArg[*unsafe.Pointer](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1), reg.DirectCallArg[unsafe.Pointer](ctx, 2)))
}

func func_CompareAndSwapUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1), reg.DirectCallArg[uint32](ctx, 2)))
}

func func_CompareAndSwapUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[uint64](ctx, 2)))
}

func func_CompareAndSwapUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CompareAndSwapUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1), reg.DirectCallArg[uintptr](ctx, 2)))
}

func method_ptr_Int32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).Add(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func method_ptr_Int32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).And(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func method_ptr_Int32_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).CompareAndSwap(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1), reg.DirectCallArg[int32](ctx, 2)))
}

func method_ptr_Int32_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).Load(reg.DirectCallArg[*q.Int32](ctx, 0)))
}

func method_ptr_Int32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).Or(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func method_ptr_Int32_Store(ctx reg.DirectCallContext) {
	(*q.Int32).Store(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1))
}

func method_ptr_Int32_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32).Swap(reg.DirectCallArg[*q.Int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func method_ptr_Int64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).Add(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Int64_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).And(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Int64_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).CompareAndSwap(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_ptr_Int64_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).Load(reg.DirectCallArg[*q.Int64](ctx, 0)))
}

func method_ptr_Int64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).Or(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Int64_Store(ctx reg.DirectCallContext) {
	(*q.Int64).Store(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_ptr_Int64_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64).Swap(reg.DirectCallArg[*q.Int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_LoadInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32(reg.DirectCallArg[*int32](ctx, 0)))
}

func func_LoadInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64(reg.DirectCallArg[*int64](ctx, 0)))
}

func func_LoadPointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadPointer(reg.DirectCallArg[*unsafe.Pointer](ctx, 0)))
}

func func_LoadUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32(reg.DirectCallArg[*uint32](ctx, 0)))
}

func func_LoadUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64(reg.DirectCallArg[*uint64](ctx, 0)))
}

func func_LoadUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUintptr(reg.DirectCallArg[*uintptr](ctx, 0)))
}

func func_OrInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OrInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func func_OrInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OrInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_OrUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OrUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func func_OrUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OrUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_OrUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.OrUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func func_StoreInt32(ctx reg.DirectCallContext) {
	q.StoreInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1))
}

func func_StoreInt64(ctx reg.DirectCallContext) {
	q.StoreInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func func_StorePointer(ctx reg.DirectCallContext) {
	q.StorePointer(reg.DirectCallArg[*unsafe.Pointer](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1))
}

func func_StoreUint32(ctx reg.DirectCallContext) {
	q.StoreUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1))
}

func func_StoreUint64(ctx reg.DirectCallContext) {
	q.StoreUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1))
}

func func_StoreUintptr(ctx reg.DirectCallContext) {
	q.StoreUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1))
}

func func_SwapInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapInt32(reg.DirectCallArg[*int32](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func func_SwapInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapInt64(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_SwapPointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapPointer(reg.DirectCallArg[*unsafe.Pointer](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1)))
}

func func_SwapUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapUint32(reg.DirectCallArg[*uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func func_SwapUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapUint64(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_SwapUintptr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SwapUintptr(reg.DirectCallArg[*uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Uint32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).Add(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func method_ptr_Uint32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).And(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func method_ptr_Uint32_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).CompareAndSwap(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1), reg.DirectCallArg[uint32](ctx, 2)))
}

func method_ptr_Uint32_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).Load(reg.DirectCallArg[*q.Uint32](ctx, 0)))
}

func method_ptr_Uint32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).Or(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func method_ptr_Uint32_Store(ctx reg.DirectCallContext) {
	(*q.Uint32).Store(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1))
}

func method_ptr_Uint32_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32).Swap(reg.DirectCallArg[*q.Uint32](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func method_ptr_Uint64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).Add(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).And(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).CompareAndSwap(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[uint64](ctx, 2)))
}

func method_ptr_Uint64_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).Load(reg.DirectCallArg[*q.Uint64](ctx, 0)))
}

func method_ptr_Uint64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).Or(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64_Store(ctx reg.DirectCallContext) {
	(*q.Uint64).Store(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1))
}

func method_ptr_Uint64_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64).Swap(reg.DirectCallArg[*q.Uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uintptr_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).Add(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Uintptr_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).And(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Uintptr_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).CompareAndSwap(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1), reg.DirectCallArg[uintptr](ctx, 2)))
}

func method_ptr_Uintptr_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).Load(reg.DirectCallArg[*q.Uintptr](ctx, 0)))
}

func method_ptr_Uintptr_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).Or(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Uintptr_Store(ctx reg.DirectCallContext) {
	(*q.Uintptr).Store(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1))
}

func method_ptr_Uintptr_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uintptr).Swap(reg.DirectCallArg[*q.Uintptr](ctx, 0), reg.DirectCallArg[uintptr](ctx, 1)))
}

func method_ptr_Value_CompareAndSwap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CompareAndSwap(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2)))
}

func method_ptr_Value_Load(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Load(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_ptr_Value_Store(ctx reg.DirectCallContext) {
	(*q.Value).Store(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1))
}

func method_ptr_Value_Swap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Swap(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

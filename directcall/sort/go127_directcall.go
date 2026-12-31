// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package sort

import (
	q "sort"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("sort", map[string]reg.DirectCallAdapter{
		"(*Float64Slice).Len":    method_ptr_Float64Slice_Len,
		"(*Float64Slice).Less":   method_ptr_Float64Slice_Less,
		"(*Float64Slice).Search": method_ptr_Float64Slice_Search,
		"(*Float64Slice).Sort":   method_ptr_Float64Slice_Sort,
		"(*Float64Slice).Swap":   method_ptr_Float64Slice_Swap,
		"(*IntSlice).Len":        method_ptr_IntSlice_Len,
		"(*IntSlice).Less":       method_ptr_IntSlice_Less,
		"(*IntSlice).Search":     method_ptr_IntSlice_Search,
		"(*IntSlice).Sort":       method_ptr_IntSlice_Sort,
		"(*IntSlice).Swap":       method_ptr_IntSlice_Swap,
		"(*StringSlice).Len":     method_ptr_StringSlice_Len,
		"(*StringSlice).Less":    method_ptr_StringSlice_Less,
		"(*StringSlice).Search":  method_ptr_StringSlice_Search,
		"(*StringSlice).Sort":    method_ptr_StringSlice_Sort,
		"(*StringSlice).Swap":    method_ptr_StringSlice_Swap,
		"(Float64Slice).Len":     method_Float64Slice_Len,
		"(Float64Slice).Less":    method_Float64Slice_Less,
		"(Float64Slice).Search":  method_Float64Slice_Search,
		"(Float64Slice).Sort":    method_Float64Slice_Sort,
		"(Float64Slice).Swap":    method_Float64Slice_Swap,
		"(IntSlice).Len":         method_IntSlice_Len,
		"(IntSlice).Less":        method_IntSlice_Less,
		"(IntSlice).Search":      method_IntSlice_Search,
		"(IntSlice).Sort":        method_IntSlice_Sort,
		"(IntSlice).Swap":        method_IntSlice_Swap,
		"(StringSlice).Len":      method_StringSlice_Len,
		"(StringSlice).Less":     method_StringSlice_Less,
		"(StringSlice).Search":   method_StringSlice_Search,
		"(StringSlice).Sort":     method_StringSlice_Sort,
		"(StringSlice).Swap":     method_StringSlice_Swap,
		"Float64s":               func_Float64s,
		"Float64sAreSorted":      func_Float64sAreSorted,
		"Ints":                   func_Ints,
		"IntsAreSorted":          func_IntsAreSorted,
		"IsSorted":               func_IsSorted,
		"Reverse":                func_Reverse,
		"Search":                 func_Search,
		"SearchFloat64s":         func_SearchFloat64s,
		"SearchInts":             func_SearchInts,
		"SearchStrings":          func_SearchStrings,
		"Slice":                  func_Slice,
		"SliceIsSorted":          func_SliceIsSorted,
		"SliceStable":            func_SliceStable,
		"Sort":                   func_Sort,
		"Stable":                 func_Stable,
		"Strings":                func_Strings,
		"StringsAreSorted":       func_StringsAreSorted,
	})
}

func method_Float64Slice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64Slice.Len(reg.DirectCallArg[q.Float64Slice](ctx, 0)))
}

func method_ptr_Float64Slice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64Slice).Len(reg.DirectCallArg[*q.Float64Slice](ctx, 0)))
}

func method_Float64Slice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64Slice.Less(reg.DirectCallArg[q.Float64Slice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Float64Slice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64Slice).Less(reg.DirectCallArg[*q.Float64Slice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_Float64Slice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64Slice.Search(reg.DirectCallArg[q.Float64Slice](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_ptr_Float64Slice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64Slice).Search(reg.DirectCallArg[*q.Float64Slice](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_Float64Slice_Sort(ctx reg.DirectCallContext) {
	q.Float64Slice.Sort(reg.DirectCallArg[q.Float64Slice](ctx, 0))
}

func method_ptr_Float64Slice_Sort(ctx reg.DirectCallContext) {
	(*q.Float64Slice).Sort(reg.DirectCallArg[*q.Float64Slice](ctx, 0))
}

func method_Float64Slice_Swap(ctx reg.DirectCallContext) {
	q.Float64Slice.Swap(reg.DirectCallArg[q.Float64Slice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_Float64Slice_Swap(ctx reg.DirectCallContext) {
	(*q.Float64Slice).Swap(reg.DirectCallArg[*q.Float64Slice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func func_Float64s(ctx reg.DirectCallContext) {
	q.Float64s(reg.DirectCallArg[[]float64](ctx, 0))
}

func func_Float64sAreSorted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64sAreSorted(reg.DirectCallArg[[]float64](ctx, 0)))
}

func method_IntSlice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IntSlice.Len(reg.DirectCallArg[q.IntSlice](ctx, 0)))
}

func method_ptr_IntSlice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IntSlice).Len(reg.DirectCallArg[*q.IntSlice](ctx, 0)))
}

func method_IntSlice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IntSlice.Less(reg.DirectCallArg[q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_IntSlice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IntSlice).Less(reg.DirectCallArg[*q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_IntSlice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IntSlice.Search(reg.DirectCallArg[q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_IntSlice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IntSlice).Search(reg.DirectCallArg[*q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_IntSlice_Sort(ctx reg.DirectCallContext) {
	q.IntSlice.Sort(reg.DirectCallArg[q.IntSlice](ctx, 0))
}

func method_ptr_IntSlice_Sort(ctx reg.DirectCallContext) {
	(*q.IntSlice).Sort(reg.DirectCallArg[*q.IntSlice](ctx, 0))
}

func method_IntSlice_Swap(ctx reg.DirectCallContext) {
	q.IntSlice.Swap(reg.DirectCallArg[q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_IntSlice_Swap(ctx reg.DirectCallContext) {
	(*q.IntSlice).Swap(reg.DirectCallArg[*q.IntSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func func_Ints(ctx reg.DirectCallContext) {
	q.Ints(reg.DirectCallArg[[]int](ctx, 0))
}

func func_IntsAreSorted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IntsAreSorted(reg.DirectCallArg[[]int](ctx, 0)))
}

func func_IsSorted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsSorted(reg.DirectCallArg[q.Interface](ctx, 0)))
}

func func_Reverse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Reverse(reg.DirectCallArg[q.Interface](ctx, 0)))
}

func func_Search(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Search(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[func(int) bool](ctx, 1)))
}

func func_SearchFloat64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SearchFloat64s(reg.DirectCallArg[[]float64](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func func_SearchInts(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SearchInts(reg.DirectCallArg[[]int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_SearchStrings(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SearchStrings(reg.DirectCallArg[[]string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Slice(ctx reg.DirectCallContext) {
	q.Slice(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[func(i int, j int) bool](ctx, 1))
}

func func_SliceIsSorted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SliceIsSorted(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[func(i int, j int) bool](ctx, 1)))
}

func func_SliceStable(ctx reg.DirectCallContext) {
	q.SliceStable(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[func(i int, j int) bool](ctx, 1))
}

func func_Sort(ctx reg.DirectCallContext) {
	q.Sort(reg.DirectCallArg[q.Interface](ctx, 0))
}

func func_Stable(ctx reg.DirectCallContext) {
	q.Stable(reg.DirectCallArg[q.Interface](ctx, 0))
}

func method_StringSlice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringSlice.Len(reg.DirectCallArg[q.StringSlice](ctx, 0)))
}

func method_ptr_StringSlice_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StringSlice).Len(reg.DirectCallArg[*q.StringSlice](ctx, 0)))
}

func method_StringSlice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringSlice.Less(reg.DirectCallArg[q.StringSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_StringSlice_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StringSlice).Less(reg.DirectCallArg[*q.StringSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_StringSlice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringSlice.Search(reg.DirectCallArg[q.StringSlice](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_StringSlice_Search(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StringSlice).Search(reg.DirectCallArg[*q.StringSlice](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_StringSlice_Sort(ctx reg.DirectCallContext) {
	q.StringSlice.Sort(reg.DirectCallArg[q.StringSlice](ctx, 0))
}

func method_ptr_StringSlice_Sort(ctx reg.DirectCallContext) {
	(*q.StringSlice).Sort(reg.DirectCallArg[*q.StringSlice](ctx, 0))
}

func method_StringSlice_Swap(ctx reg.DirectCallContext) {
	q.StringSlice.Swap(reg.DirectCallArg[q.StringSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_StringSlice_Swap(ctx reg.DirectCallContext) {
	(*q.StringSlice).Swap(reg.DirectCallArg[*q.StringSlice](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func func_Strings(ctx reg.DirectCallContext) {
	q.Strings(reg.DirectCallArg[[]string](ctx, 0))
}

func func_StringsAreSorted(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StringsAreSorted(reg.DirectCallArg[[]string](ctx, 0)))
}

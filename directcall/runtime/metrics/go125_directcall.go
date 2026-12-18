// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package metrics

import (
	q "runtime/metrics"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("runtime/metrics", map[string]reg.DirectCallAdapter{
		"(*Value).Float64":          method_ptr_Value_Float64,
		"(*Value).Float64Histogram": method_ptr_Value_Float64Histogram,
		"(*Value).Kind":             method_ptr_Value_Kind,
		"(*Value).Uint64":           method_ptr_Value_Uint64,
		"(Value).Float64":           method_Value_Float64,
		"(Value).Float64Histogram":  method_Value_Float64Histogram,
		"(Value).Kind":              method_Value_Kind,
		"(Value).Uint64":            method_Value_Uint64,
		"All":                       func_All,
		"Read":                      func_Read,
	})
}

func func_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.All())
}

func func_Read(ctx reg.DirectCallContext) {
	q.Read(reg.DirectCallArg[[]q.Sample](ctx, 0))
}

func method_Value_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Float64(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Float64(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Float64Histogram(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Float64Histogram(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Float64Histogram(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Float64Histogram(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Kind(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Kind(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Uint64(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Uint64(reg.DirectCallArg[*q.Value](ctx, 0)))
}

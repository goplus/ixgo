// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package trace

import (
	q "runtime/trace"

	context "context"
	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("runtime/trace", map[string]reg.DirectCallAdapter{
		"(*FlightRecorder).Enabled": method_ptr_FlightRecorder_Enabled,
		"(*FlightRecorder).Start":   method_ptr_FlightRecorder_Start,
		"(*FlightRecorder).Stop":    method_ptr_FlightRecorder_Stop,
		"(*Region).End":             method_ptr_Region_End,
		"(*Task).End":               method_ptr_Task_End,
		"IsEnabled":                 func_IsEnabled,
		"Log":                       func_Log,
		"Logf":                      func_Logf,
		"NewFlightRecorder":         func_NewFlightRecorder,
		"Start":                     func_Start,
		"StartRegion":               func_StartRegion,
		"Stop":                      func_Stop,
		"WithRegion":                func_WithRegion,
	})
}

func method_ptr_FlightRecorder_Enabled(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlightRecorder).Enabled(reg.DirectCallArg[*q.FlightRecorder](ctx, 0)))
}

func method_ptr_FlightRecorder_Start(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlightRecorder).Start(reg.DirectCallArg[*q.FlightRecorder](ctx, 0)))
}

func method_ptr_FlightRecorder_Stop(ctx reg.DirectCallContext) {
	(*q.FlightRecorder).Stop(reg.DirectCallArg[*q.FlightRecorder](ctx, 0))
}

func func_IsEnabled(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsEnabled())
}

func func_Log(ctx reg.DirectCallContext) {
	q.Log(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_Logf(ctx reg.DirectCallContext) {
	q.Logf(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]any](ctx, 3)...)
}

func func_NewFlightRecorder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFlightRecorder(reg.DirectCallArg[q.FlightRecorderConfig](ctx, 0)))
}

func method_ptr_Region_End(ctx reg.DirectCallContext) {
	(*q.Region).End(reg.DirectCallArg[*q.Region](ctx, 0))
}

func func_Start(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Start(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_StartRegion(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StartRegion(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Stop(ctx reg.DirectCallContext) {
	q.Stop()
}

func method_ptr_Task_End(ctx reg.DirectCallContext) {
	(*q.Task).End(reg.DirectCallArg[*q.Task](ctx, 0))
}

func func_WithRegion(ctx reg.DirectCallContext) {
	q.WithRegion(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func()](ctx, 2))
}

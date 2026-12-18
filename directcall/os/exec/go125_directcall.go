// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package exec

import (
	q "os/exec"

	context "context"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("os/exec", map[string]reg.DirectCallAdapter{
		"(*Cmd).Environ":     method_ptr_Cmd_Environ,
		"(*Cmd).Run":         method_ptr_Cmd_Run,
		"(*Cmd).Start":       method_ptr_Cmd_Start,
		"(*Cmd).String":      method_ptr_Cmd_String,
		"(*Cmd).Wait":        method_ptr_Cmd_Wait,
		"(*Error).Error":     method_ptr_Error_Error,
		"(*Error).Unwrap":    method_ptr_Error_Unwrap,
		"(*ExitError).Error": method_ptr_ExitError_Error,
		"Command":            func_Command,
		"CommandContext":     func_CommandContext,
	})
}

func method_ptr_Cmd_Environ(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cmd).Environ(reg.DirectCallArg[*q.Cmd](ctx, 0)))
}

func method_ptr_Cmd_Run(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cmd).Run(reg.DirectCallArg[*q.Cmd](ctx, 0)))
}

func method_ptr_Cmd_Start(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cmd).Start(reg.DirectCallArg[*q.Cmd](ctx, 0)))
}

func method_ptr_Cmd_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cmd).String(reg.DirectCallArg[*q.Cmd](ctx, 0)))
}

func method_ptr_Cmd_Wait(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cmd).Wait(reg.DirectCallArg[*q.Cmd](ctx, 0)))
}

func func_Command(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Command(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)...))
}

func func_CommandContext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommandContext(reg.DirectCallArg[context.Context](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]string](ctx, 2)...))
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_Error_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Unwrap(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_ExitError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExitError).Error(reg.DirectCallArg[*q.ExitError](ctx, 0)))
}

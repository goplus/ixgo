// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package syslog

import (
	q "log/syslog"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("log/syslog", map[string]reg.DirectCallAdapter{
		"(*Writer).Alert":   method_ptr_Writer_Alert,
		"(*Writer).Close":   method_ptr_Writer_Close,
		"(*Writer).Crit":    method_ptr_Writer_Crit,
		"(*Writer).Debug":   method_ptr_Writer_Debug,
		"(*Writer).Emerg":   method_ptr_Writer_Emerg,
		"(*Writer).Err":     method_ptr_Writer_Err,
		"(*Writer).Info":    method_ptr_Writer_Info,
		"(*Writer).Notice":  method_ptr_Writer_Notice,
		"(*Writer).Warning": method_ptr_Writer_Warning,
	})
}

func method_ptr_Writer_Alert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Alert(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Close(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Crit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Crit(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Debug(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Debug(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Emerg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Emerg(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Err(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Info(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Info(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Notice(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Notice(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Writer_Warning(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Warning(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

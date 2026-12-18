// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package smtp

import (
	q "net/smtp"

	tls "crypto/tls"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("net/smtp", map[string]reg.DirectCallAdapter{
		"(*Client).Auth":     method_ptr_Client_Auth,
		"(*Client).Close":    method_ptr_Client_Close,
		"(*Client).Hello":    method_ptr_Client_Hello,
		"(*Client).Mail":     method_ptr_Client_Mail,
		"(*Client).Noop":     method_ptr_Client_Noop,
		"(*Client).Quit":     method_ptr_Client_Quit,
		"(*Client).Rcpt":     method_ptr_Client_Rcpt,
		"(*Client).Reset":    method_ptr_Client_Reset,
		"(*Client).StartTLS": method_ptr_Client_StartTLS,
		"(*Client).Verify":   method_ptr_Client_Verify,
		"CRAMMD5Auth":        func_CRAMMD5Auth,
		"PlainAuth":          func_PlainAuth,
		"SendMail":           func_SendMail,
	})
}

func func_CRAMMD5Auth(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CRAMMD5Auth(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Client_Auth(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Auth(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[q.Auth](ctx, 1)))
}

func method_ptr_Client_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Close(reg.DirectCallArg[*q.Client](ctx, 0)))
}

func method_ptr_Client_Hello(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Hello(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Client_Mail(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Mail(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Client_Noop(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Noop(reg.DirectCallArg[*q.Client](ctx, 0)))
}

func method_ptr_Client_Quit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Quit(reg.DirectCallArg[*q.Client](ctx, 0)))
}

func method_ptr_Client_Rcpt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Rcpt(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Client_Reset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Reset(reg.DirectCallArg[*q.Client](ctx, 0)))
}

func method_ptr_Client_StartTLS(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).StartTLS(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[*tls.Config](ctx, 1)))
}

func method_ptr_Client_Verify(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Client).Verify(reg.DirectCallArg[*q.Client](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_PlainAuth(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PlainAuth(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func func_SendMail(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SendMail(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Auth](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[[]string](ctx, 3), reg.DirectCallArg[[]byte](ctx, 4)))
}

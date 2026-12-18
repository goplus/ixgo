// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package signal

import (
	q "os/signal"

	"github.com/goplus/ixgo/reg"
	os "os"
)

func init() {
	reg.RegisterDirectCalls("os/signal", map[string]reg.DirectCallAdapter{
		"Ignore":  func_Ignore,
		"Ignored": func_Ignored,
		"Notify":  func_Notify,
		"Reset":   func_Reset,
		"Stop":    func_Stop,
	})
}

func func_Ignore(ctx reg.DirectCallContext) {
	q.Ignore(reg.DirectCallArg[[]os.Signal](ctx, 0)...)
}

func func_Ignored(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Ignored(reg.DirectCallArg[os.Signal](ctx, 0)))
}

func func_Notify(ctx reg.DirectCallContext) {
	q.Notify(reg.DirectCallArg[chan<- os.Signal](ctx, 0), reg.DirectCallArg[[]os.Signal](ctx, 1)...)
}

func func_Reset(ctx reg.DirectCallContext) {
	q.Reset(reg.DirectCallArg[[]os.Signal](ctx, 0)...)
}

func func_Stop(ctx reg.DirectCallContext) {
	q.Stop(reg.DirectCallArg[chan<- os.Signal](ctx, 0))
}

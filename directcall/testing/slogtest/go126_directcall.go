// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package slogtest

import (
	q "testing/slogtest"

	"github.com/goplus/ixgo/reg"
	slog "log/slog"
	testing "testing"
)

func init() {
	reg.RegisterDirectCalls("testing/slogtest", map[string]reg.DirectCallAdapter{
		"Run":         func_Run,
		"TestHandler": func_TestHandler,
	})
}

func func_Run(ctx reg.DirectCallContext) {
	q.Run(reg.DirectCallArg[*testing.T](ctx, 0), reg.DirectCallArg[func(*testing.T) slog.Handler](ctx, 1), reg.DirectCallArg[func(*testing.T) map[string]any](ctx, 2))
}

func func_TestHandler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TestHandler(reg.DirectCallArg[slog.Handler](ctx, 0), reg.DirectCallArg[func() []map[string]any](ctx, 1)))
}

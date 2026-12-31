// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package synctest

import (
	q "testing/synctest"

	"github.com/goplus/ixgo/reg"
	testing "testing"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("testing/synctest", map[string]reg.DirectCallAdapter{
		"Sleep":   func_Sleep,
		"Subtest": func_Subtest,
		"Test":    func_Test,
		"Wait":    func_Wait,
	})
}

func func_Sleep(ctx reg.DirectCallContext) {
	q.Sleep(reg.DirectCallArg[time.Duration](ctx, 0))
}

func func_Subtest(ctx reg.DirectCallContext) {
	q.Subtest(reg.DirectCallArg[*testing.T](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(*testing.T)](ctx, 2))
}

func func_Test(ctx reg.DirectCallContext) {
	q.Test(reg.DirectCallArg[*testing.T](ctx, 0), reg.DirectCallArg[func(*testing.T)](ctx, 1))
}

func func_Wait(ctx reg.DirectCallContext) {
	q.Wait()
}

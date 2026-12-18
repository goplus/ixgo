// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package cryptotest

import (
	q "testing/cryptotest"

	"github.com/goplus/ixgo/reg"
	testing "testing"
)

func init() {
	reg.RegisterDirectCalls("testing/cryptotest", map[string]reg.DirectCallAdapter{
		"SetGlobalRandom": func_SetGlobalRandom,
	})
}

func func_SetGlobalRandom(ctx reg.DirectCallContext) {
	q.SetGlobalRandom(reg.DirectCallArg[*testing.T](ctx, 0), reg.DirectCallArg[uint64](ctx, 1))
}

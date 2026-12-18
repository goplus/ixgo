// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package fips140

import (
	q "crypto/fips140"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/fips140", map[string]reg.DirectCallAdapter{
		"Enabled":            func_Enabled,
		"Enforced":           func_Enforced,
		"Version":            func_Version,
		"WithoutEnforcement": func_WithoutEnforcement,
	})
}

func func_Enabled(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Enabled())
}

func func_Enforced(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Enforced())
}

func func_Version(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Version())
}

func func_WithoutEnforcement(ctx reg.DirectCallContext) {
	q.WithoutEnforcement(reg.DirectCallArg[func()](ctx, 0))
}

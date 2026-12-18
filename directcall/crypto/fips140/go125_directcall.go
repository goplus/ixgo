// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package fips140

import (
	q "crypto/fips140"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/fips140", map[string]reg.DirectCallAdapter{
		"Enabled": func_Enabled,
	})
}

func func_Enabled(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Enabled())
}

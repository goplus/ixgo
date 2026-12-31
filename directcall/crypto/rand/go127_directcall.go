// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package rand

import (
	q "crypto/rand"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("crypto/rand", map[string]reg.DirectCallAdapter{
		"Text": func_Text,
	})
}

func func_Text(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Text())
}

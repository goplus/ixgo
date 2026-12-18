// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package adler32

import (
	q "hash/adler32"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("hash/adler32", map[string]reg.DirectCallAdapter{
		"Checksum": func_Checksum,
		"New":      func_New,
	})
}

func func_Checksum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Checksum(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New())
}

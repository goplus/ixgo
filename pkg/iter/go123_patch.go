//go:build go1.23 && !linknamefix
// +build go1.23,!linknamefix

package iter

import (
	_ "embed"
	"iter"
	_ "unsafe"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/iter.go
var patch_data []byte

func init() {
	reg.RegisterExternal("iter.pullany", pullany)
	reg.RegisterExternal("iter.pullany2", pullany2)
	reg.RegisterPatch("iter", patch_data)
}

func pullany(seq func(yield func(v any) bool)) (next func() (any, bool), stop func()) {
	return iter.Pull(seq)
}

func pullany2(seq func(yield func(k, v any) bool)) (next func() (any, any, bool), stop func()) {
	return iter.Pull2(seq)
}

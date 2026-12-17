//go:build go1.23 && linknamefix
// +build go1.23,linknamefix

package iter

import (
	_ "embed"
	_ "runtime"
	_ "unsafe"

	_ "github.com/goplus/ixgo/pkg/github.com/goplus/ixgo/x/race"
	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/iter_linkname.go
var patch_data []byte

func init() {
	if err := reg.RegisterExternal("runtime.newcoro", newcoro); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("runtime.coroswitch", coroswitch); err != nil {
		panic(err)
	}
	reg.RegisterPatch("iter", patch_data)
}

type coro = struct{}

//go:linkname newcoro runtime.newcoro
func newcoro(fn func(*coro)) *coro

//go:linkname coroswitch runtime.coroswitch
func coroswitch(*coro)

//go:build go1.23 && !go1.25
// +build go1.23,!go1.25

package unique

import (
	_ "embed"
	_ "unique"
	_ "unsafe"

	_ "github.com/goplus/ixgo/pkg/github.com/goplus/ixgo/x/abi"
	_ "github.com/goplus/ixgo/pkg/github.com/goplus/ixgo/x/isync"
	_ "github.com/goplus/ixgo/pkg/runtime"
	_ "github.com/goplus/ixgo/pkg/sync"
	_ "github.com/goplus/ixgo/pkg/weak"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/clone.go
var patch_clone []byte

//go:embed _patch/handle.go
var patch_handle []byte

func init() {
	if err := reg.RegisterExternal("unique.runtime_registerUniqueMapCleanup", runtime_registerUniqueMapCleanup); err != nil {
		panic(err)
	}
	reg.RegisterPatch("unique", patch_clone, patch_handle)
}

//go:linkname runtime_registerUniqueMapCleanup unique.runtime_registerUniqueMapCleanup
func runtime_registerUniqueMapCleanup(cleanup func())

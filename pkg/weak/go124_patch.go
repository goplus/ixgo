//go:build go1.24
// +build go1.24

package weak

import (
	_ "embed"

	"unsafe"

	_ "github.com/goplus/ixgo/pkg/runtime"
	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/weak.go
var patch_data []byte

func init() {
	if err := reg.RegisterExternal("weak.runtime_registerWeakPointer", runtime_registerWeakPointer); err != nil {
		panic(err)
	}
	if err := reg.RegisterExternal("weak.runtime_makeStrongFromWeak", runtime_makeStrongFromWeak); err != nil {
		panic(err)
	}
	reg.RegisterPatch("weak", patch_data)
}

//go:linkname runtime_registerWeakPointer weak.runtime_registerWeakPointer
func runtime_registerWeakPointer(unsafe.Pointer) unsafe.Pointer

//go:linkname runtime_makeStrongFromWeak weak.runtime_makeStrongFromWeak
func runtime_makeStrongFromWeak(unsafe.Pointer) unsafe.Pointer

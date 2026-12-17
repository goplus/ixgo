//go:build go1.21
// +build go1.21

package test

import (
	_ "runtime"
	"unsafe"

	"github.com/goplus/ixgo"
)

//go:linkname setUpdate internal/godebug.setUpdate
func setUpdate(update func(string, string))

//go:linkname registerMetric internal/godebug.registerMetric
func registerMetric(name string, read func() uint64)

//go:linkname setNewIncNonDefault internal/godebug.setNewIncNonDefault
func setNewIncNonDefault(newIncNonDefault func(string) func())

//go:linkname write runtime.write
func write(fd uintptr, p unsafe.Pointer, n int32) int32

func init() {
	if err := ixgo.RegisterExternal("internal/godebug.setUpdate", setUpdate); err != nil {
		panic(err)
	}
	if err := ixgo.RegisterExternal("internal/godebug.registerMetric", registerMetric); err != nil {
		panic(err)
	}
	if err := ixgo.RegisterExternal("internal/godebug.setNewIncNonDefault", setNewIncNonDefault); err != nil {
		panic(err)
	}
	if err := ixgo.RegisterExternal("internal/godebug.write", write); err != nil {
		panic(err)
	}
}

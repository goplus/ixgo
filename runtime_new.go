//go:build !ixgo_legacy_stack

package ixgo

import (
	"runtime"

	_ "github.com/goplus/ixgo/backend/runtime"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func init() { reg.RegisterExternal("runtime.GC", gc) }

func gc(fr *interp.Frame) {
	fr.Release()
	runtime.GC()
}

// Runtime registrations are global for the new interpreter. The Context hook
// remains for the legacy build, where runtime.GC uses the legacy frame type.
func registerRuntimeGC(*Context) {}

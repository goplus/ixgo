package ixgo

import (
	"runtime"

	_ "github.com/goplus/ixgo/backend/runtime"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
	"github.com/visualfc/gid"
)

func init() { reg.RegisterExternal("runtime.GC", gc) }

func gc(fr *interp.Frame) {
	fr.Release()
	runtime.GC()
}

// GoroutineID returns the ID of the current goroutine.
func GoroutineID() uint64 {
	return gid.Get()
}

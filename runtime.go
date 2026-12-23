package ixgo

import (
	_ "github.com/goplus/ixgo/backend/runtime"
	_ "github.com/goplus/ixgo/backend/runtime/directfunc"
	"github.com/visualfc/gid"
)

// GoroutineID returns the ID of the current goroutine.
func GoroutineID() uint64 {
	return gid.Get()
}

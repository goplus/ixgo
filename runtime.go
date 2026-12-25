//go:build !ixgo.noruntime

package ixgo

import (
	_ "github.com/goplus/ixgo/backend/runtime"
	_ "github.com/goplus/ixgo/backend/runtime/directfunc"
)

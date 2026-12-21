//go:build !ixgo_legacy_stack

package ixgo

import "github.com/goplus/ixgo/reg"

// RegisterExternal registers a process-wide external function or variable.
// Deprecated: use reg.RegisterExternal.
func RegisterExternal(key string, value interface{}) { reg.RegisterExternal(key, value) }

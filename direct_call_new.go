//go:build !ixgo_legacy_stack

package ixgo

import "github.com/goplus/ixgo/reg"

type DirectCallAdapter = reg.DirectCallAdapter
type DirectCallContext = reg.DirectCallContext

// DirectCallArg returns the argument at index using its generated static type.
// A nil interface value is converted to the zero value of T.
//
// Deprecated: use reg.DirectCallArg instead.
func DirectCallArg[T any](ctx DirectCallContext, index int) T {
	return reg.DirectCallArg[T](ctx, index)
}

//go:build !ixgo_legacy_stack

package ixgo

import (
	"reflect"

	"github.com/goplus/ixgo/reg"
)

type DirectFuncMaker = reg.DirectFuncMaker
type DirectFuncVal = reg.DirectFuncVal

// RegisterDirectFunc registers a maker for functions of type typ.
//
// Deprecated: use reg.RegisterDirectFunc instead.
func RegisterDirectFunc(typ reflect.Type, maker DirectFuncMaker) {
	reg.RegisterDirectFunc(typ, maker)
}

// RegisterDirectFuncFor registers a DirectFunc for signature F.
//
// Deprecated: use reg.RegisterDirectFuncFor instead.
func RegisterDirectFuncFor[F any](bind func(DirectFuncVal) F) {
	reg.RegisterDirectFuncFor(bind)
}

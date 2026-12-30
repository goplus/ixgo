package reg

import (
	"reflect"

	"github.com/goplus/ixgo/internal/directfunc"
)

// DirectFuncVal is the payload embedded as the first field of a DirectFunc method receiver.
type DirectFuncVal = directfunc.Val

// DirectFuncMaker builds a Go method value carrying a DirectFuncVal.
type DirectFuncMaker = directfunc.Maker

// RegisterDirectFunc registers a maker for typ. A nil maker removes it.
// Existing function values retain their original entry identity after
// replacement or removal; keep the registration while those values are in use.
// A portable custom maker returns a method value whose receiver embeds
// DirectFuncVal as its first field.
func RegisterDirectFunc(typ reflect.Type, maker DirectFuncMaker) {
	directfunc.Register(typ, maker)
}

// RegisterDirectFuncFor registers a maker for the function signature F.
func RegisterDirectFuncFor[F any](bind func(DirectFuncVal) F) {
	typ := reflect.TypeFor[F]()
	if bind == nil {
		RegisterDirectFunc(typ, nil)
		return
	}
	RegisterDirectFunc(typ, func(v DirectFuncVal) reflect.Value {
		return reflect.ValueOf(bind(v))
	})
}

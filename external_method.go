package ixgo

import (
	"reflect"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/reg"
)

// ExternalVersion changes when a local or global external binding changes.
func (ctx *Context) ExternalVersion() uint64 {
	return ctx.overrideVer.Load() + reg.ExternalVersion()
}

// LookupExternalMethod resolves an override for a native interface receiver.
func (ctx *Context) LookupExternalMethod(typ reflect.Type, name string) (reflect.Value, bool) {
	return hostbind.LookupExternalMethod(typ, name, ctx.LookupExternal)
}

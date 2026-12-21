package ixgo

import (
	"fmt"
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

// ExternalVersion changes when a local or global external binding changes.
func (ctx *Context) ExternalVersion() uint64 {
	return ctx.overrideVer.Load() + reg.ExternalVersion()
}

// LookupExternalMethod resolves an override for a native interface receiver.
func (ctx *Context) LookupExternalMethod(typ reflect.Type, name string) (reflect.Value, bool) {
	base := typ
	star := ""
	if typ.Kind() == reflect.Pointer {
		base = typ.Elem()
		star = "*"
	}
	if base.PkgPath() == "" {
		return reflect.Value{}, false
	}
	suffix := base.PkgPath() + "." + base.Name() + ")." + name
	key := "(" + star + suffix
	ext, ok := ctx.LookupExternal(key)
	expected := typ
	if !ok && star != "" {
		key = "(" + suffix
		ext, ok = ctx.LookupExternal(key)
		expected = base
	}
	if !ok {
		return reflect.Value{}, false
	}
	if ext.Kind() != reflect.Func || ext.IsNil() {
		panic(fmt.Errorf("ixgo: override %s must be a function", key))
	}
	ft := ext.Type()
	recv := 0
	if interp.HasFrameParameter(ft) {
		recv = 1
	}
	if ft.NumIn() <= recv {
		panic(fmt.Errorf("ixgo: override %s must take a %s receiver, got no parameters", key, expected))
	}
	if got := ft.In(recv); got != expected && (got.Kind() != reflect.Interface || got.NumMethod() != 0) {
		panic(fmt.Errorf("ixgo: override %s must take a %s receiver, got %s", key, expected, got))
	}
	if expected == typ {
		return ext, true
	}
	return interp.AdaptExternalMethodReceiver(ext, typ, func(v reflect.Value) reflect.Value {
		if v.IsNil() {
			panic(interp.RuntimeError("invalid memory address or nil pointer dereference"))
		}
		return v.Elem()
	}), true
}

// Package hostbind resolves host bindings for source and artifact backends.
package hostbind

import (
	"go/types"
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
	"github.com/goplus/reflectx"
)

type Resolver struct {
	External    func(string) (reflect.Value, bool)
	Installed   func(string) (*reg.Package, bool)
	ReflectType func(types.Type) (reflect.Type, bool)
}

func (r Resolver) LookupExternal(key string) (reflect.Value, bool) {
	if r.External != nil {
		return r.External(key)
	}
	return reg.LookupExternal(key)
}

func (r Resolver) InstalledGlobal(path, name string) reflect.Value {
	if p, ok := r.Installed(path); ok {
		return p.Vars[name]
	}
	return reflect.Value{}
}

func (r Resolver) InstalledFunction(path, name string, recv types.Type) (reflect.Value, bool) {
	if recv != nil {
		if typ, ok := r.ReflectType(recv); ok {
			if m, ok := reflectx.MethodByName(typ, name); ok {
				return m.Func, true
			}
		}
		return reflect.Value{}, false
	}
	switch path + "." + name {
	case "unsafe.init":
		return reflect.ValueOf(func() {}), true
	case "runtime.Goexit":
		return reflect.ValueOf((*interp.Frame).Goexit), true
	case "os.Exit":
		return reflect.ValueOf(func(fr *interp.Frame, code int) { fr.Function.Interp.Exit(code) }), true
	}
	if p, ok := r.Installed(path); ok {
		if v, ok := p.Funcs[name]; ok {
			return v, true
		}
		if name == "init" {
			return reflect.ValueOf(func() {}), true
		}
	}
	return reflect.Value{}, false
}

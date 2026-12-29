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
		if p, ok := r.Installed(path); ok {
			recvName := types.TypeString(recv, func(*types.Package) string { return path })
			if _, ok := p.Vars[name]; ok {
				v := p.Vars[name]
				if v.IsValid() {
					if m, ok := reflectx.MethodByName(v.Type(), name); ok {
						return m.Func, true
					}
				}
			}
			if n, ok := types.Unalias(recv).(*types.Named); ok {
				recvName = n.Obj().Name()
			}
			wantPtr := false
			if _, ok := types.Unalias(recv).(*types.Pointer); ok {
				wantPtr = true
			}
			for _, v := range p.Vars {
				if !v.IsValid() {
					continue
				}
				typ := v.Type()
				if typ.Kind() == reflect.Pointer {
					typ = typ.Elem()
				}
				if typ.PkgPath() == path && (typ.Name() == recvName || typ.String() == recvName) {
					if wantPtr {
						typ = reflect.PointerTo(typ)
					}
					if m, ok := reflectx.MethodByName(typ, name); ok {
						return m.Func, true
					}
				}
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

// LocalGlobal allocates or retrieves an interpreter-local registered variable.
func LocalGlobal(i *interp.Interp, p *reg.Package, name string) reflect.Value {
	if typ := p.LocalVars[name]; typ != nil {
		return i.LocalState(p.Path+"."+name, func() any { return reflect.New(typ) }).(reflect.Value)
	}
	return reflect.Value{}
}

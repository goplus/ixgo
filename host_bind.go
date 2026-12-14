/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ixgo

import (
	"log"
	"reflect"
	"strings"
	"sync"

	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
)

// hostBindings is shared by source compilation, bytecode linking and runtime calls.
var hostBindings hostBindingRegistry

type hostBindingRegistry struct {
	externals sync.Map // qualified symbol -> reflect.Value
	adapters  sync.Map // qualified symbol -> DirectCallAdapter
	packages  sync.Map // package path -> struct{}
	methods   sync.Map // receiver type -> *sync.Map (method -> DirectCallAdapter)
	selectors sync.Map // package path -> *sync.Map (selector -> struct{})
}

func (r *hostBindingRegistry) registerDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	r.packages.Store(pkgPath, struct{}{})
	for selector, adapter := range bindings {
		externalKey := directCallSymbol(pkgPath, selector)
		r.adapters.Store(externalKey, adapter)
		selectors, _ := r.selectors.LoadOrStore(pkgPath, new(sync.Map))
		selectors.(*sync.Map).Store(selector, struct{}{})
	}
}

// RegisterExternal is register external variable address or func
func RegisterExternal(key string, i interface{}) {
	if i == nil {
		hostBindings.externals.Delete(key)
		return
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Func, reflect.Ptr:
		hostBindings.externals.Store(key, v)
	default:
		log.Printf("register external must variable address or func. not %v\n", v.Kind())
	}
}

func hasDirectCalls(pkgPath string) bool {
	_, ok := hostBindings.packages.Load(pkgPath)
	return ok
}

func directCallSymbol(pkgPath, selector string) string {
	if strings.HasPrefix(selector, "(*") {
		return "(*" + pkgPath + "." + selector[2:]
	}
	if strings.HasPrefix(selector, "(") {
		if end := strings.IndexByte(selector, ')'); end > 1 {
			return "(" + pkgPath + "." + selector[1:end] + selector[end:]
		}
	}
	if receiver, method, ok := strings.Cut(selector, "."); ok {
		return "(" + pkgPath + "." + receiver + ")." + method
	}
	return pkgPath + "." + selector
}

func lookupDirectCallBinding(externals *sync.Map, key string) (DirectCallAdapter, bool) {
	if externals != nil {
		if _, overridden := externals.Load(key); overridden {
			return nil, false
		}
	}
	if _, overridden := hostBindings.externals.Load(key); overridden {
		return nil, false
	}
	value, ok := hostBindings.adapters.Load(key)
	if !ok {
		return nil, false
	}
	binding := value.(DirectCallAdapter)
	if binding == nil {
		return nil, false
	}
	return binding, true
}

func resolveInvokeDirectCall(receiver reflect.Type, method string) (DirectCallAdapter, bool) {
	value, ok := hostBindings.methods.Load(receiver)
	if !ok {
		return nil, false
	}
	value, ok = value.(*sync.Map).Load(method)
	if !ok {
		return nil, false
	}
	adapter := value.(DirectCallAdapter)
	return adapter, adapter != nil
}

func (r *hostBindingRegistry) registerDirectCallMethods(pkgPath string, namedTypes map[string]reflect.Type) {
	selectors, ok := r.selectors.Load(pkgPath)
	if !ok {
		return
	}
	selectors.(*sync.Map).Range(func(key, _ any) bool {
		selector := key.(string)
		receiver, method, ok := registeredDirectCallMethod(namedTypes, selector)
		if !ok {
			return true
		}
		adapter, ok := r.adapters.Load(directCallSymbol(pkgPath, selector))
		if !ok {
			return true
		}
		methods, _ := r.methods.LoadOrStore(receiver, new(sync.Map))
		methods.(*sync.Map).Store(method, adapter.(DirectCallAdapter))
		return true
	})
}

func registeredDirectCallMethod(namedTypes map[string]reflect.Type, selector string) (reflect.Type, string, bool) {
	var receiverName, method string
	var pointer bool
	switch {
	case strings.HasPrefix(selector, "(*"):
		end := strings.Index(selector, ").")
		if end < 3 {
			return nil, "", false
		}
		receiverName, method, pointer = selector[2:end], selector[end+2:], true
	case strings.HasPrefix(selector, "("):
		end := strings.Index(selector, ").")
		if end < 2 {
			return nil, "", false
		}
		receiverName, method = selector[1:end], selector[end+2:]
	default:
		var ok bool
		receiverName, method, ok = strings.Cut(selector, ".")
		if !ok {
			return nil, "", false
		}
	}
	receiver, ok := namedTypes[receiverName]
	if !ok || method == "" {
		return nil, "", false
	}
	if pointer {
		receiver = reflect.PtrTo(receiver)
	}
	return receiver, method, true
}

func lookupRegisteredExternal(name string) (reflect.Value, bool) {
	if v, ok := hostBindings.externals.Load(name); ok {
		return v.(reflect.Value), true
	}
	return reflect.Value{}, false
}

func rangeRegisteredExternals(visit func(string, reflect.Value)) {
	hostBindings.externals.Range(func(k, v any) bool {
		visit(k.(string), v.(reflect.Value))
		return true
	})
}

func rangeDirectCallBindings(visit func(string, DirectCallAdapter)) {
	hostBindings.adapters.Range(func(k, v any) bool {
		visit(k.(string), v.(DirectCallAdapter))
		return true
	})
}

func findExternValue(externals *sync.Map, name string) (reflect.Value, bool) {
	if externals != nil {
		if v, found := externals.Load(name); found {
			if ext, ok := v.(reflect.Value); ok {
				return ext, true
			}
		}
	}
	return lookupRegisteredExternal(name)
}

type installedHostPackages interface {
	Installed(string) (*Package, bool)
}

func findExternLinkFunc(externals *sync.Map, loader installedHostPackages, link *load.Linkname) (ext reflect.Value, ok bool) {
	fullName := link.PkgPath + "." + link.Name
	if ext, ok = findExternValue(externals, fullName); ok {
		return
	}
	// check install pkg
	if pkg, found := loader.Installed(link.PkgPath); found {
		if recv := link.Recv; recv != "" {
			var star bool
			if recv[0] == '*' {
				star = true
				recv = recv[1:]
			}
			if typ, ok := pkg.NamedTypes[recv]; ok {
				if star {
					typ = reflect.PtrTo(typ)
				}
				if m, ok := reflectx.MethodByName(typ, link.Method); ok {
					return m.Func, true
				}
			}
			return
		}
		ext, ok = pkg.Funcs[link.Name]
	}
	return
}

func findExternVar(externals *sync.Map, loader installedHostPackages, pkgPath string, name string) (ext reflect.Value, ok bool) {
	fullName := pkgPath + "." + name
	if ext, ok = findExternValue(externals, fullName); ok {
		return
	}
	// check install pkg
	if pkg, found := loader.Installed(pkgPath); found {
		ext, ok = pkg.Vars[name]
	}
	return
}

func checkFuncCompatible(t1, t2 reflect.Type) bool {
	i1 := t1.NumIn()
	i2 := t2.NumIn()
	if i1 != i2 {
		return false
	}
	for i := 0; i < i1; i++ {
		if t1.In(i).Size() != t2.In(i).Size() {
			return false
		}
	}
	return true
}

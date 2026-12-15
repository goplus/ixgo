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
	"sync/atomic"

	"github.com/goplus/reflectx"
)

// DirectCallContext gives a generated direct-call adapter access to the
// current call's arguments and result register.
type DirectCallContext struct {
	frame  *frame
	result register
	args   []register
}

// DirectCallArg returns the argument at index using its generated static type.
// A nil interface value is converted to the zero value of T.
func DirectCallArg[T any](ctx DirectCallContext, index int) T {
	v := ctx.frame.reg(ctx.args[index])
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// SetResult stores the result produced by a generated direct-call adapter.
func (ctx DirectCallContext) SetResult(result any) {
	ctx.frame.setReg(ctx.result, result)
}

// DirectCallAdapter is a qexp-generated, reflection-free call adapter.
type DirectCallAdapter func(DirectCallContext)

func bindDirectCall(interp *Interp, adapter DirectCallAdapter, result register, args []register) func(*frame) {
	return func(fr *frame) {
		interp.invokeDirectCall(fr, adapter, result, args)
	}
}

func (i *Interp) invokeDirectCall(fr *frame, adapter DirectCallAdapter, result register, args []register) {
	i.trackDeferFrame(fr)
	adapter(DirectCallContext{frame: fr, result: result, args: args})
}

func (i *Interp) trackDeferFrame(fr *frame) {
	if fr != nil && fr.deferid != 0 {
		i.deferMap.Store(fr.deferid, fr)
	}
}

// hostBindings is shared by source compilation, bytecode linking and runtime calls.
var hostBindings hostBindingRegistry

type hostBindingRegistry struct {
	externals   sync.Map      // qualified symbol -> reflect.Value
	adapters    sync.Map      // qualified symbol -> DirectCallAdapter
	packages    sync.Map      // package path -> struct{}
	methods     sync.Map      // receiver type -> *sync.Map (method -> DirectCallAdapter)
	selectors   sync.Map      // package path -> *sync.Map (selector -> struct{})
	externalVer atomic.Uint64 // bumped on global external store/delete; invalidates invoke caches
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

// RegisterExternal registers an external variable address or func for the
// whole process. Method-shaped keys such as "(*net.Dialer).DialContext"
// override interface dispatch as well as direct calls. A per-Context
// Context.RegisterExternal with the same key takes precedence; passing nil
// here removes the global entry.
func RegisterExternal(key string, i interface{}) {
	if i == nil {
		if _, loaded := hostBindings.externals.LoadAndDelete(key); loaded {
			hostBindings.externalVer.Add(1)
		}
		return
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Func, reflect.Ptr:
		hostBindings.externals.Store(key, v)
		hostBindings.externalVer.Add(1)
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
		if value, ok := v.(reflect.Value); ok {
			visit(k.(string), value)
		}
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

// hostPackageBindings is a borrowed view of the symbols and types used by the linker.
type hostPackageBindings struct {
	NamedTypes, AliasTypes, Interfaces map[string]reflect.Type
	Funcs, Vars                        map[string]reflect.Value
}

func (pkg hostPackageBindings) linkFunction(name, recv, method string) (reflect.Value, bool) {
	if recv == "" {
		ext, ok := pkg.Funcs[name]
		return ext, ok
	}
	name, pointer := strings.CutPrefix(recv, "*")
	if typ, ok := pkg.NamedTypes[name]; ok {
		if pointer {
			typ = reflect.PtrTo(typ)
		}
		if m, ok := reflectx.MethodByName(typ, method); ok {
			return m.Func, true
		}
	}
	return reflect.Value{}, false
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

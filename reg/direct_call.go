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

package reg

import (
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/obj"
)

// Register identifies a slot in the interpreter register stack.
type Register = obj.Register

// DirectCallContext gives a generated direct-call adapter access to the
// current call's arguments and result register.
type DirectCallContext struct {
	stack  *[]any
	result Register
	args   []Register
}

// NewDirectCallContext binds an adapter to ixgo's interpreter register stack.
func NewDirectCallContext(stack *[]any, result Register, args []Register) DirectCallContext {
	return DirectCallContext{stack: stack, result: result, args: args}
}

// DirectCallArg returns the argument at index using its generated static type.
// A nil interface value is converted to the zero value of T.
func DirectCallArg[T any](ctx DirectCallContext, index int) T {
	v := (*ctx.stack)[ctx.args[index]]
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// SetResult stores the result produced by a generated direct-call adapter.
func (ctx DirectCallContext) SetResult(result any) {
	(*ctx.stack)[ctx.result] = result
}

// DirectCallAdapter is a qexp-generated, reflection-free call adapter.
type DirectCallAdapter func(DirectCallContext)

// hostBindings is shared by source compilation, bytecode linking and runtime calls.
var hostBindings hostBindingRegistry

type hostBindingRegistry struct {
	adapters      sync.Map // qualified symbol -> DirectCallAdapter
	packages      sync.Map // package path -> struct{}
	methods       sync.Map // receiver type -> *sync.Map (method -> DirectCallAdapter)
	selectors     sync.Map // package path -> *sync.Map (selector -> struct{})
	indexed       sync.Map // package path -> package version
	methodVersion atomic.Uint64
	indexMu       sync.Mutex
}

func (r *hostBindingRegistry) registerDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	r.indexMu.Lock()
	defer r.indexMu.Unlock()
	r.packages.Store(pkgPath, struct{}{})
	for selector, adapter := range bindings {
		externalKey := directCallSymbol(pkgPath, selector)
		r.adapters.Store(externalKey, adapter)
		selectors, _ := r.selectors.LoadOrStore(pkgPath, new(sync.Map))
		selectors.(*sync.Map).Store(selector, struct{}{})
	}
	r.indexed.Delete(pkgPath)
}

// HasDirectCalls reports whether adapters have been registered for pkgPath.
func HasDirectCalls(pkgPath string) bool {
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

// DirectCallMethodVersion changes when the receiver method index is refreshed.
func DirectCallMethodVersion() uint64 { return hostBindings.methodVersion.Load() }

// LookupDirectCallMethod finds an indexed method adapter for receiver.
func LookupDirectCallMethod(receiver reflect.Type, method string) (DirectCallAdapter, bool) {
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
	version := PackageVersion(pkgPath)
	if indexed, ok := r.indexed.Load(pkgPath); ok && indexed == version {
		return
	}
	r.indexMu.Lock()
	defer r.indexMu.Unlock()
	version = PackageVersion(pkgPath)
	if indexed, ok := r.indexed.Load(pkgPath); ok && indexed == version {
		return
	}
	updated := false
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
		updated = true
		return true
	})
	if updated {
		r.methodVersion.Add(1)
	}
	r.indexed.Store(pkgPath, version)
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

// RangeDirectCalls visits the registered adapters by qualified symbol.
func RangeDirectCalls(visit func(string, DirectCallAdapter)) {
	hostBindings.adapters.Range(func(k, v any) bool {
		if adapter := v.(DirectCallAdapter); adapter != nil {
			visit(k.(string), adapter)
		}
		return true
	})
}

// RegisterDirectCalls adds or replaces adapters and refreshes the method index
// for a loaded package. It leaves unloaded packages lazy. A nil adapter disables
// its binding without changing HasDirectCalls.
// Static calls capture their adapter when the interpreter is constructed.
func RegisterDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	hostBindings.registerDirectCalls(pkgPath, bindings)
	if pkg := packages[pkgPath].loaded(); pkg != nil {
		hostBindings.registerDirectCallMethods(pkgPath, pkg.NamedTypes)
	}
}

// LookupDirectCall finds the adapter registered for a qualified symbol.
func LookupDirectCall(key string) (DirectCallAdapter, bool) {
	value, ok := hostBindings.adapters.Load(key)
	if !ok {
		return nil, false
	}
	adapter := value.(DirectCallAdapter)
	return adapter, adapter != nil
}

//go:build ixgo_legacy_stack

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
	"reflect"
	"strings"
	"sync"

	"github.com/goplus/ixgo/reg"
	"github.com/goplus/reflectx"
)

// DirectCallContext gives an adapter access to the call's arguments and result.
//
// Deprecated: use reg.DirectCallContext instead.
type DirectCallContext = reg.DirectCallContext

// DirectCallArg returns the argument at index using its generated static type.
// A nil interface value is converted to the zero value of T.
//
// Deprecated: use reg.DirectCallArg instead.
func DirectCallArg[T any](ctx DirectCallContext, index int) T {
	return reg.DirectCallArg[T](ctx, index)
}

// DirectCallAdapter is a qexp-generated, reflection-free call adapter.
//
// Deprecated: use reg.DirectCallAdapter instead.
type DirectCallAdapter = reg.DirectCallAdapter

func bindDirectCall(interp *Interp, adapter DirectCallAdapter, result register, args []register) func(*frame) {
	return func(fr *frame) {
		interp.invokeDirectCall(fr, adapter, result, args)
	}
}

func (i *Interp) invokeDirectCall(fr *frame, adapter DirectCallAdapter, result register, args []register) {
	i.trackDeferFrame(fr)
	adapter(reg.NewDirectCallContext(&fr.stack, result, args))
}

func (i *Interp) trackDeferFrame(fr *frame) {
	if fr != nil && fr.deferid != 0 {
		i.deferMap.Store(fr.deferid, fr)
	}
}

// RegisterExternal registers an external variable address or func for the
// whole process. Method-shaped keys such as "(*net.Dialer).DialContext"
// override interface dispatch as well as direct calls. A per-Context
// Context.RegisterExternal with the same key takes precedence; passing nil
// here removes the global entry. Invalid values are reported and ignored.
//
// Deprecated: use reg.RegisterExternal instead.
func RegisterExternal(key string, i interface{}) {
	reg.RegisterExternal(key, i)
}

func lookupDirectCallBinding(externals *sync.Map, key string) (DirectCallAdapter, bool) {
	if externals != nil {
		if _, overridden := externals.Load(key); overridden {
			return nil, false
		}
	}
	if _, overridden := reg.LookupExternal(key); overridden {
		return nil, false
	}
	return reg.LookupDirectCall(key)
}

func resolveInvokeDirectCall(receiver reflect.Type, method string) (DirectCallAdapter, bool) {
	return reg.LookupDirectCallMethod(receiver, method)
}

func lookupRegisteredExternal(name string) (reflect.Value, bool) {
	return reg.LookupExternal(name)
}

func rangeRegisteredExternals(visit func(string, reflect.Value)) {
	reg.RangeExternals(visit)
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

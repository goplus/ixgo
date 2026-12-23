/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/reg"
)

// RegisterExternal registers an external variable address or func for this
// Context; pass a nil value to remove the key.
//
// Besides direct calls and variable references, a method-shaped key such as
// "(*net.Dialer).DialContext" or "(time.Time).Year" overrides interface
// method dispatch. When the receiver type has no interpreted method set, the
// precedence is override, then direct-call adapter, then native method; an
// interpreted method (msets) always wins. A value-form registration "(T).M"
// also covers invoke sites holding *T (the pointer is dereferenced first);
// a pointer key "(*T).M" requires a *T replacement. The replacement's
// receiver parameter must match the key's receiver type (an empty interface
// is also accepted) or the interpreter panics naming the key. A per-Context
// registration wins over a process-global RegisterExternal key; the nil form
// removes only the Context entry. Later registrations take effect on
// already-compiled invoke sites. Invalid values are logged and ignored.
func (ctx *Context) RegisterExternal(key string, i interface{}) {
	if i == nil {
		if _, loaded := ctx.override.LoadAndDelete(key); loaded {
			ctx.overrideVer.Add(1)
		}
		return
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Func, reflect.Ptr:
		ctx.override.Store(key, v)
		ctx.overrideVer.Add(1)
	default:
		log.Printf("register external %q: expected a pointer or function, got %v", key, v.Kind())
	}
}

// RegisterExternal registers a process-wide external function or variable.
// Deprecated: use reg.RegisterExternal.
func RegisterExternal(key string, value interface{}) { reg.RegisterExternal(key, value) }

// LookupExternal resolves an external binding, checking this Context first.
func (ctx *Context) LookupExternal(name string) (reflect.Value, bool) {
	if v, ok := ctx.override.Load(name); ok {
		return v.(reflect.Value), true
	}
	return reg.LookupExternal(name)
}

// ExternalVersion changes when a local or global external binding changes.
func (ctx *Context) ExternalVersion() uint64 {
	return ctx.overrideVer.Load() + reg.ExternalVersion()
}

// LookupExternalMethod resolves an override for a native interface receiver.
func (ctx *Context) LookupExternalMethod(typ reflect.Type, name string) (reflect.Value, bool) {
	return hostbind.LookupExternalMethod(typ, name, ctx.LookupExternal)
}

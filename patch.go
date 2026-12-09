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
	"fmt"
	"reflect"
	"regexp"
	"runtime"
	"strings"
)

// closureSymbol matches the compiler's symbol for an anonymous closure,
// e.g. main.main.func1. A plain ".func" substring is not enough: import
// paths like example.com/x.func/internal would be rejected by mistake.
var closureSymbol = regexp.MustCompile(`\.func[0-9]`)

// Patch replaces an exported function or method in the interpreter with
// replacement, deriving the override key automatically from target — the
// same mechanism RegisterExternal uses, minus the string key and exact
// signature bookkeeping. Both arguments must be functions of identical
// reflect type; target must be a named function (e.g. net.Dial) or a
// method expression (e.g. (*http.Client).Do, (*net.Dialer).DialContext,
// (time.Time).Year).
//
// Patch panics when target is not a function, is a method value or
// closure, or replacement has a different reflect type than target.
//
// The returned restore function cancels the patch: it reinstates whatever
// override was registered under the key before this patch, or removes the
// key if there was none, unless another override was registered in the
// meantime (restore then leaves that override alone). Register the patch
// before loading code: direct calls are classified at compile time and keep
// their resolution once compiled, while interface method dispatch resolves
// at run time and also honors overrides registered later.
//
//	restore := ctx.Patch(net.Dial, func(network, address string) (net.Conn, error) {
//		return nil, fmt.Errorf("blocked")
//	})
//	defer restore()
func (ctx *Context) Patch(target, replacement interface{}) (restore func()) {
	key := patchKey(target)
	tt, rt := reflect.TypeOf(target), reflect.TypeOf(replacement)
	if rt != tt {
		panic(fmt.Sprintf("ixgo: Patch %s: replacement type %v does not match target type %v", key, rt, tt))
	}
	old, _ := ctx.override.Load(key)
	repl := reflect.ValueOf(replacement)
	ctx.RegisterExternal(key, replacement)
	return func() {
		// Leave alone an override registered after the patch.
		if cur, _ := ctx.override.Load(key); !sameOverride(cur, repl) {
			return
		}
		if old == nil {
			ctx.override.Delete(key)
		} else {
			ctx.override.Store(key, old)
		}
	}
}

// sameOverride reports whether cur is the replacement installed by this
// patch (function and pointer values compare by identity).
func sameOverride(cur, repl interface{}) bool {
	if cur == nil {
		return repl == nil
	}
	rv, ok1 := cur.(reflect.Value)
	rv2, ok2 := repl.(reflect.Value)
	if !ok1 || !ok2 {
		return cur == repl
	}
	if !rv.IsValid() || !rv2.IsValid() || rv.Kind() != rv2.Kind() {
		return false
	}
	if rv.Kind() == reflect.Func || rv.Kind() == reflect.Ptr {
		return rv.Pointer() == rv2.Pointer()
	}
	return rv.Interface() == rv2.Interface()
}

// patchKey derives the RegisterExternal override key from a named function
// or method expression, e.g. net.Dial -> "net.Dial", (*http.Client).Do ->
// "(*net/http.Client).Do", (time.Time).Year -> "(time.Time).Year".
func patchKey(target interface{}) string {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Func {
		panic(fmt.Sprintf("ixgo: Patch target must be a function, got %v", v.Kind()))
	}
	name := runtime.FuncForPC(v.Pointer()).Name()
	if name == "" {
		panic("ixgo: Patch target must be a named function or method expression")
	}
	if strings.HasSuffix(name, "-fm") || closureSymbol.MatchString(name) {
		panic("ixgo: Patch target must be a named function or method expression, not a method value or closure")
	}
	// Method expression: the receiver is the first parameter. Classify by
	// looking the symbol's final segment up on the receiver type instead of
	// parsing the symbol, which cannot reliably tell pkg.T.M from pkg.Func
	// (import paths like yaml.v2 contain dots) and mis-keys value-receiver
	// methods whose symbol has no parentheses.
	if tt := v.Type(); tt.NumIn() > 0 {
		if recv, method, ok := methodExpressionOf(tt, name, v.Pointer()); ok {
			star := ""
			if recv.Kind() == reflect.Ptr {
				star = "*"
				recv = recv.Elem()
			}
			return "(" + star + recv.PkgPath() + "." + recv.Name() + ")." + method
		}
	}
	// Package-level function
	return name
}

// methodExpressionOf reports whether target is the method expression
// receiver.method: the symbol's final segment matches a method of the first
// parameter type, and its code pointer is the method itself (a coincidental
// package function with the same name would have a different pointer).
func methodExpressionOf(tt reflect.Type, name string, pc uintptr) (recv reflect.Type, method string, ok bool) {
	dot := strings.LastIndex(name, ".")
	if dot < 0 {
		return
	}
	method = name[dot+1:]
	recv = tt.In(0)
	if m, found := recv.MethodByName(method); found && m.Func.Pointer() == pc {
		return recv, method, true
	}
	return
}

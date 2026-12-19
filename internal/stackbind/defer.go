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

package stackbind

import (
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
)

func bindRecover(result register) interp.Instruction {
	return func(fr *frame) {
		if v := fr.Recover(); result >= 0 {
			fr.Set(result, v)
		}
	}
}

func bindPanicAt(arg register, source interp.Source) interp.Instruction {
	return func(fr *frame) { fr.RaisePanic(source, fr.Get(arg)) }
}

// A directly deferred recover cannot catch the owner's own panic, but can
// recover an outer panic if the owner is itself the deferred function.
func deferredRecover(fr *frame, _ []value) { fr.RecoverDeferred() }

// bindCapturedBuiltin resolves a builtin that executes after its arguments have been captured.
func bindCapturedBuiltin(source interp.Source, name string, interfaceArgs []bool) interp.DeferredBuiltin {
	switch name {
	case "print", "println":
		ln := name == "println"
		return func(fr *frame, args []value) { fr.Print(ln, interfaceArgs, args, nil) }
	case "panic":
		return func(fr *frame, args []value) { fr.RaisePanic(source, args[0]) }
	case "recover":
		return deferredRecover
	case "close":
		return func(_ *frame, args []value) { reflect.ValueOf(args[0]).Close() }
	case "copy":
		return func(_ *frame, args []value) { reflect.Copy(reflect.ValueOf(args[0]), reflect.ValueOf(args[1])) }
	case "clear":
		return func(_ *frame, args []value) { reflect.ValueOf(args[0]).Clear() }
	case "delete":
		return func(_ *frame, args []value) {
			m := reflect.ValueOf(args[0])
			m.SetMapIndex(mapKeyValue(m, args[1]), reflect.Value{})
		}
	}
	return nil
}

// capturedCall describes a lowered go or defer call. When Target, Closure and Method
// are unset, Receiver is the register containing the function value.
type capturedCall struct {
	Target        value
	Closure       *interp.Function
	Bindings      []register
	Receiver      register
	Method        string
	ResolveMethod methodResolver
	Args          []register
	Roots         []register
	Source        interp.Source
}

func (c capturedCall) capture(fr *frame) (value, []value) {
	target := c.Target
	var args []value
	switch {
	case c.Method != "":
		recv := fr.Get(c.Receiver)
		target = lookupMethod(fr, recv, reflect.TypeOf(recv), c.Method, c.Source, c.ResolveMethod, true)
		args = make([]value, len(c.Args)+1)
		args[0] = recv
	case c.Closure != nil:
		env := make([]value, len(c.Bindings))
		for j, reg := range c.Bindings {
			env[j] = fr.Get(reg)
		}
		target = &interp.Closure{Function: c.Closure, Env: env}
	case target == nil:
		target = fr.Get(c.Receiver)
	}
	if args == nil && len(c.Args) != 0 {
		args = make([]value, len(c.Args))
	}
	operands := args[len(args)-len(c.Args):]
	for j, reg := range c.Args {
		operands[j] = fr.Get(reg)
	}
	return target, args
}

// bind registers the call on the current frame, or on the owner addressed by
// a range-over-func defer-stack token when owner is a valid register.
func (c capturedCall) bind(owner register) interp.Instruction {
	if owner < 0 {
		return func(fr *frame) {
			target, args := c.capture(fr)
			fr.PushDefer(&interp.Defer{Fn: target, Args: args, Roots: captureRoots(fr, c.Roots)})
		}
	}
	return func(fr *frame) {
		token := fr.Get(owner)
		target, args := c.capture(fr)
		interp.PushOuterDefer(token, &interp.Defer{Fn: target, Args: args, Roots: captureRoots(fr, c.Roots)})
	}
}

// bindDeferredReturn reloads named result cells after running defers owned by
// the returning function, including those registered by range-over-func yields.
func bindDeferredReturn(run interp.Instruction, named []register) interp.Instruction {
	return func(fr *frame) {
		interp.RunDefers(fr)
		run(fr)
		for j, reg := range named {
			if reg >= 0 {
				if ptr := fr.Get(reg); ptr != nil {
					fr.Stack[j] = reflect.ValueOf(ptr).Elem().Interface()
				}
			}
		}
	}
}

// bindDeferStackPointer stores the token with the lowered unsafe pointer type so
// a yield closure can load it from a typed local.
func bindDeferStackPointer(dst register, typ reflect.Type) interp.Instruction {
	return func(fr *frame) {
		token := reflect.ValueOf(fr.DeferStackPointer())
		if token.Type() != typ {
			token = token.Convert(typ)
		}
		fr.Set(dst, token.Interface())
	}
}

func (c capturedCall) bindGo() interp.Instruction {
	if len(c.Roots) == 0 {
		return func(fr *frame) { fr.Go(c.capture(fr)) }
	}
	return func(fr *frame) {
		target, args := c.capture(fr)
		fr.GoWithRoots(target, args, captureRoots(fr, c.Roots))
	}
}

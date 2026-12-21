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

	"github.com/goplus/ixgo/reg"
)

// DirectFuncMaker builds a Go method value carrying a DirectFuncVal.
//
// Deprecated: use reg.DirectFuncMaker instead.
type DirectFuncMaker = reg.DirectFuncMaker

// DirectFuncVal is the payload embedded in a DirectFunc method receiver.
//
// Deprecated: use reg.DirectFuncVal instead.
type DirectFuncVal = reg.DirectFuncVal

type functionValue struct {
	interp *Interp
	pfn    *function
	typ    reflect.Type
	env    []value
}

func callDirectFunc(state any, args []any, discard bool) any {
	c := state.(*functionValue)
	caller := c.interp.tryDeferFrame()
	if discard {
		c.interp.callFunctionDiscardsResult(caller, c.pfn, args, c.env)
		return nil
	}
	return c.interp.callFunction(caller, c.pfn, args, c.env)
}

func (c *functionValue) callReflect(args []reflect.Value) []reflect.Value {
	return c.interp.callFunctionByReflect(c.interp.tryDeferFrame(), c.pfn, c.typ, args, c.env)
}

// RegisterDirectFunc registers a maker for functions of type typ.
//
// Deprecated: use reg.RegisterDirectFunc instead.
func RegisterDirectFunc(typ reflect.Type, maker DirectFuncMaker) {
	reg.RegisterDirectFunc(typ, maker)
}

// RegisterDirectFuncFor registers a DirectFunc for signature F.
//
// Deprecated: use reg.RegisterDirectFuncFor instead.
func RegisterDirectFuncFor[F any](bind func(DirectFuncVal) F) {
	reg.RegisterDirectFuncFor(bind)
}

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

// Package directfunc provides helpers for registering custom DirectFunc
// callback signatures.
//
// Common callback signatures, including scalar
// func() T results, are registered by
// github.com/goplus/ixgo/backend/runtime/directfunc, which the root ixgo
// package imports automatically. Standalone backend embedders must import that
// package themselves. Use this package
// when adding signatures or result types beyond the built-in set:
//
//	directfunc.RegisterResult[MyResult]()
//	directfunc.Register(func(c directfunc.Val) func(int) int {
//		return myFunc{c}.call
//	})
package directfunc

import (
	"reflect"

	"github.com/goplus/ixgo/reg"
)

// Val is the payload embedded as the first field of a custom DirectFunc
// method receiver.
type Val = reg.DirectFuncVal

// Maker builds a Go method value carrying a DirectFuncVal.
type Maker = reg.DirectFuncMaker

// Register registers bind for the callback signature F. A nil bind removes
// the registration. Existing function values retain their original entry
// identity after replacement or removal; keep the registration while those
// values are in use. Custom makers should return a method value whose receiver
// embeds Val as its first field.
func Register[F any](bind func(Val) F) {
	reg.RegisterDirectFuncFor[F](bind)
}

// RegisterType registers maker for typ. A nil maker removes the registration.
func RegisterType(typ reflect.Type, maker Maker) {
	reg.RegisterDirectFunc(typ, maker)
}

// Result is a zero-argument DirectFunc receiver that converts the callback
// result to T. Nil callback results produce the zero value of T.
type Result[T any] struct{ Val }

// Get invokes the callback and returns its result as T.
func (c Result[T]) Get() T {
	v := c.Call()
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// RegisterResult registers a wrapper for func() T where T is a custom result
// type. Common scalar result types are built into ixgo already.
func RegisterResult[T any]() {
	Register[func() T](func(c Val) func() T {
		return Result[T]{c}.Get
	})
}

/*
 * Copyright (c) 2023 The XGo Authors (xgo.dev). All rights reserved.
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

package typesutil

import (
	"go/types"
	"unsafe"
)

// -----------------------------------------------------------------------------

// A Scope maintains a set of objects and links to its containing
// (parent) and contained (children) scopes. Objects may be inserted
// and looked up by name. The zero value for Scope is a ready-to-use
// empty scope.
// ScopeDelete deletes an object from specified scope by its name.
func ScopeDelete(s *types.Scope, name string) types.Object {
	elems := (*Scope)(unsafe.Pointer(s)).elements()
	if o, ok := elems[name]; ok {
		delete(elems, name)
		return o
	}
	return nil
}

func SetFuncType(obj *types.Func, typ types.Type) {
	(*object)(unsafe.Pointer(obj)).typ = typ
}

func SetConstType(obj *types.Const, typ types.Type) {
	(*object)(unsafe.Pointer(obj)).typ = typ
}

func SetVarType(obj *types.Var, typ types.Type) {
	(*object)(unsafe.Pointer(obj)).typ = typ
}

// -----------------------------------------------------------------------------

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
	"go/ast"
	"go/types"
	"reflect"
	"strings"
)

func hasTypeParam(typ types.Type) bool {
	switch t := typ.(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		return t.TypeParams() != nil
	case *types.Signature:
		return t.TypeParams() != nil
	case *types.Alias:
		return t.TypeParams() != nil
	}
	return false
}

func (r *TypesLoader) hasTypeArgs(rt reflect.Type) bool {
	switch rt.Kind() {
	case reflect.Pointer:
		return r.hasTypeArgs(rt.Elem())
	case reflect.Slice:
		return r.hasTypeArgs(rt.Elem())
	case reflect.Array:
		return r.hasTypeArgs(rt.Elem())
	case reflect.Chan:
		return r.hasTypeArgs(rt.Elem())
	case reflect.Map:
		return r.hasTypeArgs(rt.Key()) || r.hasTypeArgs(rt.Elem())
	case reflect.Struct:
		if pkgPath := rt.PkgPath(); pkgPath != "" {
			if pkg, ok := r.packages[pkgPath]; ok && pkg.Complete() {
				name := rt.Name()
				var typeArgs string
				if n := strings.Index(name, "["); n != -1 {
					if end := strings.LastIndex(name, "]"); end != -1 {
						typeArgs = name[n+1 : end]
						name = name[:n]
					}
				}
				if obj := pkg.Scope().Lookup(name); obj != nil && len(typeArgs) > 0 {
					return true
				}
			}
		}
	}
	return false
}

func newTypesInfo() *types.Info {
	return &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Scopes:     make(map[ast.Node]*types.Scope),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Instances:  make(map[*ast.Ident]types.Instance),
	}
}

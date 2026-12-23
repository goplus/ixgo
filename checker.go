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

	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// MethodChecker returns a validator that reports whether method is valid for typ.
type MethodChecker func(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool

func defaultChecker(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool {
	return func(typ reflect.Type, method reflectx.Method) bool {
		if ast.IsExported(method.Name) {
			return true
		}
		if typ.PkgPath() != method.PkgPath {
			return true
		}
		return false
	}
}

func runtimeChecker(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool {
	rtyps := make(map[string]struct{})
	imthd := make(map[string]struct{})
	addIface := func(iface *types.Interface) {
		for i := 0; i < iface.NumMethods(); i++ {
			imthd[iface.Method(i).Name()] = struct{}{}
		}
	}
	ctx.Loader.Iterate(func(typ types.Type, value interface{}) {
		if iface, ok := typ.Underlying().(*types.Interface); ok {
			addIface(iface)
		}
	})
	for _, typ := range prog.RuntimeTypes() {
	retry:
		switch t := typ.(type) {
		case *types.Named:
			obj := t.Obj()
			if pkg := obj.Pkg(); pkg != nil {
				rtyps[pkg.Path()+"."+obj.Name()] = struct{}{}
			}
		case *types.Alias:
			typ = types.Unalias(t)
			goto retry
		}
	}
	return func(typ reflect.Type, method reflectx.Method) bool {
		if _, ok := rtyps[typ.PkgPath()+"."+typ.Name()]; ok {
			if ast.IsExported(method.Name) {
				return true
			}
			if typ.PkgPath() != method.PkgPath {
				if _, ok := imthd[method.Name]; ok {
					return true
				}
			}
		}
		return false
	}
}

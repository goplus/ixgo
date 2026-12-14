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
	"go/types"
	"reflect"
	"sync"

	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
	"golang.org/x/tools/go/ssa"
)

func staticDirectAdapter(fn *ssa.Function, source *Context) (DirectCallAdapter, bool) {
	if !directCallTypesCompatible(source, fn.Signature) {
		return nil, false
	}
	return lookupDirectCallBinding(&source.override, fn.String())
}

// direct calls use host Go values. A source-backed named type belongs to the
// interpreter's type universe, so crossing that boundary would produce two
// reflect types with the same printed name but different identities.
func directCallTypesCompatible(source *Context, sig *types.Signature) bool {
	if sig.Recv() != nil && !directCallTypeCompatible(source, sig.Recv().Type()) {
		return false
	}
	if !directCallTupleCompatible(source, sig.Params()) || !directCallTupleCompatible(source, sig.Results()) {
		return false
	}
	return true
}

func directCallTupleCompatible(source *Context, tuple *types.Tuple) bool {
	for i := 0; i < tuple.Len(); i++ {
		if !directCallTypeCompatible(source, tuple.At(i).Type()) {
			return false
		}
	}
	return true
}

func directCallTypeCompatible(source *Context, typ types.Type) bool {
	switch t := typ.(type) {
	case *types.Named:
		if obj := t.Obj(); obj.Pkg() != nil && source != nil && source.SourcePackage(obj.Pkg().Path()) != nil {
			return false
		}
		return true
	case *types.Pointer:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Slice:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Array:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Map:
		return directCallTypeCompatible(source, t.Key()) && directCallTypeCompatible(source, t.Elem())
	case *types.Chan:
		return directCallTypeCompatible(source, t.Elem())
	case *types.Signature:
		return directCallTypesCompatible(source, t)
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if !directCallTypeCompatible(source, t.Field(i).Type()) {
				return false
			}
		}
	}
	return true
}

func findExternFunc(interp *Interp, externals *sync.Map, loader Loader, fn *ssa.Function) (ext reflect.Value, ok bool) {
	fnName := fn.String()
	ext, ok = findExternValue(externals, fnName)
	if ok {
		typ := interp.preToType(fn.Type())
		ftyp := ext.Type()
		if typ != ftyp && checkFuncCompatible(typ, ftyp) {
			ext = xtype.ConvertFuncValue(xtype.TypeOfType(typ), ext)
		}
		return
	}
	if fn.Pkg != nil {
		if recv := fn.Signature.Recv(); recv == nil {
			if pkg, found := loader.Installed(fn.Pkg.Pkg.Path()); found {
				ext, ok = pkg.Funcs[fn.Name()]
			}
		} else if typ, found := loader.LookupReflect(recv.Type()); found {
			if m, found := reflectx.MethodByName(typ, fn.Name()); found {
				ext, ok = m.Func, true
			}
		}
	}
	return
}

type installedHostPackages interface {
	Installed(string) (*Package, bool)
}

func lookupHostPackage(loader installedHostPackages, path string) (hostPackageBindings, bool) {
	pkg, ok := loader.Installed(path)
	if !ok {
		return hostPackageBindings{}, false
	}
	return hostPackageBindings{pkg.NamedTypes, pkg.AliasTypes, pkg.Interfaces, pkg.Funcs, pkg.Vars}, true
}

func findExternLinkFunc(externals *sync.Map, loader installedHostPackages, link *load.Linkname) (reflect.Value, bool) {
	if ext, ok := findExternValue(externals, link.PkgPath+"."+link.Name); ok {
		return ext, true
	}
	if pkg, ok := lookupHostPackage(loader, link.PkgPath); ok {
		return pkg.linkFunction(link.Name, link.Recv, link.Method)
	}
	return reflect.Value{}, false
}

func findExternVar(externals *sync.Map, loader installedHostPackages, pkgPath string, name string) (ext reflect.Value, ok bool) {
	fullName := pkgPath + "." + name
	if ext, ok = findExternValue(externals, fullName); ok {
		return
	}
	// check install pkg
	if pkg, found := loader.Installed(pkgPath); found {
		ext, ok = pkg.Vars[name]
	}
	return
}

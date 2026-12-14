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
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"sync"

	"github.com/goplus/ixgo/alias"
)

var (
	registerPkgs   = make(map[string]pkgLoad)
	registerPatchs = make(map[string][]interface{})
)

// PackageList return all register packages
func PackageList() (list []string) {
	for pkg := range registerPkgs {
		list = append(list, pkg)
	}
	sort.Strings(list)
	return
}

// LookupPackage lookup register pkgs
func LookupPackage(name string) (pkg *Package, ok bool) {
	if pload, ok := registerPkgs[name]; ok {
		return pload.Package(), true
	}
	return
}

type pkgLoad interface {
	Package() *Package
}

type baseLoad struct {
	pkg *Package
}

func (p *baseLoad) Package() *Package {
	return p.pkg
}

type lazyLoad struct {
	load func() *Package
}

func (p *lazyLoad) Package() *Package {
	pkg := p.load()
	hostBindings.registerDirectCallMethods(pkg.Path, pkg.NamedTypes)
	return pkg
}

// RegisterPackage register a pkg.
func RegisterPackage(pkg *Package) {
	if p, ok := registerPkgs[pkg.Path]; ok {
		p.Package().merge(pkg)
		return
	}
	registerPkgs[pkg.Path] = &baseLoad{pkg: pkg}
	hostBindings.registerDirectCallMethods(pkg.Path, pkg.NamedTypes)
}

// RegisterPackageLazy registers a pkg with lazy initialization.
func RegisterPackageLazy(pkg string, load func() *Package) {
	if p, ok := registerPkgs[pkg]; ok {
		p.Package().merge(load())
		return
	}
	registerPkgs[pkg] = &lazyLoad{load: sync.OnceValue(load)}
}

// RegisterPatch register pkg with "pkg@patch"
func RegisterPatch(pkg string, src ...interface{}) {
	registerPatchs[pkg] = append(registerPatchs[pkg], src...)
}

type TypedConst struct {
	Typ   reflect.Type
	Value constant.Value
}

type UntypedConst struct {
	Typ   string
	Value constant.Value
}

type Package struct {
	Interfaces    map[string]reflect.Type
	NamedTypes    map[string]reflect.Type
	AliasTypes    map[string]reflect.Type
	Vars          map[string]reflect.Value
	Funcs         map[string]reflect.Value
	TypedConsts   map[string]TypedConst
	UntypedConsts map[string]UntypedConst
	Deps          map[string]string // path -> name
	Alias         map[string]alias.Type
	Name          string
	Path          string
	Source        string
	Import        func(fset *token.FileSet, pkgs map[string]*types.Package) (*types.Package, error)
}

// merge same package
func (p *Package) merge(same *Package) {
	for k, v := range same.Interfaces {
		p.Interfaces[k] = v
	}
	for k, v := range same.NamedTypes {
		p.NamedTypes[k] = v
	}
	for k, v := range same.Vars {
		p.Vars[k] = v
	}
	for k, v := range same.Funcs {
		p.Funcs[k] = v
	}
	for k, v := range same.UntypedConsts {
		p.UntypedConsts[k] = v
	}
	if same.Alias != nil {
		if p.Alias == nil {
			p.Alias = make(map[string]alias.Type)
		}
		for k, v := range same.Alias {
			p.Alias[k] = v
		}
	}
	if p.Import == nil && same.Import != nil {
		p.Import = same.Import
	}
}

// RegisterDirectCalls registers generated direct-call bindings for pkgPath.
// Registration must finish before constructing an interpreter that uses the
// package. Later registrations replace bindings with the same selector.
func RegisterDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	hostBindings.registerDirectCalls(pkgPath, bindings)
	if pkg, ok := registerPkgs[pkgPath].(*baseLoad); ok {
		hostBindings.registerDirectCallMethods(pkgPath, pkg.pkg.NamedTypes)
	}
}

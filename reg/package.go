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

package reg

import (
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"sync"

	"github.com/goplus/ixgo/alias"
)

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

// Package registration is completed before interpreters use these descriptors.
var packages = make(map[string]packageEntry)

// PackageVersion changes when a registration for path is added or merged.
func PackageVersion(path string) uint64 { return packages[path].version }

type packageEntry struct {
	version uint64
	pkg     *Package
	load    func() *Package
}

func (e packageEntry) get() *Package {
	if e.load != nil {
		return e.load()
	}
	return e.pkg
}

// PackageList returns the registered paths in sorted order.
func PackageList() []string {
	var paths []string
	for path := range packages {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// HasPackage reports whether path is registered without loading it.
func HasPackage(path string) bool {
	_, ok := packages[path]
	return ok
}

// LookupPackage returns the registered descriptor, loading it on first use.
func LookupPackage(path string) (*Package, bool) {
	e, ok := packages[path]
	return e.get(), ok
}

// LookupEagerPackage returns the descriptor if path was first registered eagerly.
// It does not load lazy entries, even if they were subsequently merged.
func LookupEagerPackage(path string) (*Package, bool) {
	pkg := packages[path].pkg
	return pkg, pkg != nil
}

// RegisterPackage registers pkg or merges it into the existing descriptor.
// Register packages before constructing interpreters that use them.
func RegisterPackage(pkg *Package) {
	if old, ok := LookupPackage(pkg.Path); ok {
		old.merge(pkg)
		entry := packages[pkg.Path]
		entry.version++
		packages[pkg.Path] = entry
		return
	}
	packages[pkg.Path] = packageEntry{pkg: pkg, version: 1}
}

// RegisterPackageLazy registers a loader that runs once on first lookup.
// If path is already registered, load runs immediately to merge its descriptor.
func RegisterPackageLazy(path string, load func() *Package) {
	if old, ok := LookupPackage(path); ok {
		old.merge(load())
		entry := packages[path]
		entry.version++
		packages[path] = entry
		return
	}
	packages[path] = packageEntry{load: sync.OnceValue(load), version: 1}
}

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
	"sync/atomic"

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
	LocalVars     map[string]reflect.Type // zero-initialized variables owned by each interpreter
	Funcs         map[string]reflect.Value
	TypedConsts   map[string]TypedConst
	UntypedConsts map[string]UntypedConst
	Deps          map[string]string // path -> name
	Alias         map[string]alias.Type
	Name          string
	Path          string
	HostPath      string // compiled package path when it differs from Path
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
	if len(same.LocalVars) != 0 {
		if p.LocalVars == nil {
			p.LocalVars = make(map[string]reflect.Type)
		}
		for k, v := range same.LocalVars {
			p.LocalVars[k] = v
		}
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
	lazy    *lazyPackage
}

type lazyPackage struct {
	load func() *Package
	pkg  atomic.Pointer[Package]
}

func (e packageEntry) loaded() *Package {
	if e.lazy != nil {
		return e.lazy.pkg.Load()
	}
	return e.pkg
}

func (e packageEntry) get() *Package {
	if e.lazy != nil {
		return e.lazy.load()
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

// LookupPackage returns the registered descriptor, loading it on first use
// and updating its direct-call method index.
func LookupPackage(path string) (*Package, bool) {
	e, ok := packages[path]
	if !ok {
		return nil, false
	}
	pkg := e.get()
	if pkg != nil {
		hostBindings.registerDirectCallMethods(pkg.Path, pkg.NamedTypes)
	}
	return pkg, true
}

// LookupEagerPackage returns the descriptor if path was first registered eagerly.
// It does not load lazy entries, even if they were subsequently merged.
func LookupEagerPackage(path string) (*Package, bool) {
	pkg := packages[path].pkg
	return pkg, pkg != nil
}

// RegisterPackage registers pkg or merges it into the existing descriptor.
// It updates the direct-call method index. Register packages before constructing
// interpreters that use them.
func RegisterPackage(pkg *Package) {
	if entry, ok := packages[pkg.Path]; ok {
		old := entry.get()
		old.merge(pkg)
		entry.version++
		packages[pkg.Path] = entry
		hostBindings.registerDirectCallMethods(old.Path, old.NamedTypes)
		return
	}
	packages[pkg.Path] = packageEntry{pkg: pkg, version: 1}
	hostBindings.registerDirectCallMethods(pkg.Path, pkg.NamedTypes)
}

// RegisterPackageLazy registers a loader that runs once on first lookup.
// If path is already registered, load runs immediately to merge its descriptor
// and update the direct-call method index.
func RegisterPackageLazy(path string, load func() *Package) {
	if entry, ok := packages[path]; ok {
		old := entry.get()
		old.merge(load())
		entry.version++
		packages[path] = entry
		hostBindings.registerDirectCallMethods(old.Path, old.NamedTypes)
		return
	}
	lazy := new(lazyPackage)
	lazy.load = sync.OnceValue(func() *Package {
		pkg := load()
		lazy.pkg.Store(pkg)
		return pkg
	})
	packages[path] = packageEntry{lazy: lazy, version: 1}
}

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

import "github.com/goplus/ixgo/reg"

// PackageList returns the paths of registered packages.
func PackageList() []string { return reg.PackageList() }

// LookupPackage loads a registered package and indexes its direct-call methods.
func LookupPackage(path string) (*Package, bool) {
	pkg, ok := reg.LookupPackage(path)
	if ok {
		hostBindings.registerDirectCallMethods(pkg.Path, pkg.NamedTypes)
	}
	return pkg, ok
}

// RegisterPackage registers a package.
func RegisterPackage(pkg *Package) {
	reg.RegisterPackage(pkg)
	LookupPackage(pkg.Path)
}

// RegisterPackageLazy registers a package with lazy initialization.
func RegisterPackageLazy(path string, load func() *Package) {
	registered := reg.HasPackage(path)
	reg.RegisterPackageLazy(path, load)
	if registered {
		LookupPackage(path)
	}
}

// RegisterPatch register pkg with "pkg@patch"
func RegisterPatch(pkg string, src ...interface{}) {
	reg.RegisterPatch(pkg, src...)
}

type TypedConst = reg.TypedConst
type UntypedConst = reg.UntypedConst
type Package = reg.Package

// RegisterDirectCalls registers generated direct-call bindings for pkgPath.
// Registration must finish before constructing an interpreter that uses the
// package. Later registrations replace bindings with the same selector.
func RegisterDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	hostBindings.registerDirectCalls(pkgPath, bindings)
	if pkg, ok := reg.LookupEagerPackage(pkgPath); ok {
		hostBindings.registerDirectCallMethods(pkgPath, pkg.NamedTypes)
	}
}

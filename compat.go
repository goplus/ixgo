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
	"reflect"

	"github.com/goplus/ixgo/reg"
)

type DirectCallAdapter = reg.DirectCallAdapter
type DirectCallContext = reg.DirectCallContext

// DirectCallArg returns the argument at index using its generated static type.
// A nil interface value is converted to the zero value of T.
//
// Deprecated: use reg.DirectCallArg instead.
func DirectCallArg[T any](ctx DirectCallContext, index int) T {
	return reg.DirectCallArg[T](ctx, index)
}

type DirectFuncMaker = reg.DirectFuncMaker
type DirectFuncVal = reg.DirectFuncVal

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

// PackageList returns the paths of registered packages.
//
// Deprecated: use reg.PackageList instead.
func PackageList() []string { return reg.PackageList() }

// LookupPackage loads a registered package and indexes its direct-call methods.
//
// Deprecated: use reg.LookupPackage instead.
func LookupPackage(path string) (*Package, bool) { return reg.LookupPackage(path) }

// RegisterPackage registers a package.
//
// Deprecated: use reg.RegisterPackage instead.
func RegisterPackage(pkg *Package) { reg.RegisterPackage(pkg) }

// RegisterPackageLazy registers a package with lazy initialization.
//
// Deprecated: use reg.RegisterPackageLazy instead.
func RegisterPackageLazy(path string, load func() *Package) { reg.RegisterPackageLazy(path, load) }

// RegisterPatch register pkg with "pkg@patch".
//
// Deprecated: use reg.RegisterPatch instead.
func RegisterPatch(pkg string, src ...interface{}) {
	reg.RegisterPatch(pkg, src...)
}

// TypedConst describes a typed registered constant.
//
// Deprecated: use reg.TypedConst instead.
type TypedConst = reg.TypedConst

// UntypedConst describes an untyped registered constant.
//
// Deprecated: use reg.UntypedConst instead.
type UntypedConst = reg.UntypedConst

// Package describes a registered package.
//
// Deprecated: use reg.Package instead.
type Package = reg.Package

// RegisterDirectCalls registers generated direct-call bindings for pkgPath.
// Registration must finish before constructing an interpreter that uses the
// package. Later registrations replace bindings with the same selector.
//
// Deprecated: use reg.RegisterDirectCalls instead.
func RegisterDirectCalls(pkgPath string, bindings map[string]DirectCallAdapter) {
	reg.RegisterDirectCalls(pkgPath, bindings)
}

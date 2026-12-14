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
	"go/types"
	"reflect"

	"github.com/goplus/ixgo/internal/typesrecord"
	"golang.org/x/tools/go/types/typeutil"
)

type FindMethod = typesrecord.FindMethod
type TypesRecord = typesrecord.TypesRecord

// TypeLookup maps between Go types and registered host types.
type TypeLookup = typesrecord.TypeLookup

// NewTypesRecord creates a runtime type converter using the supplied method-set cache.
// When multipleInterp is true, the converter uses an independent reflection context.
func NewTypesRecord(methodSets *typeutil.MethodSetCache, lookup TypeLookup, finder FindMethod, nested map[*types.Named]int, multipleInterp, checkXGo bool) *TypesRecord {
	return typesrecord.New(methodSets, lookup, finder, nested, multipleInterp, checkXGo)
}

// Keep the package identity of this marker in bytecode artifacts.
type _unused struct{}

var tyUnusedFunc = reflect.TypeFor[func(_unused)]()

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
	"strings"
	"testing"
)

// TestOverrideBareInterp verifies the override helpers tolerate an Interp built
// without a runtimeConfig, like the direct-call benchmarks construct.
func TestOverrideBareInterp(t *testing.T) {
	interp := &Interp{preloadTypes: map[types.Type]reflect.Type{
		types.Typ[types.Int]: reflect.TypeOf(int(0)),
	}}
	if m := interp.overrideMap(); m != nil {
		t.Fatal("bare interp overrideMap should be nil")
	}
	if ext, ok := findOverrideInvokeMethod(interp, reflect.TypeOf(&strings.Reader{}), "Len"); ok || ext.IsValid() {
		t.Fatalf("bare interp resolved an override: %v", ext)
	}
	if v := interp.overrideVersion(); v != hostBindings.externalVer.Load() {
		t.Fatalf("overrideVersion mismatch: %d", v)
	}
}

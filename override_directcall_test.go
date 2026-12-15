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

package ixgo_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg"
	odchost "github.com/goplus/ixgo/testdata/override_directcall/host"
)

const overrideDirectCallHostPkgPath = "github.com/goplus/ixgo/testdata/override_directcall/host"

// TestOverrideInterfaceWithDirectCall verifies that a RegisterExternal
// override beats a direct-call adapter reached through interface dispatch.
// The adapter is registered dynamically for a test-only host package, so the
// global direct-call registry stays isolated from other tests.
func TestOverrideInterfaceWithDirectCall(t *testing.T) {
	ixgo.RegisterPackage(&ixgo.Package{
		Name:          "host",
		Path:          overrideDirectCallHostPkgPath,
		Interfaces:    map[string]reflect.Type{},
		NamedTypes:    map[string]reflect.Type{"T": reflect.TypeOf(odchost.T{})},
		AliasTypes:    map[string]reflect.Type{},
		Vars:          map[string]reflect.Value{},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{},
	})
	ixgo.RegisterDirectCalls(overrideDirectCallHostPkgPath, map[string]ixgo.DirectCallAdapter{
		"(*T).Value": func(ctx ixgo.DirectCallContext) { ctx.SetResult(777) },
	})

	const source = `package main
import host "github.com/goplus/ixgo/testdata/override_directcall/host"
func main() {
	var id interface{ Value() int } = &host.T{}
	println("V:", id.Value())
}
`
	// Without an override the adapter runs.
	ctx := ixgo.NewContext(0)
	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "V: 777") {
		t.Fatalf("adapter not used without override: %q", got)
	}

	// The override wins over the adapter.
	ctx2 := ixgo.NewContext(0)
	ctx2.RegisterExternal("(*"+overrideDirectCallHostPkgPath+".T).Value", func(v interface{}) int {
		return 999
	})
	out.Reset()
	ctx2.SetPrintOutput(&out)
	if _, err := ctx2.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "V: 999") {
		t.Errorf("adapter-bound interface invoke not patched: %q", got)
	}
}

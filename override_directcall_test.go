//go:build patchdirectcall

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

// TestOverrideInterfaceWithDirectCall verifies that a RegisterExternal
// override beats an adapter-bound method reached through interface dispatch.
// The CLI links directcall packages, so a bypass here would be fail-open.
//
// This file carries the patchdirectcall build tag: linking directcall
// packages registers global direct-call bindings, which would change how the
// instruction description tests classify calls. Run it explicitly with
// go test -tags patchdirectcall -run TestOverrideInterfaceWithDirectCall.
import (
	"bytes"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/directcall/strings"
	_ "github.com/goplus/ixgo/pkg"
)

func TestOverrideInterfaceWithDirectCall(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	var r interface{ Len() int } = strings.NewReader("hi")
	println("LEN:", r.Len())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*strings.Reader).Len", func(r *strings.Reader) int {
		return 999
	})
	defer ctx.RegisterExternal("(*strings.Reader).Len", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 999") {
		t.Errorf("adapter-bound interface invoke not patched: %q", got)
	}
}

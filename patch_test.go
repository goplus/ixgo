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
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg"
)

// TestPatch demonstrates Patch intercepting two call forms:
//   - named function:    strings.ToUpper    (key "strings.ToUpper")
//   - method expression: (*strings.Reader).Len (key "(*strings.Reader).Len")
func TestPatch(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	println(strings.ToUpper("hello"))
	r := strings.NewReader("hello")
	println("LEN:", r.Len())
}
`
	ctx := ixgo.NewContext(0)
	restore := ctx.Patch(strings.ToUpper, func(s string) string {
		return "PATCHED-UPPER"
	})
	defer restore()
	restore2 := ctx.Patch((*strings.Reader).Len, func(r *strings.Reader) int {
		return 999
	})
	defer restore2()

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "PATCHED-UPPER") {
		t.Errorf("named function not patched: %q", got)
	}
	if !strings.Contains(got, "LEN: 999") {
		t.Errorf("method expression not patched: %q", got)
	}
}

// TestPatchInterfaceInvoke verifies that a RegisterExternal override also
// applies to interface method dispatch (ssa invoke), which previously
// bypassed the override map entirely.
func TestPatchInterfaceInvoke(t *testing.T) {
	const source = `package main
import ("context"; "net")
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &net.Dialer{}
	conn, err := id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("IFACE-ERR:", err.Error()) } else { conn.Close(); println("IFACE-OK") }
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("patched dialer")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "IFACE-ERR: patched dialer") {
		t.Errorf("interface invoke not patched: %q", got)
	}
}

// TestPatchValueReceiverInterface verifies an override on a value-receiver
// method reached through interface dispatch (non-pointer key form).
func TestPatchValueReceiverInterface(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(time.Time).Year", func(t time.Time) int {
		return 999
	})
	defer ctx.RegisterExternal("(time.Time).Year", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "YEAR: 999") {
		t.Errorf("value-receiver interface invoke not patched: %q", got)
	}
}

func TestPatchRejectsClosure(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Patch accepted a closure")
		}
	}()
	ctx := ixgo.NewContext(0)
	ctx.Patch(func(int) int { return 0 }, func(int) int { return 1 })
}

func TestPatchRejectsMethodValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Patch accepted a method value")
		}
	}()
	ctx := ixgo.NewContext(0)
	r := strings.NewReader("x")
	ctx.Patch(r.Len, func() int { return 1 })
}

func TestPatchRejectsTypeMismatch(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Patch accepted a mismatched replacement type")
		}
	}()
	ctx := ixgo.NewContext(0)
	ctx.Patch(strings.ToUpper, func(int) int { return 0 })
}

func TestPatchRejectsNonFunction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Patch accepted a non-function target")
		}
	}()
	ctx := ixgo.NewContext(0)
	ctx.Patch(42, func() {})
}

// TestPatchRestorePreservesPreviousOverride verifies that restore reinstates
// an override registered before the patch instead of deleting the key.
func TestPatchRestorePreservesPreviousOverride(t *testing.T) {
	const source = `package main
import "strings"
func main() { println(strings.ToUpper("x")) }
`
	run := func(ctx *ixgo.Context) string {
		var out bytes.Buffer
		ctx.SetPrintOutput(&out)
		if _, err := ctx.RunFile("main.go", source, nil); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("strings.ToUpper", func(s string) string { return "OUTER" })
	restore := ctx.Patch(strings.ToUpper, func(s string) string { return "INNER" })
	if got := run(ctx); !strings.Contains(got, "INNER") {
		t.Fatalf("patch not applied: %q", got)
	}
	restore()
	if got := run(ctx); !strings.Contains(got, "OUTER") {
		t.Errorf("restore destroyed a prior override: %q", got)
	}
}

// TestPatchNoOverride verifies that interface dispatch behaves natively when
// no override is registered (covers the fast-path guard).
func TestPatchNoOverride(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	var r interface{ Len() int } = strings.NewReader("hi")
	println("LEN:", r.Len())
}
`
	ctx := ixgo.NewContext(0)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("native interface invoke changed: %q", got)
	}
}

// TestPatchValueReceiverViaPointer verifies that a value-receiver override
// also matches when the interface holds a pointer to the type (the key
// falls back from the pointer form to the value form).
func TestPatchValueReceiverViaPointer(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = &time.Time{}
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(time.Time).Year", func(t time.Time) int {
		return 999
	})
	defer ctx.RegisterExternal("(time.Time).Year", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "YEAR: 999") {
		t.Errorf("value-receiver override missed via pointer receiver: %q", got)
	}
}

// TestPatchValueReceiverMethod verifies Patch derives the parenthesized key
// for a value-receiver method expression, whose runtime symbol has no
// parentheses (e.g. time.Time.Year).
func TestPatchValueReceiverMethod(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	restore := ctx.Patch(time.Time.Year, func(t time.Time) int { return 999 })
	defer restore()

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "YEAR: 999") {
		t.Errorf("value-receiver method expression not patched: %q", got)
	}
}

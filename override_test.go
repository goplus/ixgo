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

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg"
)

// TestNoOverrideNative verifies that interface dispatch behaves natively when
// no override is registered (covers the fast-path guard).
func TestNoOverrideNative(t *testing.T) {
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

// TestOverrideFallbackMiss verifies that the pointer-key miss on
// (*strings.Reader).Len falls back to the value key, misses there too (no
// value-form override is registered), and runs the native method. The
// unrelated net.Dial override only keeps the lookup path enabled.
func TestOverrideFallbackMiss(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	var r interface{ Len() int } = strings.NewReader("hi")
	println("LEN:", r.Len())
}
`
	ctx := ixgo.NewContext(0)
	// Any override disables the fast path, so this unrelated key still gets
	// looked up and misses.
	ctx.RegisterExternal("net.Dial", func(network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("x")
	})
	defer ctx.RegisterExternal("net.Dial", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("unexpected override effect: %q", got)
	}
}

// TestOverrideNoStrictNoResult covers the NoStrict stub path for a function
// with no results.
func TestOverrideNoStrictNoResult(t *testing.T) {
	const source = `package main
func f()
func main() {
	println(100)
}
`
	ctx := ixgo.NewContext(ixgo.EnableNoStrict)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

// TestOverrideDirectMethodCall verifies an override on a direct (non-interface)
// method call: the compile-time method resolution consults the override map.
func TestOverrideDirectMethodCall(t *testing.T) {
	const source = `package main
import ("context"; "net")
func main() {
	d := &net.Dialer{}
	conn, err := d.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("ERR:", err.Error()) } else { conn.Close(); println("OK") }
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("patched direct")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "ERR: patched direct") {
		t.Errorf("direct method call not overridden: %q", got)
	}
}

// TestNoOverrideEmbeddedNative verifies that a promoted method on an embedded
// native type without a registered override falls through to the native
// method (covers the declaring-type lookup miss path).
func TestNoOverrideEmbeddedNative(t *testing.T) {
	const source = `package main
import "strings"
type W struct{ *strings.Reader }
func (w *W) Self() int { return 1 }
func main() {
	var id interface{ Len() int } = &W{strings.NewReader("hi")}
	println("LEN:", id.Len())
}
`
	ctx := ixgo.NewContext(0)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("embedded native method changed: %q", got)
	}
}

// TestOverrideGlobalFrameExtern verifies that a process-global extern with the
// hidden interpreter frame parameter ((reflect.Value).Pointer) still works
// through interface dispatch: it is accepted by receiver validation and called
// through the frame-aware path, including the pointer-receiver value-key
// fallback.
func TestOverrideGlobalFrameExtern(t *testing.T) {
	const source = `package main
import "reflect"
func main() {
	var v interface{ Pointer() uintptr } = reflect.ValueOf((*int)(nil))
	println("PTR-OK:", v.Pointer() == 0)
}
`
	ctx := ixgo.NewContext(0)
	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "PTR-OK: true") {
		t.Errorf("frame extern via interface failed: %q", got)
	}

	// A *reflect.Value receiver misses the pointer key and falls back to the
	// value-form frame extern, which the adaption must keep frame-aware.
	const pointerSource = `package main
import "reflect"
func main() {
	v := reflect.ValueOf((*int)(nil))
	var id interface{ Pointer() uintptr } = &v
	println("PTR2-OK:", id.Pointer() == 0)
}
`
	out.Reset()
	ctx2 := ixgo.NewContext(0)
	ctx2.SetPrintOutput(&out)
	if _, err := ctx2.RunFile("main.go", pointerSource, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "PTR2-OK: true") {
		t.Errorf("frame extern value-key fallback failed: %q", got)
	}

	// A promoted method from an embedded type whose declaring extern is
	// frame-prefixed must stay frame-aware through the embedded adaption.
	const embeddedSource = `package main
import "reflect"
type W struct{ reflect.Value }
func main() {
	w := &W{reflect.ValueOf((*int)(nil))}
	var id interface{ Pointer() uintptr } = w
	println("EMBED-PTR-OK:", id.Pointer() == 0)
}
`
	out.Reset()
	ctx3 := ixgo.NewContext(0)
	ctx3.SetPrintOutput(&out)
	if _, err := ctx3.RunFile("main.go", embeddedSource, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "EMBED-PTR-OK: true") {
		t.Errorf("frame extern embedded adaption failed: %q", got)
	}
}

// TestOverridePolymorphicInvokeSites verifies that one invoke site seeing
// multiple receiver types keeps resolving each type correctly.
func TestOverridePolymorphicInvokeSites(t *testing.T) {
	const source = `package main
import ("bytes"; "strings")
func main() {
	xs := []interface{ Len() int }{strings.NewReader("hi"), bytes.NewBufferString("abc"), strings.NewReader("abcd")}
	for _, x := range xs {
		println("N:", x.Len())
	}
}
`
	ctx := ixgo.NewContext(0)
	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"N: 2", "N: 3", "N: 4"} {
		if !strings.Contains(got, want) {
			t.Errorf("polymorphic invoke site missing %q: %q", want, got)
		}
	}
}

const overrideDirectCallHostPkgPath = "github.com/goplus/ixgo/testdata/override_directcall/host"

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
	"database/sql"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg"
	odchost "github.com/goplus/ixgo/testdata/override_directcall/host"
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

func TestOverrideInterfaceInvoke(t *testing.T) {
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

// TestOverrideValueReceiverInterface verifies an override on a value-receiver
// method reached through interface dispatch (non-pointer key form).
func TestOverrideValueReceiverInterface(t *testing.T) {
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

// TestOverrideValueReceiverViaPointer verifies that a value-receiver override
// also matches when the interface holds a pointer to the type (the key falls
// back from the pointer form to the value form, and the *T receiver is
// dereferenced before the replacement runs).
func TestOverrideValueReceiverViaPointer(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = &time.Time{}
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	// The replacement uses its argument, so a missing dereference would fail.
	ctx.RegisterExternal("(time.Time).Year", func(t time.Time) int {
		return 1000 + t.Year()
	})
	defer ctx.RegisterExternal("(time.Time).Year", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "YEAR: 1001") {
		t.Errorf("value-receiver override missed via pointer receiver: %q", got)
	}
}

// TestOverrideRegisteredAfterInvoke verifies that a RegisterExternal call made
// after an invoke site resolved still takes effect: the per-receiver invoke
// cache is invalidated when the override version changes.
func TestOverrideRegisteredAfterInvoke(t *testing.T) {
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
	interp, err := ctx.LoadInterp("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	run := func() string {
		out.Reset()
		interp.RunFunc("main")
		return out.String()
	}
	if got := run(); !strings.Contains(got, "LEN: 2") {
		t.Fatalf("first run: %q", got)
	}
	const key = "(*strings.Reader).Len"
	ixgo.RegisterExternal(key, func(*strings.Reader) int { return 100 })
	defer ixgo.RegisterExternal(key, nil)
	other, err := ixgo.NewContext(0).LoadInterp("main.go", `package main
import "strings"
func length() int { var r interface{ Len() int } = strings.NewReader("hi"); return r.Len() }
func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		binding any
		want    string
	}{
		{func(*strings.Reader) int { return 999 }, "LEN: 999"},
		{func(*strings.Reader) int { return 555 }, "LEN: 555"},
		{nil, "LEN: 100"},
	} {
		ctx.RegisterExternal(key, step.binding)
		if got := run(); !strings.Contains(got, step.want) {
			t.Errorf("after RegisterExternal: got %q, want %q", got, step.want)
		}
		if got, err := other.RunFunc("length"); err != nil || got != 100 {
			t.Errorf("other context returned %v, %v; want global binding result 100", got, err)
		}
	}
	ixgo.RegisterExternal(key, nil)
	if got := run(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("after removing global binding: %q", got)
	}
}

// TestAdaptValueReceiverMismatch verifies that a value-receiver override whose
// replacement takes the wrong receiver type fails with a message naming the
// key, instead of an opaque reflect error.
func TestAdaptValueReceiverMismatch(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = &time.Time{}
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	// Wrong receiver: the replacement takes *time.Time.
	ctx.RegisterExternal("(time.Time).Year", func(t *time.Time) int {
		return 999
	})
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(time.Time).Year") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestAdaptValueReceiverNoParams verifies that a value-receiver override whose
// replacement takes no receiver at all fails with a message naming the key.
func TestAdaptValueReceiverNoParams(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = &time.Time{}
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(time.Time).Year", func() int { return 999 })
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(time.Time).Year") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestOverrideNilPointerReceiver verifies the nil-receiver guard on the
// dereferenced value-receiver override path.
func TestOverrideNilPointerReceiver(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var t *time.Time
	var id interface{ Year() int } = t
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(time.Time).Year", func(t time.Time) int { return 999 })
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "nil pointer") {
		t.Fatalf("expected nil-pointer panic, got %v", err)
	}
}

// TestOverrideValueReceiverMultiArg covers the argument-copy loop of the
// dereference adaption: a pointer receiver misses the pointer key, falls back
// to the value key, and the replacement takes an extra argument.
func TestOverrideValueReceiverMultiArg(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ AppendFormat([]byte, string) []byte } = &time.Time{}
	println("FMT:", string(id.AppendFormat(nil, "L")))
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(time.Time).AppendFormat", func(t time.Time, b []byte, layout string) []byte {
		return []byte("patched:" + layout)
	})
	defer ctx.RegisterExternal("(time.Time).AppendFormat", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "FMT: patched:L") {
		t.Errorf("multi-arg value-receiver override failed: %q", got)
	}
}

// TestOverrideDeferredInvoke verifies that a deferred interface method call
// (defer id.Method(...)) is intercepted by the override.
func TestOverrideDeferredInvoke(t *testing.T) {
	const source = `package main
import ("context"; "net")
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &net.Dialer{}
	defer id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
}
`
	ctx := ixgo.NewContext(0)
	called := false
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		called = true
		return nil, fmt.Errorf("patched defer")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("deferred invoke not overridden")
	}
}

// TestOverridePromotedMethod verifies that an override registered on an
// embedded native type intercepts interface dispatch through the embedding
// receiver, whose call-site key would otherwise miss.
func TestOverridePromotedMethod(t *testing.T) {
	const source = `package main
import ("context"; "net")
type W struct{ *net.Dialer }
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &W{&net.Dialer{}}
	conn, err := id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("ERR:", err.Error()) } else { conn.Close(); println("OK") }
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("patched embed")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "ERR: patched embed") {
		t.Errorf("promoted method not overridden: %q", got)
	}
}

// TestOverridePromotedMethodNested covers a two-level embedding chain: the
// declaring type is found by walking the embedded fields recursively.
func TestOverridePromotedMethodNested(t *testing.T) {
	const source = `package main
import ("context"; "net")
type X struct{ *net.Dialer }
type W struct{ *X }
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &W{&X{&net.Dialer{}}}
	conn, err := id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("ERR:", err.Error()) } else { conn.Close(); println("OK") }
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("patched nested")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "ERR: patched nested") {
		t.Errorf("nested promoted method not overridden: %q", got)
	}
}

// TestOverrideMutualEmbedding verifies that mutually recursive embedding (legal
// Go) terminates: the declaring-type walk tracks visited types.
func TestOverrideMutualEmbedding(t *testing.T) {
	const source = `package main
import "strings"
type A struct{ *B }
type B struct{ *A; *strings.Reader }
func build() *A {
	a := &A{}
	a.B = &B{A: a, Reader: strings.NewReader("hi")}
	return a
}
func main() {
	var id interface{ Len() int } = build()
	println("LEN:", id.Len())
}
`
	// No override registered: the native method runs.
	ctx := ixgo.NewContext(0)
	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("mutual embedding native dispatch changed: %q", got)
	}

	// An unrelated override is registered; the walk must still terminate.
	ctx2 := ixgo.NewContext(0)
	ctx2.RegisterExternal("net.Dial", func(network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("x")
	})
	defer ctx2.RegisterExternal("net.Dial", nil)
	out.Reset()
	ctx2.SetPrintOutput(&out)
	if _, err := ctx2.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 2") {
		t.Errorf("mutual embedding with latch on changed: %q", got)
	}

	// An override on the declaring type intercepts the call without recursing
	// forever.
	ctx3 := ixgo.NewContext(0)
	ctx3.RegisterExternal("(*strings.Reader).Len", func(r *strings.Reader) int { return 999 })
	defer ctx3.RegisterExternal("(*strings.Reader).Len", nil)
	out.Reset()
	ctx3.SetPrintOutput(&out)
	if _, err := ctx3.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 999") {
		t.Errorf("mutual embedding override missed: %q", got)
	}
}

// TestOverrideGlobalInterfaceInvoke verifies that a process-global
// RegisterExternal also intercepts interface dispatch, not just direct calls.
func TestOverrideGlobalInterfaceInvoke(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	var r interface{ Len() int } = strings.NewReader("hi")
	println("LEN:", r.Len())
}
`
	ixgo.RegisterExternal("(*strings.Reader).Len", func(r *strings.Reader) int { return 777 })
	defer ixgo.RegisterExternal("(*strings.Reader).Len", nil)

	ctx := ixgo.NewContext(0)
	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 777") {
		t.Errorf("global override not applied to interface invoke: %q", got)
	}
}

// TestOverrideNonFuncOverride verifies that a non-func value registered under a
// method key fails with a message naming the key instead of an opaque reflect
// panic.
func TestOverrideNonFuncOverride(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	v := 42
	ctx.RegisterExternal("(time.Time).Year", &v)
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(time.Time).Year") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestOverrideNonFuncFallbackOverride verifies the same key-naming panic on the
// value-key fallback path when the registered value is not a func.
func TestOverrideNonFuncFallbackOverride(t *testing.T) {
	const source = `package main
import "time"
func main() {
	var id interface{ Year() int } = &time.Time{}
	println("YEAR:", id.Year())
}
`
	ctx := ixgo.NewContext(0)
	v := 42
	ctx.RegisterExternal("(time.Time).Year", &v)
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(time.Time).Year") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestOverrideExactKeyNoParams verifies that a zero-parameter replacement
// registered under an exact method key fails with a message naming the key.
func TestOverrideExactKeyNoParams(t *testing.T) {
	const source = `package main
import "strings"
func main() {
	var r interface{ Len() int } = strings.NewReader("hi")
	println("LEN:", r.Len())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*strings.Reader).Len", func() int { return 999 })
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(*strings.Reader).Len") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestOverrideNilEmbeddedReceiver verifies the nil-receiver guard when the
// embedding pointer is nil on the promoted-method override path.
func TestOverrideNilEmbeddedReceiver(t *testing.T) {
	const source = `package main
import "strings"
type W struct{ *strings.Reader }
func main() {
	var w *W
	var id interface{ Len() int } = w
	println("LEN:", id.Len())
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*strings.Reader).Len", func(r *strings.Reader) int { return 999 })
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "nil pointer") {
		t.Fatalf("expected nil-pointer panic, got %v", err)
	}
}

// TestOverrideInterpretedCallSiteKey verifies that an override registered under
// the call-site key of an interpreted type (the embedding receiver) is reached
// when the invoked method is promoted and thus missing from the method set.
// The empty-interface replacement receiver is legal because it cannot fail on
// assignability.
func TestOverrideInterpretedCallSiteKey(t *testing.T) {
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
	ctx.RegisterExternal("(*main.W).Len", func(v interface{}) int { return 999 })
	defer ctx.RegisterExternal("(*main.W).Len", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "LEN: 999") {
		t.Errorf("call-site key override missed: %q", got)
	}
}

// TestOverridePromotedMethodUnnamed covers the unnamed-embedding case (the
// call-site type has no package path, so only the declaring-type lookup can
// reach the override).
func TestOverridePromotedMethodUnnamed(t *testing.T) {
	const source = `package main
import ("context"; "net")
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &struct{ *net.Dialer }{&net.Dialer{}}
	conn, err := id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("ERR:", err.Error()) } else { conn.Close(); println("OK") }
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d *net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("patched unembed")
	})
	defer ctx.RegisterExternal("(*net.Dialer).DialContext", nil)

	var out bytes.Buffer
	ctx.SetPrintOutput(&out)
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "ERR: patched unembed") {
		t.Errorf("unnamed promoted method not overridden: %q", got)
	}
}

// TestOverrideExactKeyMismatch verifies that an exact-key override whose
// replacement takes the wrong receiver fails with a message naming the key.
func TestOverrideExactKeyMismatch(t *testing.T) {
	const source = `package main
import ("context"; "net")
func main() {
	var id interface{ DialContext(ctx context.Context, network, address string) (net.Conn, error) } = &net.Dialer{}
	conn, err := id.DialContext(context.Background(), "tcp", "127.0.0.1:1")
	if err != nil { println("ERR:", err.Error()) } else { conn.Close(); println("OK") }
}
`
	ctx := ixgo.NewContext(0)
	// Wrong receiver: the replacement takes a value receiver.
	ctx.RegisterExternal("(*net.Dialer).DialContext", func(d net.Dialer, c context.Context, network, address string) (net.Conn, error) {
		return nil, fmt.Errorf("x")
	})
	_, err := ctx.RunFile("main.go", source, nil)
	if err == nil || !strings.Contains(err.Error(), "(*net.Dialer).DialContext") {
		t.Fatalf("expected panic naming the key, got %v", err)
	}
}

// TestOverrideVariadicInvokeAdapter verifies variadic arguments reach the
// replacement intact through the invoke adapters: reflect.MakeFunc delivers
// the variadic tail as a slice, so forwarding must use CallSlice.
func TestOverrideVariadicInvokeAdapter(t *testing.T) {
	const directSource = `package main
import "database/sql"
func main() {
	var db *sql.DB
	var id interface{ Exec(string, ...any) (sql.Result, error) } = db
	_, _ = id.Exec("q", 1, 2)
	println("DONE")
}
`
	const embeddedSource = `package main
import "database/sql"
type W struct{ *sql.DB }
func main() {
	w := &W{}
	var id interface{ Exec(string, ...any) (sql.Result, error) } = w
	_, _ = id.Exec("q", 1, 2)
	println("DONE")
}
`
	const valueSource = `package main
import "database/sql"
func main() {
	var db sql.DB
	var id interface{ Exec(string, ...any) (sql.Result, error) } = &db
	_, _ = id.Exec("q", 1, 2)
	println("DONE")
}
`
	cases := []struct {
		name     string
		key      string
		receiver bool // replacement takes *sql.DB (pointer) or sql.DB (value)
		source   string
	}{
		{"direct", "(*database/sql.DB).Exec", true, directSource},
		{"embedded", "(*database/sql.DB).Exec", true, embeddedSource},
		{"value-fallback", "(database/sql.DB).Exec", false, valueSource},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			got := -1
			if c.receiver {
				ctx.RegisterExternal(c.key, func(db *sql.DB, query string, v ...any) (sql.Result, error) {
					got = len(v)
					return nil, nil
				})
			} else {
				ctx.RegisterExternal(c.key, func(db sql.DB, query string, v ...any) (sql.Result, error) {
					got = len(v)
					return nil, nil
				})
			}
			var out bytes.Buffer
			ctx.SetPrintOutput(&out)
			if _, err := ctx.RunFile("main.go", c.source, nil); err != nil {
				t.Fatal(err)
			}
			if got != 2 {
				t.Errorf("variadic args not preserved: replacement saw %d args, output %q", got, out.String())
			}
		})
	}
}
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

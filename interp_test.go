// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ixgo_test

// This test runs the SSA interpreter over sample Go programs.
// Because the interpreter requires intrinsics for assembly
// functions and many low-level runtime routines, it is inherently
// not robust to evolutionary change in the standard library.
// Therefore the test cases are restricted to programs that
// use a fake standard library in testdata/src containing a tiny
// subset of simple functions useful for writing assertions.
//
// We no longer attempt to interpret any real standard packages such as
// fmt or testing, as it proved too fragile.

import (
	"bytes"
	"context"
	"fmt"
	"go/types"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/goplus/ixgo/memo"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/loader"
	"golang.org/x/tools/go/ssa"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/buildtag"
	"github.com/goplus/ixgo/testdata/info"
	"github.com/goplus/ixgo/testdata/pkg"
	"github.com/goplus/ixgo/transform"

	_ "github.com/goplus/ixgo/pkg/bytes"
	_ "github.com/goplus/ixgo/pkg/errors"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/go/constant"
	_ "github.com/goplus/ixgo/pkg/io"
	_ "github.com/goplus/ixgo/pkg/iter"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/os"
	_ "github.com/goplus/ixgo/pkg/path/filepath"
	_ "github.com/goplus/ixgo/pkg/reflect"
	_ "github.com/goplus/ixgo/pkg/runtime"
	_ "github.com/goplus/ixgo/pkg/strings"
	_ "github.com/goplus/ixgo/pkg/sync"
	_ "github.com/goplus/ixgo/pkg/time"
	_ "github.com/goplus/ixgo/testdata/alias/github.com/goplus/ixgo/testdata/alias/msg"
	_ "github.com/goplus/ixgo/testdata/alias/github.com/goplus/ixgo/testdata/alias/pkg"
	_ "github.com/goplus/ixgo/testdata/direct_call/github.com/goplus/ixgo/testdata/direct_call/pkg"
)

// These are files in github.com/goplus/ixgo/testdata/.
var testdataTests = []string{
	"boundmeth.go",
	"complit.go",
	"defer.go",
	"fieldprom.go",
	"ifaceconv.go",
	"ifaceprom.go",
	"initorder.go",
	"methprom.go",
	"mrvchain.go",
	"range.go",
	"recover.go",
	"reflect.go",
	"static.go",
	"static.go",
	"issue23536.go",
	"tinyfin.go",
	"issue5963.go",
}

func runInput(t *testing.T, input string) bool {
	fmt.Println("Input:", input)
	start := time.Now()
	_, err := ixgo.Run(input, nil, 0)
	sec := time.Since(start).Seconds()
	if err != nil {
		t.Error(err)
		fmt.Printf("FAIL %0.3fs\n", sec)
		return false
	}
	fmt.Printf("PASS %0.3fs\n", sec)
	return true
}

// TestTestdataFiles runs the interpreter on testdata/*.go.
func TestTestdataFiles(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	var failures []string
	for _, input := range testdataTests {
		if !runInput(t, filepath.Join(cwd, "testdata", input)) {
			failures = append(failures, input)
		}
	}
	printFailures(failures)
}

func printFailures(failures []string) {
	if failures != nil {
		fmt.Println("The following tests failed:")
		for _, f := range failures {
			fmt.Printf("\t%s\n", f)
		}
	}
}

func TestLoopPhiParallelAssignment(t *testing.T) {
	src := `package main

func swapLoop(n int) (int, int) {
	x, y := 1, 2
	for i := 0; i < n; i++ {
		x, y = y, x
	}
	return x, y
}

func main() {
	tests := [...]struct{ n, x, y int }{
		{0, 1, 2},
		{1, 2, 1},
		{2, 1, 2},
		{3, 2, 1},
	}
	for _, test := range tests {
		x, y := swapLoop(test.n)
		if x != test.x || y != test.y {
			panic("bad swap")
		}
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterExternal(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("main.call", func(i, j int) int {
		return i * j
	})
	var v int = 200
	ctx.RegisterExternal("main.v", &v)
	src := `package main

func call(i, j int) int {
	return i+j
}

var v int

func main() {
	if n := call(10,20); n != 200 {
		panic(n)
	}
	if v != 200 {
		panic(v)
	}
}
`
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	// reset override func
	ctx.RegisterExternal("main.call", nil)
	_, err = ctx.RunFile("main.go", src, nil)
	if err == nil || err.Error() != "30" {
		t.Fatal("must panic 30")
	}
}

func TestRegisterExternalBodyless(t *testing.T) {
	ctx := ixgo.NewContext(0)
	value := 10
	ctx.RegisterExternal("main.value", &value)
	ctx.RegisterExternal("main.sum", func(base int, args ...int) (int, int) {
		for _, arg := range args {
			base += arg
		}
		return base, len(args)
	})
	const src = `package main
var value int
func sum(base int, args ...int) (int, int)
func main() {
	f := sum
	n, count := f(value, 1, 2)
	if count != 2 { panic(count) }
	value = n
}
`
	if _, err := ctx.RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
	if value != 13 {
		t.Fatalf("external variable = %d; want 13", value)
	}
}

func TestOsExit(t *testing.T) {
	src := `package main

import "os"

func main() {
	os.Exit(-2)
}
`
	code, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if code != -2 {
		t.Fatalf("exit code %v, must -2", code)
	}
}

func TestOpAlloc(t *testing.T) {
	src := `package main

type T struct {
	n1 int
	n2 int
}

func (t T) call() int {
	return t.n1 * t.n2
}

func main() {
	var n int
	for i := 0; i < 3; i++ {
		n += T{i,3}.call()
	}
	if n != 9 {
		panic(n)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMultiResultCall(t *testing.T) {
	src := `package main

func pair(x int) (int, int) {
	return x, x + 1
}

func fib(x int) (int, int) {
	if x < 3 {
		return 0, x
	}
	a, b := fib(x - 2)
	c, d := fib(x - 1)
	return a + d, b + c
}

func unused() (int, int) {
	return 7, 8
}

func rec() (int, int) {
	if recover() != nil {
		return 0, 0
	}
	return 4, 5
}

func asTuple(x int) (int, int) {
	return x, x + 1
}

func take(t [2]int) {
	if t[0] != 3 || t[1] != 4 {
		panic(t)
	}
}

type box struct{ n int }

func (b box) pair() (int, int) {
	return b.n, b.n + 1
}

type iface interface{ pair() (int, int) }

func pairFn(x int) func() (int, int) {
	return func() (int, int) { return x, x + 1 }
}

func main() {
	a, b := pair(3)
	if a != 3 || b != 4 {
		panic(a)
	}
	_, b = pair(9)
	if b != 10 {
		panic(b)
	}
	x, y := fib(10)
	if x != 21 || y != 68 {
		panic(y)
	}
	unused()
	a, b = rec()
	if a != 4 || b != 5 {
		panic(b)
	}
	u, v := asTuple(3)
	take([2]int{u, v})
	p, q := box{5}.pair()
	if p != 5 || q != 6 {
		panic(q)
	}
	var i iface = box{7}
	p, q = i.pair()
	if p != 7 || q != 8 {
		panic(q)
	}
	r, s := pairFn(8)()
	if r != 8 || s != 9 {
		panic(s)
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
	ctx := ixgo.NewContext(0)
	ctx.SetDebug(func(*ixgo.DebugInfo) {})
	if _, err := ctx.RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPackageNamedTypeString(t *testing.T) {
	src := `package main

import (
	"path/filepath"
	"reflect"
)

type N int
type _Nil[a any, b any] struct{}

func main() {
	var v _Nil[filepath.WalkFunc, _Nil[int, N]]
	got := reflect.TypeOf(v).String()
	want := "main._Nil[path/filepath.WalkFunc,main._Nil[int,main.N]]"
	if got != want {
		panic(got)
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestExpGCCapturedClosure(t *testing.T) {
	src := `package main

import "runtime"

func check(f func(n int)) {
	inner := func(n int) { f(n) }
	wrap := func(n int) { inner(n) }
	runtime.GC()
	wrap(1)
}

func main() {
	got := 0
	check(func(n int) { got = n })
	if got != 1 {
		panic(got)
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, ixgo.ExperimentalSupportGC); err != nil {
		t.Fatal(err)
	}
}

func TestIssue30116uBoundsMessages(t *testing.T) {
	src := `package main

func want(name string, fn func(), msg string) {
	defer func() {
		got := recover()
		if got == "no panic" {
			panic(name + ": no panic")
		}
		e, ok := got.(interface{ Error() string })
		if !ok {
			panic(name)
		}
		if e.Error() != msg {
			panic(name + ": " + e.Error())
		}
	}()
	fn()
	panic("no panic")
}

var ga = [3]int{1, 2, 3}

func main() {
	a := []int{1, 2, 3}
	arr := [3]int{1, 2, 3}
	s := "123"
	_ = a[1]
	_ = arr[1]
	_ = s[1]
	_ = s[:2]
	_ = s[3:]

	backing := [5]int{1, 2, 3, 4, 5}
	b := backing[:3]
	type numbers []int
	named := numbers(b)
	for _, test := range []struct {
		name string
		got []int
		first, length, capacity int
	}{
		{"all", b[:], 1, 3, 5},
		{"prefix", b[:2], 1, 2, 5},
		{"suffix", b[1:], 2, 2, 4},
		{"explicit", b[1:2], 2, 1, 4},
		{"zero", b[0:0], 1, 0, 5},
		{"full-prefix", b[:2:2], 1, 2, 2},
		{"full-explicit", b[1:2:2], 2, 1, 1},
		{"array", arr[:], 1, 3, 3},
		{"global-array", ga[1:], 2, 2, 2},
		{"named", named[1:], 2, 2, 4},
	} {
		if len(test.got) != test.length || cap(test.got) != test.capacity {
			panic(test.name + ": length or capacity")
		}
		for i, value := range test.got {
			if value != test.first + i {
				panic(test.name + ": contents")
			}
		}
	}
	if _, ok := interface{}(named[:]).(numbers); !ok {
		panic("named slice lost its type")
	}
	var empty []int
	if empty[:] != nil || empty[:0:0] != nil {
		panic("nil slice became non-nil")
	}
	if s[:] != "123" || s[:2] != "12" || s[1:] != "23" || s[1:2] != "2" || s[3:] != "" {
		panic("string slice contents")
	}
	max := uint64(^uint64(0))
	neg := -1

	want("slice-index-u", func() { _ = a[max] }, "runtime error: index out of range [18446744073709551615] with length 3")
	want("slice-index-neg", func() { _ = a[neg] }, "runtime error: index out of range [-1]")
	want("array-index-u", func() { _ = arr[max] }, "runtime error: index out of range [18446744073709551615] with length 3")
	want("array-index-neg", func() { _ = arr[neg] }, "runtime error: index out of range [-1]")
	want("string-index-u", func() { _ = s[max] }, "runtime error: index out of range [18446744073709551615] with length 3")
	want("string-index-neg", func() { _ = s[neg] }, "runtime error: index out of range [-1]")

	want("slice2-hi-u", func() { _ = a[:max] }, "runtime error: slice bounds out of range [:18446744073709551615] with capacity 3")
	want("slice2-lo-u", func() { _ = a[max:0] }, "runtime error: slice bounds out of range [18446744073709551615:0]")
	want("slice2-hi-neg", func() { _ = a[:neg] }, "runtime error: slice bounds out of range [:-1]")
	want("slice2-lo-neg", func() { _ = a[neg:] }, "runtime error: slice bounds out of range [-1:]")
	want("string2-hi-u", func() { _ = s[:max] }, "runtime error: slice bounds out of range [:18446744073709551615] with length 3")
	want("global-array2-hi-u", func() { _ = ga[:max] }, "runtime error: slice bounds out of range [:18446744073709551615] with length 3")

	want("slice3-max-u", func() { _ = a[:0:max] }, "runtime error: slice bounds out of range [::18446744073709551615] with capacity 3")
	want("slice3-max-neg", func() { _ = a[:0:neg] }, "runtime error: slice bounds out of range [::-1]")
	want("slice3-hi-neg", func() { _ = a[:neg:3] }, "runtime error: slice bounds out of range [:-1:]")
	want("slice3-hi-u", func() { _ = a[:max:3] }, "runtime error: slice bounds out of range [:18446744073709551615:3]")
	want("slice3-lo-neg", func() { _ = a[neg:3:3] }, "runtime error: slice bounds out of range [-1::]")
	want("slice3-lo-u", func() { _ = a[max:3:3] }, "runtime error: slice bounds out of range [18446744073709551615:3:]")
	want("global-array3-max-u", func() { _ = ga[:0:max] }, "runtime error: slice bounds out of range [::18446744073709551615] with length 3")

	want("alloc-hi-u", allocHiU, "runtime error: slice bounds out of range [:18446744073709551615] with length 3")
	want("alloc-max-u", allocMaxU, "runtime error: slice bounds out of range [::18446744073709551615] with length 3")
	want("alloc-hi-neg", allocHiNeg, "runtime error: slice bounds out of range [:-1]")
	want("alloc-max-neg", allocMaxNeg, "runtime error: slice bounds out of range [::-1]")

	want("make-len-u", func() { makeConstCap(int(max)) }, "runtime error: makeslice: len out of range")
	want("make-cap", func() { makeConstCap(9) }, "runtime error: makeslice: cap out of range")
	want("make-len-neg", func() { makeConstCap(neg) }, "runtime error: makeslice: len out of range")
}

func allocHiU() {
	var loc [3]int
	max := uint64(^uint64(0))
	_ = loc[:max]
}

func allocMaxU() {
	var loc [3]int
	max := uint64(^uint64(0))
	_ = loc[:0:max]
}

func allocHiNeg() {
	var loc [3]int
	neg := -1
	_ = loc[:neg]
}

func allocMaxNeg() {
	var loc [3]int
	neg := -1
	_ = loc[:0:neg]
}

func makeConstCap(n int) {
	_ = make([]int, n, 8)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpBin(t *testing.T) {
	src := `package main

func main() {
	a := 10 // 1010
	b := 12 // 1100
	n1 := a + b
	n2 := a - b
	n3 := a * b
	n4 := a / b
	n5 := a % b
	n6 := a & b
	n7 := a | b
	n8 := a ^ b
	n9 := a &^ b
	n10 := a << 3
	n11 := a >> 3
	v1 := a > b
	v2 := a < b
	v3 := a >= b
	v4 := a <= b
	v5 := a == b
	v6 := a != b
	if n1 != 22 || n2 != -2 || n3 != 120 || n4 != 0 || n5 != 10 || n6 != 8 ||
		n7 != 14 || n8 != 6 || n9 != 2 || n10 != 80 || n11 != 1 ||
		v1 != false || v2 != true || v3 != false || v4 != true || v5 != false || v6 != true {
		println(n1, n2, n3, n4, n5, n6, n7, n8, n9, n10, n11)
		println(v1, v2, v3, v4, v5, v6)
		panic("error")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpChangeType(t *testing.T) {
	src := `package main

type T func(int, int) int

func add(i, j int) int {
	return i + j
}

type I interface{}

func main() {
	// static change type
	fn := T(add)
	if n := fn(10, 20); n != 30 {
		panic(n)
	}
	var i interface{} = I(nil)
	if i != nil {
		panic("must nil")
	}
	// dynamic change type
	var k interface{}
	i = I(k)
	if i != nil {
		panic("must nil")
	}
	i = I(100)
	if i == nil {
		panic("must not nil")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpIndex(t *testing.T) {
	src := `package main

func main() {
	var n int
	for _, v := range [3]int{1, 2, 4} {
		n += v
	}
	if n != 7 {
		panic(n)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnderscopeMap(t *testing.T) {
	src := `package main

type key struct {
	_ int
	x int
}

var (
	s1 = "s1"
	s2 = "s2"
	s3 = "s3"
	s4 = "s4"
)

func main() {
	m := make(map[key]string)
	m[key{0, 1}] = s1
	m[key{0, 2}] = s2
	m[key{0, 3}] = s3
	m[key{1, 1}] = s4
	m[key{1, 2}] = "s22"
	if n := len(m); n != 3 {
		panic(n)
	}
	if v := m[key{2, 2}]; v != "s22" {
		panic(v)
	}
	if v, ok := m[key{1,4}]; ok {
		panic(v)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMapNilInterfaces(t *testing.T) {
	cases := map[string]string{
		"constant_value": `func main() {
			m := map[string]any{"x": 1}
			m["x"] = nil
			if v, ok := m["x"]; !ok || v != nil || len(m) != 1 { panic("nil assignment lost entry") }
		}`,
		"dynamic_value": `func assign(m map[string]any, v any) { m["x"] = v }
		func main() {
			m := map[string]any{"x": 1}
			assign(m, nil)
			if v, ok := m["x"]; !ok || v != nil || len(m) != 1 { panic("nil assignment lost entry") }
		}`,
		"nil_map_constant_value": `func main() {
			defer func() {
				if err, ok := recover().(error); !ok || err.Error() != "assignment to entry in nil map" {
					panic("expected assignment to entry in nil map")
				}
			}()
			var m map[string]any
			m["x"] = nil
		}`,
		"nil_map_dynamic_value": `func assign(m map[string]any, v any) { m["x"] = v }
		func main() {
			defer func() {
				if err, ok := recover().(error); !ok || err.Error() != "assignment to entry in nil map" {
					panic("expected assignment to entry in nil map")
				}
			}()
			assign(nil, nil)
		}`,
		"nil_key": `func main() {
			m := map[any]any{nil: nil}
			if v, ok := m[nil]; !ok || v != nil { panic("nil key not present") }
			m[nil] = 7
			if m[nil] != 7 || len(m) != 1 { panic("nil key not updated") }
			delete(m, nil)
			if _, ok := m[nil]; ok || len(m) != 0 { panic("nil key not deleted") }
		}`,
		"dynamic_nil_key": `func check(k any) {
			m := make(map[any]int)
			m[k] = 7
			if v, ok := m[k]; !ok || v != 7 { panic("dynamic nil key not present") }
			delete(m, k)
			if m[k] != 0 || len(m) != 0 { panic("dynamic nil key not deleted") }
		}
		func main() { check(nil) }`,
		"nil_map_lookup_and_delete": `func main() {
			var m map[any]int
			if v, ok := m[nil]; ok || v != 0 { panic("unexpected nil map lookup") }
			delete(m, nil)
		}`,
		"deferred_delete": `func remove(m map[any]int) { defer delete(m, nil) }
		func main() {
			m := map[any]int{nil: 7}
			remove(m)
			if len(m) != 0 { panic("deferred delete failed") }
		}`,
		"typed_nil": `func main() {
			var p *int
			m := map[any]any{nil: nil, p: p}
			if len(m) != 2 || m[p] != p || m[p] == nil { panic("typed nil lost its type") }
			delete(m, nil)
			if len(m) != 1 || m[p] != p { panic("typed nil key confused with nil") }
		}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ixgo.NewContext(0).RunFile("main.go", "package main\n"+body, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOpSend(t *testing.T) {
	src := `package main

import (
	"fmt"
)

type T struct{}

func main() {
	ch := make(chan *T)
	go func() {
		ch <- nil
	}()
	v := <-ch
	if v != nil {
		panic("must nil")
	}
	if s := fmt.Sprintf("%T", v); s != "*main.T" {
		panic(s)
	}
	go func() {
		ch <- &T{}
	}()
	v = <-ch
	if v == nil {
		panic("must not nil")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestShadowedMethod(t *testing.T) {
	src := `// run

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// When computing method sets with shadowed methods, make sure we
// compute whether a method promotion involved a pointer traversal
// based on the promoted method, not the shadowed method.

package main

import (
	"bytes"
	"fmt"
)

type mystruct struct {
	f int
}

func (t mystruct) String() string {
	return "FAIL"
}

func main() {
	type deep struct {
		mystruct
	}
	s := struct {
		deep
		*bytes.Buffer
	}{
		deep{},
		bytes.NewBufferString("ok"),
	}

	if got := s.String(); got != "ok" {
		panic(got)
	}

	var i fmt.Stringer = s
	if got := i.String(); got != "ok" {
		panic(got)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestConvertUnsafePointer(t *testing.T) {
	src := `package main

import (
	"unsafe"
)

func main() {
	a := [4]int{0, 1, 2, 3}
	p := unsafe.Pointer(&a)
	p2 := unsafe.Pointer(uintptr(p) + 2*unsafe.Sizeof(a[0]))
	*(*int)(p2) = 4
	if a != [4]int{0, 1, 4, 3} {
		panic("error")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

var builtin_src = `// run

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Test internal print routines that are generated
// by the print builtin.  This test is not exhaustive,
// we're just checking that the formatting is correct.

package main

func main() {
	println((interface{})(nil)) // printeface
	println((interface {        // printiface
		f()
	})(nil))
	println((map[int]int)(nil)) // printpointer
	println(([]int)(nil))       // printslice
	println(int64(-7))          // printint
	println(uint64(7))          // printuint
	println(uint32(7))          // printuint
	println(uint16(7))          // printuint
	println(uint8(7))           // printuint
	println(uint(7))            // printuint
	println(uintptr(7))         // printuint
	println(8.0)                // printfloat
	println(complex(9.0, 10.0)) // printcomplex
	println(true)               // printbool
	println(false)              // printbool
	println("hello")            // printstring
	println("one", "two")       // printsp

	// test goprintf
	defer println((interface{})(nil))
	defer println((interface {
		f()
	})(nil))
	defer println((map[int]int)(nil))
	defer println(([]int)(nil))
	defer println(int64(-11))
	defer println(uint64(12))
	defer println(uint32(12))
	defer println(uint16(12))
	defer println(uint8(12))
	defer println(uint(12))
	defer println(uintptr(12))
	defer println(13.0)
	defer println(complex(14.0, 15.0))
	defer println(true)
	defer println(false)
	defer println("hello")
	defer println("one", "two")
}
`

var builtin_out = `(0x0,0x0)
(0x0,0x0)
0x0
[0/0]0x0
-7
7
7
7
7
7
7
+8.000000e+000
(+9.000000e+000+1.000000e+001i)
true
false
hello
one two
one two
hello
false
true
(+1.400000e+001+1.500000e+001i)
+1.300000e+001
12
12
12
12
12
12
-11
[0/0]0x0
0x0
(0x0,0x0)
(0x0,0x0)
`

var builtin_out26 = `(0x0,0x0)
(0x0,0x0)
0x0
[0/0]0x0
-7
7
7
7
7
7
7
8
(9+10i)
true
false
hello
one two
one two
hello
false
true
(14+15i)
13
12
12
12
12
12
12
-11
[0/0]0x0
0x0
(0x0,0x0)
(0x0,0x0)
`

var (
	gover, _ = strconv.Atoi(runtime.Version()[4:6])
)

func TestBuiltinPrintln(t *testing.T) {
	var out string
	if gover >= 26 {
		out = builtin_out26
	} else {
		out = builtin_out
	}
	ctx := ixgo.NewContext(0)
	var buf bytes.Buffer
	ctx.SetPrintOutput(&buf)
	_, err := ctx.RunFile("main.go", builtin_src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != out {
		t.Fatal("error", buf.String())
	}
}

type panicinfo struct {
	src string
	err string
}

func TestPanicErrorRecover(t *testing.T) {
	src := `package main
import "errors"
func main() {
	defer func() {
		err := recover()
		if err == nil {
			panic("must error")
		}
		if s := err.(error).Error(); s != "error info" {
			panic(s)
		}
	}()
	panic(errors.New("error info"))
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestEnablePrintAny(t *testing.T) {
	src := `package main

type T struct {
	X int
	Y int
}
func main() {
	println([2]int{100,200})
	println(T{100,200})
}
`
	ctx := ixgo.NewContext(0)
	var buf bytes.Buffer
	ctx.SetPrintOutput(&buf)
	_, err := ctx.RunFile("main.go", src, nil)
	if err == nil {
		t.Fatal("must panic")
	}
	if s := err.Error(); s != "illegal types for operand: print\n\t[2]int" {
		t.Fatal(s)
	}
	ctx.Mode |= ixgo.EnablePrintAny
	_, err = ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s := buf.String(); s != "[100 200]\n{100 200}\n" {
		t.Fatal(s)
	}
}

func TestFib(t *testing.T) {
	src := `package main

import (
	"sync"
)

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-2) + fib(n-1)
}

func main() {
	var wg sync.WaitGroup
	const N = 10
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			if fib(20) != 6765 {
				panic("error")
			}
			wg.Done()
		}()
	}
	wg.Wait()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFibv(t *testing.T) {
	src := `package main

import "sync"

func main() {
	var fib func(n int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-2) + fib(n-1)
	}

	var wg sync.WaitGroup
	const N = 10
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			if fib(20) != 6765 {
				panic("error")
			}
			wg.Done()
		}()
	}
	wg.Wait()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFibi(t *testing.T) {
	src := `package main

import "sync"

type I interface {
	fib(i I, n int) int
}

type T struct {
}

func (t *T) fib(i I, n int) int {
	if n < 2 {
		return n
	}
	return i.fib(i, n-2) + i.fib(i, n-1)
}

func fib(n int) int {
	t := &T{}
	return t.fib(t, n)
}

func main() {
	var wg sync.WaitGroup
	const N = 10
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			if fib(20) != 6765 {
				panic("error")
			}
			wg.Done()
		}()
	}
	wg.Wait()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestBinOpInt(t *testing.T) {
	// + - * / % & ^ &^ < <= > >=
	tsrc := `package main

import "fmt"

type T $int

func main() {
	// 0101 0110
	test(5, 6)
	testConst()
	testDivideZero()
}

func testConst() {
	var a T = 4
	var b T = 2
	var c T = 4
	check(a+b,6)
	check(a-b,2)
	check(a*b,8)
	check(a/b,2)
	check(a%b,0)
	check(a&b,0)
	check(a|b,6)
	check(a^b,6)
	check(a&^b,4)
	assert(a>b)
	assert(a>=b)
	assert(b<a)
	assert(a<=a)
	assert(a==c)
	assert(a!=b)
}

func testDivideZero() {
	defer func() {
		if r := recover(); r == nil {
			panic("must panic")
		}
	}()
	var a T
	var b T
	_ = a/b
}

func test(a, b T) {
	check(a+1, 6)
	check(1+a, 6)
	check(a+b, 11)
	check(a-1, 4)
	check(6-a, 1)
	check(b-a, 1)
	check(a*2, 10)
	check(2*a, 10)
	check(a*b, 30)
	check(a/2, 2)
	check(T(10)/a, 2)
	check(a/b, 0)
	check(a%2, 1)
	check(10%a, 0)
	check(b%a, 1)
	check(a&4, 4)
	check(1&a, 1)
	check(a&b, 4)
	check(a|4, 5)
	check(2|a, 7)
	check(a|b, 7)
	check(a^2, 7)
	check(7^a, 2)
	check(a^b, 3)
	check(a&^3, 4)
	check(3&^a, 2)
	check(a&^b, 1)
	assert(a < 6)
	assert(4 < a)
	assert(a < b)
	assert(a <= 5)
	assert(4 <= a)
	assert(a <= b)
	assert(a > 4)
	assert(6 > a)
	assert(b > a)
	assert(a >= 5)
	assert(6 >= a)
	assert(b >= a)
	assert(a == 5)
	assert(5 == a)
	assert(a != 6)
	assert(6 != a)
	assert(a != b)
	assert(a+1 == b)
}

func assert(t bool) {
	if !t {
		panic("error")
	}
}

func check(a, b T) {
	if a != b {
		panic(fmt.Errorf("error %v != %v", a, b))
	}
}
`
	types := []string{
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}
	for _, s := range types {
		t.Log("test binop xtype", s)
		src := strings.Replace(tsrc, "$int", "="+s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range types {
		t.Log("test binop named", s)
		src := strings.Replace(tsrc, "$int", s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBinOpFloat(t *testing.T) {
	tsrc := `package main

import "fmt"

type T $float

func main() {
	test(5.0, 6.5)
	testConst()
}

func testConst() {
	var a T = 4.0
	var b T = 2.0
	var c T = 4.0
	check(a+b,6)
	check(a-b,2)
	check(a*b,8)
	check(a/b,2)
	assert(a>b)
	assert(a>=b)
	assert(b<a)
	assert(a<=a)
	assert(a==c)
	assert(a!=b)
}

func test(a, b T) {
	check(a+1, 6)
	check(1+a, 6)
	check(a+b, 11.5)
	check(a-1, 4)
	check(6-a, 1)
	check(b-a, 1.5)
	check(a*2, 10)
	check(2*a, 10)
	check(a*b, 32.5)
	check(a/2, 2.5)
	check(10/a, 2)
	check(a/b, 5.0/6.5)
	assert(a < 6)
	assert(4 < a)
	assert(a < b)
	assert(a <= 5)
	assert(4 <= a)
	assert(a <= b)
	assert(a > 4)
	assert(6 > a)
	assert(b > a)
	assert(a >= 5)
	assert(6 >= a)
	assert(b >= a)
	assert(a == 5)
	assert(5 == a)
	assert(a != 6)
	assert(6 != a)
	assert(a != b)
	assert(a+1.5 == b)
}

func assert(t bool) {
	if !t {
		panic("error")
	}
}

func check(a, b T) {
	if a != b {
		panic(fmt.Errorf("error %v != %v", a, b))
	}
}
`
	types := []string{
		"float32",
		"float64",
	}
	for _, s := range types {
		t.Log("test binop xtype", s)
		src := strings.Replace(tsrc, "$float", "="+s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range types {
		t.Log("test binop named", s)
		src := strings.Replace(tsrc, "$float", s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBinOpComplex(t *testing.T) {
	tsrc := `package main

import "fmt"

type T $complex

func main() {
	test(1+2i, 3+4i)
	testConst()
}

func testConst() {
	var a T = 4i
	var b T = 2i
	var c T = 4i
	check(a+b,6i)
	check(a-b,2i)
	check(a*b,-8)
	check(a/b,2)
	assert(a == c)
	assert(a != b)
}

func test(a, b T) {
	check(a+1+2i, 2+4i)
	check(1+a, 2+2i)
	check(a+b, 4+6i)
	check(a-1, 2i)
	check(6-a, 5-2i)
	check(b-a, 2+2i)
	check(a*(2+3i), -4+7i)
	check((2-3i)*a, 8+1i)
	check(a*b, -5+10i)
	check(a/2i, 1-0.5i)
	check(10/a, 2-4i)
	check(a/b, 0.44+0.08i)
	assert(a == 1+2i)
	assert(1+2i == a)
	assert(a != 2+2i)
	assert(2+2i != a)
	assert(a != b)
	assert(a+2+2i == b)
}

func assert(t bool) {
	if !t {
		panic("error")
	}
}

func check(a, b T) {
	if a != b {
		panic(fmt.Errorf("error %v != %v", a, b))
	}
}

`
	types := []string{
		"complex64",
		"complex128",
	}
	for _, s := range types {
		t.Log("test binop xtype", s)
		src := strings.Replace(tsrc, "$complex", "="+s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range types {
		t.Log("test binop named", s)
		src := strings.Replace(tsrc, "$complex", s, 1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBinOpString(t *testing.T) {
	tsrc := `package main

import "fmt"

type T = string

func main() {
	test("go", "ssa", "go")
	testConst()
}

func testConst() {
	var a T = "hello"
	var b T = "world"
	var c T = "hello"
	check(a+b,"helloworld")
	assert(a < b)
	assert(a <= b)
	assert(b > a)
	assert(b >= a)
	assert(a == c)
	assert(a != b)
}

func test(a, b, c T) {
	check(a+"run", "gorun")
	check("run"+a, "rungo")
	check(a+b, "gossa")
	assert(a < "go1")
	assert("ao" < a)
	assert(a < b)
	assert(a <= "go")
	assert("ao" <= a)
	assert(a <= b)
	assert(a > "ao")
	assert("go1" > a)
	assert(b > a)
	assert(a >= "go")
	assert("go1" >= a)
	assert(b >= a)
	assert(a == "go")
	assert("go" == a)
	assert(a != "go1")
	assert("go1" != a)
	assert(a != b)
	assert(a == c)
}

func assert(t bool) {
	if !t {
		panic("error")
	}
}

func check(a, b T) {
	if a != b {
		panic(fmt.Errorf("error %v != %v", a, b))
	}
}
`
	t.Log("test binop string")
	_, err := ixgo.RunFile("main.go", tsrc, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("test binop named string")
	src := strings.Replace(tsrc, "= string", "string", 1)
	_, err = ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestBinOpShift(t *testing.T) {
	tsrc := `package main
type T1 $T1
type T2 $T2

func main() {
	test(4, 2)
}
func test(a T1, b T2) {
	assert(a << b == 16)
	assert(a >> b == 1)
	assert(a << T2(2) == 16)
	assert(a >> T2(2) == 1)
	assert(T1(4) << b == 16)
	assert(T1(4) >> b == 1)
	var c T1 = 4
	var d T2 = 2
	assert(c << d == 16)
	assert(c >> d == 1)
}
func assert(t bool) {
	if !t {
		panic("error")
	}
}
`
	types := []string{
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}
	for _, t1 := range types {
		t.Log("test binop shift", t1)
		for _, t2 := range types {
			r := strings.NewReplacer("$T1", "="+t1, "$T2", "="+t2)
			src := r.Replace(tsrc)
			_, err := ixgo.RunFile("main.go", src, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, t2 := range types {
			r := strings.NewReplacer("$T1", "="+t1, "$T2", t2)
			src := r.Replace(tsrc)
			_, err := ixgo.RunFile("main.go", src, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, t2 := range types {
			r := strings.NewReplacer("$T1", t1, "$T2", "="+t2)
			src := r.Replace(tsrc)
			_, err := ixgo.RunFile("main.go", src, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, t2 := range types {
			r := strings.NewReplacer("$T1", t1, "$T2", t2)
			src := r.Replace(tsrc)
			_, err := ixgo.RunFile("main.go", src, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestUnOpNot(t *testing.T) {
	src := `package main
type T bool
func main() {
	test(false,false)
	testConst()
}
func test(b1 bool, b2 T) {
	if v := !b1; v != true {
		panic("must true")
	}
	if v := !b2; v != true {
		panic("must true")
	}
}
func testConst() {
	var b1 bool
	var b2 T
	if v := !b1; v != true {
		panic("must true")
	}
	if v := !b2; v != true {
		panic("must true")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnOpSubInt(t *testing.T) {
	tsrc := `package main
type T $int

func main() {
	test(10,10)
	testConst()
}

func test(a $int, b T) {
	if r := -a; r != -10 {
		panic("must -10")
	}
	if r := -b; r != -10 {
		panic("must -10")
	}
}
func testConst() {
	var a $int = 10
	var b T = 10
	if r := -a; r != -10 {
		panic("must -10")
	}
	if r := -b; r != -10 {
		panic("must -10")
	}
}
`
	types := []string{
		"int", "int8", "int16", "int32", "int64",
	}

	for _, s := range types {
		t.Log("test unop sub", s)
		src := strings.Replace(tsrc, "$int", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnOpSubUint(t *testing.T) {
	tsrc := `package main

type T $uint

func main() {
	test(0b1010, 0b1011)
	testConst()
}

func test(a $uint, b T) {
	if r := -a; r&0xff != 0b11110110 {
		panic(r)
	}
	if r := -b; r&0xff != 0b11110101 {
		panic(r)
	}
}
func testConst() {
	var a $uint = 0b1010
	var b T = 0b1011
	if r := -a; r&0xff != 0b11110110 {
		panic(r)
	}
	if r := -b; r&0xff != 0b11110101 {
		panic(r)
	}
}
`
	types := []string{
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}
	for _, s := range types {
		src := strings.Replace(tsrc, "$uint", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnOpSubFloat(t *testing.T) {
	tsrc := `package main

type T $float

func main() {
	test(5.0, 6.5)
	testConst()
}

func test(a $float, b T) {
	if r := -a; r != -5.0 {
		panic(r)
	}
	if r := -b; r != -6.5 {
		panic(r)
	}
}
func testConst() {
	var a $float = 5.0
	var b T = 6.5
	if r := -a; r != -5.0 {
		panic(r)
	}
	if r := -b; r != -6.5 {
		panic(r)
	}
}
`
	types := []string{
		"float32", "float64",
	}
	for _, s := range types {
		t.Log("test unop sub", s)
		src := strings.Replace(tsrc, "$float", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnOpSubComplex(t *testing.T) {
	tsrc := `package main

type T $complex

func main() {
	test(1+2i, 3+4i)
	testConst()
}

func test(a $complex, b T) {
	if r := -a; r != -1-2i {
		panic(r)
	}
	if r := -b; r != -3-4i {
		panic(r)
	}
}
func testConst() {
	var a $complex = 1+2i
	var b T = 3+4i
	if r := -a; r != -1-2i {
		panic(r)
	}
	if r := -b; r != -3-4i {
		panic(r)
	}
}
`
	types := []string{
		"complex64", "complex128",
	}
	for _, s := range types {
		t.Log("test unop sub", s)
		src := strings.Replace(tsrc, "$complex", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnOpXorInt(t *testing.T) {
	tsrc := `package main

type T $int

func main() {
	test(10, 11)
	testConst()
}

func test(a $int, b T) {
	if r := ^a; r != -11 {
		panic(r)
	}
	if r := ^b; r != -12 {
		panic(r)
	}
}
func testConst() {
	var a $int = 10
	var b T = 11
	if r := ^a; r != -11 {
		panic(r)
	}
	if r := ^b; r != -12 {
		panic(r)
	}
}
`
	types := []string{
		"int", "int8", "int16", "int32", "int64",
	}

	for _, s := range types {
		t.Log("test unop xor", s)
		src := strings.Replace(tsrc, "$int", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnOpXorUint(t *testing.T) {
	tsrc := `package main

type T $uint

func main() {
	test(0b1010, 0b1011)
	testConst()
}

func test(a $uint, b T) {
	if r := ^a; r&0xff != 0b11110101 {
		panic(r)
	}
	if r := ^b; r&0xff != 0b11110100 {
		panic(r)
	}
}
func testConst() {
	var a $uint = 0b1010
	var b T = 0b1011
	if r := ^a; r&0xff != 0b11110101 {
		panic(r)
	}
	if r := ^b; r&0xff != 0b11110100 {
		panic(r)
	}
}
`
	types := []string{
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}

	for _, s := range types {
		t.Log("test unop xor", s)
		src := strings.Replace(tsrc, "$uint", s, -1)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBinOpEQ(t *testing.T) {
	src := `package main

import "unsafe"

type T struct {
	a int
	b int
	_ int
	_ int
}

func main() {
	// array
	ar1 := [2]int{10,20}
	ar2 := [2]int{10,20}
	if ar1 != ar2 {
		panic("error array")
	}
	ar1[0] = 1
	if ar1 == ar2 {
		panic("error array")
	}
	// struct & interface{}
	t1 := T{1,2,3,4}
	t2 := T{1,2,7,8}
	if t1 != t2 {
		panic("error struct")
	}
	if (interface{})(t1) != (interface{})(t2) {
		panic("error interface")
	}
	t1.a = 10
	if t1 == t2 {
		panic("error struct")
	}
	if (interface{})(t1) == (interface{})(t2) {
		panic("error interface")
	}
	// ptr
	ptr1 := &t1
	ptr2 := &t2
	if ptr1 == ptr2 {
		panic("error ptr")
	}
	ptr2 = &t1
	if ptr1 != ptr2 {
		panic("error ptr")
	}
	// unsafe pointer
	p1 := unsafe.Pointer(&t1)
	p2 := unsafe.Pointer(&t2)
	if p1 == p2 {
		panic("error unsafe pointer")
	}
	p2 = unsafe.Pointer(ptr2)
	if p1 != p2 {
		panic("error unsafe pointer")
	}
	// chan
	ch1 := make(chan int)
	ch2 := make(chan int)
	if ch1 == ch2 {
		panic("error chan")
	}
	ch3 := ch1
	if ch1 != ch3 {
		panic("error chan")
	}
	ch4 := (<-chan int)(ch1)
	ch5 := (chan<- int)(ch1)
	if ch1 != ch4 {
		panic("error chan")
	}
	if ch5 != ch1 {
		panic("error chan")
	}
	ch6 := (<-chan int)(ch2)
	ch7 := (chan<- int)(ch2)
	if ch6 == ch1 {
		panic("error chan")
	}
	if ch1 == ch7 {
		panic("error chan")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpTypeChangeBasic(t *testing.T) {
	src := `package main

import (
	"bytes"
	"fmt"
)

func main() {
	testNil()
	testConst()
	testFunc()
	testPtr()
	testSlice()
	testMap()
	testStruct()
	testArray()
	testChan()
	testInterface()
}

func testNil() {
	var p *int
	type Ptr *int
	v := Ptr(p)
	if s := fmt.Sprintf("%T %v", v, v); s != "main.Ptr <nil>" {
		panic(s)
	}
}

func testConst() {
	var n int = 10
	type T int
	v := T(n)
	if s := fmt.Sprintf("%T %v", v, v); s != "main.T 10" {
		panic(s)
	}
}

func myfunc(int) {}

type Func func(int)

func testFunc() {
	v := Func(myfunc)
	if s := fmt.Sprintf("%T %v", v, v == nil); s != "main.Func false" {
		panic(s)
	}
}

func testPtr() {
	i := 10
	p := &i
	type T *int
	v := T(p)
	i = 20
	if s := fmt.Sprintf("%T %v", v, *v); s != "main.T 20" {
		panic(s)
	}
	p2 := (*int)(v)
	i = 30
	if s := fmt.Sprintf("%T %v", p2, *p2); s != "*int 30" {
		panic(s)
	}
}

func testSlice() {
	i := []int{100, 200, 300}
	type T []int
	v := T(i)
	if s := fmt.Sprintf("%T %v", v, v); s != "main.T [100 200 300]" {
		panic(s)
	}
	p := []int(v)
	v[0] = 1
	if s := fmt.Sprintf("%T %v", p, p); s != "[]int [1 200 300]" {
		panic(s)
	}
}

func testMap() {
	i := map[int]string{1: "hello", 2: "world"}
	type T map[int]string
	v := T(i)
	if s := fmt.Sprintf("%T %v", v, v); s != "main.T map[1:hello 2:world]" {
		panic(s)
	}
	type T2 map[int]string
	v2 := T(v)
	i[1] = "hello2"
	if s := fmt.Sprintf("%T %v", v2, v2); s != "main.T map[1:hello2 2:world]" {
		panic(s)
	}
}

func testStruct() {
	type Pt struct {
		x int
		y int
	}
	type T Pt
	i := Pt{10, 20}
	v := T(i)
	i.x = 1
	if s := fmt.Sprintf("%T %v", v, v); s != "main.T {10 20}" {
		panic(s)
	}
}

func testArray() {
	ar := [3]int{100, 200, 300}
	type T [3]int
	v := T(ar)
	ar[0] = 1
	if s := fmt.Sprintf("%T %v", v, v); s != "main.T [100 200 300]" {
		panic(s)
	}
}

func testChan() {
	ch := make(chan int)
	v := (chan<- int)(ch)
	if s := fmt.Sprintf("%T", v); s != "chan<- int" {
		panic(s)
	}
	type T1 chan int
	v1 := T1(ch)
	if s := fmt.Sprintf("%T", v1); s != "main.T1" {
		panic(s)
	}
	type T2 <-chan int
	v2 := T2(ch)
	if s := fmt.Sprintf("%T", v2); s != "main.T2" {
		panic(s)
	}
	type T3 chan<- int
	v3 := T3(ch)
	if s := fmt.Sprintf("%T", v3); s != "main.T3" {
		panic(s)
	}
}

func testInterface() {
	var buf fmt.Stringer = bytes.NewBufferString("hello")
	type T fmt.Stringer
	v := T(buf)
	if s := fmt.Sprintf("%T %v", v, v.String()); s != "*bytes.Buffer hello" {
		panic(s)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpTypeChange3(t *testing.T) {
	tsrc := `package main
import "fmt"
type T $int
type T2 $int
func main() {
	test($value)
}
func test(v $int) {
	r := T(v)
	if s := fmt.Sprintf("%T", r); s != "main.T" {
		panic(s)
	}
	r2 := T2(r)
	if s := fmt.Sprintf("%T", r2); s != "main.T2" {
		panic(s)
	}
	n := $int(r2)
	if s := fmt.Sprintf("%T", n); s != "$int" {
		panic(s)
	}
	if n != v {
		panic("error")
	}
}
`
	ints := []string{
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}
	for _, s := range ints {
		t.Log("test changetype xtype", s)
		r := strings.NewReplacer("$int", s, "$value", "10")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	floats := []string{"float32", "float64"}
	for _, s := range floats {
		t.Log("test changetype xtype", s)
		r := strings.NewReplacer("$int", s, "$value", "100.5")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	comps := []string{"complex64", "complex128"}
	for _, s := range comps {
		t.Log("test changetype xtype", s)
		r := strings.NewReplacer("$int", s, "$value", "1+2i")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Log("test changetype xtype", "bool")
		r := strings.NewReplacer("$int", "bool", "$value", "true")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Log("test changetype xtype", "string")
		r := strings.NewReplacer("$int", "string", "$value", `"hello"`)
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpConvert(t *testing.T) {
	tsrc := `package main

type T = $int

const (
	V = $V
	N = $N
	F = $F
)

func main() {
	test1(V)
	test2(V)
}

func test1(n T) {
	if int(n) != N {
		panic("error")
	}
	if int8(n) != N {
		panic("error")
	}
	if int16(n) != N {
		panic("error")
	}
	if int32(n) != N {
		panic("error")
	}
	if int64(n) != N {
		panic("error")
	}
	if uint(n) != N {
		panic("error")
	}
	if uint8(n) != N {
		panic("error")
	}
	if uint16(n) != N {
		panic("error")
	}
	if uint32(n) != N {
		panic("error")
	}
	if uint64(n) != N {
		panic("error")
	}
	if uintptr(n) != N {
		panic("error")
	}
	if float32(n) != F {
		panic("error")
	}
	if float64(n) != F {
		panic("error")
	}
}

type Int int
type Int8 int8
type Int16 int16
type Int32 int32
type Int64 int64
type Uint uint
type Uint8 uint8
type Uint16 uint16
type Uint32 uint32
type Uint64 uint64
type Uintptr uintptr
type Float32 float32
type Float64 float64

func test2(n T) {
	if Int(n) != N {
		panic("error")
	}
	if Int8(n) != N {
		panic("error")
	}
	if Int16(n) != N {
		panic("error")
	}
	if Int32(n) != N {
		panic("error")
	}
	if Int64(n) != N {
		panic("error")
	}
	if Uint(n) != N {
		panic("error")
	}
	if Uint8(n) != N {
		panic("error")
	}
	if Uint16(n) != N {
		panic("error")
	}
	if Uint32(n) != N {
		panic("error")
	}
	if Uint64(n) != N {
		panic("error")
	}
	if Uintptr(n) != N {
		panic("error")
	}
	if Float32(n) != F {
		panic("error")
	}
	if Float64(n) != F {
		panic("error")
	}
}
`
	csrc := `package main

type T = $complex

const (
	N = $N
)

func main() {
	test1(N)
	test2(N)
}

func test1(n T) {
	if complex64(n) != N {
		panic("error")
	}
	if complex128(n) != N {
		panic("error")
	}
}

type Complex64 complex64
type Complex128 complex128


func test2(n T) {
	if Complex64(n) != N {
		panic("error")
	}
	if Complex128(n) != N {
		panic("error")
	}
}
`
	ints := []string{
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
	}
	floats := []string{"float32", "float64"}
	comps := []string{"complex64", "complex128"}
	for _, s := range ints {
		t.Log("test convert xtype", s)
		r := strings.NewReplacer("$int", s, "$V", "100", "$N", "100", "$F", "100")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range ints {
		t.Log("test convert typed", s)
		r := strings.NewReplacer("= $int", s, "$V", "100", "$N", "100", "$F", "100")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range floats {
		t.Log("test convert xtype", s)
		r := strings.NewReplacer("$int", s, "$V", "100.5", "$N", "100", "$F", "100.5")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range floats {
		t.Log("test convert typed", s)
		r := strings.NewReplacer("= $int", s, "$V", "100.5", "$N", "100", "$F", "100.5")
		src := r.Replace(tsrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range comps {
		t.Log("test convert xtype", s)
		r := strings.NewReplacer("$complex", s, "$N", "1+2i")
		src := r.Replace(csrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range comps {
		t.Log("test convert typed", s)
		r := strings.NewReplacer("= $complex", s, "$N", "1+2i")
		src := r.Replace(csrc)
		_, err := ixgo.RunFile("main.go", src, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpIf(t *testing.T) {
	src := `package main

type Bool bool

func main() {
	test1(true)
	test1(false)
	test2(true)
	test2(false)
	testConst1()
	testConst2()
}

func test1(b bool) {
	if b {
		println(true)
	} else {
		println(false)
	}
}
func test2(b Bool) {
	if b {
		println(true)
	} else {
		println(false)
	}
}
func testConst1() {
	var b bool
	if !b {
		println(false)
	}
	b = true
	if b {
		println(true)
	}
}
func testConst2() {
	var b Bool
	if !b {
		println(false)
	}
	b = true
	if b {
		println(true)
	}
}
`
	out := `true
false
true
false
false
true
false
true
`
	ctx := ixgo.NewContext(0)
	var buf bytes.Buffer
	ctx.SetPrintOutput(&buf)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != out {
		t.Fatal("error")
	}
}

func TestGoexitDeadlock(t *testing.T) {
	src := `package main
import (
	"os"
	"runtime"
)

func init() {
	runtime.Goexit()
	os.Exit(-1)
}

func main() {
	os.Exit(-2)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err == nil {
		t.Fatal("must panic")
	}
	if err.Error() != ixgo.ErrGoexitDeadlock.Error() {
		t.Fatal(err)
	}
}

func TestGlobalExtFunc(t *testing.T) {
	src := `package main
import "math"
var (
	max = math.Max
)
func main() {
	if max(1,3) != 3 {
		panic("error")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegisterBuiltin(t *testing.T) {
	src := `package main

func main() {
	dump_info(typeof("hello"))
	dump_ints(20,30,50)
}
`
	ixgo.RegisterCustomBuiltin("typeof", reflect.TypeOf)
	var info interface{}
	ixgo.RegisterCustomBuiltin("dump_info", func(v interface{}) {
		info = v
	})
	var all int
	ixgo.RegisterCustomBuiltin("dump_ints", func(a ...int) {
		for _, v := range a {
			all += v
		}
	})
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		panic(err)
	}
	if info != reflect.TypeOf("hello") {
		panic("error")
	}
	if all != 100 {
		panic(all)
	}
}

func TestVariadicFunc(t *testing.T) {
	src := `package main
type Context struct{}
type ClientConn struct{}
type CallOption struct{}

type UnaryInvoker func(ctx Context, method string, req, reply interface{}, cc *ClientConn, opts ...CallOption) error

func main() {
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLargeVariadicInitializer(t *testing.T) {
	// Large variadic initializers previously corrupted memory while building
	// instructions on js/wasm, before the initializer itself could execute.
	for _, count := range []int{0, 1, 216, 224, 238, 239, 512, 1024} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			var source strings.Builder
			source.WriteString(`package main

func newList(values ...interface{}) []interface{} { return values }

var list = newList(
`)
			var want []interface{}
			for index := 0; index < count; index++ {
				var value interface{}
				switch index % 5 {
				case 0:
					value = index
				case 1:
					value = strconv.Itoa(index)
				case 2:
					value = index%2 == 0
				case 3:
					value = nil // Untyped nil, distinct from the typed nil below.
				case 4:
					value = (*int)(nil)
				}
				want = append(want, value)
				if value == nil {
					source.WriteString("nil,\n")
				} else {
					fmt.Fprintf(&source, "%#v,\n", value)
				}
			}
			source.WriteString(")\nfunc Values() []interface{} { return list }\n")

			interp, err := ixgo.NewContext(0).LoadInterp("main.go", source.String())
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			defer interp.UnsafeRelease()
			if err := interp.RunInit(); err != nil {
				t.Fatalf("initialize: %v", err)
			}
			got, err := interp.RunFunc("Values")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Values() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestUnsafePointer(t *testing.T) {
	src := `package main

import (
	"unsafe"
)

func main() {
	type T1 unsafe.Pointer
	type T2 unsafe.Pointer
	i := 10
	p := unsafe.Pointer(&i)
	p1 := T1(uintptr(unsafe.Pointer(&i)))
	p2 := T2(&i)
	if T1(p) != p1 {
		panic("error T1")
	}
	if T2(p1) != (p2) {
		panic("error T2")
	}
	if unsafe.Pointer(p1) != unsafe.Pointer(p2) {
		panic("error unsafe")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAddImport(t *testing.T) {
	pkg := `package pkg
import "fmt"

func Add(i, j int) int {
	return i+j
}

func Println(a ...interface{}) {
	fmt.Println(a...)
}
`
	src := `package main
import "pkg"

func main() {
	if pkg.Add(100, 200) != 300 {
		panic("error pkg.Add")
	}
	pkg.Println("Hello")
}
`
	ctx := ixgo.NewContext(0)
	err := ctx.AddImportFile("pkg", "pkg.go", pkg)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAddImportDir(t *testing.T) {
	src := `package main
import "ixgo/pkg"

func main() {
	if pkg.Add(100, 200) != 300 {
		panic("error pkg.Add")
	}
	pkg.Println("Hello")
}
`
	ctx := ixgo.NewContext(0)
	err := ctx.AddImport("ixgo/pkg", "./testdata/pkg")
	if err != nil {
		t.Fatal(err)
	}
	_, err = ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoadImport(t *testing.T) {
	if runtime.GOOS == "darwin" {
		switch runtime.Version()[:6] {
		case "go1.14", "go1.15":
			t.Skip("skip for workflows")
		}
	}
	src := `package main
import "github.com/goplus/ixgo/testdata/loadimport"

func main() {
	if pkg.Add(100, 200) != 300 {
		panic("error pkg.Add")
	}
	pkg.Println("Hello")
}
`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAppend(t *testing.T) {
	src := `package main

type T string

func main() {
	a := []uint8("hello")
	b := "world"
	c := T("world")
	_ = append(a,b...)
	_ = append(a,c...)
}
	`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestStructEmbed(t *testing.T) {
	p := &ixgo.Package{
		Name: "info",
		Path: "github.com/goplus/ixgo/testdata/info",
		Interfaces: map[string]reflect.Type{
			"Info": reflect.TypeOf((*info.Info)(nil)).Elem(),
		},
		NamedTypes: map[string]reflect.Type{
			"MyInfo": reflect.TypeOf((*info.MyInfo)(nil)).Elem(),
		},
		Funcs: map[string]reflect.Value{
			"NewInfo": reflect.ValueOf(info.NewInfo),
		},
	}
	ixgo.RegisterPackage(p)

	src := `package main

import (
	"github.com/goplus/ixgo/testdata/info"
)

type MyInfo struct {
	*info.MyInfo
}

type MyInfo2 struct {
	info.Info
}

func main() {
	info := info.NewInfo(1)
	m := &MyInfo{info}
	check(m)
	m2 := &MyInfo2{info}
	check(m2)
}

func check(info info.Info) {
	info.SetMode(-1)
	if info.Mode() != -1 {
		panic("mode")
	}
	if info.Count(1, 2, 3) != 3 {
		panic("count")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestBuildTags(t *testing.T) {
	if runtime.GOOS == "darwin" {
		switch runtime.Version()[:6] {
		case "go1.14", "go1.15":
			t.Skip("skip for workflows")
		}
	}
	src1 := `package main

import (
	"github.com/goplus/ixgo/testdata/msg"
)

func main() {
	if msg.Info != "nomsg" {
		panic(msg.Info)
	}
}
`
	ctx1 := ixgo.NewContext(0)
	_, err := ctx1.RunFile("main.go", src1, nil)
	if err != nil {
		t.Fatal(err)
	}

	src2 := `package main

import (
	"github.com/goplus/ixgo/testdata/msg"
)

func main() {
	if msg.Info != "msg" {
		panic(msg.Info)
	}
}
`
	ctx2 := ixgo.NewContext(0)
	ctx2.BuildContext.BuildTags = []string{"msg"}
	_, err = ctx2.RunFile("main.go", src2, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestEqualChan(t *testing.T) {
	src := `package main

func main() {
	ch := make(chan bool)
	ch1 := (<-chan bool)(ch)
	ch2 := (chan<- bool)(ch)
	var i interface{} = ch
	var i1 interface{} = ch1
	var i2 interface{} = ch2

	check(ch == ch1, true)
	check(ch == ch2, true)
	check(i == i1, false)
	check(i == i2, false)
	check(i1 == i2, false)

	check(ch != ch1, false)
	check(ch != ch2, false)
	check(i != i1, true)
	check(i != i2, true)
	check(i1 != i2, true)
}

func check(b1 bool, b2 bool) {
	if b1 != b2 {
		panic("error")
	}
}
`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIssue23545(t *testing.T) {
	src := `package main

func main() {
	if a := Get(); a != dummyID(1234) {
		panic("FAIL")
	}
	var i1 interface{} = Get()
	var i2 interface{} = dummyID(1234)
	if i1 == i2 {
		panic("FAIL")
	}
}

func dummyID(x int) [Size]interface{} {
	var out [Size]interface{}
	out[0] = x
	return out
}

const Size = 32

type OutputID [Size]interface{}

//go:noinline
func Get() OutputID {
	return dummyID(1234)
}
`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMakeChan(t *testing.T) {
	src := `package main

type Send chan<- int
type Recv <-chan int

func main() {
	_ = make(chan int)
	_ = make(<-chan int)
	_ = make(chan<- int)
	_ = make(Send)
	_ = make(Recv)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNoStrictMode(t *testing.T) {
	src := `package main
import "fmt"

func f() int

func main() {
	var a int
	println(100)
}
`
	ctx := ixgo.NewContext(ixgo.EnableNoStrict)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestReflectArray(t *testing.T) {
	var src = `package main

import (
	"reflect"
	"fmt"
)

type IntArray [2]int

func (i IntArray) String() string {
	return fmt.Sprintf("(%v,%v)", i[0], i[1])
}

func (i *IntArray) Set(x, y int) {
	*(*int)(&i[0]), *(*int)(&i[1]) = x, y
}

func (i IntArray) Get() (int, int) {
	return i[0], i[1]
}

func (i IntArray) Scale(v int) IntArray {
	return IntArray{i[0] * v, i[1] * v}
}

func main() {
	var a IntArray
	a.Set(100,200)
	b := a.Scale(5)
	if b[0] != 500 || b[1] != 1000 {
		panic("error")
	}
	typ := reflect.TypeOf((*IntArray)(nil)).Elem()
	v := reflect.New(typ).Elem()
	v.Addr().MethodByName("Set").Call([]reflect.Value{reflect.ValueOf(100),reflect.ValueOf(200)})
	x := v.MethodByName("Scale").Call([]reflect.Value{reflect.ValueOf(5)})
	if x[0].Index(0).Int() != 500 || x[0].Index(1).Int() != 1000 {
		panic("error reflect")
	}
}
`
	ctx := ixgo.NewContext(0)
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

// A FileInfo describes a file and is returned by Stat.
type fileInfo struct {
	name    string
	size    int64
	mode    fs.FileMode
	modTime time.Time
	isDir   bool
}

func (f fileInfo) Name() string {
	return f.name
}
func (f fileInfo) Size() int64 {
	return f.size
}
func (f fileInfo) Mode() fs.FileMode {
	return f.mode
}
func (f fileInfo) ModTime() time.Time {
	return f.modTime
}
func (f fileInfo) IsDir() bool {
	return f.isDir
}
func (f fileInfo) Sys() interface{} {
	return nil
}

func TestBuildContext(t *testing.T) {
	ctx := ixgo.NewContext(0)
	const pkgDir = "mypkg"
	const mypkg = `package mypkg
import "fmt"

func Demo(n int) {
	fmt.Println(n)
}
`
	ctx.Lookup = func(root, path string) (dir string, found bool) {
		if path == "mypkg" {
			return pkgDir, true
		}
		return
	}
	ctx.BuildContext.IsDir = func(path string) bool {
		if path == pkgDir {
			return true
		}
		return false
	}
	ctx.BuildContext.ReadDir = func(dir string) ([]fs.FileInfo, error) {
		if dir == pkgDir {
			return []fs.FileInfo{&fileInfo{name: "mypkg.go", size: int64(len(mypkg)), mode: 0644}}, nil
		}
		return nil, nil
	}
	ctx.BuildContext.OpenFile = func(path string) (io.ReadCloser, error) {
		var buf bytes.Buffer
		buf.WriteString(mypkg)
		return io.NopCloser(&buf), nil
	}
	_, err := ctx.RunFile("main.go", `package main
import "mypkg"

func main() {
	mypkg.Demo(100)
}
`, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeRefelct(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.OptionLoadRutimeImethod)
	ctx.RegisterExternal("main.run", func(v interface{}) {
		if e, ok := v.(interface{ MainEntry() }); ok {
			e.MainEntry()
		}
	})
	_, err := ctx.RunFile("main.go", `package main

type Game struct {
	run bool
}

func (p *Game) MainEntry() {
	println("main entry")
	p.run = true
}

type T = Game

func run(interface{})

func main() {
	g := &T{}
	run(g)
	if !g.run {
		panic("error")
	}
}
`, nil)
	if err != nil {
		panic(err)
	}
}

func TestEmbedImethod(t *testing.T) {
	p := &ixgo.Package{
		Name: "pkg",
		Path: "github.com/goplus/ixgo/testdata/pkg",
		NamedTypes: map[string]reflect.Type{
			"App": reflect.TypeOf((*pkg.App)(nil)).Elem(),
		},
		Funcs: map[string]reflect.Value{
			"RunApp":  reflect.ValueOf(pkg.RunApp),
			"RunTest": reflect.ValueOf(pkg.RunTest),
		},
	}
	ixgo.RegisterPackage(p)
	src := `
package main

import "github.com/goplus/ixgo/testdata/pkg"

type MyApp struct {
	pkg.App
}

func (p *MyApp) MainEntry() {
	if !p.IsInit() {
		panic("init app error")
	}
	println("MainEntry: app")
}

type TestApp struct {
	pkg.App
}

func (p *TestApp) MainEntry() {
	if !p.IsTest() {
		panic("init test error")
	}
	println("MainEntry: test")
}

func main() {
	pkg.RunApp(&MyApp{})
	pkg.RunTest(&TestApp{})
}
`
	for _, mode := range []ixgo.Mode{ixgo.OptionLoadDefaultImethod, ixgo.OptionLoadRutimeImethod, ixgo.OptionLoadAllImethod} {
		_, err := ixgo.RunFile("main.go", src, nil, mode)
		if err != nil {
			t.Errorf("error: %v mode: %d", err, mode)
		}
	}
}

func TestEmbedImethod2(t *testing.T) {
	src := `
package main

import "github.com/goplus/ixgo/testdata2/pkg"

type MyApp struct {
	pkg.App
}

func (p *MyApp) MainEntry() {
	if !p.IsInit() {
		panic("init app error")
	}
	println("MainEntry: app")
}

type TestApp struct {
	pkg.App
}

func (p *TestApp) MainEntry() {
	if !p.IsTest() {
		panic("init test error")
	}
	println("MainEntry: test")
}

func main() {
	pkg.RunApp(&MyApp{})
	pkg.RunTest(&TestApp{})
}
`
	data, err := os.ReadFile("./testdata/pkg/pkg.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []ixgo.Mode{ixgo.OptionLoadDefaultImethod, ixgo.OptionLoadRutimeImethod, ixgo.OptionLoadAllImethod} {
		ctx := ixgo.NewContext(mode)
		ctx.AddImportFile("github.com/goplus/ixgo/testdata2/pkg", "pkg.go", data)
		_, err := ctx.RunFile("main.go", src, nil)
		if err != nil {
			t.Errorf("error: %v mode: %d", err, mode)
		}
	}
}

func TestExternFunc(t *testing.T) {
	type Stub struct {
		Add func(int, int) int
		Sub func(int, int) int
	}
	src := `
package main

type Stub struct {
	Add func(int, int) int
	Sub func(int, int) int
}

func GetStub() *Stub

func main() {
	stub := GetStub()
	v1 := stub.Add(100, 200)
	if v1 != 300 {
		panic("error add")
	}
	v2 := stub.Sub(100, 200)
	if v2 != -100 {
		panic("error sub")
	}
}
`
	ctx := ixgo.NewContext(0)
	ctx.RegisterExternal("main.GetStub", func() *Stub {
		return &Stub{
			Add: func(a, b int) int {
				return a + b
			},
			Sub: reflect.MakeFunc(reflect.TypeOf(func(int, int) int { return 0 }), func(args []reflect.Value) []reflect.Value {
				return []reflect.Value{reflect.ValueOf(int(args[0].Int()) - int(args[1].Int()))}
			}).Interface().(func(int, int) int),
		}
	})
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegisterPatch(t *testing.T) {
	ctx := ixgo.NewContext(0)
	err := ctx.RegisterPatch("fmt", `
package fmt

import (
	"fmt"
	"math"
)

const Pi = math.Pi

var (
	Patch = "v1.0"
)

func Println1(v ...interface{}) {
	fmt.Println(v...)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	err = ctx.RegisterPatch("fmt", `
package fmt
import "fmt"

func Println2(v ...interface{}) {
	fmt.Println(v...)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	src := `
package main

import "fmt"

func main() {
	fmt.Println1(fmt.Pi,fmt.Patch)
	fmt.Println2("hello world")
}
`
	_, err = ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPrebuildSSA(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.RegisterPatch("fmt", `package fmt
import "fmt"

func Dump(v ...interface{}) {
	fmt.Println(v...)
}
`)
	ctx.RegisterPatch("log", `package log
import "fmt"

func Dump(v ...interface{}) {
	fmt.Dump(v...)
}
`)
	var src = `
package main

import "log"

func main() {
	log.Println("hello world")
	log.Dump("hello world")
}
`
	ctx.PrebuildSSA("log")
	if ctx.Builder.Program().ImportedPackage("log") == nil {
		t.Fatal("error imported log")
	}
	if ctx.Builder.Program().ImportedPackage("fmt") == nil {
		t.Fatal("error imported fmt")
	}
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ctx.Builder.Program().ImportedPackage("log") != nil {
		t.Fatal("not imported log")
	}
	if ctx.Builder.Program().ImportedPackage("fmt") != nil {
		t.Fatal("not imported fmt")
	}
	ctx.PrebuildSSA("log")
	if ctx.Builder.Program().ImportedPackage("log") == nil {
		t.Fatal("error imported log")
	}
	if ctx.Builder.Program().ImportedPackage("fmt") == nil {
		t.Fatal("error imported fmt")
	}
	_, err = ctx.RunFile("main.go", strings.Replace(src, "world", "xgo", 2), nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnsafeBuiltins(t *testing.T) {
	src := `// run

// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"math"
	"unsafe"
)

const maxUintptr = 1 << (8 * unsafe.Sizeof(uintptr(0)))

func main() {
	var p [10]byte

	// unsafe.Add
	{
		p1 := unsafe.Pointer(&p[1])
		assert(unsafe.Add(p1, 1) == unsafe.Pointer(&p[2]))
		assert(unsafe.Add(p1, -1) == unsafe.Pointer(&p[0]))
	}

	// unsafe.Slice
	{
		s := unsafe.Slice(&p[0], len(p))
		assert(&s[0] == &p[0])
		assert(len(s) == len(p))
		assert(cap(s) == len(p))

		// nil pointer with zero length returns nil
		assert(unsafe.Slice((*int)(nil), 0) == nil)

		// nil pointer with positive length panics
		mustPanic(func() { _ = unsafe.Slice((*int)(nil), 1) })

		// negative length
		var neg int = -1
		mustPanic(func() { _ = unsafe.Slice(new(byte), neg) })

		// length too large
		var tooBig uint64 = math.MaxUint64
		mustPanic(func() { _ = unsafe.Slice(new(byte), tooBig) })

		// size overflows address space
		mustPanic(func() { _ = unsafe.Slice(new(uint64), maxUintptr/8) })
		mustPanic(func() { _ = unsafe.Slice(new(uint64), maxUintptr/8+1) })
	}

	// unsafe.String / unsafe.StringData
	{
		s := unsafe.String(&p[0], 3)
		assert(s == string(p[:3]))
		assert(unsafe.StringData(s) == &p[0])
		assert(unsafe.String((*byte)(nil), 0) == "")
		sd := unsafe.SliceData(p[:])
		assert(sd == &p[0])
	}
}

func assert(ok bool) {
	if !ok {
		panic("FAIL")
	}
}

func mustPanic(f func()) {
	defer func() {
		assert(recover() != nil)
	}()
	f()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSliceToArrayPointer(t *testing.T) {
	src := `// run

// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Test conversion from slice to array pointer.

package main

func wantPanic(fn func(), s string) {
	defer func() {
		err := recover()
		if err == nil {
			panic("expected panic")
		}
		if got := err.(error).Error(); got != s {
			panic("expected panic " + s + " got " + got)
		}
	}()
	fn()
}

func main() {
	s := make([]byte, 8, 10)
	if p := (*[8]byte)(s); &p[0] != &s[0] {
		panic("*[8]byte conversion failed")
	}
	wantPanic(
		func() {
			_ = (*[9]byte)(s)
		},
		"runtime error: cannot convert slice with length 8 to pointer to array with length 9",
	)

	var n []byte
	if p := (*[0]byte)(n); p != nil {
		panic("nil slice converted to *[0]byte should be nil")
	}

	z := make([]byte, 0)
	if p := (*[0]byte)(z); p == nil {
		panic("empty slice converted to *[0]byte should be non-nil")
	}

	// Test with named types
	type Slice []int
	type Int4 [4]int
	type PInt4 *[4]int
	ii := make(Slice, 4)
	if p := (*Int4)(ii); &p[0] != &ii[0] {
		panic("*Int4 conversion failed")
	}
	if p := PInt4(ii); &p[0] != &ii[0] {
		panic("PInt4 conversion failed")
	}
}

// test static variable conversion

var (
	ss  = make([]string, 10)
	s5  = (*[5]string)(ss)
	s10 = (*[10]string)(ss)

	ns  []string
	ns0 = (*[0]string)(ns)

	zs  = make([]string, 0)
	zs0 = (*[0]string)(zs)
)

func init() {
	if &ss[0] != &s5[0] {
		panic("s5 conversion failed")
	}
	if &ss[0] != &s10[0] {
		panic("s10 conversion failed")
	}
	if ns0 != nil {
		panic("ns0 should be nil")
	}
	if zs0 == nil {
		panic("zs0 should not be nil")
	}
}
`
	if strings.HasPrefix(runtime.Version(), "go1.2") {
		src = strings.ReplaceAll(src, "to pointer to array", "to array or pointer to array")
	}
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAlias(t *testing.T) {
	var cfg loader.Config
	cfg.Import("github.com/goplus/ixgo/testdata/alias/pkg")
	prog, err := cfg.Load()
	if err != nil {
		t.Fatal(err)
	}
	info := prog.Package("github.com/goplus/ixgo/testdata/alias/pkg")
	if info == nil {
		t.Fatal("load pkg error")
	}
	pkg := info.Pkg
	t.Log(pkg.Scope())

	ctx := ixgo.NewContext(ixgo.EnableDumpImports | ixgo.DisableRecover)
	pkg2, err := ctx.Loader.Import("github.com/goplus/ixgo/testdata/alias/pkg")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(pkg2.Scope())

	if pkg.Path() != pkg2.Path() {
		t.Fatal("pkg path error", pkg2.Path())
	}
	if pkg.Scope().Len() != pkg2.Scope().Len() {
		t.Fatal("scope len error")
	}
	for _, name := range pkg.Scope().Names() {
		obj := pkg.Scope().Lookup(name)
		obj2 := pkg2.Scope().Lookup(name)
		if obj.Type().String() != obj2.Type().String() {
			t.Fatalf("object type error: %v %v", obj, obj2)
		}
		if named, ok := obj.Type().(*types.Named); ok {
			named2 := obj2.Type().(*types.Named)
			if named.NumMethods() != named2.NumMethods() {
				t.Fatalf("named method error: %v %v", named, named2)
			}
			for i := 0; i < named.NumMethods(); i++ {
				m := named.Method(i)
				m2 := named2.Method(i)
				if m.String() != m2.String() {
					t.Fatalf("method error: %v %v", m, m2)
				}
			}
		}
	}
}

func TestLinknameError1(t *testing.T) {
	pkg := `package pkg
func add(v ...int) (sum int) {
	for _, n := range v {
		sum += n
	}
	return
}
`
	src := `package main
import (
	_ "pkg"
)

//go:linkname add pkg.add
func add(v ...int) int

func main() {
}
`
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	_, err := ctx.RunFile("main.go", src, nil)
	if err == nil {
		t.Fatal("must error")
	}
	if err.Error() != `main.go:6:1: //go:linkname only allowed in Go files that import "unsafe"` {
		t.Fatal(err)
	}
}

func TestLinknameError2(t *testing.T) {
	pkg := `package pkg
func add(v ...int) (sum int) {
	for _, n := range v {
		sum += n
	}
	return
}
`
	src := `package main
import (
	_ "unsafe"
	_ "pkg"
)

//go:linkname add2 pkg.add
func add(v ...int) int

func main() {
}
`
	ctx := ixgo.NewContext(0)
	ctx.AddImportFile("pkg", "pkg.go", pkg)
	_, err := ctx.RunFile("main.go", src, nil)
	if err == nil {
		t.Fatal("must error")
	}
	if err.Error() != `main.go:7:1: //go:linkname must refer to declared function or variable` {
		t.Fatal(err)
	}
}

func TestGeneratedDirectCalls(t *testing.T) {
	if _, err := ixgo.Run("./testdata/direct_call/cmd", nil, 0); err != nil {
		t.Fatal(err)
	}
}

// Unnamed struct with an unexported field and a promoted method is cloned by
// NewMethodSet (goplus/reflectx#115).
func TestUnnamedStructUnexportedFieldPkgPath(t *testing.T) {
	const source = `package main

import "reflect"

type E struct{}

func (E) M() {}

func main() {
	var x struct {
		E
		hidden int
	}
	_ = x.M
	t := reflect.TypeOf(x)
	hidden, ok := t.FieldByName("hidden")
	if !ok {
		panic("missing hidden")
	}
	if hidden.PkgPath != "main" {
		panic("hidden PkgPath=" + hidden.PkgPath)
	}
}
`
	if _, err := ixgo.NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestGCChannelLoopLiveness(t *testing.T) {
	const source = `package main
import "runtime"
func main() {
	p := new(int)
	*p = 42
	ch := make(chan bool, 1)
	for i := 0; i < 3; i++ {
		if *p != 42 { panic("live loop pointer cleared") }
		ch <- true
		<-ch
		select { case ch <- true: }
		select { case <-ch: }
		runtime.GC()
	}
}
`
	if _, err := ixgo.NewContext(ixgo.ExperimentalSupportGC).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestGCRecoveredNamedResults(t *testing.T) {
	const source = `package main
import "runtime"
var sink *[20]byte
func result(explicit bool) (x [20]byte) {
	for i := range x { x[i] = byte(i) }
	sink = &x
	sink = nil
	defer func() { recover() }()
	runtime.GC()
	if explicit { panic("recover") }
	var p *int
	for { _ = *p }
}
func main() {
	for i := 0; i < 3; i++ {
		for _, explicit := range []bool{true, false} {
			x := result(explicit)
			for j, v := range x {
				if v != byte(j) { panic("recovered named array result was cleared") }
			}
		}
	}
}
`
	if _, err := ixgo.NewContext(ixgo.ExperimentalSupportGC).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestIcallCached(t *testing.T) {
	src := `
package main

import (
	"bytes"
)

type T struct {
	bytes.Buffer
}

func (t *T) Text() string {
	return t.String()
}

func main() {
	var t T
	t.WriteString("hello world")
	var s interface{ String() string } = &t
	if got := s.String(); got != "hello world" {
		panic(got)
	}
}
`
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)

	pkg1, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	pkg2, err := ctx.LoadFile("main.go", src)
	if err != nil {
		t.Fatal(err)
	}

	capacity, orgAllocate, _ := ixgo.IcallStat()
	orgCached := ixgo.IcallCached()

	interp1, err := ctx.NewInterp(pkg1)
	if err != nil {
		t.Fatal(err)
	}
	interp2, err := ctx.NewInterp(pkg2)
	if err != nil {
		t.Fatal(err)
	}

	type slotStats struct{ allocated, cached, local int }
	stats := func() slotStats {
		_, allocated, _ := ixgo.IcallStat()
		return slotStats{allocated, ixgo.IcallCached(), interp1.IcallAlloc() + interp2.IcallAlloc()}
	}
	created := stats()

	_, err = ctx.RunInterp(interp1, "main.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	interp1.UnsafeRelease()

	firstReleased := stats()

	_, err = ctx.RunInterp(interp2, "main.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	interp2.UnsafeRelease()
	released := stats()

	t.Run("slots", func(t *testing.T) {
		if capacity == 0 {
			t.Skip("icall slots unavailable")
		}
		for _, snapshot := range []struct {
			step  string
			stats slotStats
		}{
			{"after creating interpreters", created},
			{"after releasing interp1", firstReleased},
		} {
			s := snapshot.stats
			if s.cached == 0 || s.allocated-s.cached-(orgAllocate-orgCached) != s.local {
				t.Errorf("%s: allocated %d, cached %d, local %d", snapshot.step, s.allocated, s.cached, s.local)
			}
		}
		if released.allocated-released.cached != orgAllocate-orgCached {
			t.Errorf("after release: allocated %d, cached %d; want %d non-cached slots", released.allocated, released.cached, orgAllocate-orgCached)
		}
	})
}

func promotedWrapperSrc(fields, prefix string, mode int) string {
	return fmt.Sprintf(`package main

import "os"

type Wrapper struct {
	%s
	os.FileMode
}

func New() any {
	return &Wrapper{Prefix: %s, FileMode: %d}
}

func main() {
	w := &Wrapper{Prefix: %s, FileMode: %d}
	want := os.FileMode(%d).String()
	var s interface{ String() string } = w
	if g := s.String(); g != want {
		panic(g)
	}
}
`, fields, prefix, mode, prefix, mode, mode)
}

func loadPromotedWrapper(t *testing.T, src string) (*ixgo.Interp, any) {
	t.Helper()
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	interp, err := ctx.LoadInterp("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	obj, err := interp.RunFunc("New")
	if err != nil {
		t.Fatal(err)
	}
	return interp, obj
}

func TestInterpretedPromotedMethod(t *testing.T) {
	src := `package main

type Game struct{ name string }
func (g *Game) MainEntry() string { return g.name }
type Role struct{ Game }
func New() any { return &Role{Game: Game{name: "local"}} }
func main() {}`
	beforeCached := ixgo.IcallCached()
	interp, err := ixgo.NewContext(ixgo.SupportMultipleInterp).LoadInterp("main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	obj, err := interp.RunFunc("New")
	if err != nil {
		t.Fatal(err)
	}
	if got := obj.(interface{ MainEntry() string }).MainEntry(); got != "local" {
		t.Fatalf("MainEntry() = %q, want local", got)
	}
	t.Run("slots", func(t *testing.T) {
		if capacity, _, _ := ixgo.IcallStat(); capacity == 0 {
			t.Skip("icall slots unavailable")
		}
		if interp.IcallAlloc() == 0 {
			t.Fatal("interpreted promoted method did not use a context-owned slot")
		}
		if got := ixgo.IcallCached(); got != beforeCached {
			t.Fatalf("interpreted promoted method changed global cache from %d to %d", beforeCached, got)
		}
	})
}

func TestResetIcall(t *testing.T) {
	interp, err := ixgo.NewContext(ixgo.SupportMultipleInterp).LoadInterp("reset_icall.go", `package main

type Value struct{ n int }
func (v *Value) Get() int { return v.n }
func New() any { return &Value{n: 42} }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	v, err := interp.RunFunc("New")
	if err != nil {
		t.Fatal(err)
	}
	if got := v.(interface{ Get() int }).Get(); got != 42 {
		t.Fatalf("Get() = %d; want 42", got)
	}
	if capacity, _, _ := ixgo.IcallStat(); capacity != 0 && interp.IcallAlloc() == 0 {
		t.Fatal("expected an allocated icall slot before reset")
	}
	interp.ResetIcall()
	if got := interp.IcallAlloc(); got != 0 {
		t.Fatalf("IcallAlloc after reset = %d; want 0", got)
	}
}

func TestInterpretedPromotedMethodSharing(t *testing.T) {
	const src = `package main
type Game struct{ name string }
func (g *Game) String() string { return %q + g.name }
type RoleA struct{ Game; tail int }
type RoleB struct{ Game; tail string }
type Leaf struct{ *Game }
type Value struct{ pad *Game; Leaf }
type Pointer struct{ pad *Game; *Leaf }
type RoleC struct{ *Value; tail int }
type RoleD struct{ Pointer; tail int }
func New() []any { return []any{
	&RoleA{Game: Game{"A"}}, &RoleB{Game: Game{"B"}},
	&RoleC{Value: &Value{Leaf: Leaf{&Game{"C"}}}}, &RoleD{Pointer: Pointer{Leaf: &Leaf{&Game{"D"}}}},
} }
func main() {}
`
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	// Isolate the four outer methods in the slot count.
	ctx.MethodChecker = func(*ixgo.Context, *ssa.Program) func(reflect.Type, reflectx.Method) bool {
		return func(typ reflect.Type, m reflectx.Method) bool {
			return strings.HasPrefix(typ.Name(), "Role") && m.Name == "String"
		}
	}
	capacity, before, _ := ixgo.IcallStat()
	cached := ixgo.IcallCached()
	t.Cleanup(func() {
		_, used, _ := ixgo.IcallStat()
		if got := ixgo.IcallCached(); used != before || got != cached {
			t.Errorf("after release: used %d, cached %d; want %d, %d", used, got, before, cached)
		}
	})
	// A and B share an entry through their local FuncId. C and D have
	// identical offsets but dereference pointers at different levels.
	const wantSlots = 3
	load := func(prefix string) *ixgo.Interp {
		t.Helper()
		interp, err := ctx.LoadInterp("main.go", fmt.Sprintf(src, prefix))
		if err != nil {
			t.Fatal(err)
		}
		if got := interp.IcallAlloc(); capacity != 0 && got != wantSlots {
			interp.UnsafeRelease()
			t.Fatalf("live slots for %s = %d, want %d", prefix, got, wantSlots)
		}
		return interp
	}
	check := func(interp *ixgo.Interp, prefix string) {
		t.Helper()
		objects, err := interp.RunFunc("New")
		if err != nil {
			t.Fatal(err)
		}
		roles := objects.([]any)
		for i, name := range []string{"A", "B", "C", "D"} {
			want := prefix + name
			callPromotedString(t, want, roles[i], want)
		}
	}
	survivor := load("first")
	defer survivor.UnsafeRelease()
	func() {
		other := load("second")
		defer other.UnsafeRelease()
		check(survivor, "first")
		check(other, "second")
	}()
	check(survivor, "first")
}

func callPromotedString(t *testing.T, label string, obj any, want string) {
	t.Helper()
	s, ok := obj.(interface{ String() string })
	if !ok {
		t.Fatalf("%s: missing String method", label)
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("%s: String() panicked: %v", label, p)
		}
	}()
	if g := s.String(); g != want {
		t.Fatalf("%s: interface String() = %q, want %q", label, g, want)
	}
	out := reflect.ValueOf(obj).MethodByName("String").Call(nil)
	if g := out[0].Interface().(string); g != want {
		t.Fatalf("%s: reflect String() = %q, want %q", label, g, want)
	}
}

// Sequential interpreters whose wrappers share a promoted-method index but
// not field offsets must not reuse reflectx method table entries (issue #513).
// Prefix values are chosen so a wrong-offset read of os.FileMode yields
// FileMode(111) or FileMode(len("abc")) instead of the embedded mode.
func TestPromotedMethodLayoutSameIndexDifferentOffsets(t *testing.T) {
	srcInt64 := promotedWrapperSrc("Prefix int64", "111", 11)
	srcString := promotedWrapperSrc("Prefix string", `"abc"`, 22)
	wantA := os.FileMode(11).String()
	wantB := os.FileMode(22).String()

	a, objA := loadPromotedWrapper(t, srcInt64)
	defer a.UnsafeRelease()
	callPromotedString(t, "A", objA, wantA)
	if _, err := a.RunMain(); err != nil {
		t.Fatal(err)
	}

	b, objB := loadPromotedWrapper(t, srcString)
	defer b.UnsafeRelease()
	callPromotedString(t, "B", objB, wantB)
	if _, err := b.RunMain(); err != nil {
		t.Fatal(err)
	}
}

func TestPromotedMethodLayoutReverseOrder(t *testing.T) {
	srcString := promotedWrapperSrc("Prefix string", `"abc"`, 22)
	srcInt64 := promotedWrapperSrc("Prefix int64", "111", 11)
	wantA := os.FileMode(11).String()
	wantB := os.FileMode(22).String()

	b, objB := loadPromotedWrapper(t, srcString)
	defer b.UnsafeRelease()
	callPromotedString(t, "B", objB, wantB)

	a, objA := loadPromotedWrapper(t, srcInt64)
	defer a.UnsafeRelease()
	callPromotedString(t, "A", objA, wantA)
}

func TestPromotedMethodLayoutIdentical(t *testing.T) {
	capacity, _, _ := ixgo.IcallStat()
	src := promotedWrapperSrc("Prefix int64", "111", 11)
	want := os.FileMode(11).String()

	a, objA := loadPromotedWrapper(t, src)
	callPromotedString(t, "A", objA, want)
	a.UnsafeRelease()
	_, allocA, _ := ixgo.IcallStat()
	cachedA := ixgo.IcallCached()

	b, objB := loadPromotedWrapper(t, src)
	callPromotedString(t, "B", objB, want)
	b.UnsafeRelease()
	_, allocB, _ := ixgo.IcallStat()
	cachedB := ixgo.IcallCached()
	t.Run("slots", func(t *testing.T) {
		if capacity == 0 {
			t.Skip("icall slots unavailable")
		}
		if allocB != allocA || cachedB != cachedA {
			t.Fatalf("identical layouts should reuse icall slots: alloc %d->%d cached %d->%d",
				allocA, allocB, cachedA, cachedB)
		}
	})
}

// TestPromotedMethodLayoutIcallUsage compares the actual icall occupancy of
// promoted methods. Identical promotion layouts reuse the cached method table;
// a different promotion layout gets a separate table so the promoted call
// remains safe.
func TestPromotedMethodLayoutIcallUsage(t *testing.T) {
	capacity, _, _ := ixgo.IcallStat()

	loadAndMeasure := func(src, label, want string) (allocated, cached int) {
		t.Helper()
		interp, obj := loadPromotedWrapper(t, src)
		callPromotedString(t, label, obj, want)
		interp.UnsafeRelease()
		_, allocated, _ = ixgo.IcallStat()
		cached = ixgo.IcallCached()
		return
	}

	srcA := promotedWrapperSrc("Prefix int64", "111", 11)
	allocatedA, cachedA := loadAndMeasure(srcA, "A", os.FileMode(11).String())
	allocatedSame, cachedSame := loadAndMeasure(srcA, "same", os.FileMode(11).String())

	// The trailing field changes the outer type size while preserving the
	// promoted method's index and offset. It must reuse the existing table.
	srcTrailing := `package main

import "os"

type Wrapper struct {
	Prefix int64
	os.FileMode
	Extra int64
}

func New() any {
	return &Wrapper{Prefix: 111, FileMode: 11}
}

func main() {}
`
	allocatedTrailing, cachedTrailing := loadAndMeasure(srcTrailing, "trailing", os.FileMode(11).String())
	t.Run("slots", func(t *testing.T) {
		if capacity == 0 {
			t.Skip("icall slots unavailable")
		}
		if allocatedSame != allocatedA || cachedSame != cachedA {
			t.Fatalf("identical promoted layouts changed icall usage: alloc %d->%d cached %d->%d",
				allocatedA, allocatedSame, cachedA, cachedSame)
		}
		if allocatedTrailing != allocatedSame || cachedTrailing != cachedSame {
			t.Fatalf("trailing-only layout changed icall usage: alloc %d->%d cached %d->%d",
				allocatedSame, allocatedTrailing, cachedSame, cachedTrailing)
		}
	})
}

func TestPromotedMethodLayoutDifferentIndices(t *testing.T) {
	srcLeading := `package main

import "os"

type Wrapper struct {
	os.FileMode
	Extra int64
}

func New() any {
	return &Wrapper{FileMode: 11, Extra: 111}
}

func main() {}
`
	srcTrailing := promotedWrapperSrc("Prefix int64", "111", 22)

	a, objA := loadPromotedWrapper(t, srcLeading)
	defer a.UnsafeRelease()
	callPromotedString(t, "leading", objA, os.FileMode(11).String())

	b, objB := loadPromotedWrapper(t, srcTrailing)
	defer b.UnsafeRelease()
	callPromotedString(t, "trailing", objB, os.FileMode(22).String())
}

func TestPromotedMethodNativeReadCloser(t *testing.T) {
	const src = `package main
import "bytes"
type Wrapper struct {
	bytes.Buffer
	Closed bool
}
func (w *Wrapper) Close() error { w.Closed = true; return nil }
func New() any {
	w := new(Wrapper)
	w.WriteString("hybrid")
	return w
}
func main() {}`
	interp, obj := loadPromotedWrapper(t, src)
	defer interp.UnsafeRelease()
	rc := obj.(io.ReadCloser)
	data, err := io.ReadAll(rc)
	if err != nil || string(data) != "hybrid" {
		t.Fatalf("ReadAll = %q, %v", data, err)
	}
	if err := rc.Close(); err != nil {
		t.Fatal(err)
	}
	if !reflect.ValueOf(obj).Elem().FieldByName("Closed").Bool() {
		t.Fatal("interpreted Close did not update the receiver")
	}
}

// Receiver layouts coexist in one interpreter: the single-pointer wrapper
// needs its own interface adapter, while trailing-field variants can share one.
func TestPromotedMethodReceiverStorage(t *testing.T) {
	const source = `package main

import (
	"fmt"
	"io"
	"strings"
)

type Wrapped struct {
	*strings.Reader
}

type Wrapped1 struct {
	*strings.Reader
	Extra [3]int64
}

type Wrapped2 struct {
	*strings.Reader
	Extra [5]int64
}

func main() {
	for _, reader := range []io.Reader{
		Wrapped{Reader: strings.NewReader("hello")},
		&Wrapped{Reader: strings.NewReader("hello")},
		Wrapped1{Reader: strings.NewReader("hello")},
		&Wrapped1{Reader: strings.NewReader("hello")},
		Wrapped2{Reader: strings.NewReader("hello")},
		&Wrapped2{Reader: strings.NewReader("hello")},
	} {
		data, err := io.ReadAll(reader)
		if err != nil || string(data) != "hello" {
			panic(fmt.Sprintf("%T: ReadAll = %q, %v; want %q, nil", reader, data, err, "hello"))
		}
	}
}
`
	if _, err := ixgo.NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}
func TestTestdataFilesAfterTransform(t *testing.T) {
	for _, name := range testdataTests {
		t.Run(name, func(t *testing.T) {
			input := filepath.Join("testdata", name)
			ctx := ixgo.NewContext(0)
			pkg, err := ctx.LoadFile(input, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := transform.Transform(pkg); err != nil {
				t.Fatal(err)
			}
			if _, err := ctx.RunPkg(pkg, input, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestUntypedNil(t *testing.T) {
	src := `package main

type T func()

func main() {
	if T(nil) != nil {
		panic("error")
	}
	if !(T(nil) == nil) {
		panic("error")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRangeOverNilArrayPointer(t *testing.T) {
	src := `package main

type holder struct {
	data *[3]int
}

var calls int

func nilPtrFunc() *[4]int {
	calls++
	return nil
}

var nilPtrVar *[4]int

func shouldPanic(f func()) {
	defer func() {
		if recover() == nil {
			panic("should have panicked")
		}
	}()
	f()
}

func shouldNotPanic(f func()) { f() }

func main() {
	sum := 0
	var p *[4]int
	for i := range (*p) {
		sum += i
	}
	if sum != 6 {
		panic(sum)
	}

	n := 0
	for i := range p {
		n += i
	}
	if n != 6 {
		panic(n)
	}

	shouldPanic(func() { _ = len(*nilPtrFunc()) })
	shouldNotPanic(func() { _ = len(nilPtrFunc()) })
	shouldNotPanic(func() { _ = len(*nilPtrVar) })
	shouldNotPanic(func() { _ = len(nilPtrVar) })
	shouldPanic(func() { _ = cap(*nilPtrFunc()) })
	shouldNotPanic(func() { _ = cap(*nilPtrVar) })

	calls = 0
	shouldPanic(func() {
		for range *nilPtrFunc() {
		}
	})
	if calls != 1 {
		panic(calls)
	}
	shouldNotPanic(func() {
		for range nilPtrFunc() {
		}
	})
	shouldNotPanic(func() {
		for range *nilPtrVar {
		}
	})
	shouldNotPanic(func() {
		for range nilPtrVar {
		}
	})

	calls = 0
	p = nilPtrFunc()
	sum = 0
	for i := range *p {
		sum += i
	}
	if calls != 1 || sum != 6 {
		panic(sum)
	}

	shouldPanic(func() {
		var q *[3]int
		_ = *q
	})
	shouldPanic(func() {
		f := func() [3]int {
			var q *[3]int
			return *q
		}
		_ = f()
	})
	shouldPanic(func() {
		var ip *int
		_ = *ip
	})
	shouldPanic(func() {
		var q *[3]int
		s := []int{1, 2}
		_ = *q
		for range s {
		}
	})
	shouldPanic(func() {
		var q *[3]int
		_ = *q
		for i := range *q {
			_ = i
		}
	})
	shouldPanic(func() {
		var q *[3]int
		for _, v := range *q {
			_ = v
		}
	})
	shouldPanic(func() {
		ch := make(chan *[3]int, 1)
		ch <- nil
		for range *<-ch {
		}
	})

	h := &holder{}
	n = 0
	for i := range *h.data {
		n += i
	}
	if n != 3 {
		panic(n)
	}

	shouldPanic(func() {
		next := func() holder { return holder{} }
		for range *next().data {
		}
	})
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
	ctx := ixgo.NewContext(0)
	ctx.SetDebug(func(*ixgo.DebugInfo) {})
	if _, err := ctx.RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPanicInfo(t *testing.T) {
	var infos []panicinfo
	if gover >= 26 {
		infos = []panicinfo{
			{`panic(100)`, `100`},
			{`panic(100.0)`, `100`},
			{`panic("hello")`, `hello`},
			{`panic((*interface{})(nil))`, `(*interface {}) 0x0`},
			{`type T int; panic(T(100))`, `main.T(100)`},
			{`type T float64; panic(T(100.0))`, `main.T(100)`},
			{`type T string; panic(T("hello"))`, `main.T("hello")`},
			{`type T struct{}; panic((*T)(nil))`, `(*main.T) 0x0`},
		}
	} else {
		infos = []panicinfo{
			{`panic(100)`, `100`},
			{`panic(100.0)`, `+1.000000e+002`},
			{`panic("hello")`, `hello`},
			{`panic((*interface{})(nil))`, `(*interface {}) 0x0`},
			{`type T int; panic(T(100))`, `main.T(100)`},
			{`type T float64; panic(T(100.0))`, `main.T(+1.000000e+002)`},
			{`type T string; panic(T("hello"))`, `main.T("hello")`},
			{`type T struct{}; panic((*T)(nil))`, `(*main.T) 0x0`},
		}
	}
	ctx := ixgo.NewContext(0)
	for _, info := range infos {
		src := fmt.Sprintf("package main;func main(){%v}", info.src)
		code, err := ctx.RunFile("main.go", src, nil)
		if code != 2 || err == nil {
			t.Fatalf("%v must panic", info.src)
		}
		if s := err.Error(); s != info.err {
			t.Fatalf("%v err is %v, want %v", info.src, s, info.err)
		}
	}
}

func TestPanicError(t *testing.T) {
	src := `package main
import "errors"

func test() {
	panic(errors.New("error info"))
}

func main() {
	test()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err == nil {
		t.Fatal("must panic")
	}
	if s := err.Error(); s != "error info" {
		t.Fatalf("error %q", s)
	}
	pe, ok := err.(ixgo.PanicError)
	if !ok {
		t.Fatal("error type must ixgo.PanicError")
	}
	ve, ok := pe.Value.(error)
	if !ok {
		t.Fatal("e.Value type must error")
	}
	if s := ve.Error(); s != "error info" {
		t.Fatalf("e.Value %q", s)
	}
	if stack := string(pe.Stack()); !strings.Contains(stack, "main.test") || !strings.Contains(stack, "main.main") {
		t.Fatalf("missing interpreted frames in panic stack: %s", stack)
	}
}

func TestUserFuncConvert(t *testing.T) {
	src := `package main

import "fmt"

type myint int
type point struct {
	x int
	y int
}

func mytest1(n myint, pt point) myint
func mytest2(n myint, pt *point) myint

func main() {
	n := mytest1(100, point{100,200})
	if n != 400 {
		panic(fmt.Errorf("error mytest1, must 400, have %v",n))
	}
	n = mytest2(100, &point{100,200})
	if n != 30000 {
		panic(fmt.Errorf("error mytest2, must 30000, have %v",n))
	}
}
`
	ctx := ixgo.NewContext(0)
	ixgo.RegisterExternal("main.mytest1", func(n int, pt struct {
		x int
		y int
	}) int {
		return n + pt.x + pt.y
	})
	ctx.RegisterExternal("main.mytest2", func(n int, pt *struct {
		x int
		y int
	}) int {
		return n * (pt.x + pt.y)
	})
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunContext(t *testing.T) {
	var src string = `
package main

import "time"

func main() {
	println("hello world")
	ch := make(chan int)
	go func() {
		for i := 0; i < 10; i++ {
			timeout := time.After(time.Second * 1)
			select {
			case <-timeout:
				println("work")
			}
		}
		ch <- 1
	}()
	<-ch
	println("exit")
}
`
	ctx := ixgo.NewContext(0)
	ctx.RunContext, _ = context.WithTimeout(context.Background(), 1e9)
	code, err := ctx.RunFile("main.go", src, nil)
	if code != 2 {
		t.Fatalf("exit code must 2")
	}
	t.Log("cancel context:", err)
}

func TestGCChannelSafepoints(t *testing.T) {
	if buildtag.LLGo {
		t.Skip("LLGo finalizer scheduling is not deterministic enough for this test")
	}
	for _, park := range []string{
		`<-release`,
		`_, _ = <-release`,
		`release <- true`,
		`select { case <-release: }`,
	} {
		t.Run(park, func(t *testing.T) {
			source := fmt.Sprintf(`package main
import ("runtime"; "time")
type receiver struct { values chan int; padding [32]byte }
func (r *receiver) next() int { return <-r.values }
func park(release chan bool) { %s }
func main() {
	values := make(chan int)
	ready := make(chan bool)
	release := make(chan bool)
	exited := make(chan bool)
	finalized := make(chan bool)
	r := &receiver{values: values}
	runtime.SetFinalizer(r, func(*receiver) { close(finalized) })
	go func() {
		if r.next() != 42 { panic("receive") }
		close(ready)
		park(release)
		close(exited)
	}()
	values <- 42
	<-ready
	// The receiver must be dead even while its goroutine is parked.
	deadline := time.NewTimer(5*time.Second)
	defer deadline.Stop()
waitFinalizer:
	for {
		runtime.GC()
		select {
		case <-finalized: break waitFinalizer
		case <-deadline.C: panic("receiver retained by parked frame")
		default: time.Sleep(time.Millisecond)
		}
	}
	close(release)
	<-exited
}
`, park)
			// A send needs a matching receive rather than a closed channel.
			if park == `release <- true` {
				source = strings.Replace(source, "close(release)", "<-release", 1)
			}
			ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
			if _, err := ctx.RunFile("main.go", source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGCLoopValueReclamation(t *testing.T) {
	if buildtag.LLGo {
		t.Skip("LLGo finalizer scheduling is not deterministic enough for this test")
	}
	const source = `package main
import ("runtime"; "time")
func allocate(finalized chan bool) []byte {
	p := new([10<<20]byte)
	p[0] = 42
	runtime.SetFinalizer(p, func(*[10<<20]byte) { close(finalized) })
	return p[:]
}
func collected(finalized chan bool) {
	deadline := time.NewTimer(5*time.Second)
	defer deadline.Stop()
	for {
		runtime.GC()
		select {
		case <-finalized: return
		case <-deadline.C: panic("dead loop value retained")
		default:
		}
		time.Sleep(time.Millisecond)
	}
}
func check(c chan []byte, finalized chan bool, ranged bool) {
	if ranged {
		for x := range c {
			runtime.GC()
			select {
			case <-finalized: panic("range value collected while live")
			default:
			}
			if len(x) != 10<<20 || x[0] != 42 { panic("range value") }
			x = nil
			collected(finalized)
			if x != nil { panic("nil assignment") }
		}
	} else {
		for {
			x, ok := <-c
			if !ok { break }
			runtime.GC()
			select {
			case <-finalized: panic("received value collected while live")
			default:
			}
			if len(x) != 10<<20 || x[0] != 42 { panic("received value") }
			x = nil
			collected(finalized)
			if x != nil { panic("nil assignment") }
		}
	}
}
func main() {
	for _, ranged := range []bool{true, false} {
		finalized := make(chan bool)
		c := make(chan []byte, 1)
		c <- allocate(finalized)
		close(c)
		check(c, finalized, ranged)
	}
}
`
	if _, err := ixgo.NewContext(ixgo.ExperimentalSupportGC).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestInterpRecoverFixtures(t *testing.T) {
	for _, input := range []string{"coverage.go", "recover2.go"} {
		t.Run(input, func(t *testing.T) { runInput(t, filepath.Join("testdata", input)) })
	}
}

func TestRangeFuncYieldRecover(t *testing.T) {
	src := `package main

import "runtime"

func grow(n int) {
	var buf [1024]byte
	if n > 0 { grow(n-1) }
	runtime.KeepAlive(&buf)
}

func once(yield func() bool) { yield() }

func afterGC(yield func() bool) {
	grow(256)
	runtime.GC()
	yield()
}

func worker(yield func() bool) {
	done := make(chan bool)
	go func() { done <- yield() }()
	<-done
}

func duringPanic(yield func() bool) {
	defer func() { if recover() != "iterator" { panic("lost iterator panic") } }()
	defer yield()
	panic("iterator")
}

func helper() any {
	for range once { return recover() }
	return nil
}

func main() {
	defer func() {
		for range duringPanic {
			if recover() != nil { panic("recovered while iterator was panicking") }
		}
		for range worker {
			if recover() != nil { panic("recovered on another goroutine") }
		}
		for range once {
			if helper() != nil { panic("recovered in helper") }
			if func() any { return recover() }() != nil { panic("recovered in closure") }
			for range afterGC {
				if recover() != "outer" || recover() != nil { panic("nested recover") }
			}
		}
	}()
	panic("outer")
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestRangeFuncYieldDefer(t *testing.T) {
	src := `package main

import (
	"iter"
	"sync"
)

func yield2(yield func(int) bool) {
	_ = yield(1) && yield(2)
}

func yield3(yield func(int) bool) {
	_ = yield(1) && yield(2) && yield(3)
}

var saved []int

func save(n int) { saved = append(saved, n) }

func f() {
	n := 0
	for _ = range yield2 {
		for _ = range yield3 {
			n++
			defer save(n)
		}
	}
}

func g() (r int) {
	for range yield2 {
		defer func() { r++ }()
	}
	return
}

func h() int {
	n := 0
	for range yield2 {
		defer func() { n++ }()
	}
	return n
}

func noDefer() {
	for range yield2 {
	}
}

func wrapped() {
	saved = nil
	for i := 0; i < 1; i++ {
		for v := range yield2 {
			defer save(v)
		}
	}
}

func nestedGoto() {
	saved = nil
	dfr := 0
	goto L0
L0:
	for i0 := range yield2 {
		dfr++
		defer save(dfr)
		for i1 := range yield2 {
			_ = i1
		}
		_ = i0
	}
}

func seq(yield func(int) bool) {
	for i := range yield2 {
		defer save(i)
		if !yield(i) {
			return
		}
	}
}

func pull() {
	saved = nil
	next, stop := iter.Pull(seq)
	defer stop()
	for {
		_, ok := next()
		if !ok {
			break
		}
	}
}

func seqGo(yield func(int) bool) {
	_ = yield(1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		yield(2)
	}()
	wg.Wait()
}

func otherGo() {
	saved = nil
	for i := range seqGo {
		defer save(i)
	}
}

func rec() {
	saved = nil
	defer func() { recover() }()
	for i := range yield2 {
		defer save(i)
		if i == 2 {
			panic("boom")
		}
	}
}

func main() {
	noDefer()
	saved = nil
	f()
	if len(saved) != 6 || saved[0] != 6 || saved[5] != 1 {
		panic(saved)
	}
	if g() != 2 {
		panic("named return")
	}
	if h() != 0 {
		panic("unnamed return")
	}
	wrapped()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	nestedGoto()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	pull()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	otherGo()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	rec()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestNestedGenericTypeString(t *testing.T) {
	src := `package main

import "reflect"

type intish interface{ ~int }

func F[A intish]() {
	type T[B intish] struct{}
	type U[_ any] int
	got := reflect.TypeOf(T[U[int]]{}).String()
	want := "main.T[int;main.U[int;int]·2]"
	if got != want {
		panic(got)
	}
}

func main() { F[int]() }
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestNestedLocalTypeString(t *testing.T) {
	src := `package main

import "reflect"

func local() {
	type U int
	type T[B any] struct{}
	got := reflect.TypeOf(T[U]{}).String()
	want := "main.T[main.U·1]"
	if got != want {
		panic(got)
	}
}

func main() { local() }
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestIter(t *testing.T) {
	src := `
package main

import (
	"fmt"
	"iter"
)

// Pairs returns an iterator that yields consecutive pairs from seq.
func Pairs[V any](seq iter.Seq[V]) iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		next, stop := iter.Pull(seq)
		defer stop() // ensure stop is called to prevent goroutine leak

		for {
			v1, ok1 := next()
			if !ok1 {
				return
			}
			v2, ok2 := next()
			// if ok2 is false, v2 is the zero value; still yield the last pair
			if !yield(v1, v2) {
				return
			}
			if !ok2 {
				return
			}
		}
	}
}

// Count generates a simple sequence from 1 to n.
func Count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	// use Pairs to convert Count(5) into paired iteration
	for a, b := range Pairs(Count(5)) {
		fmt.Printf("(%d, %d)\n", a, b)
	}
	// output:
	// (1, 2)
	// (3, 4)
	// (5, 0)  // when odd count, second value is zero value
}
	`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

var fieldAddrModes = [...]struct {
	name string
	mode ixgo.Mode
}{
	{name: "uncached"},
	{name: "cached", mode: ixgo.EnableCachedReg},
}

func TestFieldAddrCache(t *testing.T) {
	const source = `package main

type record struct { value int }

func update(left, right *record) {
	for i := 0; i < 4; i++ {
		current := left
		if i >= 2 { current = right }
		*(&current.value) += i + 1
	}
}

func main() {
	left, right := &record{}, &record{}
	for i := 0; i < 8; i++ { update(left, right) }
	if left.value != 24 || right.value != 56 { panic("wrong cached address") }
}
`
	for _, mode := range fieldAddrModes {
		t.Run(mode.name, func(t *testing.T) {
			ctx := ixgo.NewContext(mode.mode)
			ctx.SetLeastCallForEnablePool(0)
			if _, err := ctx.RunFile("main.go", source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFieldAddrCacheNilReceiver(t *testing.T) {
	const source = `package main

type record struct { value int }

func main() {
	r := &record{}
	for i := 0; i < 2; i++ {
		current := r
		if i != 0 { current = nil }
		_ = &current.value
	}
}
`
	for _, mode := range fieldAddrModes {
		t.Run(mode.name, func(t *testing.T) {
			_, err := ixgo.NewContext(mode.mode).RunFile("main.go", source, nil)
			if err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
				t.Fatalf("got error %v, want nil pointer dereference", err)
			}
		})
	}
}

func TestFieldAddrCacheReleasesReceiver(t *testing.T) {
	const source = `package main

import "runtime"

type record struct { value [8]int64 }

var finalized = make(chan struct{}, 1)
var sink *[8]int64

func main() {
	receiver := new(record)
	runtime.SetFinalizer(receiver, func(*record) { finalized <- struct{}{} })
	sink = &receiver.value
	sink = nil
	for i := 0; i < 5; i++ { runtime.GC() }
	select {
	case <-finalized:
	default:
		panic("cached receiver kept object alive")
	}
}
`
	mode := ixgo.ExperimentalSupportGC | ixgo.EnableCachedReg
	if _, err := ixgo.NewContext(mode).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestNamedPointerFieldAddr(t *testing.T) {
	const source = `package main

type B *struct{ A }
type A interface{ m(B) }

type s struct{}

func (s) m(B) {}

func main() {
	var b B = new(struct{ A })
	b.A = s{}
	(*b).m(b)
}
`
	for _, mode := range fieldAddrModes {
		t.Run(mode.name, func(t *testing.T) {
			if _, err := ixgo.NewContext(mode.mode).RunFile("main.go", source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func BenchmarkFieldAddrCache(b *testing.B) {
	const source = `package main

type record struct { value int }

var items [128]record

func Receivers(vary bool) []*record {
	receivers := make([]*record, len(items))
	for i := range receivers {
		index := 0
		if vary { index = i }
		receivers[i] = &items[index]
	}
	return receivers
}

func FieldAddr(receivers []*record) *int {
	var addr *int
	for _, receiver := range receivers {
		addr = &receiver.value
	}
	return addr
}

func main() {}
`
	for _, mode := range fieldAddrModes {
		for _, test := range []struct {
			name string
			vary bool
		}{
			{name: "hit"},
			{name: "miss", vary: true},
		} {
			b.Run(mode.name+"/"+test.name, func(b *testing.B) {
				ctx := ixgo.NewContext(mode.mode)
				ctx.SetLeastCallForEnablePool(0)
				interp, err := ctx.LoadInterp("main.go", source)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(interp.UnsafeRelease)
				receivers, err := interp.RunFunc("Receivers", test.vary)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if _, err := interp.RunFunc("FieldAddr", receivers); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

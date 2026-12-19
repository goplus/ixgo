//go:build ixgo_legacy_stack

package ixgo_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

func TestIcallCached(t *testing.T) {
	src := `
package main

import (
	"bytes"
	"fmt"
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
	fmt.Println(&t)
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
	if capacity == 0 {
		t.Skip("skip unused icall")
	}
	orgCached := ixgo.IcallCached()
	defer func() {
		_, allocate, _ := ixgo.IcallStat()
		cached := ixgo.IcallCached()
		if allocate-cached != orgAllocate-orgCached {
			t.Fatalf("allocate release error: %v %v", allocate, cached)
		}
	}()

	interp1, err := ctx.NewInterp(pkg1)
	if err != nil {
		t.Fatal(err)
	}
	interp2, err := ctx.NewInterp(pkg2)
	if err != nil {
		t.Fatal(err)
	}

	checkStats := func(step string) {
		_, allocate, _ := ixgo.IcallStat()
		cached := ixgo.IcallCached()
		alloc1 := interp1.IcallAlloc()
		alloc2 := interp2.IcallAlloc()
		if cached == 0 || allocate-cached-(orgAllocate-orgCached) != alloc1+alloc2 {
			t.Fatalf("%s: cached error: all %v, cached %v, alloc1 %v, alloc2 %v",
				step, allocate, cached, alloc1, alloc2)
		}
	}

	checkStats("after creating interpreters")

	_, err = ctx.RunInterp(interp1, "main.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	interp1.UnsafeRelease()

	checkStats("after releasing interp1")

	_, err = ctx.RunInterp(interp2, "main.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	interp2.UnsafeRelease()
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

func TestInterpretedPromotedMethodUsesLocalSlots(t *testing.T) {
	if capacity, _, _ := ixgo.IcallStat(); capacity == 0 {
		t.Skip("skip icall test under llgo or ifacefuncval")
	}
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
	obj, err := interp.RunFunc("New")
	if err != nil {
		interp.UnsafeRelease()
		t.Fatal(err)
	}
	if got := obj.(interface{ MainEntry() string }).MainEntry(); got != "local" {
		t.Fatalf("MainEntry() = %q, want local", got)
	}
	if interp.IcallAlloc() == 0 {
		t.Fatal("interpreted promoted method did not use a context-owned slot")
	}
	if got := ixgo.IcallCached(); got != beforeCached {
		t.Fatalf("interpreted promoted method changed global cache from %d to %d", beforeCached, got)
	}
	interp.UnsafeRelease()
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
	if capacity == 0 {
		t.Skip("skip icall test under llgo or ifacefuncval")
	}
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
	if allocB != allocA || cachedB != cachedA {
		t.Fatalf("identical layouts should reuse icall slots: alloc %d->%d cached %d->%d",
			allocA, allocB, cachedA, cachedB)
	}
}

// TestPromotedMethodLayoutIcallUsage compares the actual icall occupancy of
// promoted methods. Identical promotion layouts reuse the cached method table;
// a different promotion layout gets a separate table so the promoted call
// remains safe.
func TestPromotedMethodLayoutIcallUsage(t *testing.T) {
	capacity, _, _ := ixgo.IcallStat()
	if capacity == 0 {
		t.Skip("skip icall test under llgo or ifacefuncval")
	}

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
	if allocatedSame != allocatedA || cachedSame != cachedA {
		t.Fatalf("identical promoted layouts changed icall usage: alloc %d->%d cached %d->%d",
			allocatedA, allocatedSame, cachedA, cachedSame)
	}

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
	if allocatedTrailing != allocatedSame || cachedTrailing != cachedSame {
		t.Fatalf("trailing-only layout changed icall usage: alloc %d->%d cached %d->%d",
			allocatedSame, allocatedTrailing, cachedSame, cachedTrailing)
	}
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

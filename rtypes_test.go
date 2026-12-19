package ixgo

import (
	"bytes"
	"go/constant"
	"go/types"
	"reflect"
	"testing"
	"unsafe"

	foo "github.com/goplus/ixgo/testdata/foo/v2"
	"github.com/goplus/ixgo/testdata/getpkg"
	"github.com/goplus/ixgo/testdata/namedmap"
	unknownpkg "github.com/goplus/ixgo/testdata/unknownpkg"
	"github.com/goplus/reflectx"
)

type getpkgFieldHolder struct {
	T getpkg.T
}

type getpkgCurpkgHolder struct {
	A foo.T
	B unknownpkg.U
}

func TestGetPackageLoadsRegistered(t *testing.T) {
	const path = "ixgo.test/getpkgreg"
	RegisterPackage(&Package{
		Name: "getpkgreg",
		Path: path,
		UntypedConsts: map[string]UntypedConst{
			"Answer": {Typ: "untyped int", Value: constant.MakeInt64(42)},
		},
	})
	loader := NewContext(0).Loader.(*TypesLoader)
	pkg := loader.GetPackage(path)
	if !pkg.Complete() {
		t.Fatalf("GetPackage(%q) returned an incomplete placeholder", path)
	}
	if pkg.Scope().Lookup("Answer") == nil {
		t.Fatal("registered const Answer was not installed")
	}
}

func TestNamedMapRecursiveConversion(t *testing.T) {
	loader := NewContext(0).Loader.(*TypesLoader)
	rt := reflect.TypeOf(namedmap.Values(nil))

	// Element.Back recursively converts Values before the outer call caches it.
	got := loader.ToType(rt)
	pkg, ok := loader.LookupPackage(rt.PkgPath())
	if !ok {
		t.Fatal("missing type package")
	}
	obj := pkg.Scope().Lookup(rt.Name())
	if obj == nil || obj.Type() != got {
		t.Fatal("recursive conversion created duplicate named types")
	}
}

func TestGetPackageUnknownIsPlaceholder(t *testing.T) {
	loader := NewContext(0).Loader.(*TypesLoader)
	pkg := loader.GetPackage("ixgo.test/does-not-exist")
	if pkg.Complete() {
		t.Fatal("unknown package should remain a placeholder")
	}
}

func TestGetPackageLoadsRegisteredFromReflectField(t *testing.T) {
	const depPath = "github.com/goplus/ixgo/testdata/getpkg"
	RegisterPackage(&Package{
		Name: "getpkg",
		Path: depPath,
		NamedTypes: map[string]reflect.Type{
			"T": reflect.TypeOf((*getpkg.T)(nil)).Elem(),
		},
	})
	RegisterPackage(&Package{
		Name: "holder",
		Path: "ixgo.test/getpkgholder",
		NamedTypes: map[string]reflect.Type{
			"Holder": reflect.TypeOf((*getpkgFieldHolder)(nil)).Elem(),
		},
	})
	ctx := NewContext(0)
	if _, err := ctx.Loader.Import("ixgo.test/getpkgholder"); err != nil {
		t.Fatal(err)
	}
	pkg, err := ctx.Loader.Import(depPath)
	if err != nil {
		t.Fatal(err)
	}
	if !pkg.Complete() {
		t.Fatal("getpkg should be loaded from the registry, not left as a placeholder")
	}
	obj := pkg.Scope().Lookup("T")
	if obj == nil {
		t.Fatal("missing type T")
	}
	if _, ok := obj.Type().Underlying().(*types.Struct); !ok {
		t.Fatalf("T type = %T, want struct", obj.Type().Underlying())
	}
}

func TestGetPackagePreservesCurpkgAfterNestedImport(t *testing.T) {
	const (
		fooPath     = "github.com/goplus/ixgo/testdata/foo/v2"
		unknownPath = "github.com/goplus/ixgo/testdata/unknownpkg"
		holderPath  = "ixgo.test/curpkgholder"
	)
	RegisterPackage(&Package{
		Name: "foo",
		Path: fooPath,
		NamedTypes: map[string]reflect.Type{
			"T": reflect.TypeOf((*foo.T)(nil)).Elem(),
		},
	})
	RegisterPackage(&Package{
		Name: "holder",
		Path: holderPath,
		Deps: map[string]string{
			fooPath:     "foo",
			unknownPath: "othername",
		},
		NamedTypes: map[string]reflect.Type{
			"Holder": reflect.TypeOf((*getpkgCurpkgHolder)(nil)).Elem(),
		},
	})
	ctx := NewContext(0)
	if _, err := ctx.Loader.Import(holderPath); err != nil {
		t.Fatal(err)
	}
	loader := ctx.Loader.(*TypesLoader)
	pkg := loader.GetPackage(unknownPath)
	if got, want := pkg.Name(), "othername"; got != want {
		t.Fatalf("unknown package name = %q, want %q (curpkg.Deps lost after nested Import)", got, want)
	}
}

func TestGetPackageRegisteredImportErrorFallsBack(t *testing.T) {
	const path = "ixgo.test/badsrc"
	RegisterPackage(&Package{
		Name:   "badsrc",
		Path:   path,
		Source: "package badsrc\nfunc (",
	})
	loader := NewContext(0).Loader.(*TypesLoader)
	pkg := loader.GetPackage(path)
	if pkg.Complete() {
		t.Fatal("failed registered source load should fall back to a placeholder")
	}
	if got, want := pkg.Name(), "badsrc"; got != want {
		t.Fatalf("placeholder name = %q, want %q", got, want)
	}
}

type namedInt int

type namedFloat float64

type namedComplex complex128

type namedString string

func TestIndexAndStringLookupBounds(t *testing.T) {
	src := `package main
var i int
var u uint64
func main() {
	s := "123"
	arr := [3]int{1, 2, 3}
	i = 1
	_ = s[i]
	_ = arr[i]
	u = ^uint64(0)
	func() { defer func() { recover() }(); _ = s[u] }()
	func() { defer func() { recover() }(); _ = arr[u] }()
	_ = s[:2]
	_ = s[3:]
}
`
	if _, err := NewContext(0).RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}

func TestFieldXAndErrors(t *testing.T) {
	type T struct{ A, B int }
	v := &T{1, 2}
	p, err := fieldAddrX(v, 0)
	if err != nil || *p.(*int) != 1 {
		t.Fatal("fieldAddrX", p, err)
	}
	got, err := fieldX(v, 1)
	if err != nil || got.(int) != 2 {
		t.Fatal("fieldX", got, err)
	}
	if _, err := fieldAddrX((*T)(nil), 0); err == nil {
		t.Fatal("fieldAddrX nil")
	}
	if _, err := fieldX((*T)(nil), 0); err == nil {
		t.Fatal("fieldX nil")
	}
	if _, err := fieldAddrAt((*T)(nil), 0, reflect.TypeOf(0)); err == nil {
		t.Fatal("fieldAddrAt nil")
	}
	ms := allMethodX(reflect.TypeOf(v))
	_ = ms

	if (ExitError(2)).Error() == "" {
		t.Fatal("ExitError")
	}
	if (PlainError("p")).Error() != "p" {
		t.Fatal("PlainError")
	}
	(PlainError("p")).RuntimeError()
	if (RuntimeError("r")).Error() != "runtime error: r" {
		t.Fatal("RuntimeError")
	}
	(RuntimeError("r")).RuntimeError()
	pe := PanicError{Value: 1}
	if pe.Error() == "" || pe.Stack() != nil {
		t.Fatal("PanicError")
	}
	fe := FatalError{Value: "x"}
	if fe.Error() == "" {
		t.Fatal("FatalError")
	}
}

func TestWritevalueNamed(t *testing.T) {
	var buf bytes.Buffer
	writevalue(&buf, namedFloat(1.5), true)
	writevalue(&buf, namedComplex(1+2i), true)
	writeany(&buf, namedInt(3))
	writeany(&buf, namedFloat(1.25))
	writeany(&buf, namedComplex(3+4i))
	writeany(&buf, namedString("s"))
	writevalue(&buf, complex128(1+2i), true)
	writevalue(&buf, complex64(1+2i), true)
	writevalue(&buf, float32(1.5), true)
	writevalue(&buf, float64(1.5), true)
	var inner interface{ M() }
	var outer interface{} = inner
	writevalue(&buf, outer, true)
	type namedUintptr uintptr
	writevalue(&buf, namedUintptr(1), true)
	writeany(&buf, error(PlainError("e")))
	writeinterface(&buf, 1)
	writevalue(&buf, []int{1}, false)
	writevalue(&buf, map[int]int{1: 1}, false)
	writevalue(&buf, (func())(nil), true)
	writevalue(&buf, (chan int)(nil), true)
	writevalue(&buf, unsafe.Pointer(nil), true)
	writevalue(&buf, [2]int{1, 2}, true)
	writevalue(&buf, namedString("s"), true)
	mustPanic(t, func() {
		var b bytes.Buffer
		writevalue(&b, struct{ A int }{1}, false)
	})
	writevalue(&buf, struct{ A int }{1}, true)
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestTypesRecordSnapshotsCheckXGo(t *testing.T) {
	ctx := NewContext(0)
	without := NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, ctx.Mode&CheckGopOverloadFunc != 0)
	ctx.Mode |= CheckGopOverloadFunc
	with := NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, ctx.Mode&CheckGopOverloadFunc != 0)
	ctx.Mode &^= CheckGopOverloadFunc
	if without.CheckXGo || !with.CheckXGo {
		t.Fatalf("checkXGo snapshots = %v, %v; want false, true", without.CheckXGo, with.CheckXGo)
	}
}

package ixgo

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/ixgo/internal/typesutil"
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

var genericMethodResult bool

func TestIsGenericMethod(t *testing.T) {
	src := `package methods

type Base struct{}
func (Base) Value() {}
func (*Base) Pointer() {}
type Outer struct { Base }
type PointerOuter struct { *Base }
type Generic[T any] struct{}
func (Generic[T]) Value() T { var zero T; return zero }
func (*Generic[T]) Pointer() {}

func selections(b Base, o Outer, p PointerOuter, g Generic[int]) {
	_ = b.Value
	_ = b.Pointer
	_ = o.Value
	_ = o.Pointer
	_ = p.Value
	_ = p.Pointer
	_ = g.Value
	_ = g.Pointer
	_ = Base.Value
	_ = (*Base).Pointer
	_ = Outer.Value
	_ = (*Outer).Pointer
	_ = PointerOuter.Value
	_ = PointerOuter.Pointer
	_ = Generic[int].Value
	_ = (*Generic[int]).Pointer
}
`
	if typesutil.SupportsGenericMethods {
		src += `
func (Base) Method[T any](v T) T { return v }
func (*Base) PointerMethod[T any](v T) T { return v }
func (Generic[T]) Method[U any](v U) U { return v }
func (*Generic[T]) PointerMethod[U any](v U) U { return v }
`
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "methods.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	pkg, err := new(types.Config).Check("methods", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}

	check := func(name string, sel *types.Selection, want bool) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			if got := typesrecord.IsGenericMethod(sel); got != want {
				t.Fatalf("isGenericMethod(%s) = %v, want %v", sel, got, want)
			}
			if allocs := testing.AllocsPerRun(100, func() {
				genericMethodResult = typesrecord.IsGenericMethod(sel)
			}); allocs != 0 {
				t.Fatalf("isGenericMethod allocated %g times per call", allocs)
			}
		})
	}
	for _, name := range []string{"Base", "Outer", "PointerOuter", "Generic"} {
		typ := pkg.Scope().Lookup(name).Type()
		if name == "Generic" {
			typ, err = types.Instantiate(nil, typ, []types.Type{types.Typ[types.Int]}, true)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, recv := range []types.Type{typ, types.NewPointer(typ)} {
			set := types.NewMethodSet(recv)
			for i := 0; i < set.Len(); i++ {
				sel := set.At(i)
				want := sel.Obj().Name() == "Method" || sel.Obj().Name() == "PointerMethod"
				check(recv.String()+"/"+sel.Obj().Name(), sel, want)
			}
		}
	}
	for expr, sel := range info.Selections {
		check(fset.Position(expr.Pos()).String(), sel, false)
	}
}

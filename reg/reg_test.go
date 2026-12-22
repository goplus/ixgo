package reg

import (
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"testing"
)

func TestPackageRegistration(t *testing.T) {
	const path = "example.com/reg-test"
	t.Cleanup(func() { delete(packages, path) })
	loads := 0
	RegisterPackageLazy(path, func() *Package {
		loads++
		return &Package{Path: path, Funcs: make(map[string]reflect.Value)}
	})
	if !HasPackage(path) || !slices.Contains(PackageList(), path) {
		t.Fatal("lazy package missing from registry")
	}
	if _, ok := LookupEagerPackage(path); ok || loads != 0 {
		t.Fatal("metadata lookup materialized the lazy package")
	}
	p, ok := LookupPackage(path)
	if !ok || loads != 1 {
		t.Fatalf("LookupPackage: ok=%v, loads=%d", ok, loads)
	}
	RegisterPackage(&Package{Path: path, Funcs: map[string]reflect.Value{"F": reflect.ValueOf(func() {})},
		Import: func(*token.FileSet, map[string]*types.Package) (*types.Package, error) { return nil, nil }})
	got, ok := LookupPackage(path)
	if !ok || got != p || loads != 1 || !got.Funcs["F"].IsValid() || got.Import == nil {
		t.Fatalf("merged package: %v, ok=%v, loads=%d", got, ok, loads)
	}
}

func TestExternalRegistration(t *testing.T) {
	const key = "example.com/reg-test.Value"
	t.Cleanup(func() { RegisterExternal(key, nil) })
	start := ExternalVersion()
	value := 42
	RegisterExternal(key, &value)
	RegisterExternal(key, value)
	got, ok := LookupExternal(key)
	if !ok || got.Interface() != &value || ExternalVersion() != start+1 {
		t.Fatal("external registration or version mismatch")
	}
	RegisterExternal(key, nil)
	if _, ok := LookupExternal(key); ok || ExternalVersion() != start+2 {
		t.Fatal("external deletion or version mismatch")
	}
}

func TestPatchRegistrationOrder(t *testing.T) {
	const path = "example.com/reg-test"
	t.Cleanup(func() { delete(patches, path) })
	RegisterPatch(path, "first")
	RegisterPatch(path, "second", "third")
	var got []interface{}
	RangePatches(func(p string, src []interface{}) {
		if p == path {
			got = src
		}
	})
	if !slices.Equal(got, []interface{}{"first", "second", "third"}) {
		t.Fatalf("patches = %v", got)
	}
}

func TestRangePatchesSorted(t *testing.T) {
	const a, b = "example.com/reg-test-sorted-a", "example.com/reg-test-sorted-b"
	t.Cleanup(func() { delete(patches, a); delete(patches, b) })
	RegisterPatch(b, "b")
	RegisterPatch(a, "a")
	var names []string
	RangePatches(func(p string, _ []interface{}) {
		if p == a || p == b {
			names = append(names, p)
		}
	})
	if !slices.Equal(names, []string{a, b}) {
		t.Fatalf("patches not visited in sorted order: %v", names)
	}
}

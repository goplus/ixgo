package reg

import (
	"reflect"
	"testing"
)

func TestDirectCallSymbolQualifiesMethods(t *testing.T) {
	const pkgPath = "example.com/p"
	tests := map[string]string{
		"T.Value":    "(example.com/p.T).Value",
		"(*T).Value": "(*example.com/p.T).Value",
		"Add":        "example.com/p.Add",
	}
	for selector, want := range tests {
		if got := directCallSymbol(pkgPath, selector); got != want {
			t.Errorf("directCallSymbol(%q) = %q; want %q", selector, got, want)
		}
	}
}

type lazyDirectCallReceiver struct{}

func TestDirectCallLazyPackageRegistration(t *testing.T) {
	const path = "ixgo.test/directcall-lazy"
	const selector = "(*Receiver).Value"
	receiver := reflect.TypeFor[*lazyDirectCallReceiver]()
	t.Cleanup(func() {
		delete(packages, path)
		hostBindings.packages.Delete(path)
		hostBindings.selectors.Delete(path)
		hostBindings.indexed.Delete(path)
		hostBindings.adapters.Delete(directCallSymbol(path, selector))
		hostBindings.methods.Delete(receiver)
	})
	loads := 0
	RegisterPackageLazy(path, func() *Package {
		loads++
		return &Package{Path: path, Name: "lazy", NamedTypes: map[string]reflect.Type{
			"Receiver": receiver.Elem(),
		}}
	})
	var result int
	RegisterDirectCalls(path, map[string]DirectCallAdapter{selector: func(DirectCallContext) { result = 42 }})
	if loads != 0 {
		t.Fatal("registering an adapter loaded the lazy package")
	}
	if _, ok := LookupDirectCallMethod(receiver, "Value"); ok {
		t.Fatal("receiver was indexed before package materialization")
	}
	if _, ok := LookupPackage(path); !ok || loads != 1 {
		t.Fatalf("LookupPackage returned ok=%v with %d loads", ok, loads)
	}
	adapter, ok := LookupDirectCallMethod(receiver, "Value")
	if !ok {
		t.Fatal("receiver was not indexed after package materialization")
	}
	adapter(DirectCallContext{})
	if result != 42 {
		t.Fatalf("adapter result = %d; want 42", result)
	}
	// A repeated lookup leaves the existing index untouched.
	hostBindings.methods.Delete(receiver)
	LookupPackage(path)
	if _, ok := LookupDirectCallMethod(receiver, "Value"); ok {
		t.Fatal("repeat lookup rebuilt the index")
	}
	RegisterDirectCalls(path, map[string]DirectCallAdapter{selector: func(DirectCallContext) { result = 43 }})
	adapter, ok = LookupDirectCallMethod(receiver, "Value")
	if !ok {
		t.Fatal("replacement adapter was not indexed")
	}
	adapter(DirectCallContext{})
	if result != 43 {
		t.Fatalf("replacement adapter result = %d; want 43", result)
	}
	if loads != 1 {
		t.Fatalf("loader ran %d times; want 1", loads)
	}
	if _, ok := LookupEagerPackage(path); ok {
		t.Fatal("a loaded lazy package became eager")
	}
	RegisterDirectCalls(path, map[string]DirectCallAdapter{selector: nil})
	if _, ok := LookupDirectCallMethod(receiver, "Value"); ok {
		t.Fatal("disabled method adapter was still indexed")
	}
	if _, ok := LookupDirectCall(directCallSymbol(path, selector)); ok || !HasDirectCalls(path) {
		t.Fatal("disabled adapter changed package registration semantics")
	}
	// A package merge can make another receiver available for indexing.
	const extraSelector = "(*Extra).Value"
	extra := reflect.TypeFor[*struct{ extra bool }]()
	t.Cleanup(func() {
		hostBindings.adapters.Delete(directCallSymbol(path, extraSelector))
		hostBindings.methods.Delete(extra)
	})
	RegisterDirectCalls(path, map[string]DirectCallAdapter{extraSelector: func(DirectCallContext) {}})
	LookupPackage(path)
	if _, ok := LookupDirectCallMethod(extra, "Value"); ok {
		t.Fatal("indexed an unregistered receiver")
	}
	RegisterPackage(&Package{Path: path, NamedTypes: map[string]reflect.Type{"Extra": extra.Elem()}})
	LookupPackage(path)
	if _, ok := LookupDirectCallMethod(extra, "Value"); !ok {
		t.Fatal("merged receiver was not indexed")
	}
}

package directfunc

import (
	"reflect"
	"testing"
)

type testDefaultFn struct {
	Val
	id int
}

func (f testDefaultFn) call() int { return f.id }

func testDefaultMaker(id int) Maker {
	return func(v Val) reflect.Value {
		return reflect.ValueOf(testDefaultFn{v, id}.call)
	}
}

func registeredTestDefaultID(t *testing.T, typ reflect.Type) int {
	t.Helper()
	maker, ok := Lookup(typ)
	if !ok {
		t.Fatalf("missing registration for %v", typ)
	}
	fn := maker(Val{}).Interface().(func() int)
	return fn()
}

func TestRegisterDefaultSkipsMakerWhenRegistered(t *testing.T) {
	t.Cleanup(IsolateForTest())
	typ := reflect.TypeFor[func() int]()
	Register(typ, testDefaultMaker(7))
	called := false
	RegisterDefault(typ, func(v Val) reflect.Value {
		called = true
		panic("duplicate RegisterDefault must not run maker")
	})
	if called {
		t.Fatal("RegisterDefault invoked maker for an existing registration")
	}
	if got := registeredTestDefaultID(t, typ); got != 7 {
		t.Fatalf("registration = %d, want 7", got)
	}
}

func TestRegisterDefaultOrder(t *testing.T) {
	t.Cleanup(IsolateForTest())
	typ := reflect.TypeFor[func() int]()
	RegisterDefault(typ, testDefaultMaker(1))
	RegisterDefault(typ, testDefaultMaker(2))
	if got := registeredTestDefaultID(t, typ); got != 1 {
		t.Fatalf("default override = %d, want 1", got)
	}
	Register(typ, testDefaultMaker(3))
	if got := registeredTestDefaultID(t, typ); got != 3 {
		t.Fatalf("user registration = %d, want 3", got)
	}
	RegisterDefault(typ, testDefaultMaker(4))
	if got := registeredTestDefaultID(t, typ); got != 3 {
		t.Fatalf("default overwrote user registration = %d, want 3", got)
	}
	Register(typ, nil)
	RegisterDefault(typ, testDefaultMaker(5))
	if got := registeredTestDefaultID(t, typ); got != 5 {
		t.Fatalf("default after unregister = %d, want 5", got)
	}
}

package abi

import (
	"testing"
	"unsafe"
)

func TestRuntimeTypeLayout(t *testing.T) {
	m := TypeFor[map[int]string]()
	if m.Kind() != Map || m.Key() != TypeFor[int]() || m.Elem() != TypeFor[string]() || m.MapType().Hasher == nil {
		t.Fatal("map descriptor does not match the runtime layout")
	}
	f := TypeFor[func(int, ...string) bool]().FuncType()
	if f == nil || f.NumIn() != 2 || f.NumOut() != 1 || !f.IsVariadic() ||
		f.In(0) != TypeFor[int]() || f.In(1) != TypeFor[[]string]() || f.Out(0) != TypeFor[bool]() {
		t.Fatal("function descriptor does not match the runtime layout")
	}
	if !m.IsDirectIface() || TypeFor[string]().IsDirectIface() || !TypeFor[unsafe.Pointer]().IsDirectIface() {
		t.Fatal("direct interface flags do not match the runtime layout")
	}
}

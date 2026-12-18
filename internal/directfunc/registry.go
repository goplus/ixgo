// Package directfunc implements the shared function wrapper and maker registry.
package directfunc

import (
	"fmt"
	"reflect"
	"sync"
)

// Maker creates a function value whose receiver embeds Val as its first field.
type Maker func(Val) reflect.Value

type entry struct {
	maker Maker
	pc    uintptr
}

var registry = struct {
	sync.RWMutex
	makers map[reflect.Type]entry
	pcs    map[uintptr]int
}{makers: make(map[reflect.Type]entry), pcs: make(map[uintptr]int)}

func CheckType(typ reflect.Type, v reflect.Value) {
	if !v.IsValid() || v.Kind() != reflect.Func || v.Type() != typ {
		panic(fmt.Sprintf("ixgo: DirectFunc maker returned %v, want %v", v, typ))
	}
	if v.IsNil() {
		panic("ixgo: DirectFunc maker returned a nil function")
	}
}

func Register(typ reflect.Type, maker Maker) {
	if typ == nil || typ.Kind() != reflect.Func {
		panic("ixgo: DirectFunc type must be a function")
	}
	var next entry
	if maker != nil {
		sentinel := new(int)
		v := maker(New(sentinel, nil))
		CheckType(typ, v)
		next = entry{maker, validate(v, sentinel)}
	}
	registry.Lock()
	defer registry.Unlock()
	if old := registry.makers[typ]; old.pc != 0 {
		if n := registry.pcs[old.pc] - 1; n == 0 {
			delete(registry.pcs, old.pc)
		} else {
			registry.pcs[old.pc] = n
		}
	}
	if maker == nil {
		delete(registry.makers, typ)
		return
	}
	registry.makers[typ] = next
	if next.pc != 0 {
		registry.pcs[next.pc]++
	}
}

func lookup(typ reflect.Type) (Maker, bool) {
	registry.RLock()
	e, ok := registry.makers[typ]
	registry.RUnlock()
	return e.maker, ok
}

func Lookup(typ reflect.Type) (Maker, bool) { return lookup(typ) }

func hasPC(pc uintptr) bool {
	registry.RLock()
	ok := registry.pcs[pc] != 0
	registry.RUnlock()
	return ok
}

// IsolateForTest replaces registrations until the returned cleanup runs.
func IsolateForTest() func() {
	registry.Lock()
	makers, pcs := registry.makers, registry.pcs
	registry.makers, registry.pcs = make(map[reflect.Type]entry), make(map[uintptr]int)
	registry.Unlock()
	return func() {
		registry.Lock()
		registry.makers, registry.pcs = makers, pcs
		registry.Unlock()
	}
}

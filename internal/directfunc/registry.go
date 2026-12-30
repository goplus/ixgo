// Package directfunc implements the shared function wrapper and maker registry.
package directfunc

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
)

// Maker creates a function value whose receiver embeds Val as its first field.
type Maker func(Val) reflect.Value

type entry struct {
	maker Maker
	pc    uintptr
}

type snapshot struct {
	makers map[reflect.Type]entry
	pcs    map[uintptr]bool
}

type registryState struct {
	sync.Mutex
	current atomic.Pointer[snapshot]
}

var registry = func() *registryState {
	r := &registryState{}
	r.current.Store(&snapshot{makers: make(map[reflect.Type]entry), pcs: make(map[uintptr]bool)})
	return r
}()

func loadSnapshot() *snapshot { return registry.current.Load() }

func cloneSnapshot(s *snapshot) *snapshot {
	makers := make(map[reflect.Type]entry, len(s.makers)+1)
	for typ, e := range s.makers {
		makers[typ] = e
	}
	pcs := make(map[uintptr]bool, len(s.pcs)+1)
	for pc, n := range s.pcs {
		pcs[pc] = n
	}
	return &snapshot{makers: makers, pcs: pcs}
}

func CheckType(typ reflect.Type, v reflect.Value) {
	if !v.IsValid() || v.Kind() != reflect.Func || v.Type() != typ {
		panic(fmt.Sprintf("ixgo: DirectFunc maker returned %v, want %v", v, typ))
	}
	if v.IsNil() {
		panic("ixgo: DirectFunc maker returned a nil function")
	}
}

func prepareEntry(typ reflect.Type, maker Maker, builtin bool) entry {
	if typ == nil || typ.Kind() != reflect.Func {
		panic("ixgo: DirectFunc type must be a function")
	}
	if maker == nil {
		return entry{}
	}
	sentinel := new(int)
	v := maker(New(sentinel, nil))
	CheckType(typ, v)
	if builtin || ValidateUserMaker {
		return entry{maker, validate(v, sentinel)}
	}
	return entry{maker: maker}
}

func Register(typ reflect.Type, maker Maker) {
	next := prepareEntry(typ, maker, false)
	registry.Lock()
	defer registry.Unlock()
	oldSnapshot := loadSnapshot()
	nextSnapshot := cloneSnapshot(oldSnapshot)
	// PCs of replaced or removed makers remain so previously bound functions
	// stay decodable; this set is intentionally never pruned.
	if maker == nil {
		delete(nextSnapshot.makers, typ)
		registry.current.Store(nextSnapshot)
		return
	}
	nextSnapshot.makers[typ] = next
	if next.pc != 0 {
		nextSnapshot.pcs[next.pc] = true
	}
	registry.current.Store(nextSnapshot)
}

// RegisterDefault registers maker only when typ has no registration yet. It is
// used by built-in runtime maker packages so custom host registrations remain
// effective regardless of package initialization order.
func RegisterDefault(typ reflect.Type, maker Maker) {
	if _, exists := loadSnapshot().makers[typ]; exists {
		return
	}
	if maker == nil {
		prepareEntry(typ, nil, true)
		return
	}
	next := prepareEntry(typ, maker, true)
	registry.Lock()
	defer registry.Unlock()
	oldSnapshot := loadSnapshot()
	if _, exists := oldSnapshot.makers[typ]; exists {
		return
	}
	nextSnapshot := cloneSnapshot(oldSnapshot)
	nextSnapshot.makers[typ] = next
	if next.pc != 0 {
		nextSnapshot.pcs[next.pc] = true
	}
	registry.current.Store(nextSnapshot)
}

func lookup(typ reflect.Type) (Maker, bool) {
	e, ok := loadSnapshot().makers[typ]
	return e.maker, ok
}

func Lookup(typ reflect.Type) (Maker, bool) { return lookup(typ) }

func hasPC(pc uintptr) bool {
	return loadSnapshot().pcs[pc]
}

// IsolateForTest replaces registrations until the returned cleanup runs.
func IsolateForTest() func() {
	registry.Lock()
	oldSnapshot := loadSnapshot()
	registry.current.Store(&snapshot{makers: make(map[reflect.Type]entry), pcs: make(map[uintptr]bool)})
	registry.Unlock()
	return func() {
		registry.Lock()
		registry.current.Store(oldSnapshot)
		registry.Unlock()
	}
}

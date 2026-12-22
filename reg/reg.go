// Package reg stores host package, source patch, external, and direct-call registrations.
package reg

import (
	"log"
	"maps"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
)

var externals sync.Map // map[string]reflect.Value
var externalVersion atomic.Uint64
var patches = make(map[string][]interface{})

// RegisterExternal registers a process-wide external variable address or function.
// Passing nil removes the registration. Other values must be pointers or functions;
// invalid values are logged and ignored.
func RegisterExternal(key string, value interface{}) {
	if value == nil {
		if _, ok := externals.LoadAndDelete(key); ok {
			externalVersion.Add(1)
		}
		return
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Func, reflect.Ptr:
		externals.Store(key, v)
		externalVersion.Add(1)
	default:
		log.Printf("register external %q: expected a pointer or function, got %v", key, v.Kind())
	}
}

// LookupExternal returns the registered address or function for key.
func LookupExternal(key string) (reflect.Value, bool) {
	if v, ok := externals.Load(key); ok {
		return v.(reflect.Value), true
	}
	return reflect.Value{}, false
}

// RangeExternals visits the registered external addresses and functions.
func RangeExternals(fn func(string, reflect.Value)) {
	externals.Range(func(k, v any) bool {
		fn(k.(string), v.(reflect.Value))
		return true
	})
}

// ExternalVersion changes when an external registration is added, replaced, or removed.
func ExternalVersion() uint64 { return externalVersion.Load() }

// RegisterPatch appends patches for pkg in registration order.
// Register patches before constructing interpreters that use them.
func RegisterPatch(pkg string, src ...interface{}) {
	patches[pkg] = append(patches[pkg], src...)
}

// RangePatches visits the registered source patches grouped by package in
// sorted package order.
func RangePatches(fn func(string, []interface{})) {
	for _, pkg := range slices.Sorted(maps.Keys(patches)) {
		fn(pkg, append([]interface{}(nil), patches[pkg]...))
	}
}

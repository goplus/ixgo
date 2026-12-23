//go:build llgo

package directfunc

import (
	"github.com/visualfc/funcval"
	"reflect"
	"sync"
	"unsafe"
)

const Supported = true
const NeedsMap = true

// DirectMakers is false because llgo drops the receiver environment when a
// bound method value is copied through reflection (for example, a channel).
const DirectMakers = false

func validate(reflect.Value, *int) uintptr { return 0 }

type Values struct{ entries sync.Map }

type reflectValue struct {
	typ  unsafe.Pointer
	ptr  unsafe.Pointer
	flag uintptr
}

func (m *Values) Store(v reflect.Value, state any, direct bool) {
	ptr := (*reflectValue)(unsafe.Pointer(&v)).ptr
	if ptr == nil {
		return
	}
	m.entries.Store(ptr, state)
	if !direct {
		// MakeFunc values can be reboxed while retaining the FFI entry pointer.
		m.entries.Store(*(*unsafe.Pointer)(ptr), state)
	}
}

func (m *Values) Load(v reflect.Value) any {
	ptr := (*reflectValue)(unsafe.Pointer(&v)).ptr
	if ptr == nil {
		return nil
	}
	if state, ok := m.entries.Load(ptr); ok {
		return state
	}
	state, _ := m.entries.Load(*(*unsafe.Pointer)(ptr))
	return state
}

func State(*funcval.FuncVal) any { return nil }

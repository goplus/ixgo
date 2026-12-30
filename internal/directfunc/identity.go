package directfunc

import (
	"reflect"
	"sync"
	"unsafe"

	"github.com/goplus/ixgo/internal/buildtag"
	"github.com/visualfc/funcval"
)

const Supported = funcval.IsSupport || buildtag.LLGo

// LLGo user makers may return arbitrary closures. Only our built-in makers
// guarantee the receiver layout needed to extract interpreter state.
const ValidateUserMaker = funcval.IsSupport && !buildtag.LLGo

func receiverState(fv *funcval.FuncVal) any {
	// The maker contract places Val at the start of the method receiver.
	return (*struct {
		funcval.FuncVal
		state any
	})(unsafe.Pointer(fv)).state
}

func validate(v reflect.Value, sentinel *int) uintptr {
	if funcval.IsSupport {
		fv, n := funcval.Get(v.Interface())
		if n != 0 || fv == nil {
			panic("ixgo: DirectFunc maker must return a method value")
		}
		if receiverState(fv) != sentinel {
			panic("ixgo: DirectFunc receiver must embed DirectFuncVal as its first field")
		}
		return fv.Fn
	}
	return 0
}

func State(fv *funcval.FuncVal) any {
	if fv != nil && (fv.Fn == voidPC || hasPC(fv.Fn)) {
		return receiverState(fv)
	}
	return nil
}

type Values struct{ entries sync.Map }

// Function values sharing a MakeFunc entry still have distinct closure pointers.
func funcIdentity(v reflect.Value) unsafe.Pointer {
	fn := v.Interface()
	return (*[2]unsafe.Pointer)(unsafe.Pointer(&fn))[1]
}

func (m *Values) Store(v reflect.Value, state any) {
	m.entries.Store(funcIdentity(v), state)
}

func (m *Values) Load(v reflect.Value) any {
	state, _ := m.entries.Load(funcIdentity(v))
	return state
}

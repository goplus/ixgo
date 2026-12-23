//go:build !llgo

package directfunc

import (
	"reflect"
	"unsafe"

	"github.com/visualfc/funcval"
)

const Supported = funcval.IsSupport
const NeedsMap = false

// DirectMakers reports whether bound method value makers keep their receiver
// state across reflection boundaries.
const DirectMakers = Supported

func receiverState(fv *funcval.FuncVal) any {
	// The maker contract places Val at the start of the method receiver.
	return (*struct {
		funcval.FuncVal
		state any
	})(unsafe.Pointer(fv)).state
}

func validate(v reflect.Value, sentinel *int) uintptr {
	if Supported {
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

type Values struct{}

func (*Values) Store(reflect.Value, any, bool) {}
func (*Values) Load(reflect.Value) any         { return nil }

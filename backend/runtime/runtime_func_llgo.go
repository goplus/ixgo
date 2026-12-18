//go:build llgo

package runtime

import (
	"path/filepath"
	"reflect"
	"runtime"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterExternal("(reflect.Value).Pointer", valuePointer)
	reg.RegisterExternal("(reflect.Value).UnsafePointer", valueUnsafePointer)
}

func valuePointer(fr *interp.Frame, v reflect.Value) uintptr {
	if v.Kind() == reflect.Func {
		if f, _, ok := fr.Function.Interp.LookupFunctionValue(v.Interface()); ok {
			return uintptr(f.Base)
		}
	}
	return v.Pointer()
}

func valueUnsafePointer(fr *interp.Frame, v reflect.Value) unsafe.Pointer {
	if v.Kind() == reflect.Func {
		if f, _, ok := fr.Function.Interp.LookupFunctionValue(v.Interface()); ok {
			return unsafe.Pointer(uintptr(f.Base))
		}
	}
	return v.UnsafePointer()
}

type inlineFunc struct {
	entry uintptr
	name  string
	pc    uintptr
	file  string
	line  int
}

func runtimeFunc(f *interp.Function) *runtime.Func {
	pos := f.PositionForPC(0)
	fn := &inlineFunc{entry: uintptr(f.Base), name: f.RuntimeName(), pc: uintptr(f.Base), file: filepath.ToSlash(pos.Filename), line: pos.Line}
	return (*runtime.Func)(unsafe.Pointer(fn))
}

func isInlineFunc(*runtime.Func) bool { return true }

func funcFileLine(fr *interp.Frame, f *runtime.Func, pc uintptr) (string, int) {
	entry := f.Entry()
	if isInlineFunc(f) && pc >= entry {
		if fn, ok := fr.Function.Interp.FindFunctionByEntry(entry); ok {
			pos := fn.PositionForPC(0)
			if pc != entry {
				pos = fn.PositionForPC(interp.PC(pc - entry - 1))
				if !pos.IsValid() {
					return "?", 0
				}
			}
			if pos.Filename == "" {
				return "??", pos.Line
			}
			return filepath.ToSlash(pos.Filename), pos.Line
		}
	}
	return f.FileLine(pc)
}

//go:linkname runtimePanic github.com/xgo-dev/llgo/runtime/internal/runtime.Panic
func runtimePanic(any)

func panicPC() uintptr {
	return reflect.ValueOf(runtimePanic).Pointer()
}

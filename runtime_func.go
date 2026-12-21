//go:build ixgo_legacy_stack && !llgo
// +build ixgo_legacy_stack,!llgo

package ixgo

import (
	"path/filepath"
	"reflect"
	"runtime"
	"unsafe"

	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/visualfc/funcval"
)

func init() {
	if funcval.IsSupport {
		RegisterExternal("(reflect.Value).Pointer", func(fr *frame, v reflect.Value) uintptr {
			if v.Kind() == reflect.Func {
				if c := fr.pfn.Interp.getMakeFuncVal(v.Interface()); c != nil && c.interp == fr.pfn.Interp {
					return uintptr(c.pfn.base)
				}
			}
			return v.Pointer()
		})
		RegisterExternal("(reflect.Value).UnsafePointer", func(fr *frame, v reflect.Value) unsafe.Pointer {
			if v.Kind() == reflect.Func {
				if c := fr.pfn.Interp.getMakeFuncVal(v.Interface()); c != nil && c.interp == fr.pfn.Interp {
					return unsafe.Pointer(uintptr(c.pfn.base))
				}
			}
			return v.UnsafePointer()
		})
	}
}

//go:linkname runtimePanic runtime.gopanic
func runtimePanic(e interface{})

type funcinl struct {
	ones  uint32  // set to ^0 to distinguish from _func
	entry uintptr // entry of the real (the "outermost") frame
	name  string
	file  string
	line  int
}

func inlineFunc(entry uintptr) *funcinl {
	return &funcinl{ones: ^uint32(0), entry: entry}
}

func isInlineFunc(f *runtime.Func) bool {
	return (*funcinl)(unsafe.Pointer(f)).ones == ^uint32(0)
}

func runtimeFuncFileLine(fr *frame, f *runtime.Func, pc uintptr) (file string, line int) {
	entry := f.Entry()
	if isInlineFunc(f) && pc > entry {
		interp := fr.pfn.Interp
		if pfn := findFuncByEntry(interp, int(entry)); pfn != nil {
			// pc-1 : fn.instr.pos
			fpos := pfn.PositionForPC(int(pc - entry - 1))
			if !fpos.IsValid() {
				return "?", 0
			}
			if fpos.Filename == "" {
				return "??", fpos.Line
			}
			file, line = filepath.ToSlash(fpos.Filename), fpos.Line
			return
		}
	}
	return f.FileLine(pc)
}

const supportFuncVal = funcval.IsSupport

func dynamicFunCall(interp *Interp, iv register, ir register, ia []register, dests []register) func(fr *frame) {
	return func(fr *frame) {
		fn := fr.reg(iv)
		if c := interp.getMakeFuncVal(fn); c != nil && c.interp == interp {
			if c.pfn.Recover == nil {
				interp.callFunctionByStackNoRecoverWithEnv(fr, c.pfn, ir, ia, c.env, dests)
			} else {
				interp.callFunctionByStackWithEnv(fr, c.pfn, ir, ia, c.env, dests)
			}
			return
		}
		v := reflect.ValueOf(fn)
		interp.callExternalByStack(fr, v, ir, ia, dests)
	}
}

func (pfn *function) makeFunction(typ reflect.Type, env []value) reflect.Value {
	c := &functionValue{interp: pfn.Interp, pfn: pfn, typ: typ, env: env}
	if supportFuncVal {
		if v, ok := directfunc.Make(typ, directfunc.New(c, callDirectFunc)); ok {
			return v
		}
	}
	return reflect.MakeFunc(typ, c.callReflect)
}

var directFuncReflectPC = reflect.ValueOf((*functionValue)(nil).callReflect).Pointer()

type interpExt struct{}

// Callers must check interpreter ownership.
func (*interpExt) getMakeFuncVal(fn interface{}) *functionValue {
	v := reflect.ValueOf(fn)
	if !supportFuncVal || v.Kind() != reflect.Func || v.IsNil() {
		return nil
	}
	fv, n := funcval.Get(fn)
	if n == 0 {
		c, _ := directfunc.State(fv).(*functionValue)
		return c
	}
	if n == 1 && fv != nil && fv.Fn == directFuncReflectPC {
		return (*struct {
			funcval.FuncVal
			receiver *functionValue
		})(unsafe.Pointer(fv)).receiver
	}
	return nil
}

func bytecodeFuncIdentity(fn any) (pointer, env unsafe.Pointer, ok bool) {
	return (*emptyInterface)(unsafe.Pointer(&fn)).word, nil, true
}

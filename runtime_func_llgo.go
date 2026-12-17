//go:build llgo
// +build llgo

package ixgo

import (
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"unsafe"

	"github.com/goplus/ixgo/x/abi"
)

const IsLLGo = true

func init() {
	if err := RegisterExternal("(reflect.Value).Pointer", func(fr *frame, v reflect.Value) uintptr {
		if v.Kind() == reflect.Func {
			if c := fr.pfn.Interp.getMakeFuncValue(v); c != nil && c.interp == fr.pfn.Interp {
				return uintptr(c.pfn.base)
			}
		}
		return v.Pointer()
	}); err != nil {
		panic(err)
	}
	if err := RegisterExternal("(reflect.Value).UnsafePointer", func(fr *frame, v reflect.Value) unsafe.Pointer {
		if v.Kind() == reflect.Func {
			if c := fr.pfn.Interp.getMakeFuncValue(v); c != nil && c.interp == fr.pfn.Interp {
				return unsafe.Pointer(uintptr(c.pfn.base))
			}
		}
		return v.UnsafePointer()
	}); err != nil {
		panic(err)
	}
}

type funcinl struct {
	entry uintptr
	name  string
	pc    uintptr
	file  string
	line  int
}

func inlineFunc(entry uintptr) *funcinl {
	fn := &funcinl{entry: entry}
	return fn
}

func isInlineFunc(f *runtime.Func) bool {
	return true
}

//go:linkname runtimePanic github.com/xgo-dev/llgo/runtime/internal/runtime.Panic
func runtimePanic(e interface{})

func runtimeFuncFileLine(fr *frame, f *runtime.Func, pc uintptr) (file string, line int) {
	entry := f.Entry()
	if isInlineFunc(f) && pc >= entry {
		interp := fr.pfn.Interp
		if pfn := findFuncByEntry(interp, int(entry)); pfn != nil {
			fpos := pfn.metadata.entry
			if pc != entry {
				// pc-1 : fn.instr.pos
				fpos = pfn.PositionForPC(int(pc - entry - 1))
				if !fpos.IsValid() {
					return "?", 0
				}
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

const supportFuncVal = true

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

type interpExt struct {
	makeFuncs sync.Map
}

// llgoClosure is the FFI-backed data block used by LLGo's reflect.MakeFunc.
type llgoClosure struct {
	fn  unsafe.Pointer
	env unsafe.Pointer
}

func (i *interpExt) getMakeFuncValue(v reflect.Value) *DirectFuncVal {
	pv := (*reflectValue)(unsafe.Pointer(&v))
	return i.loadMakeFunc(pv.ptr)
}

func (i *interpExt) getMakeFuncVal(v interface{}) *DirectFuncVal {
	e := (*emptyInterface)(unsafe.Pointer(&v))
	return i.loadMakeFunc(e.word)
}

func (i *interpExt) loadMakeFunc(ptr unsafe.Pointer) *DirectFuncVal {
	if ptr == nil {
		return nil
	}
	if r, ok := i.makeFuncs.Load(ptr); ok {
		return r.(*DirectFuncVal)
	}
	r, ok := i.makeFuncs.Load((*llgoClosure)(ptr).fn)
	if !ok {
		return nil
	}
	return r.(*DirectFuncVal)
}

func (pfn *function) makeFunction(typ reflect.Type, env []value) reflect.Value {
	interp := pfn.Interp
	c := &DirectFuncVal{interp: interp, pfn: pfn, typ: typ, env: env}
	if v, ok := makeDirectFunction(*c, typ); ok {
		interp.makeFuncs.Store((*reflectValue)(unsafe.Pointer(&v)).ptr, c)
		return v
	}
	v := reflect.MakeFunc(typ, func(args []reflect.Value) []reflect.Value {
		return interp.callFunctionByReflect(interp.tryDeferFrame(), pfn, typ, args, env)
	})
	fn := (*reflectValue)(unsafe.Pointer(&v)).ptr
	interp.makeFuncs.Store((*llgoClosure)(fn).fn, c)
	return v
}

func validateDirectFunc(typ reflect.Type, maker DirectFuncMaker) uintptr {
	checkDirectFuncType(typ, maker)
	return 0
}

func llgoClosureIdentity(word unsafe.Pointer, size uintptr) (pointer, env unsafe.Pointer, ok bool) {
	if size != unsafe.Sizeof(llgoClosure{}) {
		return nil, nil, false
	}
	if word == nil {
		return nil, nil, true
	}
	closure := (*llgoClosure)(word)
	return closure.fn, closure.env, true
}

func bytecodeFuncIdentity(fn any) (pointer, env unsafe.Pointer, ok bool) {
	box := (*emptyInterface)(unsafe.Pointer(&fn))
	if box.typ == nil {
		return nil, nil, false
	}
	t := abi.TypeOf(fn)
	if t == nil {
		return nil, nil, false
	}
	if t.Kind() == abi.Struct && t.IsClosure() {
		return llgoClosureIdentity(box.word, t.Size())
	}
	if t.Kind() == abi.Func {
		// Named function types can use a physical closure descriptor while
		// retaining Func as their public kind. Follow the ABI descriptor so
		// the code and environment are handled like an ordinary closure.
		if t.FuncType().PhysicalClosure() != nil {
			return llgoClosureIdentity(box.word, t.Size())
		}
		// A plain function value must fit in one interface word before its
		// code pointer can be used as an identity.
		if t.Size() != unsafe.Sizeof(box.word) {
			return nil, nil, false
		}
		if t.IsDirectIface() || box.word == nil {
			return box.word, nil, true
		}
		return *(*unsafe.Pointer)(box.word), nil, true
	}
	return nil, nil, false
}

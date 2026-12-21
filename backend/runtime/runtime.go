// Package runtime provides the standard runtime functions for the new interpreter.
package runtime

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterExternal("os.Exit", osExit)
	reg.RegisterExternal("runtime.Goexit", goexit)
	reg.RegisterExternal("runtime.Caller", caller)
	reg.RegisterExternal("runtime.FuncForPC", funcForPC)
	reg.RegisterExternal("runtime.Callers", runtimeCallers)
	reg.RegisterExternal("(*runtime.Frames).Next", framesNext)
	reg.RegisterExternal("(*runtime.Func).FileLine", funcFileLine)
	reg.RegisterExternal("runtime.Stack", stack)
	reg.RegisterExternal("runtime/debug.Stack", debugStack)
	reg.RegisterExternal("runtime/debug.PrintStack", printStack)
	reg.RegisterExternal("runtime.GC", gc)
}

func osExit(fr *interp.Frame, code int) { fr.Function.Interp.Exit(code) }

func goexit(fr *interp.Frame) { fr.Goexit() }

func caller(fr *interp.Frame, skip int) (pc uintptr, file string, line int, ok bool) {
	if skip < 0 {
		return runtime.Caller(skip)
	}
	pcs := make([]uintptr, 1)
	if n := callers(fr, skip, pcs); n != 0 {
		f, _ := framesNext(fr, runtime.CallersFrames(pcs))
		return f.PC, f.File, f.Line, f.PC != 0
	}
	return
}

// runtimeCallers includes the runtime.Callers frame before interpreted callers.
func runtimeCallers(fr *interp.Frame, skip int, pcs []uintptr) int {
	if len(pcs) == 0 {
		return 0
	}
	if skip > 0 {
		return callers(fr, skip-1, pcs)
	}
	pcs[0] = reflect.ValueOf(runtime.Callers).Pointer()
	return 1 + callers(fr, 0, pcs[1:])
}

// callers collects interpreted frames, starting at the frame invoking the runtime.
func callers(fr *interp.Frame, skip int, pcs []uintptr) int {
	if len(pcs) == 0 {
		return 0
	}
	stackPC := make([]uintptr, 0, 1)
	for current := fr; current != nil && current.Valid(); current = current.Caller {
		for p := current.Panic; p != nil; p = p.Parent {
			stackPC = append(stackPC, panicPC())
			stackPC = append(stackPC, p.PCS...)
		}
		stackPC = append(stackPC, current.RuntimePC())
	}
	filtered := stackPC[:0]
	for _, pc := range stackPC {
		if f, _, ok := fr.Function.Interp.FindFunctionByPC(pc); ok && isWrapper(f.Metadata.Name) {
			continue
		}
		if f, _, ok := fr.Function.Interp.FindFunctionByPC(pc); ok && f.Metadata.RuntimeName != f.Metadata.Name && f.Metadata.InterfaceThunk {
			continue
		}
		filtered = append(filtered, pc)
	}
	if skip < 0 {
		skip = 0
	} else if skip >= len(filtered) {
		return 0
	}
	return copy(pcs, filtered[skip:])
}

func funcForPC(fr *interp.Frame, pc uintptr) *runtime.Func {
	if f, _, ok := fr.Function.Interp.FindFunctionByPC(pc); ok {
		return runtimeFunc(f)
	}
	return runtime.FuncForPC(pc)
}

func isWrapper(name string) bool {
	return strings.HasSuffix(name, "$bound") || strings.HasSuffix(name, "$thunk")
}

type runtimeFrames struct {
	callers    []uintptr
	nextPC     uintptr
	frames     []runtime.Frame
	frameStore [2]runtime.Frame
}

func framesNext(fr *interp.Frame, frames *runtime.Frames) (frame runtime.Frame, more bool) {
	state := (*runtimeFrames)(unsafe.Pointer(frames))
	for len(state.frames) < 2 && len(state.callers) != 0 {
		pc := state.callers[0]
		state.callers = state.callers[1:]
		f := funcForPC(fr, pc)
		if f == nil {
			continue
		}
		state.frames = append(state.frames, runtime.Frame{PC: pc, Func: f, Function: f.Name(), Entry: f.Entry()})
	}
	switch len(state.frames) {
	case 0:
		return runtime.Frame{}, false
	case 1:
		frame, state.frames = state.frames[0], state.frameStore[:0]
	case 2:
		frame = state.frames[0]
		state.frameStore[0] = state.frames[1]
		state.frames = state.frameStore[:1]
	default:
		frame, state.frames = state.frames[0], state.frames[1:]
	}
	more = len(state.frames) != 0
	if frame.Func != nil {
		frame.File, frame.Line = funcFileLine(fr, frame.Func, frame.PC)
	}
	return
}

func extractGoroutine() (string, bool) {
	buf := make([]byte, 1024)
	n := runtime.Stack(buf, false)
	text := string(buf[:n])
	if strings.HasPrefix(text, "goroutine") {
		if pos := strings.IndexByte(text, '\n'); pos >= 0 {
			return text[:pos+1], true
		}
	}
	return "", false
}

func stack(fr *interp.Frame, buf []byte, all bool) int {
	if len(buf) == 0 {
		return 0
	}
	var out bytes.Buffer
	if header, ok := extractGoroutine(); ok {
		out.WriteString(header)
	} else {
		out.WriteString("goroutine 1 [running]:\n")
	}
	pcs := make([]uintptr, 64)
	n := callers(fr, 0, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := framesNext(fr, frames)
		if f.Function == "runtime.gopanic" {
			out.WriteString("panic()")
		} else {
			out.WriteString(f.Function)
			out.WriteString("()")
		}
		out.WriteByte('\n')
		out.WriteByte('\t')
		out.WriteString(fmt.Sprintf("%v:%v", f.File, f.Line))
		if f.PC != f.Entry {
			out.WriteString(fmt.Sprintf(" +0x%x", f.PC-f.Entry))
		}
		out.WriteByte('\n')
		if !more {
			break
		}
	}
	return copy(buf, out.Bytes())
}

func debugStack(fr *interp.Frame) []byte {
	buf := make([]byte, 1024)
	for {
		n := stack(fr, buf, false)
		if n < len(buf) {
			return buf[:n]
		}
		buf = make([]byte, len(buf)*2)
	}
}

func printStack(fr *interp.Frame) { _, _ = os.Stderr.Write(debugStack(fr)) }

func lookupExternal(name string) (reflect.Value, bool) {
	return reg.LookupExternal(name)
}

func gc(fr *interp.Frame) {
	fr.Release()
	runtime.GC()
}

package bytecodeexec

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"unsafe"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// CallPlan holds operands and per-site dispatch state for special calls.
type CallPlan struct {
	Roots   []obj.Register
	Closure *interp.Function
	Method  string
	Builtin *BuiltinCall
	invoke  *invokePlan
}

func (d *Instruction) runRootedCall(fr *interp.Frame) {
	// A callee safepoint can clear the caller's registers before it returns.
	defer runtime.KeepAlive(captureCallArgs(fr, d.Call.Roots))
	d.runCall(fr)
}

func (d *Instruction) runCall(fr *interp.Frame) {
	switch {
	case d.Body != nil:
		d.Body.Call(fr, d.Result, d.Args, d.Dests, nil)
	case d.Direct != nil:
		hostbind.InvokeDirect(fr, d.Direct, d.Result, d.Args, d.Dests)
	case d.Call != nil:
		d.runSpecialCall(fr)
	default:
		fr.CallDynamic(d.callTarget(fr.Stack), d.Result, d.Args, d.Dests)
	}
}

func (d *Instruction) runSpecialCall(fr *interp.Frame) {
	p := d.Call
	switch {
	case p.Closure != nil:
		p.Closure.Call(fr, d.Result, d.Args, d.Dests, nil)
	case p.Builtin != nil:
		v := p.Builtin.run(fr, fr.Stack, d.Args)
		if d.Dests != nil {
			if len(d.Dests) == 1 && d.Dests[0] >= 0 {
				fr.Set(d.Dests[0], v)
			}
		} else if d.Result >= 0 && p.Builtin.hasResult {
			fr.Set(d.Result, v)
		}
	case p.Method != "":
		d.runInvoke(fr)
	default:
		fr.CallDynamic(d.callTarget(fr.Stack), d.Result, d.Args, d.Dests)
	}
}

func (d *Instruction) runAsyncCall(fr *interp.Frame) {
	var roots []interp.Value
	if d.Call != nil {
		roots = captureCallArgs(fr, d.Call.Roots)
	}
	args := d.Args
	var target interp.Value
	switch p := d.Call; {
	case p != nil && p.Closure != nil:
		args = d.Args[:p.Closure.Args]
		target = &interp.Closure{Function: p.Closure, Env: captureCallArgs(fr, d.Args[p.Closure.Args:])}
	case p != nil && p.Builtin != nil:
		target = p.Builtin
	case p != nil && p.Method != "":
		target = fr.LookupMethod(fr.Get(d.Target), p.Method, d.Source)
	default:
		target = d.callTarget(fr.Stack)
	}
	values := captureCallArgs(fr, args)
	if d.Op == obj.OpGo {
		fr.GoWithRoots(target, values, roots)
		return
	}
	call := &interp.Defer{Fn: target, Args: values, Roots: roots}
	if d.DeferStack >= 0 {
		interp.PushOuterDefer(fr.Get(d.DeferStack), call)
	} else {
		fr.PushDefer(call)
	}
}

func captureCallArgs(fr *interp.Frame, regs []obj.Register) []interp.Value {
	if len(regs) == 0 {
		return nil
	}
	args := make([]interp.Value, len(regs))
	for j, r := range regs {
		args[j] = fr.Get(r)
	}
	return args
}

// BuiltinCall is a resolved builtin operation. A nil register list at execution
// denotes values already captured by go or defer.
type BuiltinCall struct {
	name          string
	source        obj.Source
	interfaceArgs []bool
	constant      uintptr
	message       string
	hasResult     bool
}

func (b *BuiltinCall) Name() string { return b.name }

func BindBuiltinCall(name string, source obj.Source, argc int, async bool, interfaceArgs []bool, constant uintptr, message string) (*BuiltinCall, int, error) {
	minArgs, maxArgs, results := 0, 0, 0
	var allowsAsync bool
	switch name {
	case "append":
		minArgs, maxArgs, results = 1, 2, 1
	case "copy":
		minArgs, maxArgs, results, allowsAsync = 2, 2, 1, true
	case "close", "clear", "panic":
		minArgs, maxArgs, allowsAsync = 1, 1, true
	case "delete":
		minArgs, maxArgs, allowsAsync = 2, 2, true
	case "print", "println":
		maxArgs, allowsAsync = argc, true
	case "len", "cap", "real", "imag", "SliceData", "StringData":
		minArgs, maxArgs, results = 1, 1, 1
	case "complex", "Add", "Slice", "String":
		minArgs, maxArgs, results = 2, 2, 1
	case "recover":
		results, allowsAsync = 1, true
	case "ixgo:recoverAt":
		minArgs, maxArgs, results = 1, 1, 1
	case "ssa:deferstack", "ixgo:recoverToken":
		results = 1
	case "ssa:wrapnilchk":
		minArgs, maxArgs, results = 3, 3, 1
	case "Sizeof", "Alignof":
		minArgs, maxArgs, results = 0, 2, 1
	case "Offsetof":
		maxArgs, results = argc, 1
	case "min", "max":
		minArgs, maxArgs, results = 1, argc, 1
	default:
		return nil, 0, fmt.Errorf("unsupported builtin %q", name)
	}
	if argc < minArgs || argc > maxArgs || (async && !allowsAsync) || len(interfaceArgs) > argc {
		return nil, 0, fmt.Errorf("invalid %s builtin call", name)
	}
	return &BuiltinCall{name, source, slices.Clone(interfaceArgs), constant, message, results != 0}, results, nil
}

// RunDeferred runs a builtin using captured values. A directly deferred recover
// cannot recover the panic of the function that deferred it.
func (b *BuiltinCall) RunDeferred(fr *interp.Frame, args []interp.Value) {
	if b.name == "recover" {
		fr.RecoverDeferred()
		return
	}
	b.run(fr, args, nil)
}

func builtinArg(args []interp.Value, regs []obj.Register, j int) interp.Value {
	if regs != nil {
		j = int(regs[j])
	}
	return args[j]
}

func (b *BuiltinCall) run(fr *interp.Frame, args []interp.Value, regs []obj.Register) interp.Value {
	switch b.name {
	case "print", "println":
		fr.Print(b.name == "println", b.interfaceArgs, args, regs)
		return nil
	case "ixgo:recoverAt":
		return fr.RecoverAt(builtinArg(args, regs, 0))
	case "ixgo:recoverToken":
		return fr.RecoverToken()
	case "recover":
		return fr.Recover()
	case "ssa:deferstack":
		return fr.DeferStackPointer()
	case "Sizeof", "Alignof", "Offsetof":
		if b.message != "" {
			fr.RaisePlainError(b.source, b.message)
		}
		return b.constant
	}

	x := builtinArg(args, regs, 0)
	v := reflect.ValueOf(x)
	switch b.name {
	case "append":
		if len(regs) == 1 {
			return x
		}
		w := reflect.ValueOf(builtinArg(args, regs, 1))
		if w.Kind() == reflect.String {
			w = reflect.ValueOf([]byte(w.String()))
		}
		if v.Len()+w.Len() < v.Len() {
			fr.RaiseRuntimeError(b.source, "len out of range")
		}
		return reflect.AppendSlice(v, w).Interface()
	case "copy":
		return reflect.Copy(v, reflect.ValueOf(builtinArg(args, regs, 1)))
	case "close":
		v.Close()
	case "clear":
		v.Clear()
	case "delete":
		key := reflect.ValueOf(builtinArg(args, regs, 1))
		if !key.IsValid() {
			key = reflect.Zero(v.Type().Key())
		}
		v.SetMapIndex(key, reflect.Value{})
	case "len", "cap":
		if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() == reflect.Array {
			return v.Type().Elem().Len()
		}
		if b.name == "len" {
			return v.Len()
		}
		return v.Cap()
	case "real", "imag":
		c := v.Complex()
		f := real(c)
		if b.name == "imag" {
			f = imag(c)
		}
		if v.Kind() == reflect.Complex64 {
			return float32(f)
		}
		return f
	case "complex":
		w := reflect.ValueOf(builtinArg(args, regs, 1))
		if v.Kind() == reflect.Float32 {
			return complex(float32(v.Float()), float32(w.Float()))
		}
		return complex(v.Float(), w.Float())
	case "panic":
		fr.RaisePanic(b.source, x)
	case "ssa:wrapnilchk":
		if x == nil || v.IsNil() {
			t := reflect.ValueOf(builtinArg(args, regs, 1)).String()
			m := reflect.ValueOf(builtinArg(args, regs, 2)).String()
			fr.RaisePlainError(b.source, fmt.Sprintf("value method %s.%s called using nil *%s pointer", t, m, strings.TrimPrefix(t, "main.")))
		}
		return x
	case "min", "max":
		for _, r := range regs[1:] {
			w := reflect.ValueOf(args[r])
			if betterBuiltinBound(v, w, b.name == "max") {
				v = w
			}
		}
		return v.Interface()
	case "Add":
		return unsafe.Add(v.UnsafePointer(), builtinIntBits(builtinArg(args, regs, 1)))
	case "Slice", "String":
		return b.unsafeView(fr, v, builtinArg(args, regs, 1))
	case "SliceData":
		if v.Cap() > 0 {
			return v.Slice(0, 1).Index(0).Addr().Interface()
		}
		if v.IsNil() {
			return reflect.Zero(reflect.PointerTo(v.Type().Elem())).Interface()
		}
		return reflect.New(v.Type().Elem()).Interface()
	case "StringData":
		return unsafe.StringData(v.String())
	}
	return nil
}

func betterBuiltinBound(v, w reflect.Value, max bool) bool {
	if max {
		switch v.Kind() {
		case reflect.Float32, reflect.Float64:
			x, y := v.Float(), w.Float()
			return x < y || math.IsNaN(y) || x == 0 && y == 0 && !math.Signbit(y)
		default:
			v, w = w, v
		}
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return w.Int() < v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return w.Uint() < v.Uint()
	case reflect.Float32, reflect.Float64:
		x, y := v.Float(), w.Float()
		return y < x || math.IsNaN(y) || x == 0 && y == 0 && math.Signbit(y)
	case reflect.String:
		return w.String() < v.String()
	default:
		panic("bytecodeexec: invalid min/max operand")
	}
}

func builtinIntBits(x interp.Value) uint64 {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return uint64(v.Int())
	default:
		return v.Uint()
	}
}

func (b *BuiltinCall) unsafeView(fr *interp.Frame, ptr reflect.Value, length interp.Value) any {
	n := builtinIntBits(length)
	p := ptr.UnsafePointer()
	elem := ptr.Type().Elem()
	size := elem.Size()
	prefix := "unsafe." + b.name + ": "
	if int(n) < 0 || uint64(int(n)) != n {
		fr.RaiseRuntimeError(b.source, prefix+"len out of range")
	}
	if p == nil && n != 0 {
		fr.RaiseRuntimeError(b.source, prefix+"ptr is nil and len is not zero")
	}
	if size != 0 && uintptr(n) > -uintptr(p)/size {
		fr.RaiseRuntimeError(b.source, prefix+"len out of range")
	}
	if b.name == "String" {
		return unsafe.String((*byte)(p), int(n))
	}
	if p == nil {
		return reflect.Zero(reflect.SliceOf(elem)).Interface()
	}
	return reflect.NewAt(reflect.ArrayOf(int(n), elem), p).Elem().Slice(0, int(n)).Interface()
}

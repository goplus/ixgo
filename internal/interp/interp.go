/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package interp

import (
	"bytes"
	"fmt"
	"go/token"
	"io"
	"log"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/internal/printany"
	"github.com/visualfc/gid"
)

// Interp owns the executable functions and entry points of a stack program.
// The compiler supplies their frame layouts and already-bound instructions.
type Interp struct {
	icall           IcallContext
	config          Config
	traceLog        *log.Logger
	entries         map[string]*Function
	symbols         map[string]Value
	entryTypes      map[string]reflect.Type
	methods         map[reflect.Type]map[string]*Function
	funcs           []*Function
	exited          atomic.Bool
	goexited        atomic.Bool
	exitCode        atomic.Int64
	mainID          atomic.Uint64
	goroutines      atomic.Int32 // active interpreted go calls
	chexit          chan int
	programRun      atomic.Pointer[programRun]
	hostCallers     sync.Map // goroutine ID -> *hostScope
	makeFuncs       directfunc.Values
	nextBase        int
	hasHostWrappers atomic.Bool // source-signature wrappers may need an implicit caller
	deferFrames     sync.Map
	deferCount      atomic.Int32
}

type Config struct {
	// PackageState holds interpreter-local package values. REPL revisions share one store per session.
	PackageState                   *sync.Map
	CallForPool                    int
	DisableRecover                 bool
	DisableDynamicFuncCallAnalysis bool
	Hooks                          RuntimeHooks
	LookupExternalMethod           func(reflect.Type, string) (reflect.Value, bool)
	Output                         io.Writer
	EnablePrintAny                 bool
	EnableTracing                  bool      // Trace instructions to TraceOutput, or through the standard log package (stderr by default) when TraceOutput is nil.
	TraceOutput                    io.Writer // Destination for EnableTracing output; nil uses the standard log package (stderr by default).
	PanicFunc                      func(*Frame, Source, error) error
	ExecutionTracker               *ExecutionTracker
	Debug                          func(DebugRef)
	// WorkerPanic captures a handler for the current host run, if any.
	WorkerPanic func() func(root *Frame, value any, exiting bool)
}

func New(config Config) *Interp {
	if config.PackageState == nil {
		config.PackageState = new(sync.Map)
	}
	i := &Interp{config: config, entries: make(map[string]*Function), chexit: make(chan int), nextBase: 100}
	if config.TraceOutput != nil {
		i.traceLog = log.New(config.TraceOutput, "", log.LstdFlags)
	}
	i.mainID.Store(gid.Get())
	return i
}

// LocalState returns the value associated with key in this interpreter.
// create may run concurrently; only one value is retained.
func (i *Interp) LocalState(key any, create func() any) any {
	if v, ok := i.config.PackageState.Load(key); ok {
		return v
	}
	v, _ := i.config.PackageState.LoadOrStore(key, create())
	return v
}

// ReserveFunction creates a stable identity before its body is bound.
func (i *Interp) ReserveFunction(results, args, env, numRegs int) *Function {
	f := &Function{Interp: i, Code: Code{Results: results, Args: args, Env: env, Stack: make([]Value, numRegs), ChildFrame: -1}}
	if i.config.ExecutionTracker != nil {
		f.RunMode |= RunTracked
	}
	f.pool = &sync.Pool{New: func() any { return f.NewFrame() }}
	i.funcs = append(i.funcs, f)
	return f
}

// AssignPCs assigns a virtual PC range after the function body is bound.
func (f *Function) AssignPCs(count int) {
	f.Base = f.Interp.nextBase
	f.pcCount = count
	f.Interp.nextBase += count + 2
}

// FindFunctionByPC resolves a virtual PC to its function and relative PC.
func (i *Interp) FindFunctionByPC(pc uintptr) (*Function, PC, bool) {
	if pc == 0 {
		return nil, 0, false
	}
	for _, f := range i.funcs {
		base := uintptr(f.Base)
		end := base + uintptr(f.pcCount)
		if base != 0 && pc >= base && pc <= end {
			return f, PC(pc - base), true
		}
	}
	return nil, 0, false
}

// FindFunctionByEntry resolves a function's virtual entry PC.
func (i *Interp) FindFunctionByEntry(entry uintptr) (*Function, bool) {
	if entry == 0 {
		return nil, false
	}
	for _, f := range i.funcs {
		if uintptr(f.Base) == entry {
			return f, true
		}
	}
	return nil, false
}

func (i *Interp) BindEntry(name string, f *Function) {
	if f == nil || f.Interp != i {
		panic("ixgo: entry must belong to the interpreter")
	}
	i.entries[name] = f
}

// BindSymbol records a package-level runtime value before publication.
func (i *Interp) BindSymbol(name string, v Value) {
	if i.symbols == nil {
		i.symbols = make(map[string]Value)
	}
	i.symbols[name] = v
}

// BindEntryType records the Go signature for an entry bound by the compiler.
func (i *Interp) BindEntryType(name string, typ reflect.Type) {
	if i.entryTypes == nil {
		i.entryTypes = make(map[string]reflect.Type)
	}
	i.entryTypes[name] = typ
}

// GetSymbol resolves an unqualified main-package name. Construct callable
// wrappers on demand; ordinary RunFunc calls only need the executable entry.
func (i *Interp) GetSymbol(name string) (Value, bool) {
	if typ := i.entryTypes[name]; typ != nil {
		return i.entries[name].MakeFunction(typ, nil).Interface(), true
	}
	v, ok := i.symbols[name]
	return v, ok
}

// BindMethod registers a cached implementation before the interpreter is published.
// It returns false for a duplicate receiver and name.
func (i *Interp) BindMethod(t reflect.Type, name string, f *Function) bool {
	if i.methods == nil {
		i.methods = make(map[reflect.Type]map[string]*Function)
	}
	m := i.methods[t]
	if m == nil {
		m = make(map[string]*Function)
		i.methods[t] = m
	}
	if m[name] != nil {
		return false
	}
	m[name] = f
	return true
}

// LookupFunctionValue resolves a reflected interpreted function to its function and environment.
func (i *Interp) LookupFunctionValue(v any) (*Function, []Value, bool) {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || rv.Kind() != reflect.Func || rv.IsNil() {
		return nil, nil, false
	}
	c := i.interpretedFunction(v, rv)
	if c == nil {
		return nil, nil, false
	}
	return c.Function, c.Env, true
}

// RunFunc calls an installed entry point.
func (i *Interp) RunFunc(name string, args ...Value) (result Value, err error) {
	f, ok := i.entries[name]
	if !ok {
		return nil, fmt.Errorf("no function %v", name)
	}
	if len(args) != f.Args || f.Env != 0 {
		return nil, fmt.Errorf("ixgo: invalid arguments or environment for %s", name)
	}
	caller := rootFrame()
	if i.hasHostWrappers.Load() {
		id := gid.Get()
		if _, active := i.hostCallers.Load(id); !active {
			i.hostCallers.Store(id, new(hostScope))
			defer i.hostCallers.Delete(id)
		}
	}
	defer i.recoverEntry(caller, &err)
	result = i.callFunction(caller, f, args, nil, false)
	return result, nil
}

func (i *Interp) recoverEntry(caller *Frame, err *error) {
	switch p := recover().(type) {
	case nil:
	case exitPanic:
		i.exitCode.Store(int64(p))
		i.exited.Store(true)
	case goexitSignal:
		if i.goroutines.Load() == 0 {
			*err = ErrGoexitDeadlock
		} else {
			i.exitCode.Store(int64(<-i.chexit))
			i.exited.Store(true)
		}
	default:
		if i.config.DisableRecover {
			panic(p)
		}
		*err = i.entryPanic(caller, p)
	}
}

// A scope is read and written only by its owning goroutine.
type hostScope struct{ caller *Frame }

func (i *Interp) entryPanic(caller *Frame, p Value) error {
	switch p := p.(type) {
	case interface {
		error
		PanicValue() Value
	}:
		return p
	case reportedPanic:
		return p.err
	default:
		fr := caller.Callee
		for fr != nil && fr.Callee != nil {
			fr = fr.Callee
		}
		return i.reportPanic(fr, nil, FatalError{stack: frameStack(fr), Value: p})
	}
}

func frameStack(fr *Frame) []byte {
	var stack strings.Builder
	for ; fr != nil && fr.Function != nil; fr = fr.Caller {
		fn := fr.Function
		pos := fn.PositionForPC(fr.PC - 1)
		fmt.Fprintf(&stack, "%s()\n\t%s:%d\n", fn.Metadata.RuntimeName, pos.Filename, pos.Line)
	}
	return []byte(stack.String())
}

func (i *Interp) callFunction(caller *Frame, f *Function, args, env []Value, discard bool) (result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	copyCallValues(fr.Stack[f.Results:f.Results+f.Args], args)
	copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	return i.finishCall(caller, f, fr, discard)
}

func (i *Interp) callFunction1(caller *Frame, f *Function, a0 Value, env []Value, discard bool) (result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	if f.Args > 0 {
		fr.Stack[f.Results] = a0
	}
	if f.Env != 0 {
		copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	}
	return i.finishCall(caller, f, fr, discard)
}

func (i *Interp) callFunction2(caller *Frame, f *Function, a0, a1 Value, env []Value, discard bool) (result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	if f.Args > 0 {
		fr.Stack[f.Results] = a0
	}
	if f.Args > 1 {
		fr.Stack[f.Results+1] = a1
	}
	if f.Env != 0 {
		copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	}
	return i.finishCall(caller, f, fr, discard)
}

func (i *Interp) callFunction3(caller *Frame, f *Function, a0, a1, a2 Value, env []Value, discard bool) (result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	if f.Args > 0 {
		fr.Stack[f.Results] = a0
	}
	if f.Args > 1 {
		fr.Stack[f.Results+1] = a1
	}
	if f.Args > 2 {
		fr.Stack[f.Results+2] = a2
	}
	if f.Env != 0 {
		copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	}
	return i.finishCall(caller, f, fr, discard)
}

func (i *Interp) callFunction4(caller *Frame, f *Function, a0, a1, a2, a3 Value, env []Value, discard bool) (result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	if f.Args > 0 {
		fr.Stack[f.Results] = a0
	}
	if f.Args > 1 {
		fr.Stack[f.Results+1] = a1
	}
	if f.Args > 2 {
		fr.Stack[f.Results+2] = a2
	}
	if f.Args > 3 {
		fr.Stack[f.Results+3] = a3
	}
	if f.Env != 0 {
		copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	}
	return i.finishCall(caller, f, fr, discard)
}

func (i *Interp) finishCall(caller *Frame, f *Function, fr *Frame, discard bool) (result Value) {
	if f.Dispatch != nil {
		f.RunDispatch(fr)
	} else {
		f.Run(fr)
	}
	if !discard {
		if fr.PC != obj.InvalidPC {
			if f.Results > 1 {
				result = make(Tuple, f.Results)
			}
		} else if f.Results == 1 {
			result = fr.Stack[0]
		} else if f.Results > 1 {
			result = fr.resultTuple()
		}
	}
	f.DeleteFrame(caller, fr)
	return
}

func copyCallValues(dst, src []Value) {
	switch len(dst) {
	case 0:
	case 1:
		if len(src) != 0 {
			dst[0] = src[0]
		}
	default:
		copy(dst, src)
	}
}

// EnterMain marks the current host goroutine as the foreground program runner.
func (i *Interp) EnterMain() func() {
	old := i.mainID.Swap(gid.Get())
	return func() { i.mainID.Store(old) }
}

// DeferFrame returns the active deferred frame on the calling goroutine.
func (i *Interp) DeferFrame() *Frame {
	if i.deferCount.Load() != 0 {
		if fr, ok := i.deferFrames.Load(gid.Get()); ok {
			return fr.(*Frame)
		}
	}
	return nil
}

func (i *Interp) Exited() bool { return i.exited.Load() }

func (i *Interp) Abort() { i.exited.Store(true) }

func (i *Interp) Exit(code int) {
	if i != nil && i.goexited.Load() {
		i.chexit <- code
		return
	}
	panic(exitPanic(code))
}

func (i *Interp) ExitCode() int { return int(i.exitCode.Load()) }

func (i *Interp) RunInit() error {
	i.goexited.Store(false)
	i.exitCode.Store(0)
	i.exited.Store(false)
	_, err := i.RunFunc("init")
	return err
}

func (i *Interp) RunMain() (int, error) {
	if i.exited.Load() {
		return i.ExitCode(), nil
	}
	_, err := i.RunFunc("main")
	if i.exited.Load() {
		return i.ExitCode(), err
	}
	if err != nil {
		return 2, err
	}
	return 0, nil
}

type PanicError struct {
	stack []byte
	Value Value
}

func (p PanicError) Error() string {
	var buf bytes.Buffer
	printany.WriteAny(&buf, p.Value)
	return buf.String()
}

func (p PanicError) PanicValue() Value { return p.Value }

func (p PanicError) Stack() []byte {
	return p.stack
}

type FatalError struct {
	stack []byte
	Value Value
}

func (p FatalError) Error() string {
	var buf bytes.Buffer
	printany.WriteAny(&buf, p.Value)
	return buf.String()
}

func (p FatalError) Stack() []byte {
	return p.stack
}

type RuntimeError string

func (e RuntimeError) Error() string { return "runtime error: " + string(e) }
func (RuntimeError) RuntimeError()   {}

type PlainError string

func (e PlainError) Error() string { return string(e) }
func (PlainError) RuntimeError()   {}

func (i *Interp) callDeferred(caller *Frame, target Value, args []Value) {
	switch target := target.(type) {
	case DeferredBuiltin:
		target(caller, args)
	case interface{ RunDeferred(*Frame, []Value) }:
		target.RunDeferred(caller, args)
	case *Function:
		i.callFunction(caller, target, args, nil, true)
	case *Closure:
		i.callFunction(caller, target.Function, args, target.Env, true)
	default:
		fn, ok := target.(reflect.Value)
		if !ok {
			fn = reflect.ValueOf(target)
		}
		i.callExternal(caller, fn, args, nil, HasFrameParameter(fn.Type()))
	}
}

func (i *Interp) callExternalOne(caller *Frame, fn, in reflect.Value) Value {
	if i.hasHostWrappers.Load() {
		return i.callExternalOneWithScope(caller, fn, in)
	}
	i.trackDeferFrame(caller)
	return fn.Call([]reflect.Value{in})[0].Interface()
}

// Source is the diagnostic identity attached to an instruction by lowering.
// Implementations can carry source metadata without coupling execution to SSA.
type Source interface {
	String() string
	Pos() token.Pos
}

type reportedPanic struct{ err error }

func (i *Interp) reportPanic(fr *Frame, source Source, err error) error {
	if callback := i.config.PanicFunc; callback != nil {
		if replacement := callback(fr, source, err); replacement != nil {
			return replacement
		}
	}
	return err
}

func (i *Interp) callExternalOneWithScope(caller *Frame, fn, in reflect.Value) Value {
	defer i.enterHostScope(caller)()
	i.trackDeferFrame(caller)
	return fn.Call([]reflect.Value{in})[0].Interface()
}

// A variadic call supplies the final argument as a slice, as in lowered Go calls.
func (i *Interp) callExternal(caller *Frame, fn reflect.Value, args []Value, regs []Register, withFrame bool) []reflect.Value {
	if i.hasHostWrappers.Load() {
		return i.callExternalWithScope(caller, fn, args, regs, withFrame)
	}
	return i.invokeExternal(caller, fn, args, regs, withFrame)
}

func (i *Interp) callExternalWithScope(caller *Frame, fn reflect.Value, args []Value, regs []Register, withFrame bool) []reflect.Value {
	defer i.enterHostScope(caller)()
	return i.invokeExternal(caller, fn, args, regs, withFrame)
}

func (i *Interp) enterHostScope(caller *Frame) func() {
	id := gid.Get()
	if v, ok := i.hostCallers.Load(id); ok {
		scope := v.(*hostScope)
		previous := scope.caller
		scope.caller = caller
		return func() { scope.caller = previous }
	}
	i.hostCallers.Store(id, &hostScope{caller: caller})
	return func() { i.hostCallers.Delete(id) }
}

func (i *Interp) invokeExternal(caller *Frame, fn reflect.Value, args []Value, regs []Register, withFrame bool) []reflect.Value {
	i.trackDeferFrame(caller)
	typ := fn.Type()
	n := len(args)
	if regs != nil {
		n = len(regs)
	}
	offset := 0
	if withFrame {
		offset = 1
	}
	var small [8]reflect.Value
	count := n + offset
	var in []reflect.Value
	if count <= len(small) {
		in = small[:count]
	} else {
		in = make([]reflect.Value, count)
	}
	if withFrame {
		in[0] = reflect.ValueOf(caller)
	}
	for j := 0; j < n; j++ {
		var arg Value
		if regs != nil {
			arg = caller.Get(regs[j])
		} else {
			arg = args[j]
		}
		if arg == nil {
			in[j+offset] = reflect.Zero(typ.In(j + offset))
		} else {
			in[j+offset] = reflect.ValueOf(arg)
		}
	}
	if typ.IsVariadic() {
		return fn.CallSlice(in)
	}
	return fn.Call(in)
}

func (i *Interp) trackDeferFrame(fr *Frame) {
	if fr.DeferID != 0 {
		i.deferFrames.Store(fr.DeferID, fr)
	}
}

func (i *Interp) enterDefer(fr *Frame) func() {
	id := gid.Get()
	old, hadOld := i.deferFrames.Load(id)
	oldID := fr.DeferID
	i.deferCount.Add(1)
	fr.DeferID = id
	i.deferFrames.Store(id, fr)
	return func() {
		if hadOld {
			i.deferFrames.Store(id, old)
		} else {
			i.deferFrames.Delete(id)
		}
		fr.DeferID = oldID
		i.deferCount.Add(-1)
	}
}

// MakeHostFunction exposes a frame-aware host binding with its source signature.
func (i *Interp) MakeHostFunction(fn reflect.Value, typ reflect.Type) reflect.Value {
	i.hasHostWrappers.Store(true)
	return reflect.MakeFunc(typ, func(args []reflect.Value) []reflect.Value {
		caller := i.activeHostCaller()
		in := make([]reflect.Value, len(args)+1)
		in[0] = reflect.ValueOf(caller)
		copy(in[1:], args)
		if typ.IsVariadic() {
			return fn.CallSlice(in)
		}
		return fn.Call(in)
	})
}

func (i *Interp) activeHostCaller() *Frame {
	if v, ok := i.hostCallers.Load(gid.Get()); ok && v.(*hostScope).caller != nil {
		return v.(*hostScope).caller
	}
	panic("ixgo: frame-aware host function called without an active caller in its interpreter")
}

func externalResult(results []reflect.Value) Value {
	switch len(results) {
	case 0:
		return nil
	case 1:
		return results[0].Interface()
	default:
		r := make(Tuple, len(results))
		for j, v := range results {
			r[j] = v.Interface()
		}
		return r
	}
}

// HasFrameParameter reports whether a host binding takes an implicit frame.
func HasFrameParameter(typ reflect.Type) bool {
	return typ.NumIn() != 0 && typ.In(0) == reflect.TypeFor[*Frame]()
}

func (i *Interp) callbackCaller() *Frame {
	if fr := i.DeferFrame(); fr != nil {
		return fr
	}
	return callbackRoot
}

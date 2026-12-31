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
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"runtime"
	"unsafe"

	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/reflectx"
	"github.com/visualfc/gid"
)

// Instruction is a stack-backend operation. Lowering binds all operands before
// publishing one of these concrete functions.
type Instruction func(*Frame)

// RuntimeHooks is the small host surface needed by the copied runtime core.
// The root package can implement it when this package becomes the executor.
type RuntimeHooks interface {
	RuntimeError(*Frame, error) error
	PlainError(*Frame, error) error
	FindMethod(reflect.Type, string) (*Function, bool)
}

// BytecodeDispatch runs a bound instruction stream in a shared frame.
type BytecodeDispatch interface{ Run(*Frame) }

// RawScalarDispatch optionally executes a dispatcher and returns its single
// scalar result as unboxed bits. It reports false without side effects when no
// raw result is available before execution starts; an aborted or canceled
// execution can also report false after partially updating the frame.
type RawScalarDispatch interface {
	RunScalar(*Frame) (uint64, bool)
}

// CleanupMode controls register and local object cleanup when recycling a frame.
type CleanupMode uint8

const (
	CleanupDefault    CleanupMode = iota // Use ResetFrame to clean up according to the frame layout.
	CleanupSkipLocals                    // Preserve registers and local objects.
	CleanupLocals                        // Clear register ranges and zero reusable local objects.
)

// RunMode selects the execution wrapper chosen by the binder.
type RunMode uint8

// RunNormal executes stack instructions without recovery, tracking, or dispatch.
const RunNormal RunMode = 0

const (
	// RunAuto selects execution behavior from the function and interpreter state.
	RunAuto RunMode = 1 << iota
	RunRecovery
	RunTracked
)

// Code contains immutable executable state. The compiler fills it before publishing the Function.
type Code struct {
	CleanupMode      CleanupMode             // selects cached-frame cleanup
	RunMode          RunMode                 // selects the execution wrapper
	ClearRegs        []RegRange              // register ranges cleared on reuse
	Instructions     []Instruction           // stack instructions
	Blocks           []PC                    // instruction block entry PCs
	Stack            []Value                 // frame register template
	CacheRegs        []Register              // registers retaining cached frames
	LocalRefs        []Register              // reusable local objects to zero
	Dispatch         BytecodeDispatch        // runs bytecode or Numeric code
	GCRegsForPC      func(pc int) []Register // dead registers at a GC point
	Results          int                     // result count
	Args             int                     // argument count
	Env              int                     // captured environment count
	Base             int                     // virtual PC base
	ChildFrame       Register                // cached child-frame register
	ReleaseOnChannel bool                    // releases dead roots before channel operations
	FrameCacheSafe   bool                    // permits lightweight frame cleanup
	ShortLeaf        bool                    // permits the bounded callback-free call path
}

// RegRange is a half-open range of register indices.
type RegRange struct{ Start, End Register }

// Metadata is runtime-only source information. It deliberately contains no
// SSA objects, so the copied executor stays independent of lowering.
type Metadata struct {
	Name            string
	RuntimeName     string
	InterfaceThunk  bool
	ShortName       string
	Signature       *types.Signature
	Entry           token.Pos
	FileSet         *token.FileSet
	SourcePositions []token.Pos
	Trace           []string
}

// Frame is an execution frame. Stack storage can be returned to Function's
// pool after the function returns.
type Frame struct {
	Function *Function
	Stack    []Value
	PC       PC
	Block    int32
	Pred     int32
	Caller   *Frame
	Callee   *Frame
	Defers   *Defer
	Panic    *Panic
	Phi      []Value
	DeferID  uint64
	cancel   Cancellation
	shared   bool
	// Raw scalar result handoff for typed directfunc callbacks.
	RawResult  bool
	ScalarDone bool
	ScalarBits uint64
}

// rootFrame creates a root frame. A root frame has no executable block.
func rootFrame() *Frame { return &Frame{Block: -1} }

// callbackRoot is an immutable root frame shared by callback entries that do
// not need a linked caller chain.
var callbackRoot = &Frame{Block: -1, shared: true}

// RunReturn0 ends a frame without copying results.
func RunReturn0(fr *Frame) { fr.PC = obj.InvalidPC }

// Release clears references that are no longer needed in the current call chain.
func (fr *Frame) Release() {
	for ; fr.Valid(); fr = fr.Caller {
		f := fr.Function
		for _, r := range f.CacheRegs {
			fr.Stack[r] = nil
		}
		clear(fr.Phi)
		if pc := int(fr.PC) - 1; f.GCRegsForPC != nil && pc >= 0 {
			for _, r := range f.GCRegsForPC(pc) {
				fr.Stack[r] = nil
			}
		}
	}
}

// RuntimePC returns the virtual program counter of the current instruction.
func (fr *Frame) RuntimePC() uintptr {
	return uintptr(fr.Function.Base + int(fr.PC))
}

func (fr *Frame) Set(reg Register, value Value) { fr.Stack[reg] = value }

func (fr *Frame) Get(reg Register) Value { return fr.Stack[reg] }

func (fr *Frame) resultTuple() Tuple {
	if fr == nil || fr.Function == nil || fr.Function.Results == 0 {
		return nil
	}
	return append(Tuple(nil), fr.Stack[:fr.Function.Results]...)
}

func (fr *Frame) RuntimeError(text string) error {
	err := RuntimeError(text)
	if fr != nil && fr.Function != nil && fr.Function.Interp.config.Hooks != nil {
		return fr.Function.Interp.config.Hooks.RuntimeError(fr, err)
	}
	return err
}

func (fr *Frame) Jump(block int32) {
	fr.Pred, fr.Block = fr.Block, block
	fr.PC = fr.Function.Blocks[block]
}

func (fr *Frame) Aborted() bool { return fr != nil && fr.PC != obj.InvalidPC }

func (fr *Frame) Valid() bool {
	return fr != nil && fr.Function != nil && fr.Block >= 0
}

// Run executes a detached frame from its prepared PC as a top-level entry.
func (fr *Frame) Run() (err error) {
	f := fr.Function
	i := f.Interp
	caller := rootFrame()
	caller.Callee, fr.Caller = fr, caller
	if i.hasHostWrappers.Load() {
		id := gid.Get()
		if _, active := i.hostCallers.Load(id); !active {
			i.hostCallers.Store(id, new(hostScope))
			defer i.hostCallers.Delete(id)
		}
	}
	defer i.recoverEntry(caller, &err)
	if f.Dispatch != nil {
		f.RunDispatch(fr)
	} else {
		f.Run(fr)
	}
	return nil
}

// Goexit unwinds the entry goroutine without terminating the host caller.
func (fr *Frame) Goexit() {
	i := fr.Function.Interp
	if gid.Get() == i.mainID.Load() {
		i.goexited.Store(true)
		panic(goexitSignal{})
	}
	runtime.Goexit()
}

// Go invokes the evaluated target and arguments in a new goroutine.
func (fr *Frame) Go(target Value, args []Value) {
	fr.GoWithRoots(target, args, nil)
}

// GoWithRoots keeps pointer operands of uintptr arguments alive through the call.
func (fr *Frame) GoWithRoots(target Value, args, roots []Value) {
	fn := fr.Function
	i := fn.Interp
	var handle func(*Frame, any, bool)
	if hook := i.config.WorkerPanic; hook != nil {
		handle = hook()
	}
	root := rootFrame()
	root.Function = fn
	root.cancel = fr.cancel
	run := i.prepareGoCall(root, target, args)
	i.goroutines.Add(1)
	go func() {
		defer i.goroutines.Add(-1)
		defer runtime.KeepAlive(roots)
		if handle != nil {
			defer func() {
				switch v := recover().(type) {
				case nil:
				case exitPanic:
					handle(root, int(v), true)
				case reportedPanic:
					handle(root, v.err, false)
				default:
					handle(root, v, false)
				}
			}()
		}
		run()
	}()
}

func (i *Interp) prepareGoCall(root *Frame, target Value, args []Value) func() {
	var fn *Function
	var env []Value
	switch target := target.(type) {
	case *Function:
		fn = target
	case *Closure:
		fn, env = target.Function, target.Env
	}
	if fn == nil && root.Function.GCRegsForPC != nil {
		// A reflected call would keep the closure alive while the worker runs.
		rv, ok := target.(reflect.Value)
		if !ok {
			rv = reflect.ValueOf(target)
		}
		if closure := i.interpretedFunction(target, rv); closure != nil {
			fn, env = closure.Function, closure.Env
		}
	}
	if fn == nil {
		return func() { i.callDeferred(root, target, args) }
	}
	// Do not keep the launch arguments or closure environment alive separately
	// from the worker frame: channel safepoints can release its dead slots.
	fr := fn.AllocFrame(root)
	copy(fr.Stack[fn.Results:fn.Results+fn.Args], args)
	copy(fr.Stack[fn.Results+fn.Args:fn.Results+fn.Args+fn.Env], env)
	return func() {
		if fn.Dispatch != nil {
			fn.RunDispatch(fr)
		} else {
			fn.Run(fr)
		}
		fn.DeleteFrame(root, fr)
	}
}

func (fr *Frame) PushDefer(d *Defer) { pushDefer(&fr.Defers, d) }

func (fr *Frame) hasDefers() bool { return deferHead(&fr.Defers).Load() != nil }

func (fr *Frame) unwind(arg Value) {
	fr.Panic = &Panic{Value: arg}
	for callee := fr.Callee; callee.Aborted(); callee = callee.Callee {
		if p := callee.Panic; p.active() {
			if p.Parent.active() {
				fr.Panic.Parent = p.Parent
				link := p.Parent
				for link.Parent != nil {
					link = link.Parent
				}
				link.PCS = append(link.PCS, callee.RuntimePC())
			} else {
				fr.Panic.PCS = append([]uintptr{callee.RuntimePC()}, fr.Panic.PCS...)
			}
			fr.Panic.PCS = append(append([]uintptr(nil), p.PCS...), fr.Panic.PCS...)
		} else {
			fr.Panic.PCS = append([]uintptr{callee.RuntimePC()}, fr.Panic.PCS...)
		}
	}
	RunDefers(fr)
}

func (fr *Frame) runDefer(d *Defer) {
	defer runtime.KeepAlive(d.Roots)
	ok := false
	defer func() {
		if !ok {
			p := recover()
			if p == nil {
				// Goexit continues unwinding this goroutine after this handler.
				fr.Panic = nil
				fr.runDeferList(d.Tail)
				return
			}
			fr.Panic = &Panic{Value: p, Parent: fr.Panic}
			if d.Tail != nil {
				for callee := fr.Callee; callee.Aborted(); callee = callee.Callee {
					fr.Panic.PCS = append([]uintptr{callee.RuntimePC()}, fr.Panic.PCS...)
				}
			}
		}
	}()
	fr.Function.Interp.callDeferred(fr, d.Fn, d.Args)
	ok = true
}

func (fr *Frame) runDeferList(d *Defer) {
	for ; d != nil; d = d.Tail {
		fr.runDefer(d)
	}
	if fr.Panic.active() {
		panic(fr.Panic.Value)
	}
}

// RecoverDeferred executes a defer recover() in its owner's frame. It cannot
// recover the owner's panic, but the owner may itself be the deferred call
// for an outer panic.
func (fr *Frame) RecoverDeferred() { fr.Recover() }

// RecoverToken identifies the panic a direct recover in this frame may consume.
func (fr *Frame) RecoverToken() *Panic {
	if fr.Function.Interp.config.DisableRecover || fr.Panic.active() || fr.Caller == nil || !fr.Caller.Panic.active() {
		return nil
	}
	return fr.Caller.Panic
}

// RecoverAt consumes the captured panic only if it is current on this goroutine.
func (fr *Frame) RecoverAt(token Value) Value {
	p, _ := token.(*Panic)
	if p != nil {
		for f := fr; f != nil; f = f.Caller {
			if current := f.Panic; current.active() {
				if current == p {
					return p.recoverValue()
				}
				break
			}
		}
	}
	return nil
}

// Recover returns the active panic value in the current frame.
func (fr *Frame) Recover() Value { return fr.RecoverToken().recoverValue() }

func (p *Panic) recoverValue() Value {
	if p == nil {
		return nil
	}
	switch p.Value.(type) {
	case goexitSignal, exitPanic:
		return nil
	}
	p.recovered = true
	v := p.Value
	if reported, ok := v.(reportedPanic); ok {
		v = reported.err
	}
	if payload, ok := v.(interface{ PanicValue() Value }); ok {
		return payload.PanicValue()
	}
	return v
}

func (fr *Frame) RaisePanic(source Source, value Value) {
	fr.panicError(source, PanicError{stack: frameStack(fr), Value: value})
}

func (fr *Frame) DeferStackPointer() unsafe.Pointer { return unsafe.Pointer(&fr.Defers) }

func (fr *Frame) Print(newline bool, interfaceArgs []bool, args []Value, regs []Register) {
	cfg := &fr.Function.Interp.config
	PrintBuiltin(cfg.Output, cfg.EnablePrintAny, newline, interfaceArgs, args, regs)
}

func (fr *Frame) TrackHostCaller() { fr.Function.Interp.trackDeferFrame(fr) }

// LookupBoundMethod resolves interpreted methods and external overrides.
func (fr *Frame) LookupBoundMethod(typ reflect.Type, name string) (Value, bool) {
	i := fr.Function.Interp
	if fn := i.methods[typ][name]; fn != nil {
		return fn, true
	}
	if hooks := i.config.Hooks; hooks != nil {
		if fn, ok := hooks.FindMethod(typ, name); ok {
			return fn, true
		}
	}
	if lookup := i.config.LookupExternalMethod; lookup != nil {
		if v, ok := lookup(typ, name); ok {
			return v, true
		}
	}
	return nil, false
}

func (fr *Frame) LookupMethod(recv Value, name string, source Source) Value {
	typ := reflect.TypeOf(recv)
	if typ == nil {
		fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
	}
	if v, ok := fr.LookupBoundMethod(typ, name); ok {
		return v
	}
	return fr.LookupNativeMethod(typ, name, source)
}

func reflectTypeMethod(typ reflect.Type, index int) reflect.Method {
	return callableReflectMethod(typ, typ.Method(index))
}

func reflectTypeMethodByName(typ reflect.Type, name string) (reflect.Method, bool) {
	m, ok := typ.MethodByName(name)
	if ok {
		m = callableReflectMethod(typ, m)
	}
	return m, ok
}

func callableReflectMethod(typ reflect.Type, m reflect.Method) reflect.Method {
	// Preserve the public method index but use reflectx's callable representation
	// for dynamic methods whose Tfn stores a func value rather than a text PC.
	if m.Func.IsValid() {
		if bound, ok := reflectx.MethodByName(typ, m.Name); ok && bound.Func.IsValid() {
			m.Func = bound.Func
		}
	}
	return m
}

// LookupNativeMethod is the final fallback after interpreter and host adapters.
func (fr *Frame) LookupNativeMethod(typ reflect.Type, name string, source Source) Value {
	if typ == reflect.TypeOf(reflect.TypeFor[int]()) {
		switch name {
		case "Method":
			return reflect.ValueOf(reflectTypeMethod)
		case "MethodByName":
			return reflect.ValueOf(reflectTypeMethodByName)
		}
	}
	if m, ok := reflectx.MethodByName(typ, name); ok {
		return m.Func
	}
	fr.RaisePlainError(source, fmt.Sprintf("no code for method: %v.%s", typ, name))
	return nil
}

// CallExternal invokes a host binding using arguments from frame registers.
func (fr *Frame) CallExternal(fn reflect.Value, args []Register, withFrame bool) []reflect.Value {
	return fr.Function.Interp.callExternal(fr, fn, nil, args, withFrame)
}

// CallExternalOne invokes a host binding with one prepared argument and result.
func (fr *Frame) CallExternalOne(fn, arg reflect.Value) Value {
	return fr.Function.Interp.callExternalOne(fr, fn, arg)
}

func (fr *Frame) CallDynamic(target Value, result Register, args, dests []Register) {
	if closure, ok := target.(*Closure); ok {
		closure.Function.Call(fr, result, args, dests, closure.Env)
		return
	}
	rv, ok := target.(reflect.Value)
	if !ok {
		rv = reflect.ValueOf(target)
	}
	i := fr.Function.Interp
	if closure := i.interpretedFunction(target, rv); closure != nil {
		closure.Function.Call(fr, result, args, dests, closure.Env)
		return
	}
	out := i.callExternal(fr, rv, nil, args, HasFrameParameter(rv.Type()))
	if dests == nil {
		if len(out) != 0 && result >= 0 {
			fr.Set(result, externalResult(out))
		}
		return
	}
	for j, dst := range dests {
		if dst >= 0 {
			fr.Set(dst, out[j].Interface())
		}
	}
}

func (fr *Frame) panicError(source Source, err error) {
	i := fr.Function.Interp
	if i.config.PanicFunc != nil {
		panic(reportedPanic{i.reportPanic(fr, source, err)})
	}
	panic(err)
}

// ReportError invokes diagnostic reporting for an error that does not unwind the frame.
func (fr *Frame) ReportError(source Source, err error) {
	fr.Function.Interp.reportPanic(fr, source, err)
}

func (fr *Frame) RaiseRuntimeError(source Source, text string) {
	fr.panicError(source, fr.RuntimeError(text))
}

func (fr *Frame) RaisePlainError(source Source, text string) {
	var e error = PlainError(text)
	if hooks := fr.Function.Interp.config.Hooks; hooks != nil {
		e = hooks.PlainError(fr, e)
	}
	fr.panicError(source, e)
}

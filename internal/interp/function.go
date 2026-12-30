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
	"go/token"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/visualfc/funcval"
)

// Function is the executable identity and frame layout used by the stack core.
type Function struct {
	HostBound bool // Body is a linked host replacement.

	Interp *Interp
	Code
	pool         *sync.Pool
	used, cached atomic.Int32
	Metadata     Metadata
	Recover      []Instruction
	pcCount      int
	recoverBlock int // block index plus one, zero for a manually bound handler
}

// AllocFrame acquires a callee frame from the function pool.
func (f *Function) AllocFrame(caller *Frame) *Frame {
	var fr *Frame
	if f.cached.Load() == 1 {
		fr = f.pool.Get().(*Frame)
		fr.PC, fr.Block, fr.Pred = 0, 0, 0
	} else {
		if f.used.Add(1) > int32(f.Interp.config.CallForPool) {
			f.cached.Store(1)
		}
		fr = f.NewFrame()
	}
	fr.Caller = caller
	fr.cancel = f.Interp.frameCancellation(caller)
	if caller != nil {
		fr.DeferID = caller.DeferID
		if !caller.shared {
			caller.Callee = fr
		}
	}
	return fr
}

// NewFrame allocates a fresh frame and copies the function's initial registers.
func (f *Function) NewFrame() *Frame {
	return &Frame{Function: f, Stack: append([]Value{}, f.Stack...)}
}

// DeleteFrame returns a callee frame to the function pool.
func (f *Function) DeleteFrame(caller *Frame, fr *Frame) {
	if caller != nil && !caller.shared && caller.Callee == fr {
		caller.Callee = nil
	}
	if f.cached.Load() == 1 {
		f.ReleaseFrame(fr)
		f.pool.Put(fr)
	}
}

// AllocFrameFromCaller takes a cached child from the caller or acquires a frame.
func (f *Function) AllocFrameFromCaller(caller *Frame) *Frame {
	if caller != nil && caller.Function != nil && caller.Function.ChildFrame >= 0 {
		reg := caller.Function.ChildFrame
		if spare, ok := caller.Stack[reg].(*Frame); ok && spare.Function == f {
			caller.Stack[reg] = nil
			spare.PC, spare.Block, spare.Pred = 0, 0, 0
			spare.Caller, spare.DeferID = caller, caller.DeferID
			spare.cancel = caller.cancel
			caller.Callee = spare
			return spare
		}
	}
	return f.AllocFrame(caller)
}

// DeleteFrameToCaller returns a frame to the caller cache or function pool.
func (f *Function) DeleteFrameToCaller(caller, child *Frame) {
	if caller != nil && caller.Function != nil && caller.Function.ChildFrame >= 0 && f.cached.Load() == 1 {
		reg := caller.Function.ChildFrame
		if caller.Stack[reg] != nil {
			f.DeleteFrame(caller, child)
			return
		}
		caller.Callee = nil
		f.ReleaseFrame(child)
		caller.Stack[reg] = child
		return
	}
	f.DeleteFrame(caller, child)
}

// ReleaseFrame clears execution state before a frame goes back into a cache.
func (f *Function) ReleaseFrame(fr *Frame) {
	switch f.CleanupMode {
	case CleanupSkipLocals:
	case CleanupLocals:
		f.clearFrameLocals(fr)
	default:
		f.ResetFrame(fr)
		return
	}
	clearFrameState(fr)
}

func clearFrameState(fr *Frame) {
	clear(fr.Phi)
	fr.Caller, fr.Callee = nil, nil
	fr.Defers, fr.Panic = nil, nil
	fr.DeferID = 0
	fr.cancel = nil
}

// clearFrameLocals clears reference slots and zeroes reusable local objects.
//
//go:noinline
func (f *Function) clearFrameLocals(fr *Frame) {
	for _, regs := range f.ClearRegs {
		clear(fr.Stack[regs.Start:regs.End])
	}
	for _, reg := range f.LocalRefs {
		if local := fr.Stack[reg]; local != nil {
			reflect.ValueOf(local).Elem().SetZero()
		}
	}
}

// ResetFrame restores the register layout and clears execution state.
func (f *Function) ResetFrame(fr *Frame) {
	if !f.FrameCacheSafe {
		if f.ClearRegs != nil {
			f.clearFrameLocals(fr)
		} else if r := f.ChildFrame; r >= 0 {
			// The spare is already reset and can retain its own cached child.
			copy(fr.Stack[:r], f.Stack[:r])
			copy(fr.Stack[r+1:], f.Stack[r+1:])
		} else {
			copy(fr.Stack, f.Stack)
		}
	}
	clearFrameState(fr)
}

// RuntimeName returns the name used for runtime stack reporting.
func (f *Function) RuntimeName() string {
	if f.Metadata.RuntimeName != "" {
		return f.Metadata.RuntimeName
	}
	return f.Metadata.Name
}

// IsCallerWrapper reports whether caller depth skips this generated frame.
func (f *Function) IsCallerWrapper() bool {
	m := &f.Metadata
	return strings.HasSuffix(m.Name, "$bound") || strings.HasSuffix(m.Name, "$thunk") ||
		(m.InterfaceThunk && m.RuntimeName != m.Name)
}

// EntryPosition returns the declaration position used by runtime.Func.Entry.
func (f *Function) EntryPosition() token.Position {
	if f.Metadata.FileSet == nil {
		return token.Position{}
	}
	return f.Metadata.FileSet.Position(f.Metadata.Entry)
}

// PositionForPC returns the source position for a function-relative PC.
func (f *Function) PositionForPC(pc PC) token.Position {
	if f.Metadata.FileSet == nil || pc < 0 || int(pc) >= len(f.Metadata.SourcePositions) {
		return token.Position{}
	}
	return f.Metadata.FileSet.Position(f.Metadata.SourcePositions[pc])
}

// SetRecoverBlock publishes the recovery block of a compiled body, or clears it with -1.
func (f *Function) SetRecoverBlock(block int) {
	f.recoverBlock = block + 1
	f.Recover = nil
	if block >= 0 {
		f.RunMode |= RunRecovery
	} else {
		f.RunMode &^= RunRecovery
	}
}

// Run executes a bound function.
func (f *Function) Run(fr *Frame) {
	switch f.RunMode {
	case RunNormal:
		f.runInstructions(fr)
	case RunTracked:
		f.runTracked(fr)
	case RunRecovery:
		f.runWithRecovery(fr)
	case RunTracked | RunRecovery:
		f.runTrackedWithRecovery(fr)
	default:
		f.runAuto(fr)
	}
}

// RunDispatch executes a bound bytecode or Numeric dispatcher.
func (f *Function) RunDispatch(fr *Frame) {
	switch f.RunMode {
	case RunNormal:
		f.Dispatch.Run(fr)
	case RunTracked:
		f.runTrackedDispatch(fr)
	case RunRecovery:
		f.runWithRecoveryDispatch(fr)
	case RunTracked | RunRecovery:
		f.runTrackedWithRecoveryDispatch(fr)
	default:
		f.runAutoDispatch(fr)
	}
}

func (f *Function) runBody(fr *Frame) {
	f.runInstructions(fr)
}

func (f *Function) runAutoDispatch(fr *Frame) {
	recovery := f.Recover != nil || f.recoverBlock != 0
	if tracker := f.Interp.config.ExecutionTracker; tracker != nil && !tracker.IsClosed() {
		if recovery {
			f.runTrackedWithRecoveryDispatch(fr)
		} else {
			f.runTrackedDispatch(fr)
		}
		return
	}
	if recovery {
		f.runWithRecoveryDispatch(fr)
		return
	}
	f.Dispatch.Run(fr)
}

func (f *Function) runAuto(fr *Frame) {
	recovery := f.Recover != nil || f.recoverBlock != 0
	if tracker := f.Interp.config.ExecutionTracker; tracker != nil && !tracker.IsClosed() {
		if recovery {
			f.runTrackedWithRecovery(fr)
		} else {
			f.runTracked(fr)
		}
		return
	}
	if recovery {
		f.runWithRecovery(fr)
		return
	}
	f.runInstructions(fr)
}

func (f *Function) runTracked(fr *Frame) {
	tracker := f.Interp.config.ExecutionTracker
	if tracker == nil || tracker.IsClosed() {
		f.runBody(fr)
		return
	}
	tracking := new(ExecutionFrame)
	if tracker.Enter(tracking) {
		defer tracker.Leave(tracking)
	}
	f.runBody(fr)
}

func (f *Function) runTrackedDispatch(fr *Frame) {
	tracker := f.Interp.config.ExecutionTracker
	if tracker == nil || tracker.IsClosed() {
		f.Dispatch.Run(fr)
		return
	}
	tracking := new(ExecutionFrame)
	if tracker.Enter(tracking) {
		defer tracker.Leave(tracking)
	}
	f.Dispatch.Run(fr)
}

func (f *Function) runTrackedWithRecoveryDispatch(fr *Frame) {
	tracker := f.Interp.config.ExecutionTracker
	if tracker == nil || tracker.IsClosed() {
		f.runWithRecoveryDispatch(fr)
		return
	}
	tracking := new(ExecutionFrame)
	if tracker.Enter(tracking) {
		defer tracker.Leave(tracking)
	}
	f.runWithRecoveryDispatch(fr)
}

func (f *Function) runWithRecoveryDispatch(fr *Frame) {
	defer func() {
		if fr.PC == obj.InvalidPC || !fr.hasDefers() {
			return
		}
		p := recover()
		switch p.(type) {
		case goexitSignal:
			RunDefers(fr)
			panic(p)
		case nil:
			RunDefers(fr)
			return
		}
		fr.unwind(p)
		if f.recoverBlock != 0 {
			fr.Jump(int32(f.recoverBlock - 1))
			f.Dispatch.Run(fr)
			return
		}
		for _, fn := range f.Recover {
			fn(fr)
		}
	}()
	f.Dispatch.Run(fr)
}

func (f *Function) runTrackedWithRecovery(fr *Frame) {
	tracker := f.Interp.config.ExecutionTracker
	if tracker == nil || tracker.IsClosed() {
		f.runWithRecovery(fr)
		return
	}
	tracking := new(ExecutionFrame)
	if tracker.Enter(tracking) {
		defer tracker.Leave(tracking)
	}
	f.runWithRecovery(fr)
}

func (f *Function) runWithRecovery(fr *Frame) {
	defer func() {
		if fr.PC == obj.InvalidPC || !fr.hasDefers() {
			return
		}
		p := recover()
		switch p.(type) {
		case goexitSignal:
			RunDefers(fr)
			panic(p)
		}
		if p == nil {
			// An abort or Goexit runs defers without an active panic.
			RunDefers(fr)
			return
		}
		fr.unwind(p)
		if f.recoverBlock != 0 {
			fr.Jump(int32(f.recoverBlock - 1))
			f.runBody(fr)
			return
		}
		for _, fn := range f.Recover {
			fn(fr)
		}
	}()
	f.runBody(fr)
}

func (f *Function) runInstructions(fr *Frame) {
	instructions, exited := f.Instructions, &f.Interp.exited
	cancel := fr.Cancellation()
	for fr.PC != obj.InvalidPC && !exited.Load() && !cancel.Canceled() {
		instruction := instructions[fr.PC]
		fr.PC++
		instruction(fr)
	}
}

type functionValue struct {
	Closure
	typ reflect.Type
}

func (v *functionValue) call(args []reflect.Value) []reflect.Value {
	return v.Function.CallReflect(v.typ, args, v.Env)
}

// Keep the probe and actual method value at the same expression: LLGo can
// emit a distinct wrapper for each binding site.
func reflectCallback(v *functionValue) func([]reflect.Value) []reflect.Value { return v.call }

var functionValuePC = reflect.ValueOf(reflectCallback(nil)).Pointer()

func callDirectFunc(state any, args []any, discard bool) any {
	v := state.(*functionValue)
	return v.Function.CallValues(args, v.Env, discard)
}

func callDirectFunc1(state any, a0 any, discard bool) any {
	v := state.(*functionValue)
	return v.Function.CallValues1(a0, v.Env, discard)
}

func callDirectFunc2(state any, a0, a1 any, discard bool) any {
	v := state.(*functionValue)
	return v.Function.CallValues2(a0, a1, v.Env, discard)
}

func callDirectFunc3(state any, a0, a1, a2 any, discard bool) any {
	v := state.(*functionValue)
	return v.Function.CallValues3(a0, a1, a2, v.Env, discard)
}

func callDirectFunc4(state any, a0, a1, a2, a3 any, discard bool) any {
	v := state.(*functionValue)
	return v.Function.CallValues4(a0, a1, a2, a3, v.Env, discard)
}

func (f *Function) MakeFunction(typ reflect.Type, env []Value) reflect.Value {
	v := &functionValue{Closure{Function: f, Env: env}, typ}
	if directfunc.Supported {
		if fn, decodable := directfunc.Make(typ, directfunc.New(v, directFuncCalls)); fn.IsValid() {
			if !decodable && !f.Interp.config.DisableDynamicFuncCallAnalysis {
				f.Interp.makeFuncs.Store(fn, v)
			}
			return fn
		}
	}
	fn := reflect.MakeFunc(typ, reflectCallback(v))
	if !funcval.IsSupport && !f.Interp.config.DisableDynamicFuncCallAnalysis {
		f.Interp.makeFuncs.Store(fn, v)
	}
	return fn
}

func (i *Interp) interpretedFunction(target Value, rv reflect.Value) *Closure {
	if i.config.DisableDynamicFuncCallAnalysis || rv.Kind() != reflect.Func || rv.IsNil() {
		return nil
	}
	var v *functionValue
	if funcval.IsSupport {
		if _, ok := target.(reflect.Value); ok {
			target = rv.Interface()
		}
		fv, wrappers := funcval.Get(target)
		if fv == nil {
			return nil
		}
		switch {
		case wrappers == 0:
			v, _ = directfunc.State(fv).(*functionValue)
		case wrappers == 1 && fv.Fn == functionValuePC:
			v = (*struct {
				funcval.FuncVal
				receiver *functionValue
			})(unsafe.Pointer(fv)).receiver
		}
	}
	if v == nil && !directfunc.ValidateUserMaker {
		v, _ = i.makeFuncs.Load(rv).(*functionValue)
	}
	if v != nil && v.Function.Interp == i {
		return &v.Closure
	}
	return nil
}

// CallValues invokes an interpreted callback without reflection.
func (f *Function) CallValues(args, env []Value, discard bool) Value {
	i := f.Interp
	defer unwrapCallbackPanic()
	return i.callFunction(i.callbackCaller(), f, args, env, discard)
}

// CallValues1 invokes a one-argument interpreted callback without building an
// argument slice.
func (f *Function) CallValues1(a0 Value, env []Value, discard bool) Value {
	i := f.Interp
	defer unwrapCallbackPanic()
	return i.callFunction1(i.callbackCaller(), f, a0, env, discard)
}

// CallValues2 invokes a two-argument interpreted callback without building an
// argument slice.
func (f *Function) CallValues2(a0, a1 Value, env []Value, discard bool) Value {
	i := f.Interp
	defer unwrapCallbackPanic()
	return i.callFunction2(i.callbackCaller(), f, a0, a1, env, discard)
}

// CallValues3 invokes a three-argument interpreted callback without building an
// argument slice.
func (f *Function) CallValues3(a0, a1, a2 Value, env []Value, discard bool) Value {
	i := f.Interp
	defer unwrapCallbackPanic()
	return i.callFunction3(i.callbackCaller(), f, a0, a1, a2, env, discard)
}

// CallValues4 invokes a four-argument interpreted callback without building an
// argument slice.
func (f *Function) CallValues4(a0, a1, a2, a3 Value, env []Value, discard bool) Value {
	i := f.Interp
	defer unwrapCallbackPanic()
	return i.callFunction4(i.callbackCaller(), f, a0, a1, a2, a3, env, discard)
}

func unwrapCallbackPanic() {
	if p := recover(); p != nil {
		if reported, ok := p.(reportedPanic); ok {
			panic(reported.err)
		}
		panic(p)
	}
}

func (f *Function) CallReflect(typ reflect.Type, args []reflect.Value, env []Value) []reflect.Value {
	defer unwrapCallbackPanic()
	i := f.Interp
	caller := i.callbackCaller()
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	for j, v := range args {
		fr.Stack[f.Results+j] = v.Interface()
	}
	copy(fr.Stack[f.Results+f.Args:], env)
	if f.Dispatch != nil {
		f.RunDispatch(fr)
	} else {
		f.Run(fr)
	}
	var out []reflect.Value
	if f.Results != 0 {
		out = make([]reflect.Value, f.Results)
		for j, v := range fr.Stack[:f.Results] {
			if fr.PC != obj.InvalidPC || v == nil {
				out[j] = reflect.Zero(typ.Out(j))
			} else {
				out[j] = reflect.ValueOf(v)
			}
		}
	}
	f.DeleteFrame(caller, fr)
	return out
}

// CanRunShortLeaf reports whether a stack call can use its caller's exit poll.
func (fn *Function) CanRunShortLeaf() bool {
	return fn.ShortLeaf && fn.CanRunDirect()
}

// CanRunDirect reports whether the stack binder can execute this function's
// instruction stream directly from a specialized caller.
func (fn *Function) CanRunDirect() bool {
	return fn.RunMode == RunNormal && fn.Dispatch == nil
}

func (fn *Function) Call(caller *Frame, result Register, args, dests []Register, env []Value) {
	if caller != nil && caller.DeferID != 0 {
		defer fn.Interp.trackDeferFrame(caller)
	}
	fr := fn.AllocFrameFromCaller(caller)
	for j, src := range args {
		fr.Stack[fn.Results+j] = caller.Get(src)
	}
	if env != nil {
		copy(fr.Stack[fn.Results+fn.Args:], env)
	}
	if fn.Dispatch != nil {
		fn.RunDispatch(fr)
	} else {
		fn.Run(fr)
	}
	if fr.PC == obj.InvalidPC && (dests != nil || result >= 0) {
		copyResults(caller, fr, result, dests)
	}
	fn.DeleteFrameToCaller(caller, fr)
}

// Closure pairs a resolved function with the values captured by its body.
type Closure struct {
	Function *Function
	Env      []Value
}

// copyResults copies callee results into caller registers. A nil destination
// list preserves the compact single-result and Tuple conventions.
func copyResults(caller, callee *Frame, result Register, dests []Register) {
	if caller == nil || callee == nil {
		return
	}
	if dests != nil {
		for i, dst := range dests {
			if dst >= 0 && i < len(callee.Stack) {
				caller.Stack[dst] = callee.Stack[i]
			}
		}
		return
	}
	switch callee.Function.Results {
	case 0:
	case 1:
		caller.Stack[result] = callee.Stack[0]
	default:
		caller.Stack[result] = callee.resultTuple()
	}
}

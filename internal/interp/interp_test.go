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
	"errors"
	"go/token"
	"reflect"
	"runtime"
	"testing"

	_ "github.com/goplus/ixgo/backend/runtime/directfunc"
	"github.com/goplus/ixgo/internal/directfunc"
)

func TestHostCallersPerInterpreter(t *testing.T) {
	a, b := New(Config{}), New(Config{})
	frame := func(i *Interp) *Frame {
		return i.ReserveFunction(0, 0, 0, 0).AllocFrame(nil)
	}
	outer, inner, other := frame(a), frame(a), frame(b)
	type binding = func(*Frame) *Frame
	typ := reflect.TypeFor[func() *Frame]()
	identity := reflect.ValueOf(binding(func(fr *Frame) *Frame { return fr }))
	callA := a.MakeHostFunction(identity, typ).Interface().(func() *Frame)
	callB := b.MakeHostFunction(identity, typ).Interface().(func() *Frame)
	call := func(i *Interp, fr *Frame, fn func()) {
		i.callExternal(fr, reflect.ValueOf(fn), nil, nil, false)
	}
	check := func(fn func() *Frame, want *Frame) {
		t.Helper()
		if got := fn(); got != want {
			t.Fatalf("caller = %p, want %p", got, want)
		}
	}
	panicValue := new(int)
	call(a, outer, func() {
		check(callA, outer)
		call(b, other, func() {
			check(callA, outer)
			check(callB, other)
		})
		func() {
			defer func() {
				if got := recover(); got != panicValue {
					t.Fatalf("panic = %v, want %v", got, panicValue)
				}
			}()
			call(a, inner, func() {
				check(callA, inner)
				panic(panicValue)
			})
		}()
		check(callA, outer)
	})
	call(b, other, func() {
		defer func() {
			if got := recover(); got != "ixgo: frame-aware host function called without an active caller in its interpreter" {
				t.Fatalf("call without owning interpreter's frame: panic = %v", got)
			}
		}()
		callA()
	})
}

func TestCallReusesChildAndWritesResults(t *testing.T) {
	i := New(Config{})
	parent := i.ReserveFunction(0, 0, 0, 4)
	parent.ChildFrame = 3
	fn := i.ReserveFunction(2, 1, 0, 4)
	fn.cached.Store(1)
	var first *Frame
	fn.Instructions = []Instruction{func(fr *Frame) {
		if first == nil {
			first = fr
		} else if first != fr {
			t.Fatal("child frame was not reused")
		}
		if fr.Get(3) != nil || fr.Caller.Stack[parent.ChildFrame] != nil {
			t.Fatal("child was not reset or removed from the caller cache")
		}
		fr.Set(3, new(int))
		fr.Set(0, fr.Get(2))
		fr.Set(1, fr.Get(2).(int)+1)
		RunReturn0(fr)
	}}
	caller := parent.NewFrame()
	for _, n := range []int{41, 42} {
		caller.Set(0, n)
		fn.Call(caller, -1, []Register{0}, []Register{1, 2}, nil)
		if caller.Get(1) != n || caller.Get(2) != n+1 || caller.Get(3) != first || caller.Callee != nil {
			t.Fatalf("invalid results or child ownership: %v", caller.Stack)
		}
	}
}

func TestResetKeepsNestedSpareUntilRelease(t *testing.T) {
	i := New(Config{})
	fn := i.ReserveFunction(0, 0, 0, 3)
	fn.ChildFrame = 1
	fn.CacheRegs = []Register{fn.ChildFrame}
	fn.Stack[2] = 42
	fn.cached.Store(1)

	parent := fn.NewFrame()
	child := fn.AllocFrameFromCaller(parent)
	grandchild := fn.AllocFrameFromCaller(child)
	fn.DeleteFrameToCaller(child, grandchild)
	child.Set(0, new(int))
	child.Set(2, nil)
	fn.DeleteFrameToCaller(parent, child)

	if got := fn.AllocFrameFromCaller(parent); got != child {
		t.Fatal("child frame was not reused")
	}
	if child.Get(0) != nil || child.Get(2) != 42 {
		t.Fatal("reset did not restore registers around the spare")
	}
	if got := fn.AllocFrameFromCaller(child); got != grandchild {
		t.Fatal("nested spare was not reused")
	}
	fn.DeleteFrameToCaller(child, grandchild)
	child.Release()
	if child.Get(fn.ChildFrame) != nil {
		t.Fatal("explicit release kept the spare")
	}
}

func TestExternalCallbackUsesDeferFrameOrRoot(t *testing.T) {
	i := New(Config{})
	caller := i.ReserveFunction(0, 0, 0, 2).NewFrame()
	fn := i.ReserveFunction(0, 0, 0, 0)
	var parent *Frame
	fn.Instructions = []Instruction{func(fr *Frame) {
		parent = fr.Caller
		RunReturn0(fr)
	}}
	callback := fn.MakeFunction(reflect.TypeFor[func()](), nil).Interface().(func())
	var explicit *Frame
	general := reflect.ValueOf(func(fr *Frame) { explicit = fr; callback() })
	one := reflect.ValueOf(func(n int) int { callback(); return n + 1 })
	caller.Set(0, 41)
	check := func(deferred bool) {
		t.Helper()
		for _, run := range []func(){func() { i.callExternal(caller, general, nil, nil, true) }, func() { caller.Set(1, caller.CallExternalOne(one, reflect.ValueOf(caller.Get(0)))) }} {
			parent = nil
			run()
			if deferred && parent != caller || !deferred && (parent == nil || parent.Function != nil) {
				t.Fatalf("callback parent = %p, caller = %p, deferred = %v", parent, caller, deferred)
			}
		}
		if explicit != caller || caller.Get(1) != 42 {
			t.Fatal("explicit frame or reflected result was lost")
		}
	}
	check(false)
	func() {
		defer i.enterDefer(caller)()
		check(true)
	}()
	check(false)
}

func TestResetFrameWithStackCleanup(t *testing.T) {
	i := New(Config{})
	fn := i.ReserveFunction(0, 0, 0, 2)
	fn.ClearRegs = []RegRange{{Start: 1, End: 2}}
	fr := fn.NewFrame()
	fr.Stack[0], fr.Stack[1] = 42, new(int)
	fr.Caller = rootFrame()
	fn.ResetFrame(fr)
	if fr.Stack[0] != 42 || fr.Stack[1] != nil || fr.Caller != nil {
		t.Fatal("selective cleanup lost a scalar or retained a reference")
	}
	fn.ClearRegs = nil
	fn.FrameCacheSafe = true
	fn.ResetFrame(fr)
	if fr.Stack[0] != 42 {
		t.Fatal("cache-safe cleanup reset a scalar")
	}
}

func TestInterpExitAndRestart(t *testing.T) {
	i := New(Config{})
	init := i.ReserveFunction(0, 0, 0, 0)
	init.Instructions = []Instruction{RunReturn0}
	i.BindEntry("init", init)

	main := i.ReserveFunction(0, 0, 0, 0)
	calls := 0
	main.Instructions = []Instruction{
		func(*Frame) { calls++; i.Exit(7) },
		func(*Frame) { t.Fatal("executed instruction after Exit") },
	}
	i.BindEntry("main", main)
	for _, want := range []int{1, 1, 2} {
		if want == 2 {
			if err := i.RunInit(); err != nil {
				t.Fatal(err)
			}
		}
		if code, err := i.RunMain(); code != 7 || err != nil || calls != want {
			t.Fatalf("RunMain = %d, %v, calls = %d; want 7, nil, %d", code, err, calls, want)
		}
	}
}

func TestProgramGoexit(t *testing.T) {
	for _, worker := range []string{"none", "exit"} {
		t.Run(worker, func(t *testing.T) {
			i := New(Config{})
			main := i.ReserveFunction(0, 0, 0, 0)
			check := i.ReserveFunction(0, 0, 0, 0)
			deferRan := false
			release := make(chan struct{})
			check.Instructions = []Instruction{func(fr *Frame) {
				deferRan = true
				close(release)
				if v := fr.Recover(); v != nil {
					t.Errorf("recover = %v", v)
				}
			}, RunReturn0}
			main.RunMode |= RunRecovery
			main.Recover = []Instruction{func(*Frame) { t.Error("Goexit resumed recovery block") }}
			main.Instructions = []Instruction{func(fr *Frame) {
				fr.PushDefer(&Defer{Fn: check})
				if worker != "none" {
					fr.Go(func() {
						if worker == "exit" {
							<-release
							i.Exit(19)
						}
					}, nil)
				}
				fr.Goexit()
			}, func(*Frame) { t.Error("execution continued after Goexit") }}
			i.BindEntry("main", main)
			code, err := i.RunMain()
			if worker == "exit" {
				if err != nil || code != 19 {
					t.Fatalf("RunMain() = %d, %v", code, err)
				}
			} else if code != 2 || !errors.Is(err, ErrGoexitDeadlock) {
				t.Fatalf("RunMain() = %d, %v", code, err)
			}
			if !deferRan {
				t.Fatal("Goexit skipped defer")
			}
		})
	}
}

func TestWorkerGoexit(t *testing.T) {
	i := New(Config{})
	fn := i.ReserveFunction(0, 0, 0, 0)
	worker := &Frame{Function: fn}
	done := make(chan struct{})
	worker.Go(func() {
		defer close(done)
		worker.Goexit()
		t.Error("worker continued after Goexit")
	}, nil)
	<-done
	for i.goroutines.Load() != 0 {
		runtime.Gosched()
	}
	if i.goexited.Load() || i.Exited() {
		t.Fatal("worker Goexit changed main exit state")
	}
}

func TestExecutionTrackerClosedUpdate(t *testing.T) {
	var callbacks int
	tracker := NewExecutionTracker(func(ExecutionPosition) { callbacks++ })
	tracker.Close()

	tracker.mu.Lock()
	event := tracker.updateLocked(1, token.Position{Filename: "closed.go", Line: 1})
	tracker.mu.Unlock()
	tracker.notify(event)
	if event.Sequence != 0 || callbacks != 0 {
		t.Fatalf("closed tracker accepted update: event=%v callbacks=%d", event, callbacks)
	}
}

func TestResetFrameReusesLocalObject(t *testing.T) {
	i := New(Config{})
	fn := i.ReserveFunction(0, 0, 0, 2)
	fn.ClearRegs = []RegRange{{Start: 1, End: 2}}
	fn.LocalRefs = []Register{0}
	fr := fn.NewFrame()
	local := &struct{ Ref *int }{Ref: new(int)}
	fr.Stack[0], fr.Stack[1] = local, local.Ref
	fn.ResetFrame(fr)
	if fr.Stack[0] != local || local.Ref != nil || fr.Stack[1] != nil {
		t.Fatal("frame reset did not retain the local object and clear its references")
	}
}

func TestLookupFunctionValueNilMakeFunc(t *testing.T) {
	i := New(Config{})
	typ := reflect.TypeFor[func(int) int]()
	fn := reflect.MakeFunc(typ, nil)
	if _, _, ok := i.LookupFunctionValue(fn.Interface()); ok {
		t.Fatal("recognized a nil MakeFunc wrapper as an interpreted function")
	}
}

func TestDynamicFunctionOwnership(t *testing.T) {
	i, other, disabled := New(Config{}), New(Config{}), New(Config{DisableDynamicFuncCallAnalysis: true})
	typ := reflect.TypeFor[func(int) int]()
	fn := i.ReserveFunction(1, 1, 1, 3)
	fn.Instructions = []Instruction{func(fr *Frame) {
		fr.Stack[0] = fr.Stack[1].(int) + fr.Stack[2].(int)
		RunReturn0(fr)
	}}
	v := fn.MakeFunction(typ, []Value{2})
	for _, tc := range []struct {
		runtime *Interp
		target  Value
	}{
		{i, v}, {i, v.Interface()}, {other, v.Interface()}, {disabled, v.Interface()},
		{i, func(n int) int { return n + 2 }},
	} {
		caller := tc.runtime.ReserveFunction(0, 0, 0, 2).NewFrame()
		caller.Stack[0] = 40
		caller.CallDynamic(tc.target, 1, []Register{0}, nil)
		if caller.Stack[1] != 42 {
			t.Fatalf("dynamic result = %v; want 42", caller.Stack[1])
		}
		if tc.runtime == disabled && tc.runtime.makeFuncs.Load(v) != nil {
			t.Fatal("disabled dynamic analysis retained callback state")
		}
	}
	if c := i.interpretedFunction(v.Interface(), v); (c != nil) != directfunc.Supported {
		t.Fatalf("local function recognition = %v", c != nil)
	}
	if c := other.interpretedFunction(v.Interface(), v); c != nil {
		t.Fatal("recognized a function owned by a different interpreter")
	}
	disabledFn := disabled.ReserveFunction(1, 1, 0, 2)
	foreign := disabledFn.MakeFunction(typ, nil)
	if disabled.makeFuncs.Load(foreign) != nil {
		t.Fatal("disabled dynamic analysis retained callback state")
	}
	if c := disabled.interpretedFunction(foreign.Interface(), foreign); c != nil {
		t.Fatal("disabled dynamic analysis recognized a local function")
	}
}

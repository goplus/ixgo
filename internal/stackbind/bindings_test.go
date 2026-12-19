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

package stackbind

import (
	"bytes"
	"errors"
	"go/token"
	"io"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
)

func TestDeferCaptureAndNamedReturn(t *testing.T) {
	i := interp.New(interp.Config{CallForPool: 1})
	var calls []int
	f := i.ReserveFunction(1, 0, 0, 4)
	yield := i.ReserveFunction(0, 3, 0, 3)
	// The yield captures a boxed token, as range-over-func lowering can do.
	type deferToken unsafe.Pointer
	yield.Instructions = []interp.Instruction{
		bindOuterDefer(0, func(n int, r *int) { calls = append(calls, n); *r += n }, []interp.Register{1, 2}),
		interp.RunReturn0,
	}
	f.Instructions = []interp.Instruction{
		func(fr *interp.Frame) { fr.Set(1, 2); fr.Set(2, new(int)) },
		bindDefer(func(n int, r *int) { calls = append(calls, n); *r += n }, []interp.Register{1, 2}),
		bindDeferStackPointer(3, reflect.TypeFor[unsafe.Pointer]()),
		func(fr *interp.Frame) {
			fr.Set(1, 7)
			fr.Set(3, deferToken(fr.Get(3).(unsafe.Pointer)))
		},
		bindStaticCall(yield, -1, []interp.Register{3, 1, 2}, nil),
		func(fr *interp.Frame) { fr.Set(1, 99) },
		bindDeferredReturn(interp.RunReturn0, []interp.Register{2}),
	}
	i.BindEntry("f", f)
	for range 3 {
		calls = nil
		if got, err := i.RunFunc("f"); got != 9 || err != nil || !reflect.DeepEqual(calls, []int{7, 2}) {
			t.Fatalf("f() = %v, %v; defers = %v", got, err, calls)
		}
	}
}

func TestRecoverDirectAndIndirect(t *testing.T) {
	for _, tc := range []struct {
		name string
		val  any
	}{
		{"value", new(int)},
		{"nil", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := interp.New(interp.Config{})
			helper := i.ReserveFunction(1, 0, 0, 1)
			helper.Instructions = []interp.Instruction{bindRecover(0), interp.RunReturn0}
			deferred := i.ReserveFunction(0, 0, 1, 3)
			deferred.Instructions = []interp.Instruction{
				bindStaticCall(helper, 1, nil, nil),
				bindRecover(2),
				func(fr *interp.Frame) {
					if indirect, got := fr.Get(1), fr.Get(2); indirect != nil || got != tc.val {
						t.Errorf("recover via helper = %v, directly = %v; want nil, %v", indirect, got, tc.val)
					}
					*fr.Get(0).(*bool) = true
				},
				interp.RunReturn0,
			}
			f := i.ReserveFunction(1, 1, 0, 3)
			f.RunMode = interp.RunAuto
			f.Recover = []interp.Instruction{func(fr *interp.Frame) { fr.Set(0, *fr.Get(2).(*bool)) }, interp.RunReturn0}
			f.Instructions = []interp.Instruction{
				func(fr *interp.Frame) { fr.Set(2, new(bool)) },
				(capturedCall{Closure: deferred, Bindings: []interp.Register{2}}).bind(-1),
				bindDefer(interp.DeferredBuiltin(deferredRecover), nil),
				bindPanic(1),
			}
			i.BindEntry("f", f)
			if got, err := i.RunFunc("f", tc.val); got != true || err != nil {
				t.Fatalf("f() = %v, %v; want true, nil", got, err)
			}
		})
	}
}

func TestReplacementPanic(t *testing.T) {
	i := interp.New(interp.Config{})
	var first, second any
	reader := func(out *any) *interp.Function {
		f := i.ReserveFunction(0, 0, 0, 1)
		f.Instructions = []interp.Instruction{bindRecover(0), func(fr *interp.Frame) { *out = fr.Get(0) }, interp.RunReturn0}
		return f
	}
	f := i.ReserveFunction(0, 2, 0, 2)
	f.RunMode |= interp.RunRecovery
	f.Recover = []interp.Instruction{interp.RunReturn0}
	f.Instructions = []interp.Instruction{
		bindDefer(reader(&second), nil),
		bindDefer(reader(&first), nil),
		bindDefer(bindCapturedBuiltin(nil, "panic", nil), []interp.Register{1}),
		bindPanic(0),
	}
	i.BindEntry("f", f)
	if _, err := i.RunFunc("f", "original", "replacement"); err != nil || first != "replacement" || second != nil {
		t.Fatalf("panic = %v; defer recover results = %v, %v", err, first, second)
	}
}

func TestHostCallAndCallbackDeferContext(t *testing.T) {
	i := interp.New(interp.Config{})
	callback := i.ReserveFunction(1, 0, 0, 1)
	callback.Instructions = []interp.Instruction{bindRecover(0), interp.RunReturn0}
	goCallback := callback.MakeFunction(reflect.TypeFor[func() any](), nil).Interface().(func() any)
	if got := goCallback(); got != nil {
		t.Fatalf("callback outside defer recovered %v", got)
	}
	var gotPanic any
	f := i.ReserveFunction(2, 1, 0, 4)
	f.RunMode |= interp.RunRecovery
	f.Recover = []interp.Instruction{interp.RunReturn0}
	f.Instructions = []interp.Instruction{
		BindExternal(reflect.ValueOf(func(fr *interp.Frame, args ...int) (int, int, bool) {
			return fr.Get(2).(int), -1, args == nil
		}), -1, []interp.Register{3}, []interp.Register{0, -1, 1}),
		bindDefer(func() { gotPanic = goCallback() }, nil),
		bindPanic(2),
	}
	i.BindEntry("f", f)
	if got, err := i.RunFunc("f", 42); err != nil || !reflect.DeepEqual(got, interp.Tuple{42, true}) || gotPanic != 42 {
		t.Fatalf("f() = %v, %v; callback recovered %v", got, err, gotPanic)
	}
	if got := goCallback(); got != nil {
		t.Fatalf("callback after defer recovered %v", got)
	}
}

func TestGoexitRunsRemainingDefers(t *testing.T) {
	i := interp.New(interp.Config{})
	f := i.ReserveFunction(0, 0, 0, 0)
	f.RunMode |= interp.RunRecovery
	f.Recover = []interp.Instruction{func(*interp.Frame) { t.Error("Goexit entered recover block") }}
	calls := 0
	f.Instructions = []interp.Instruction{
		bindDefer(func() { calls++ }, nil),
		bindDefer(runtime.Goexit, nil),
		interp.RunDefers,
		interp.RunReturn0,
	}
	i.BindEntry("f", f)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = i.RunFunc("f")
		t.Error("RunFunc returned after Goexit")
	}()
	<-done
	if calls != 1 {
		t.Fatalf("ran %d defers after Goexit, want 1", calls)
	}
}

type deferRecorder struct{ calls *[]int }

func (r deferRecorder) Record(n int) { *r.calls = append(*r.calls, n) }

func TestDeferredMethodAndBuiltinCapture(t *testing.T) {
	i := interp.New(interp.Config{})
	var calls []int
	m := map[any]int{nil: 1, "keep": 2}
	f := i.ReserveFunction(0, 0, 0, 4)
	f.Instructions = []interp.Instruction{
		func(fr *interp.Frame) { fr.Set(0, deferRecorder{&calls}); fr.Set(1, 42); fr.Set(2, m) },
		(capturedCall{Receiver: 0, Method: "Record", Args: []interp.Register{1}}).bind(-1),
		bindDefer(bindCapturedBuiltin(nil, "delete", nil), []interp.Register{2, 3}),
		func(fr *interp.Frame) {
			if m[nil] != 1 || len(calls) != 0 {
				t.Error("deferred call ran during registration")
			}
			fr.Set(0, nil)
			fr.Set(1, 99)
			fr.Set(3, "keep")
		},
		interp.RunDefers,
		interp.RunReturn0,
	}
	i.BindEntry("f", f)
	if _, err := i.RunFunc("f"); err != nil || !reflect.DeepEqual(calls, []int{42}) || !reflect.DeepEqual(m, map[any]int{"keep": 2}) {
		t.Fatalf("f() error = %v; calls = %v, map = %v", err, calls, m)
	}
}

func TestAbortRunsDefersWithoutPanic(t *testing.T) {
	i := interp.New(interp.Config{})
	f := i.ReserveFunction(0, 0, 0, 0)
	f.RunMode |= interp.RunRecovery
	f.Recover = []interp.Instruction{func(*interp.Frame) { t.Error("abort entered recover block") }}
	ran := false
	f.Instructions = []interp.Instruction{
		bindDefer(func() { ran = true }, nil),
		func(*interp.Frame) { i.Abort() },
		func(*interp.Frame) { t.Error("execution continued after Abort") },
	}
	i.BindEntry("f", f)
	if _, err := i.RunFunc("f"); err != nil || !ran {
		t.Fatalf("f() error = %v; ran defer = %v", err, ran)
	}
}

type builtinSource struct{}

func (builtinSource) String() string { return "builtin call" }
func (builtinSource) Pos() token.Pos { return 7 }

func TestBuiltinOutput(t *testing.T) {
	var out bytes.Buffer
	cfg := interp.Config{Output: &out, EnablePrintAny: true}
	i := interp.New(cfg)
	cfg.Output = io.Discard // The interpreter owns a copy of the configuration.
	f := i.ReserveFunction(0, 1, 0, 2)
	f.Instructions = []interp.Instruction{
		bindDefer(bindCapturedBuiltin(nil, "println", nil), []interp.Register{0}),
		func(fr *interp.Frame) { fr.Set(0, [1]int{2}) },
		bindBuiltin(nil, "println", -1, []interp.Register{0, 1}, []bool{false, true}),
		bindBuiltin(nil, "println", -1, nil, nil),
		interp.RunDefers,
		interp.RunReturn0,
	}
	i.BindEntry("print", f)
	if _, err := i.RunFunc("print", "captured"); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "[2] (0x0,0x0)\n\ncaptured\n"; got != want {
		t.Fatalf("output = %q; want %q", got, want)
	}
}

func TestBuiltinPanicDiagnostics(t *testing.T) {
	for _, name := range []string{"panic", "deferred panic", "Slice", "host panic"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			replacement := errors.New("replacement")
			i := interp.New(interp.Config{PanicFunc: func(fr *interp.Frame, source interp.Source, err error) error {
				calls++
				if fr == nil || fr.Function == nil || fr.Function.Metadata.Name != name {
					t.Errorf("missing panicking frame: %v", fr)
				}
				if name == "host panic" {
					if source != nil || err.Error() != "host" {
						t.Errorf("host panic diagnostic = %v, %v", source, err)
					}
				} else if source == nil || source.Pos() != 7 {
					t.Errorf("missing builtin source: %v", source)
				}
				return replacement
			}})
			f := i.ReserveFunction(0, 0, 0, 3)
			f.Metadata.Name = name
			source := builtinSource{}
			switch name {
			case "panic":
				f.Instructions = []interp.Instruction{bindBuiltin(source, "panic", -1, []interp.Register{0}, nil)}
			case "deferred panic":
				f.Instructions = []interp.Instruction{
					bindDefer(bindCapturedBuiltin(source, "panic", nil), []interp.Register{0}),
					interp.RunDefers,
				}
			case "Slice":
				f.Stack[0], f.Stack[1] = (*int)(nil), 1
				f.Instructions = []interp.Instruction{bindBuiltin(source, "Slice", 2, []interp.Register{0, 1}, nil)}
			case "host panic":
				f.Instructions = []interp.Instruction{BindExternal(reflect.ValueOf(func() { panic("host") }), -1, nil, nil)}
			}
			f.Instructions = append(f.Instructions, interp.RunReturn0)
			i.BindEntry("test", f)
			if _, err := i.RunFunc("test"); err != replacement || calls != 1 {
				t.Fatalf("RunFunc error = %v, hook calls = %d; want replacement and one call", err, calls)
			}
		})
	}
}

func TestExecutionTrackerInternalUnwind(t *testing.T) {
	var events []interp.ExecutionPosition
	tracker := interp.NewExecutionTracker(func(e interp.ExecutionPosition) { events = append(events, e) },
		interp.ExecutionOptions{TrackStack: true, Filter: func(pos token.Position) bool { return pos.Line != 3 }})
	defer tracker.Close()
	i := interp.New(interp.Config{ExecutionTracker: tracker})
	position := func(line int) interp.Instruction {
		return bindPosition(tracker, token.Position{Filename: "test.go", Line: line})
	}
	if position(3) != nil {
		t.Fatal("tracker bound filtered position")
	}
	d := i.ReserveFunction(0, 0, 0, 0)
	d.RunMode = interp.RunAuto
	d.Instructions = []interp.Instruction{position(2), bindBuiltin(nil, "recover", -1, nil, nil), interp.RunReturn0}
	f := i.ReserveFunction(0, 1, 0, 1)
	f.RunMode = interp.RunAuto
	f.Recover = []interp.Instruction{position(4), interp.RunReturn0}
	f.Instructions = []interp.Instruction{position(1), bindDefer(d, nil), bindPanic(0)}
	i.BindEntry("f", f)
	for range 3 {
		events = nil
		if _, err := i.RunFunc("f", "panic"); err != nil {
			t.Fatal(err)
		}
		var lines []int
		for _, e := range events {
			lines = append(lines, e.Position.Line)
		}
		if !reflect.DeepEqual(lines, []int{1, 2, 1, 4, 0}) || !events[4].Clear || len(events[1].Stack) != 2 {
			t.Fatalf("unexpected tracking events: %v", events)
		}
	}
	tracker.Close()
	events = nil
	if _, err := i.RunFunc("f", "panic after closing tracker"); err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("closed tracker published events: %v", events)
	}
}

func TestBuiltinStackOperands(t *testing.T) {
	type signed int8
	i := interp.New(interp.Config{})
	f := i.ReserveFunction(3, 3, 0, 7)
	f.Instructions = []interp.Instruction{
		bindBuiltin(nil, "append", 6, []interp.Register{3, 4}, nil),
		bindBuiltin(nil, "len", 0, []interp.Register{6}, nil),
		bindBuiltin(nil, "copy", -1, []interp.Register{3, 4}, nil),
		bindBuiltin(nil, "SliceData", 1, []interp.Register{6}, nil),
		bindBuiltin(nil, "min", 2, []interp.Register{5, 5}, nil),
		interp.RunReturn0,
	}
	i.BindEntry("f", f)
	dst := []byte{0}
	got, err := i.RunFunc("f", dst, "ok", signed(-8))
	result, ok := got.(interp.Tuple)
	if err != nil || !ok || result[0] != 3 || *result[1].(*byte) != 0 || result[2] != signed(-8) || dst[0] != 'o' {
		t.Fatalf("f() = %#v, %v; dst = %q", got, err, dst)
	}
}

func bindDefer(target value, args []register) interp.Instruction {
	return (capturedCall{Target: target, Args: args}).bind(-1)
}

func bindOuterDefer(owner register, target value, args []register) interp.Instruction {
	return (capturedCall{Target: target, Args: args}).bind(owner)
}

func bindPanic(arg register) interp.Instruction { return bindPanicAt(arg, nil) }

func TestBoundExternalOneRestoresCaller(t *testing.T) {
	i := interp.New(interp.Config{})
	outer := i.ReserveFunction(0, 0, 0, 0).NewFrame()
	inner := i.ReserveFunction(0, 0, 0, 2).NewFrame()
	identity := reflect.ValueOf(func(fr *frame) *frame { return fr })
	caller := i.MakeHostFunction(identity, reflect.TypeFor[func() *frame]()).Interface().(func() *frame)
	fail := false
	bound := BindExternal(reflect.ValueOf(func(p *int) int {
		if caller() != inner {
			t.Fatal("bound call did not publish its frame")
		}
		if fail {
			panic("host panic")
		}
		if p == nil {
			return 42
		}
		return *p
	}), 1, []register{0}, nil)
	outer.CallExternal(reflect.ValueOf(func() {
		bound(inner)
		if inner.Stack[1] != 42 || caller() != outer {
			t.Fatal("wrong result or caller after return")
		}
		fail = true
		func() {
			defer func() {
				if recover() != "host panic" {
					t.Fatal("host panic did not propagate")
				}
			}()
			bound(inner)
		}()
		if caller() != outer {
			t.Fatal("caller was not restored after panic")
		}
	}), nil, false)
}

func TestCallOneArgWithoutCallerCache(t *testing.T) {
	i := interp.New(interp.Config{})
	caller := i.ReserveFunction(0, 0, 0, 2).NewFrame()
	fn := i.ReserveFunction(1, 1, 0, 3)
	fn.DeleteFrame(nil, fn.AllocFrame(nil))
	fn.ShortLeaf = true
	fn.Instructions = []interp.Instruction{func(fr *frame) {
		if fr.Caller != caller || caller.Callee != fr || fr.Stack[2] != nil {
			t.Fatal("invalid caller linkage or stale child frame")
		}
		fr.Stack[2] = new(int)
		fr.Stack[0] = fr.Stack[1].(int) + 1
		interp.RunReturn0(fr)
	}}
	call := bindOneArg(fn, 0, 1, true)
	for _, v := range []int{40, 41} {
		caller.Stack[0] = v
		call(caller)
		if caller.Stack[1] != v+1 || caller.Callee != nil {
			t.Fatal("invalid result or callee linkage")
		}
	}
}

func TestCallerDispatchSkipsShortLeafAfterAbort(t *testing.T) {
	for _, poolOnly := range []bool{true, false} {
		i := interp.New(interp.Config{})
		caller := i.ReserveFunction(0, 0, 0, 3)
		if !poolOnly {
			caller.ChildFrame = 2
		}
		fn := i.ReserveFunction(1, 1, 0, 2)
		fn.ShortLeaf = true
		fn.Instructions = []interp.Instruction{func(*frame) { t.Fatal("leaf ran after Abort") }}
		caller.Instructions = []interp.Instruction{
			func(*frame) { i.Abort() },
			bindOneArg(fn, 0, 1, poolOnly),
			interp.RunReturn0,
		}
		fr := caller.NewFrame()
		caller.Run(fr)
		if fr.PC != 1 || fr.Callee != nil || fr.Stack[1] != nil {
			t.Fatalf("caller continued after Abort: PC = %d", fr.PC)
		}
	}
}

func TestBindTwoArgTwoResult(t *testing.T) {
	i := interp.New(interp.Config{})
	parent := i.ReserveFunction(0, 0, 0, 3)
	parent.ChildFrame = 2
	fn := i.ReserveFunction(2, 2, 0, 5)
	fn.ShortLeaf = true
	fn.DeleteFrame(nil, fn.AllocFrame(nil))
	var child *frame
	fn.Instructions = []interp.Instruction{func(fr *frame) {
		if child != nil && fr != child {
			t.Fatal("child frame was not reused")
		}
		child = fr
		if fr.Stack[4] != nil || fr.Caller.Stack[2] != nil || fr.Caller.Callee != fr {
			t.Fatal("invalid child state at entry")
		}
		a, b := fr.Stack[2].(int), fr.Stack[3].(int)
		fr.Stack[0], fr.Stack[1], fr.Stack[4] = a+b, a-b, new(int)
		interp.RunReturn0(fr)
	}}
	// Results overwrite the argument registers only after both inputs are read.
	call := bindTwoArgTwoResult(fn, 0, 1, 1, 0)
	caller := parent.NewFrame()
	for _, a := range []int{4, 7} {
		caller.Stack[0], caller.Stack[1] = a, 3
		call(caller)
		if caller.Stack[0] != a-3 || caller.Stack[1] != a+3 || caller.Stack[2] != child || caller.Callee != nil {
			t.Fatalf("unexpected caller state: %v", caller.Stack)
		}
	}

	parent.Instructions = []interp.Instruction{func(*frame) { i.Abort() }, call, interp.RunReturn0}
	parent.Run(caller)
	if caller.PC != 1 || caller.Stack[0] != 4 || caller.Stack[1] != 10 {
		t.Fatalf("caller continued after Abort: PC=%d stack=%v", caller.PC, caller.Stack)
	}

	// An active defer uses the generic, exit-aware call path.
	fn.Instructions = []interp.Instruction{func(*frame) { t.Fatal("short leaf ran after Abort") }}
	caller.PushDefer(&interp.Defer{Fn: interp.DeferredBuiltin(func(fr *frame, _ []interp.Value) { call(fr) })})
	interp.RunDefers(caller)
	if caller.Stack[0] != 4 || caller.Stack[1] != 10 || caller.Callee != nil {
		t.Fatalf("aborted call changed caller state: %v", caller.Stack)
	}
}

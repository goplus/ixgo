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

package ixgo

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/goplus/ixgo/reg"
	directcalltest "github.com/goplus/ixgo/testdata/direct_call/host"
	"github.com/visualfc/funcval"
)

const (
	testDirectCallPkgPath     = "ixgo.test/direct_call"
	testDirectCallSelector    = "Add"
	testDirectCallExternalKey = testDirectCallPkgPath + ".Add"
	testDirectCallHostPkgPath = "github.com/goplus/ixgo/testdata/direct_call/host"
	testCounterSelector       = "(*Counter).Value"
	testCounterExternalKey    = "(*" + testDirectCallHostPkgPath + ".Counter).Value"
	testValueCounterSelector  = "ValueCounter.Value"
	testValuePointerSelector  = "(*ValueCounter).Value"
	testRecorderSelector      = "(*Recorder).Record"
)

func directCallAdd(a, b int) int {
	return a + b
}

func registerStaticDirectCallPackage(binding DirectCallAdapter) {
	RegisterPackage(&Package{
		Name:          "directcall",
		Path:          testDirectCallPkgPath,
		Interfaces:    map[string]reflect.Type{},
		NamedTypes:    map[string]reflect.Type{},
		AliasTypes:    map[string]reflect.Type{},
		Vars:          map[string]reflect.Value{},
		Funcs:         map[string]reflect.Value{"Add": reflect.ValueOf(directCallAdd)},
		TypedConsts:   map[string]TypedConst{},
		UntypedConsts: map[string]UntypedConst{},
	})
	RegisterDirectCalls(testDirectCallPkgPath, map[string]DirectCallAdapter{
		testDirectCallSelector: binding,
	})
}

func registerHostDirectCalls(bindings map[string]DirectCallAdapter) {
	RegisterPackage(&Package{
		Name:       "host",
		Path:       testDirectCallHostPkgPath,
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"Counter":         reflect.TypeOf(directcalltest.Counter(0)),
			"Reader":          reflect.TypeFor[directcalltest.Reader](),
			"ByteReader":      reflect.TypeFor[directcalltest.ByteReader](),
			"FallbackCounter": reflect.TypeOf(directcalltest.FallbackCounter(0)),
			"Recorder":        reflect.TypeOf(directcalltest.Recorder{}),
			"ValueCounter":    reflect.TypeOf(directcalltest.ValueCounter(0)),
		},
		AliasTypes:    map[string]reflect.Type{},
		Vars:          map[string]reflect.Value{},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]TypedConst{},
		UntypedConsts: map[string]UntypedConst{},
	})
	RegisterDirectCalls(testDirectCallHostPkgPath, bindings)
}

func clearExternalCallOverride(t testing.TB, key string) {
	t.Helper()
	RegisterExternal(key, nil)
	t.Cleanup(func() { RegisterExternal(key, nil) })
}

func TestDirectCallContext(t *testing.T) {
	stack := []any{nil, nil}
	ctx := reg.NewDirectCallContext(&stack, 1, []register{0})
	if got := reg.DirectCallArg[*int](ctx, 0); got != nil {
		t.Fatalf("nil argument = %v; want nil", got)
	}
	ctx.SetResult(42)
	if got := stack[1]; got != 42 {
		t.Fatalf("result = %v; want 42", got)
	}
}

func TestDirectCallGoAndInvokeDeferUseRegularPath(t *testing.T) {
	var directCalls int32
	registerHostDirectCalls(map[string]DirectCallAdapter{
		testRecorderSelector: func(ctx DirectCallContext) {
			atomic.AddInt32(&directCalls, 1)
			(*directcalltest.Recorder).Record(
				reg.DirectCallArg[*directcalltest.Recorder](ctx, 0),
				reg.DirectCallArg[int](ctx, 1),
			)
		},
	})

	const source = `package main

import host "github.com/goplus/ixgo/testdata/direct_call/host"

type recorder interface {
	Record(int)
}

func main() {
	target := host.Recorder{Values: make(chan int, 2)}
	go target.Record(1)
	if got := <-target.Values; got != 1 {
		panic(got)
	}

	var sink recorder = &target
	defer func() {
		if got := <-target.Values; got != 2 {
			panic(got)
		}
	}()
	defer sink.Record(2)
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&directCalls); got != 0 {
		t.Fatalf("go/defer direct adapter calls = %d; want 0", got)
	}
}

func TestContextOverrideSkipsStaticDirectCall(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var directCalls, overrideCalls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		directCalls++
		ctx.SetResult(-1)
	})
	ctx := NewContext(0)
	ctx.RegisterExternal(testDirectCallExternalKey, func(a, b int) int {
		overrideCalls++
		return a + b + 1
	})

	const source = `package main

import directcall "ixgo.test/direct_call"

func main() {
	if got := directcall.Add(20, 22); got != 43 {
		panic(got)
	}
}
`
	if _, err := ctx.RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if directCalls != 0 || overrideCalls != 1 {
		t.Fatalf("calls: direct=%d override=%d; want 0, 1", directCalls, overrideCalls)
	}
}

func TestRegisteredExternalSkipsStaticDirectCall(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var directCalls, overrideCalls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		directCalls++
		ctx.SetResult(-1)
	})
	RegisterExternal(testDirectCallExternalKey, func(a, b int) int {
		overrideCalls++
		return a + b + 1
	})

	const source = `package main

import directcall "ixgo.test/direct_call"

func main() {
	if got := directcall.Add(20, 22); got != 43 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if directCalls != 0 || overrideCalls != 1 {
		t.Fatalf("calls: direct=%d override=%d; want 0, 1", directCalls, overrideCalls)
	}
}

func TestStaticPackageCallUsesDirectCall(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var calls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		calls++
		ctx.SetResult(directCallAdd(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
	})

	const source = `package main

import directcall "ixgo.test/direct_call"

func main() {
	if got := directcall.Add(20, 22); got != 42 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("direct adapter calls = %d; want 1", calls)
	}
}

func TestStaticMethodCallUsesDirectCall(t *testing.T) {
	clearExternalCallOverride(t, testCounterExternalKey)
	var calls int
	registerHostDirectCalls(map[string]DirectCallAdapter{
		testCounterSelector: func(ctx DirectCallContext) {
			calls++
			ctx.SetResult((*directcalltest.Counter).Value(reg.DirectCallArg[*directcalltest.Counter](ctx, 0)))
		},
	})

	const source = `package main

import host "github.com/goplus/ixgo/testdata/direct_call/host"

func main() {
	counter := host.Counter(7)
	if got := counter.Value(); got != 7 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("direct adapter calls = %d; want 1", calls)
	}
}

func TestInvokeUsesDirectCallsAndReflectFallback(t *testing.T) {
	var pointerCalls, valueCalls, valuePointerCalls int
	registerHostDirectCalls(map[string]DirectCallAdapter{
		testCounterSelector: func(ctx DirectCallContext) {
			pointerCalls++
			ctx.SetResult((*directcalltest.Counter).Value(reg.DirectCallArg[*directcalltest.Counter](ctx, 0)))
		},
		testValueCounterSelector: func(ctx DirectCallContext) {
			valueCalls++
			ctx.SetResult(directcalltest.ValueCounter.Value(reg.DirectCallArg[directcalltest.ValueCounter](ctx, 0)))
		},
		testValuePointerSelector: func(ctx DirectCallContext) {
			valuePointerCalls++
			ctx.SetResult((*directcalltest.ValueCounter).Value(reg.DirectCallArg[*directcalltest.ValueCounter](ctx, 0)))
		},
	})

	const source = `package main

import host "github.com/goplus/ixgo/testdata/direct_call/host"

type counter interface {
	Value() int
}

func value(v counter) int {
	return v.Value()
}

func main() {
	pointer := host.Counter(7)
	valueCounter := host.ValueCounter(8)
	valuePointer := host.ValueCounter(10)
	fallback := host.FallbackCounter(9)
	if value(&pointer) != 7 || value(valueCounter) != 8 || value(&valuePointer) != 10 || value(&fallback) != 9 {
		panic("unexpected counter value")
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if pointerCalls != 1 || valueCalls != 1 || valuePointerCalls != 1 {
		t.Fatalf("direct adapter calls = (%d, %d, %d); want (1, 1, 1)", pointerCalls, valueCalls, valuePointerCalls)
	}
}

func TestInvokeUsesRegisteredSelector(t *testing.T) {
	var directCalls int
	registerHostDirectCalls(map[string]DirectCallAdapter{
		testCounterSelector: func(ctx DirectCallContext) {
			directCalls++
			ctx.SetResult(-1)
		},
	})

	const source = `package main

import host "github.com/goplus/ixgo/testdata/direct_call/host"

type counter interface {
	Value() int
}

func value(v counter) int {
	return v.Value()
}

func main() {
	counter := host.Counter(7)
	if got := value(&counter); got != -1 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if directCalls != 1 {
		t.Fatalf("direct adapter calls = %d; want 1", directCalls)
	}
}

func TestStaticDirectCallUsesRegisteredSelector(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var directCalls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		directCalls++
		ctx.SetResult(-1)
	})

	const source = `package main

import directcall "ixgo.test/direct_call"

func main() {
	if got := directcall.Add(20, 22); got != -1 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if directCalls != 1 {
		t.Fatalf("direct adapter calls = %d; want 1", directCalls)
	}
}

func TestStaticDirectCallIgnoresRemovedTargetSignature(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var directCalls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		directCalls++
		ctx.SetResult(-1)
	})

	const source = `package main

import directcall "ixgo.test/direct_call"

func main() {
	if got := directcall.Add(20, 22); got != -1 {
		panic(got)
	}
}
`
	if _, err := NewContext(0).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
	if directCalls != 1 {
		t.Fatalf("direct adapter calls = %d; want 1", directCalls)
	}
}

func TestDirectFuncCompatibilityAPI(t *testing.T) {
	isolateDirectFuncs(t)
	RegisterDirectFunc(reflect.TypeFor[func(int) int](), func(v DirectFuncVal) reflect.Value {
		return reflect.ValueOf(func(n int) int { return v.Call(n).(int) + 1 })
	})
	RegisterDirectFuncFor(func(v DirectFuncVal) func(int) int {
		return func(n int) int { return v.Call(n).(int) + 1 }
	})
}

func TestDirectCallCompatibilityAPI(t *testing.T) {
	var stack = []any{int(41), nil}
	ctx := reg.NewDirectCallContext(&stack, 1, []reg.Register{0})
	var api DirectCallContext = ctx
	if got := DirectCallArg[int](api, 0); got != 41 {
		t.Fatalf("DirectCallArg = %d, want 41", got)
	}
	var adapter DirectCallAdapter = func(c DirectCallContext) {
		c.SetResult(DirectCallArg[int](c, 0) + 1)
	}
	adapter(ctx)
	if got := stack[1]; got != 42 {
		t.Fatalf("SetResult = %v, want 42", got)
	}
}

type exampleFunc struct {
	DirectFuncVal
}

func (c exampleFunc) Int(n int) int {
	return c.Call(n).(int)
}

type checkVoidFunc struct {
	DirectFuncVal
}

func (c checkVoidFunc) call() {
	c.CallDiscard()
}

func TestDirectFuncRegisterAndCall(t *testing.T) {
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func(int) int {
		return exampleFunc{c}.Int
	})

	_, err := RunFile("main.go", `package main
func main() {
	add := func(x int) int { return x + 1 }
	if add(41) != 42 {
		panic(add(41))
	}
}
`, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDirectFuncs(t *testing.T) {
	for _, mode := range []struct {
		name string
		mode Mode
	}{
		{name: "uncached"},
		{name: "cached", mode: EnableCachedReg},
		{name: "dynamic_fallback", mode: EnableCachedReg | DisableDynamicFuncCallAnalysis},
	} {
		t.Run(mode.name, func(t *testing.T) {
			interp := loadDirectFuncs(t, mode.mode, 0)
			left := newDirectFuncs(t, interp, 0)
			right := newDirectFuncs(t, interp, 1)
			increment, even, other := left.increment, left.even, right.even
			if !even() || other() {
				t.Fatal("independent closures lost their initial environment")
			}
			// Retained closures survive frame reuse.
			for i := 0; i < 4; i++ {
				increment()
				if even() || other() {
					t.Fatal("native function changed the wrong closure environment")
				}
				runFunc(t, interp, "InvokeVoid", increment)
				if !runFunc(t, interp, "InvokeBool", even).(bool) {
					t.Fatal("interpreted dynamic function lost its environment")
				}
			}
			nativeCalls := 0
			runFunc(t, interp, "InvokeVoid", func() { nativeCalls++ })
			if nativeCalls != 1 || !runFunc(t, interp, "InvokeBool", func() bool { return true }).(bool) {
				t.Fatal("native function fallback failed")
			}
			otherInterp := loadDirectFuncs(t, mode.mode, 0)
			runFunc(t, otherInterp, "InvokeVoid", increment)
			if runFunc(t, otherInterp, "InvokeBool", even).(bool) || other() {
				t.Fatal("function invoked from another interpreter lost its environment")
			}
			invoke := func(f func()) { f() }
			reentrant := runFunc(t, interp, "Reentrant", invoke, 0).(func() bool)
			if reentrant() || !reentrant() {
				t.Fatal("nested host functions lost their environment")
			}
			if !runFunc(t, interp, "Signatures", invoke, func(f func() bool) bool { return f() }).(bool) {
				t.Fatal("named or unsupported function signature failed")
			}
			fallbacks := runFunc(t, interp, "Fallbacks").([]interface{})
			if !reflect.ValueOf(fallbacks[0]).Call(nil)[0].Bool() {
				t.Fatal("named bool result changed")
			}
			if got := fallbacks[1].(func(int) int)(41); got != 42 {
				t.Fatalf("function with argument = %d; want 42", got)
			}
			if got := fallbacks[2].(func(...int) int)(20, 22); got != 42 {
				t.Fatalf("variadic function = %d; want 42", got)
			}
			if value, ok := fallbacks[3].(func() (int, bool))(); value != 42 || !ok {
				t.Fatalf("multiple function results = (%d, %v); want (42, true)", value, ok)
			}
		})
	}
}

func TestRegisterDirectFuncValidation(t *testing.T) {
	t.Run("nil_type", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFunc(nil, nil)
	})
	t.Run("not_a_function", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFunc(reflect.TypeFor[int](), nil)
	})
	t.Run("nil_function", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFunc(reflect.TypeFor[func() int](), func(DirectFuncVal) reflect.Value {
			return reflect.ValueOf((func() int)(nil))
		})
	})
	t.Run("wrong_result_type", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFunc(reflect.TypeFor[func()](), func(DirectFuncVal) reflect.Value {
			return reflect.ValueOf(func() bool { return false })
		})
	})
	t.Run("make_func", func(t *testing.T) {
		if !directfunc.ValidateUserMaker {
			t.Skip("user maker receiver layout is not validated")
		}
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFuncFor(func(DirectFuncVal) func() {
			return func() {}
		})
	})
	t.Run("missing_funcval", func(t *testing.T) {
		if !directfunc.ValidateUserMaker {
			t.Skip("user maker receiver layout is not validated")
		}
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		reg.RegisterDirectFuncFor(func(DirectFuncVal) func() {
			return missingDirectFuncVal{}.call
		})
	})
	t.Run("reflect_make_func", func(t *testing.T) {
		if !directfunc.ValidateUserMaker {
			t.Skip("user maker receiver layout is not validated")
		}
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		typ := reflect.TypeFor[func()]()
		reg.RegisterDirectFunc(typ, func(DirectFuncVal) reflect.Value {
			return reflect.MakeFunc(typ, func([]reflect.Value) []reflect.Value { return nil })
		})
	})
	t.Run("unregister", func(t *testing.T) {
		isolateDirectFuncs(t)
		reg.RegisterDirectFuncFor(func(c DirectFuncVal) func() int {
			return resultFunc[int]{c}.get
		})
		typ := reflect.TypeFor[func() int]()
		if _, ok := directfunc.Lookup(typ); !ok {
			t.Fatal("expected registration")
		}
		reg.RegisterDirectFunc(typ, nil)
		if _, ok := directfunc.Lookup(typ); ok {
			t.Fatal("expected RegisterDirectFunc nil maker to unregister")
		}
	})
	t.Run("unregister_for", func(t *testing.T) {
		isolateDirectFuncs(t)
		reg.RegisterDirectFuncFor(func(c DirectFuncVal) func() int {
			return resultFunc[int]{c}.get
		})
		reg.RegisterDirectFuncFor[func() int](nil)
		if _, ok := directfunc.Lookup(reflect.TypeFor[func() int]()); ok {
			t.Fatal("expected RegisterDirectFuncFor nil bind to unregister")
		}
	})
}

func TestCheckDirectFuncType(t *testing.T) {
	typ := reflect.TypeFor[func()]()
	t.Run("ok", func(t *testing.T) {
		checkDirectFuncType(typ, func(DirectFuncVal) reflect.Value {
			return reflect.ValueOf(checkVoidFunc{}.call)
		})
	})
	t.Run("invalid", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		checkDirectFuncType(typ, func(DirectFuncVal) reflect.Value {
			return reflect.Value{}
		})
	})
	t.Run("wrong_type", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		checkDirectFuncType(typ, func(DirectFuncVal) reflect.Value {
			return reflect.ValueOf(func() bool { return false })
		})
	})
	t.Run("nil_function", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		checkDirectFuncType(typ, func(DirectFuncVal) reflect.Value {
			return reflect.ValueOf((func())(nil))
		})
	})
}

func TestDirectFuncExternalMakeFunc(t *testing.T) {
	interp := loadDirectFuncs(t, EnableCachedReg, 0)
	calls := 0
	void := reflect.MakeFunc(reflect.TypeFor[func()](), func([]reflect.Value) []reflect.Value {
		calls++
		return nil
	}).Interface()
	boolean := reflect.MakeFunc(reflect.TypeFor[func() bool](), func([]reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(calls%2 == 0)}
	}).Interface()
	for i := 1; i <= 4; i++ {
		runFunc(t, interp, "InvokeVoid", void)
		if got := runFunc(t, interp, "InvokeBool", boolean).(bool); got != (i%2 == 0) {
			t.Fatalf("reflected function result = %v after %d calls", got, i)
		}
	}
	if calls != 4 {
		t.Fatalf("reflected function called %d times; want 4", calls)
	}
}

func TestDirectFuncsConcurrent(t *testing.T) {
	const workers, calls = 8, 100
	interp := loadDirectFuncs(t, EnableCachedReg, 0)
	sets := make([]directFuncSet, workers)
	for worker := range sets {
		sets[worker] = newDirectFuncs(t, interp, worker)
	}
	var wg sync.WaitGroup
	var failed [workers]bool
	for worker, functions := range sets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			increment, even := functions.increment, functions.even
			for call := 0; call < calls; call++ {
				increment()
				if even() != ((worker+call+1)%2 == 0) {
					failed[worker] = true
				}
			}
		}()
	}
	wg.Wait()
	for worker, functions := range sets {
		if got := functions.count(); got != worker+calls || failed[worker] {
			t.Errorf("worker %d: count = %d, incorrect predicate = %v", worker, got, failed[worker])
		}
	}
}

func TestDirectFuncAbort(t *testing.T) {
	for _, function := range []struct {
		name       string
		want, zero []interface{}
	}{
		{name: "Void"},
		{name: "Bool", want: []interface{}{true}, zero: []interface{}{false}},
		{name: "Int", want: []interface{}{42}, zero: []interface{}{0}},
		{name: "Multi", want: []interface{}{42, true}, zero: []interface{}{0, false}},
	} {
		for _, pool := range []struct {
			name      string
			threshold int
		}{
			{name: "pooled", threshold: 0},
			{name: "unpooled", threshold: 1 << 30},
		} {
			for _, state := range []struct {
				name   string
				warmup int
				during bool
			}{
				{name: "cold_before"},
				{name: "hot_before", warmup: 2},
				{name: "cold_during", during: true},
				{name: "hot_during", warmup: 2, during: true},
			} {
				t.Run(function.name+"/"+pool.name+"/"+state.name, func(t *testing.T) {
					interp := loadDirectFuncs(t, EnableCachedReg, pool.threshold)
					hooks, bodies := 0, 0
					abortInside := false
					runFunc(t, interp, "SetHooks", func() {
						hooks++
						if abortInside {
							interp.Abort()
						}
					}, func() { bodies++ })
					fn, ok := interp.GetSymbol(function.name)
					if !ok {
						t.Fatalf("missing function %s", function.name)
					}
					for i := 0; i < state.warmup; i++ {
						checkAbortCall(t, fn, function.want)
					}
					if hooks != state.warmup || bodies != state.warmup {
						t.Fatalf("warmup: hooks = %d, bodies = %d; want %d", hooks, bodies, state.warmup)
					}
					wantHooks := state.warmup
					if state.during {
						abortInside = true
						wantHooks++
					} else {
						interp.Abort()
					}
					for i := 0; i < 3; i++ {
						checkAbortCall(t, fn, function.zero)
						if hooks != wantHooks || bodies != state.warmup {
							t.Fatalf("after abort: hooks = %d, bodies = %d; want %d, %d", hooks, bodies, wantHooks, state.warmup)
						}
					}
				})
			}
		}
	}
}

func TestDirectFuncResults(t *testing.T) {
	interp := loadDirectFuncs(t, EnableCachedReg, 0)
	var retained Tuple
	want := Tuple{42, true}
	abort := false
	runFunc(t, interp, "SetHooks", func() {
		if retained != nil && !reflect.DeepEqual(retained, want) {
			t.Errorf("retained result before Return = %v, want %v", retained, want)
		}
		if abort {
			interp.Abort()
		}
	}, func() {})
	runFunc(t, interp, "Multi")
	retained = runFunc(t, interp, "Multi").(Tuple)
	fn, ok := interp.GetSymbol("Multi")
	if !ok {
		t.Fatal("missing Multi function")
	}
	checkAbortCall(t, fn, []interface{}{42, true})
	abort = true
	checkAbortCall(t, fn, []interface{}{0, false})
	if got := runFunc(t, interp, "Multi"); !reflect.DeepEqual(got, Tuple{nil, nil}) {
		t.Errorf("aborted tuple = %v, want two empty slots", got)
	}
	if !reflect.DeepEqual(retained, want) {
		t.Errorf("retained result after Abort = %v, want %v", retained, want)
	}
}

func BenchmarkDirectFunc(b *testing.B) {
	for _, name := range []string{"void", "bool", "create_void", "create_bool", "create_int", "dynamic_void_128", "dynamic_bool_128", "stop"} {
		b.Run(name, func(b *testing.B) {
			interp := loadDirectFuncs(b, EnableCachedReg, 0)
			sets := newDirectFuncs(b, interp, 0)
			var function interface{} = sets.increment
			switch name {
			case "bool":
				function = sets.even
			case "create_void":
				function = runFunc(b, interp, "CreateAndCallVoid", func(f func()) { f() })
			case "create_bool":
				function = runFunc(b, interp, "CreateAndCallBool", func(f func() bool) bool { return f() })
			case "create_int":
				function = runFunc(b, interp, "CreateAndCallInt", func(f func() int) int { return f() })
			case "dynamic_void_128":
				function = runFunc(b, interp, "DynamicVoid", sets.increment)
			case "dynamic_bool_128":
				function = runFunc(b, interp, "DynamicBool", sets.even)
			case "stop":
				sentinel := new(int)
				function = runFunc(b, interp, "Stop", func() { panic(sentinel) })
			}
			b.ReportAllocs()
			switch function := function.(type) {
			case func() int:
				for b.Loop() {
					function()
				}
			case func() bool:
				for b.Loop() {
					function()
				}
			case func():
				if name == "stop" {
					for b.Loop() {
						catchPanic(function)
					}
				} else {
					for b.Loop() {
						function()
					}
				}
			}
		})
	}
}

type directFuncSet struct {
	increment func()
	even      func() bool
	count     func() int
}

type argFunc struct {
	DirectFuncVal
}

func (c argFunc) Int(n int) {
	c.CallDiscard(n)
}

func (c argFunc) IntRet(n int) int {
	v := c.Call(n)
	if v == nil {
		return 0
	}
	return v.(int)
}

func (c argFunc) IntBool(n int) bool {
	v := c.Call(n)
	return v != nil && v.(bool)
}

type resultFunc[T any] struct {
	DirectFuncVal
}

func (c resultFunc[T]) get() T {
	v := c.Call()
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// missingDirectFuncVal is at least as large as DirectFuncVal so validation can
// decode the receiver without reading past it. It does not embed DirectFuncVal.
type missingDirectFuncVal struct {
	_ [16]uintptr
}

func (missingDirectFuncVal) call() {}

func checkReflectBridges(t *testing.T, fn interface{}, want int) {
	t.Helper()
	if !funcval.IsSupport {
		return
	}
	_, n := funcval.Get(fn)
	if n != want {
		t.Errorf("function %T uses %d reflection bridges; want %d", fn, n, want)
	}
}

func isolateDirectFuncs(t testing.TB) {
	t.Helper()
	t.Cleanup(directfunc.IsolateForTest())
}

func enableDirectFuncResults(t testing.TB) {
	t.Helper()
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func() bool {
		return resultFunc[bool]{c}.get
	})
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func() int {
		return resultFunc[int]{c}.get
	})
}

func loadDirectFuncs(t testing.TB, mode Mode, threshold int) *Interp {
	t.Helper()
	enableDirectFuncResults(t)
	return newDirectFuncInterp(t, mode, threshold)
}

func newDirectFuncInterp(t testing.TB, mode Mode, threshold int) *Interp {
	t.Helper()
	ctx := NewContext(mode | SupportMultipleInterp)
	ctx.SetLeastCallForEnablePool(threshold)
	interp, err := ctx.LoadInterp("directfunc.go", directFuncSource)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(interp.UnsafeRelease)
	return interp
}

func runFunc(t testing.TB, interp *Interp, name string, args ...interface{}) interface{} {
	t.Helper()
	v, err := interp.RunFunc(name, args...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func newDirectFuncs(t testing.TB, interp *Interp, start int) directFuncSet {
	t.Helper()
	v := runFunc(t, interp, "MakeFuncs", start).([]interface{})
	return directFuncSet{v[0].(func()), v[1].(func() bool), v[2].(func() int)}
}

func catchPanic(f func()) (value interface{}) {
	defer func() { value = recover() }()
	f()
	return nil
}

func checkAbortCall(t *testing.T, fn interface{}, want []interface{}) {
	t.Helper()
	var got []interface{}
	switch fn := fn.(type) {
	case func():
		fn()
	case func() bool:
		got = []interface{}{fn()}
	case func() int:
		got = []interface{}{fn()}
	case func() (int, bool):
		n, ok := fn()
		got = []interface{}{n, ok}
	default:
		t.Fatalf("unexpected function type %T", fn)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("function result = %v; want %v", got, want)
	}
}

const directFuncSource = `package main

import (
	"reflect"
	"runtime"
)

func MakeFuncs(start int) []interface{} {
	n := start
	return []interface{}{
		func() { n++ },
		func() bool { return n % 2 == 0 },
		func() int { return n },
	}
}

func MakeArgFuncs(start int) []interface{} {
	n := start
	return []interface{}{
		func(x int) { n += x },
		func(x int) int { n += x; return n },
		func(x int) bool { return (n+x)%2 == 0 },
	}
}

func InvokeVoid(f func()) { f() }
func InvokeBool(f func() bool) bool { return f() }
func InvokeInt(f func(int), x int) { f(x) }
func InvokeIntInt(f func(int) int, x int) int { return f(x) }
func InvokeIntBool(f func(int) bool, x int) bool { return f(x) }

func Reentrant(invoke func(func()), start int) func() bool {
	n := start
	return func() bool {
		invoke(func() { n++ })
		return n % 2 == 0
	}
}

func Signatures(call func(func()), predicate func(func() bool) bool) bool {
	type Action func()
	type Predicate func() bool
	n := 0
	a := Action(func() { n++ })
	p := Predicate(func() bool { return n == 1 })
	call(a)
	return predicate(p)
}

func Fallbacks() []interface{} {
	type Flag bool
	return []interface{}{
		func() Flag { return true },
		func(x int) int { return x + 1 },
		func(xs ...int) int { return xs[0] + xs[1] },
		func() (int, bool) { return 42, true },
	}
}

func RecoverVoid(value interface{}, mark func()) func() {
	return func() {
		defer func() { recover(); mark() }()
		panic(value)
	}
}

func RecoverBool(value interface{}) func() bool {
	return func() (ok bool) {
		defer func() { recover(); ok = true }()
		panic(value)
	}
}

func Stop(stop func()) func() { return func() { stop() } }
func Panic(value interface{}) func() { return func() { panic(value) } }

func DeferredReentry(invoke func(func())) func() bool {
	return func() (ok bool) {
		defer func() {
			nestedRecovered := false
			invoke(func() { nestedRecovered = recover() != nil })
			ok = !nestedRecovered && recover() == "panic"
		}()
		panic("panic")
	}
}

func PointerNames(a func(), b func() bool) []string {
	for _, f := range []interface{}{(func())(nil), (func() bool)(nil)} {
		v := reflect.ValueOf(f)
		if v.Pointer() != 0 || v.UnsafePointer() != nil { panic("nil function pointer") }
	}
	return []string{
		runtime.FuncForPC(reflect.ValueOf(a).Pointer()).Name(),
		runtime.FuncForPC(reflect.ValueOf(b).Pointer()).Name(),
	}
}

func CreateAndCallVoid(call func(func())) func() {
	n := 0
	return func() { call(func() { n++ }) }
}

func CreateAndCallBool(call func(func() bool) bool) func() bool {
	n := 0
	return func() bool { return call(func() bool { n++; return n % 2 == 0 }) }
}

func CreateAndCallInt(call func(func() int) int) func() int {
	n := 0
	return func() int { return call(func() int { n++; return n }) }
}

func DynamicVoid(f func()) func() {
	return func() { for i := 0; i < 128; i++ { f() } }
}

func DynamicBool(f func() bool) func() bool {
	return func() bool {
		var result bool
		for i := 0; i < 128; i++ { result = f() }
		return result
	}
}

var hook, body func()

func SetHooks(h, b func()) { hook, body = h, b }
func Void() { hook(); body() }
func Bool() bool { hook(); body(); return true }
func Int() int { hook(); body(); return 42 }
func Multi() (int, bool) { hook(); body(); return 42, true }

func main() {}
`

func checkDirectFuncType(typ reflect.Type, maker DirectFuncMaker) {
	directfunc.CheckType(typ, maker(DirectFuncVal{}))
}

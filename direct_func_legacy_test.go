//go:build ixgo_legacy_stack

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
	"testing"

	"github.com/goplus/ixgo/reg"
)

func TestDirectFuncFunctionValues(t *testing.T) {
	i := loadDirectFuncs(t, 0, 0)
	values := runFunc(t, i, "MakeFuncs", 1).([]interface{})
	for _, fn := range values {
		checkReflectBridges(t, fn, 0)
		c := i.getMakeFuncVal(fn)
		if c == nil || c.interp != i || c.pfn == nil || len(c.env) != 1 {
			t.Fatalf("function %T lost its interpreter, function or closure environment", fn)
		}
	}
	external := reflect.MakeFunc(reflect.TypeFor[func()](), func([]reflect.Value) []reflect.Value {
		return nil
	}).Interface()
	for _, fn := range []interface{}{
		nil, (func())(nil), (func() bool)(nil), func() {}, func() bool { return true }, external,
		42, "not a function", new(int), []int{1}, map[string]int{"x": 1}, make(chan int),
	} {
		if i.getMakeFuncVal(fn) != nil {
			t.Errorf("value %T identified as an interpreted function", fn)
		}
	}
}

func TestDirectFuncDefaultMakeFunc(t *testing.T) {
	isolateDirectFuncs(t)
	i := newDirectFuncInterp(t, 0, 0)
	values := runFunc(t, i, "MakeFuncs", 1).([]interface{})
	for index, fn := range values {
		want := 1
		if index == 0 {
			want = 0 // func() is built in.
		}
		checkReflectBridges(t, fn, want)
		c := i.getMakeFuncVal(fn)
		if c == nil || c.interp != i || c.pfn == nil || len(c.env) != 1 {
			t.Fatalf("function %T lost its interpreter, function or closure environment", fn)
		}
	}
	left := directFuncSet{values[0].(func()), values[1].(func() bool), values[2].(func() int)}
	if left.even() {
		t.Fatal("even(1) = true")
	}
	left.increment()
	if !left.even() || left.count() != 2 {
		t.Fatalf("after increment: even = %v, count = %d", left.even(), left.count())
	}
}

func TestDirectFuncWithArgs(t *testing.T) {
	t.Run("default_makefunc", func(t *testing.T) {
		isolateDirectFuncs(t)
		i := newDirectFuncInterp(t, 0, 0)
		values := runFunc(t, i, "MakeArgFuncs", 1).([]interface{})
		for _, fn := range values {
			checkReflectBridges(t, fn, 1)
		}
		add := values[0].(func(int))
		sum := values[1].(func(int) int)
		even := values[2].(func(int) bool)
		add(3)
		if got := sum(2); got != 6 {
			t.Fatalf("func(int) int = %d; want 6", got)
		}
		if even(1) {
			t.Fatal("func(int) bool(1) = true; want false")
		}
	})
	t.Run("registered", func(t *testing.T) {
		enableArgFuncs(t)
		i := loadDirectFuncs(t, EnableCachedReg, 0)
		values := runFunc(t, i, "MakeArgFuncs", 1).([]interface{})
		for _, fn := range values {
			checkReflectBridges(t, fn, 0)
			c := i.getMakeFuncVal(fn)
			if c == nil || c.interp != i || c.pfn == nil || len(c.env) != 1 {
				t.Fatalf("function %T lost its interpreter, function or closure environment", fn)
			}
		}
		add := values[0].(func(int))
		sum := values[1].(func(int) int)
		even := values[2].(func(int) bool)
		add(3)
		if got := sum(2); got != 6 {
			t.Fatalf("func(int) int = %d; want 6", got)
		}
		if even(1) {
			t.Fatal("native func(int) bool lost its environment")
		}
		runFunc(t, i, "InvokeInt", add, 4)
		if got := runFunc(t, i, "InvokeIntInt", sum, 1).(int); got != 11 {
			t.Fatalf("interpreted func(int) int = %d; want 11", got)
		}
		if !runFunc(t, i, "InvokeIntBool", even, 1).(bool) {
			t.Fatal("interpreted func(int) bool lost its environment")
		}
		native := 0
		runFunc(t, i, "InvokeInt", func(x int) { native = x }, 9)
		if native != 9 {
			t.Fatalf("native func(int) = %d; want 9", native)
		}
		if got := runFunc(t, i, "InvokeIntInt", func(x int) int { return x + 1 }, 41).(int); got != 42 {
			t.Fatalf("native func(int) int = %d; want 42", got)
		}
		if !runFunc(t, i, "InvokeIntBool", func(x int) bool { return x == 7 }, 7).(bool) {
			t.Fatal("native func(int) bool fallback failed")
		}
	})
}

func TestDirectFuncRecover(t *testing.T) {
	interp := loadDirectFuncs(t, EnableCachedReg, 0)
	for _, value := range []interface{}{"panic", nil} {
		marks := 0
		void := runFunc(t, interp, "RecoverVoid", value, func() { marks++ }).(func())
		boolean := runFunc(t, interp, "RecoverBool", value).(func() bool)
		for i := 0; i < 3; i++ {
			void()
			if !boolean() {
				t.Fatalf("bool function failed to recover panic(%v)", value)
			}
		}
		panicFunc := runFunc(t, interp, "Panic", value).(func())
		if got, ok := catchPanic(panicFunc).(PanicError); !ok || got.Value != value {
			t.Fatalf("script panic = %v; want PanicError carrying %v", got, value)
		}
		if marks != 3 {
			t.Fatalf("void function recovered %d times; want 3", marks)
		}
	}
	reentrant := runFunc(t, interp, "DeferredReentry", func(f func()) { f() }).(func() bool)
	if !reentrant() {
		t.Fatal("nested host function changed deferred recover semantics")
	}
	// The host consumes its own stop sentinel.
	sentinel := new(int)
	stop := runFunc(t, interp, "Stop", func() { panic(sentinel) }).(func())
	for i := 0; i < 3; i++ {
		if got := catchPanic(stop); got != sentinel {
			t.Fatalf("host recovered %v; want original sentinel %p", got, sentinel)
		}
	}
	if !runFunc(t, interp, "InvokeBool", func() bool { return true }).(bool) {
		t.Fatal("interpreter unusable after host recovered sentinel")
	}
}

func TestDirectFuncRuntimeNames(t *testing.T) {
	if IsLLGo {
		t.Skip("requires gc runtime names")
	}
	for _, mode := range []Mode{0, EnableCachedReg, EnableCachedReg | DisableDynamicFuncCallAnalysis} {
		interp := loadDirectFuncs(t, mode, 0)
		funcs := newDirectFuncs(t, interp, 0)
		names := runFunc(t, interp, "PointerNames", funcs.increment, funcs.even).([]string)
		for i, name := range names {
			if name != []string{"main.MakeFuncs.func1", "main.MakeFuncs.func2"}[i] {
				t.Errorf("mode %v: function %d runtime name = %q; want interpreted closure", mode, i, name)
			}
		}
	}
}

func enableArgFuncs(t testing.TB) {
	t.Helper()
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func(int) {
		return argFunc{c}.Int
	})
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func(int) int {
		return argFunc{c}.IntRet
	})
	reg.RegisterDirectFuncFor(func(c DirectFuncVal) func(int) bool {
		return argFunc{c}.IntBool
	})
}

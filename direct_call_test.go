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
	"sync/atomic"
	"testing"

	"github.com/goplus/ixgo/reg"
	directcalltest "github.com/goplus/ixgo/testdata/direct_call/host"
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

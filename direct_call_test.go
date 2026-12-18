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
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/goplus/ixgo/reg"
	directcalltest "github.com/goplus/ixgo/testdata/direct_call/host"
	"golang.org/x/tools/go/ssa"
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

func directCallWrongAdd(a, b int) int {
	return a + b + 1
}

func directCallWrongCounterValue(*directcalltest.Counter) int {
	return -1
}

type pendingDirectCallReceiver struct{}

func (*pendingDirectCallReceiver) Value() int { return 42 }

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
	fr := &frame{stack: []value{nil, nil}}
	ctx := DirectCallContext{frame: fr, result: 1, args: []register{0}}
	if got := DirectCallArg[*int](ctx, 0); got != nil {
		t.Fatalf("nil argument = %v; want nil", got)
	}
	ctx.SetResult(42)
	if got := fr.reg(1); got != 42 {
		t.Fatalf("result = %v; want 42", got)
	}
}

func directCallSignature(fn *ssa.Function) *types.Signature {
	sig := fn.Signature
	if sig.Recv() != nil {
		sig = wrapMethodType(sig)
	}
	return sig
}

func TestDirectCallSignatureIncludesMethodReceiver(t *testing.T) {
	recv := types.NewVar(token.NoPos, nil, "recv", types.Typ[types.Int])
	param := types.NewVar(token.NoPos, nil, "v", types.Typ[types.String])
	result := types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool])
	sig := types.NewSignature(recv, types.NewTuple(param), types.NewTuple(result), false)

	got := directCallSignature(&ssa.Function{Signature: sig})
	if got.Recv() != nil {
		t.Fatalf("direct-call signature still has receiver %v", got.Recv())
	}
	if got.Params().Len() != 2 || got.Params().At(0) != recv || got.Params().At(1) != param {
		t.Fatalf("direct-call params = %v; want (%v, %v)", got.Params(), recv, param)
	}
	if got.Results() != sig.Results() {
		t.Fatalf("direct-call results = %v; want %v", got.Results(), sig.Results())
	}
}

func TestDirectCallMethodRegistrationDoesNotDependOnPackageOrder(t *testing.T) {
	pkgPath := reflect.TypeOf(pendingDirectCallReceiver{}).PkgPath()
	adapter := DirectCallAdapter(func(ctx DirectCallContext) { ctx.SetResult(42) })
	RegisterDirectCalls(pkgPath, map[string]DirectCallAdapter{
		"pendingDirectCallReceiver.Value":       adapter,
		"(*pendingDirectCallReceiver).ValuePtr": adapter,
	})
	RegisterPackage(&Package{
		Name:       "ixgo",
		Path:       pkgPath,
		NamedTypes: map[string]reflect.Type{"pendingDirectCallReceiver": reflect.TypeOf(pendingDirectCallReceiver{})},
	})
	got, ok := resolveInvokeDirectCall(reflect.TypeOf(pendingDirectCallReceiver{}), "Value")
	if !ok || got == nil {
		t.Fatal("pending method binding was not registered")
	}
	got, ok = resolveInvokeDirectCall(reflect.TypeOf((*pendingDirectCallReceiver)(nil)), "ValuePtr")
	if !ok || got == nil {
		t.Fatal("pending pointer method binding was not registered")
	}
}

func TestDirectCallSymbolQualifiesMethods(t *testing.T) {
	const pkgPath = "example.com/p"
	tests := map[string]string{
		"T.Value":    "(example.com/p.T).Value",
		"(*T).Value": "(*example.com/p.T).Value",
		"Add":        "example.com/p.Add",
	}
	for selector, want := range tests {
		if got := directCallSymbol(pkgPath, selector); got != want {
			t.Errorf("directCallSymbol(%q) = %q; want %q", selector, got, want)
		}
	}
}

func TestDirectCallRegistrationMergesAndReplaces(t *testing.T) {
	const pkgPath = "ixgo.test/direct_call_registration"
	first := func(DirectCallContext) {}
	replacement := func(DirectCallContext) {}
	valueMethod := func(DirectCallContext) {}
	pointerMethod := func(DirectCallContext) {}

	RegisterDirectCalls(pkgPath, map[string]DirectCallAdapter{
		"Add":   first,
		"(T).M": valueMethod,
	})
	RegisterDirectCalls(pkgPath, map[string]DirectCallAdapter{
		"Add":    replacement,
		"(*T).M": pointerMethod,
	})

	tests := []struct {
		key  string
		want DirectCallAdapter
	}{
		{key: pkgPath + ".Add", want: replacement},
		{key: "(" + pkgPath + ".T).M", want: valueMethod},
		{key: "(*" + pkgPath + ".T).M", want: pointerMethod},
	}
	for _, test := range tests {
		got, ok := lookupDirectCallBinding(nil, test.key)
		if !ok {
			t.Fatalf("binding %q was not registered", test.key)
		}
		if got == nil {
			t.Fatalf("binding %q has nil adapter", test.key)
		}
	}
}

func TestStaticPackageCallUsesDirectCall(t *testing.T) {
	clearExternalCallOverride(t, testDirectCallExternalKey)
	var calls int
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		calls++
		ctx.SetResult(directCallAdd(DirectCallArg[int](ctx, 0), DirectCallArg[int](ctx, 1)))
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
			ctx.SetResult((*directcalltest.Counter).Value(DirectCallArg[*directcalltest.Counter](ctx, 0)))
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
			ctx.SetResult((*directcalltest.Counter).Value(DirectCallArg[*directcalltest.Counter](ctx, 0)))
		},
		testValueCounterSelector: func(ctx DirectCallContext) {
			valueCalls++
			ctx.SetResult(directcalltest.ValueCounter.Value(DirectCallArg[directcalltest.ValueCounter](ctx, 0)))
		},
		testValuePointerSelector: func(ctx DirectCallContext) {
			valuePointerCalls++
			ctx.SetResult((*directcalltest.ValueCounter).Value(DirectCallArg[*directcalltest.ValueCounter](ctx, 0)))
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

func TestDirectCallGoAndInvokeDeferUseRegularPath(t *testing.T) {
	var directCalls int32
	registerHostDirectCalls(map[string]DirectCallAdapter{
		testRecorderSelector: func(ctx DirectCallContext) {
			atomic.AddInt32(&directCalls, 1)
			(*directcalltest.Recorder).Record(
				DirectCallArg[*directcalltest.Recorder](ctx, 0),
				DirectCallArg[int](ctx, 1),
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

func TestDirectCallPreservesDeferFrame(t *testing.T) {
	adapter := DirectCallAdapter(func(ctx DirectCallContext) {
		ctx.SetResult(directCallAdd(DirectCallArg[int](ctx, 0), DirectCallArg[int](ctx, 1)))
	})
	interp := &Interp{}
	fr := &frame{stack: []value{20, 22, nil}, deferid: 7}
	interp.invokeDirectCall(fr, adapter, 2, []register{0, 1})
	if got := fr.reg(2); got != 42 {
		t.Fatalf("result = %v; want 42", got)
	}
	got, ok := interp.deferMap.Load(uint64(7))
	if !ok || got != fr {
		t.Fatalf("defer frame = (%v, %v); want (%p, true)", got, ok, fr)
	}
}

func TestDeferContext(t *testing.T) {
	const source = `package main
func Hold(wait func()) { defer wait() }
func Deferred(invoke func(func()), native func(), nested, fail bool) (caught interface{}) {
	defer func() { caught = recover() }()
	defer func() {
		invoke(func() {
			if nested { defer native() }
			native()
			if fail { PanicNested() }
		})
	}()
	panic("outer")
}
func PanicNested() {
	defer func() {}()
	panicLeaf()
}
func panicLeaf() { panic("callback") }
`
	for _, test := range []struct {
		name   string
		nested bool
		panic  bool
		calls  int
	}{
		{name: "plain", calls: 3},
		{name: "nested_defer", nested: true, calls: 6},
		{name: "host_recovers_callback", panic: true, calls: 3},
		{name: "nested_defer_host_recovers", nested: true, panic: true, calls: 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := NewContext(SupportMultipleInterp | EnableCachedReg)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("defer.go", source)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(i.UnsafeRelease)
			ready, release := make(chan struct{}), make(chan struct{})
			done := make(chan error, 1)
			go func() {
				_, err := i.RunFunc("Hold", func() { close(ready); <-release })
				done <- err
			}()
			select {
			case <-ready:
			case err := <-done:
				t.Fatalf("deferred call did not block: %v", err)
			}
			defer func() {
				close(release)
				if err := <-done; err != nil {
					t.Error(err)
				}
			}()
			calls := 0
			invoke := func(callback func()) {
				id := GoroutineID()
				caller, ok := i.deferMap.Load(id)
				if !ok {
					t.Fatal("missing active deferred frame")
				}
				for n := 0; n < 3; n++ {
					if test.panic {
						var panicked bool
						func() {
							defer func() { panicked = recover() != nil }()
							callback()
						}()
						if !panicked {
							t.Error("callback panic was not propagated to the host")
						}
					} else {
						callback()
					}
					current, ok := i.deferMap.Load(id)
					if !ok || current != caller {
						t.Errorf("call %d: deferred frame was not restored", n)
					}
				}
			}
			result, err := i.RunFunc("Deferred", invoke, func() { calls++ }, test.nested, test.panic)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := i.deferMap.Load(GoroutineID()); ok {
				t.Error("completed defer retained its goroutine mapping")
			}
			if i.tryDeferFrame().pfn != nil {
				t.Error("callback re-entry found a completed frame")
			}
			if result != "outer" {
				t.Errorf("recovered panic = %v; want outer", result)
			}
			if calls != test.calls {
				t.Errorf("native calls = %d; want %d", calls, test.calls)
			}
		})
	}
}

func BenchmarkDirectCall(b *testing.B) {
	fnValue := reflect.ValueOf(directCallAdd)
	registerStaticDirectCallPackage(func(ctx DirectCallContext) {
		ctx.SetResult(directCallAdd(DirectCallArg[int](ctx, 0), DirectCallArg[int](ctx, 1)))
	})
	RegisterExternal(testDirectCallExternalKey, nil)
	interp := &Interp{preloadTypes: map[types.Type]reflect.Type{
		types.Typ[types.Int]: reflect.TypeOf(int(0)),
	}}
	fr := &frame{stack: []value{20, 22, nil}}
	ia := []register{0, 1}

	b.Run("direct", func(b *testing.B) {
		adapter := DirectCallAdapter(func(ctx DirectCallContext) {
			ctx.SetResult(directCallAdd(DirectCallArg[int](ctx, 0), DirectCallArg[int](ctx, 1)))
		})
		call := func(fr *frame) {
			interp.invokeDirectCall(fr, adapter, 2, ia)
		}
		b.ReportAllocs()
		for b.Loop() {
			call(fr)
		}
	})
	b.Run("reflect", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			interp.callExternalByStack(fr, fnValue, 2, ia, nil)
		}
	})

	registerHostDirectCalls(map[string]DirectCallAdapter{
		testCounterSelector: func(ctx DirectCallContext) {
			ctx.SetResult((*directcalltest.Counter).Value(DirectCallArg[*directcalltest.Counter](ctx, 0)))
		},
	})
	var counter directcalltest.Counter
	methodFrame := &frame{stack: []value{&counter, nil}}
	methodArgs := []register{0}
	uncachedMethodCall := func(fr *frame) {
		rtype := reflect.TypeOf(fr.reg(0))
		ext, ok := findExternMethod(interp, rtype, "Value")
		if !ok {
			panic("method not found")
		}
		if adapter, ok := resolveInvokeDirectCall(rtype, "Value"); ok {
			interp.invokeDirectCall(fr, adapter, 1, methodArgs)
			return
		}
		interp.callExternalByStack(fr, ext, 1, methodArgs, nil)
	}

	b.Run("dynamic_direct", func(b *testing.B) {
		b.Run("cached", func(b *testing.B) {
			call := bindInvoke(interp, nil, "Value", 1, 0, nil, nil)
			b.ReportAllocs()
			for b.Loop() {
				call(methodFrame)
			}
		})
		b.Run("uncached", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				uncachedMethodCall(methodFrame)
			}
		})
	})
	var fallback directcalltest.FallbackCounter
	fallbackFrame := &frame{stack: []value{&fallback, nil}}
	b.Run("dynamic_fallback", func(b *testing.B) {
		b.Run("cached", func(b *testing.B) {
			call := bindInvoke(interp, nil, "Value", 1, 0, nil, nil)
			b.ReportAllocs()
			for b.Loop() {
				call(fallbackFrame)
			}
		})
		b.Run("uncached", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				uncachedMethodCall(fallbackFrame)
			}
		})
	})
}

type lazyDirectCallReceiver struct{}

var lazyRegistrationID atomic.Uint64

func TestDirectCallLazyPackageRegistration(t *testing.T) {
	path := fmt.Sprintf("ixgo.test/directcall-lazy/%d", lazyRegistrationID.Add(1))
	const selector = "(*Receiver).Value"
	receiver := reflect.TypeFor[*lazyDirectCallReceiver]()
	t.Cleanup(func() {
		hostBindings.packages.Delete(path)
		hostBindings.selectors.Delete(path)
		hostBindings.indexed.Delete(path)
		hostBindings.adapters.Delete(directCallSymbol(path, selector))
		hostBindings.methods.Delete(receiver)
	})
	loads := 0
	reg.RegisterPackageLazy(path, func() *Package {
		loads++
		return &Package{Path: path, Name: "lazy", NamedTypes: map[string]reflect.Type{
			"Receiver": receiver.Elem(),
		}}
	})
	var result int
	RegisterDirectCalls(path, map[string]DirectCallAdapter{selector: func(DirectCallContext) { result = 42 }})
	if loads != 0 {
		t.Fatal("registering an adapter loaded the lazy package")
	}
	if _, ok := resolveInvokeDirectCall(receiver, "Value"); ok {
		t.Fatal("receiver was indexed before package materialization")
	}
	if _, ok := LookupPackage(path); !ok || loads != 1 {
		t.Fatalf("LookupPackage returned ok=%v with %d loads", ok, loads)
	}
	adapter, ok := resolveInvokeDirectCall(receiver, "Value")
	if !ok {
		t.Fatal("receiver was not indexed after package materialization")
	}
	adapter(DirectCallContext{})
	if result != 42 {
		t.Fatalf("adapter result = %d; want 42", result)
	}
	// A repeated lookup leaves the existing index untouched.
	hostBindings.methods.Delete(receiver)
	LookupPackage(path)
	if _, ok := resolveInvokeDirectCall(receiver, "Value"); ok {
		t.Fatal("repeat lookup rebuilt the index")
	}
	RegisterDirectCalls(path, map[string]DirectCallAdapter{selector: func(DirectCallContext) { result = 43 }})
	LookupPackage(path)
	adapter, ok = resolveInvokeDirectCall(receiver, "Value")
	if !ok {
		t.Fatal("replacement adapter was not indexed")
	}
	adapter(DirectCallContext{})
	if result != 43 {
		t.Fatalf("replacement adapter result = %d; want 43", result)
	}
	// A package merge can make another receiver available for indexing.
	const extraSelector = "(*Extra).Value"
	extra := reflect.TypeFor[*struct{ extra bool }]()
	t.Cleanup(func() {
		hostBindings.adapters.Delete(directCallSymbol(path, extraSelector))
		hostBindings.methods.Delete(extra)
	})
	RegisterDirectCalls(path, map[string]DirectCallAdapter{extraSelector: func(DirectCallContext) {}})
	LookupPackage(path)
	if _, ok := resolveInvokeDirectCall(extra, "Value"); ok {
		t.Fatal("indexed an unregistered receiver")
	}
	reg.RegisterPackage(&Package{Path: path, NamedTypes: map[string]reflect.Type{"Extra": extra.Elem()}})
	LookupPackage(path)
	if _, ok := resolveInvokeDirectCall(extra, "Value"); !ok {
		t.Fatal("merged receiver was not indexed")
	}
}

// TestOverrideBareInterp verifies the override helpers tolerate an Interp built
// without a runtimeConfig, like the direct-call benchmarks construct.
func TestOverrideBareInterp(t *testing.T) {
	interp := &Interp{preloadTypes: map[types.Type]reflect.Type{
		types.Typ[types.Int]: reflect.TypeOf(int(0)),
	}}
	if m := interp.overrideMap(); m != nil {
		t.Fatal("bare interp overrideMap should be nil")
	}
	if ext, ok := findOverrideInvokeMethod(interp, reflect.TypeOf(&strings.Reader{}), "Len"); ok || ext.IsValid() {
		t.Fatalf("bare interp resolved an override: %v", ext)
	}
	if v := interp.overrideVersion(); v != reg.ExternalVersion() {
		t.Fatalf("overrideVersion mismatch: %d", v)
	}
}

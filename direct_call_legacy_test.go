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
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo/reg"
	directcalltest "github.com/goplus/ixgo/testdata/direct_call/host"
	"golang.org/x/tools/go/ssa"
)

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

func directCallWrongAdd(a, b int) int {
	return a + b + 1
}

func directCallWrongCounterValue(*directcalltest.Counter) int {
	return -1
}

type pendingDirectCallReceiver struct{}

func (*pendingDirectCallReceiver) Value() int { return 42 }

func registerTestMethodAdapter(t *testing.T, selector string, adapter DirectCallAdapter) {
	t.Helper()

	registerHostDirectCalls(map[string]DirectCallAdapter{selector: adapter})
	t.Cleanup(func() { RegisterDirectCalls(testDirectCallHostPkgPath, map[string]DirectCallAdapter{selector: nil}) })
}

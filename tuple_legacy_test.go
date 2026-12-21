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
)

func TestFrameCleanup(t *testing.T) {
	interp, c := loadFrameCompiler(t, EnableCachedReg)
	p := testMainFunc(interp, "Work")
	compiled := c.testCompile(p)
	if len(compiled.Fn.Locals) != 1 || compiled.Fn.Locals[0].Heap || len(p.cacheRegs) == 0 {
		t.Fatal("fixture needs one reusable local and a hidden cache")
	}
	argReg := compiled.regIndex(compiled.Fn.Params[0])
	localReg := compiled.regIndex(compiled.Fn.Locals[0])
	var active *frame
	first := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) {
		active = fr
		fr.phiVals = []value{new(int)}
		first(fr)
	}
	for call := 0; call < 3; call++ {
		var local value
		result := runFrame(t, interp, "Work", func() { local = active.stack[localReg] })
		if result != 7 || local == nil {
			t.Fatalf("call %d: result = %v, local = %v", call, result, local)
		}
		if active.caller != nil || active.callee != nil || active._defer != nil || active._panic != nil || active.deferid != 0 {
			t.Fatalf("call %d: returned frame retains its call chain", call)
		}
		if active.stack[argReg] != nil {
			t.Errorf("call %d: callback argument retained", call)
		}
		if active.stack[localReg] != local || !reflect.ValueOf(local).Elem().IsZero() {
			t.Errorf("call %d: reusable local was replaced or retained a value", call)
		}
		for _, reg := range p.cacheRegs {
			if active.stack[reg] != nil {
				t.Errorf("call %d: hidden cache %d retained %T", call, reg, active.stack[reg])
			}
		}
		for _, v := range active.phiVals {
			if v != nil {
				t.Errorf("call %d: phi scratch retained %T", call, v)
			}
		}
	}
}

func TestFrameSkipNonRefClear(t *testing.T) {
	interp, c := loadFrameCompiler(t, 0)
	p := testMainFunc(interp, "Add")
	compiled := c.testCompile(p)
	argReg := compiled.regIndex(compiled.Fn.Params[0])
	var active *frame
	first := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) {
		active = fr
		first(fr)
	}
	if got := runFrame(t, interp, "Add", 11); got != 11 {
		t.Fatalf("Add(11) = %v", got)
	}
	if got := runFrame(t, interp, "Add", 22); got != 22 {
		t.Fatalf("Add(22) = %v", got)
	}
	if active == nil {
		t.Fatal("frame not captured")
	}
	if active.stack[0] != 22 {
		t.Errorf("int result slot cleared, got %v", active.stack[0])
	}
	if active.stack[argReg] != 22 {
		t.Errorf("int arg slot cleared, got %v", active.stack[argReg])
	}
}

func TestFrameReusesChild(t *testing.T) {
	interp := loadTuple(t)
	p := testMainFunc(interp, "Pair")
	first := p.Instrs[0]
	var calls []*frame
	p.Instrs[0] = func(fr *frame) {
		calls = append(calls, fr)
		fr.phiVals = []value{new(int)}
		first(fr)
	}
	for n := 1; n <= 3; n++ {
		calls = nil
		if got := runTuple(t, interp, "PairCalls", n); !reflect.DeepEqual(got, Tuple{2*n + 1, 2*n + 3}) {
			t.Fatalf("PairCalls(%d) = %v", n, got)
		}
		if len(calls) != 2 || calls[0] != calls[1] {
			t.Fatal("successive calls did not reuse the returned child")
		}
		fr := calls[0]
		if fr.caller != nil || fr.callee != nil || fr._defer != nil || fr._panic != nil || fr.deferid != 0 {
			t.Fatal("cached child retained its call chain")
		}
		if fr.phiVals[0] != nil {
			t.Fatal("cached child retained phi scratch")
		}
	}
	calls = nil
	if got := runTuple(t, interp, "MixedPairCalls", 7); !reflect.DeepEqual(got, Tuple{32, 44}) {
		t.Fatalf("MixedPairCalls = %v; want [32 44]", got)
	}
	if len(calls) != 2 || calls[0] != calls[1] {
		t.Fatal("calling another function lost the cached child")
	}
}

func TestFrameElidedTupleCleanup(t *testing.T) {
	interp, c := loadTupleCompiler(t)
	callee := testMainFunc(interp, "RefPair")
	parent := testMainFunc(interp, "RefCalls")
	elidedTuples := c.testCompile(parent).elidedTuples
	if callee.frameCacheSafe || parent.childFrameReg < 0 {
		t.Fatal("fixture needs a reference-bearing child and an elided tuple")
	}
	var active, child *frame
	firstParent, firstChild := parent.Instrs[0], callee.Instrs[0]
	parent.Instrs[0] = func(fr *frame) { active = fr; firstParent(fr) }
	callee.Instrs[0] = func(fr *frame) { child = fr; firstChild(fr) }
	retained := runTuple(t, interp, "RefPair", 7)
	for n := 1; n <= 3; n++ {
		if got := runFrame(t, interp, "RefCalls", n); got != 4*n+4 {
			t.Fatalf("RefCalls(%d) = %v", n, got)
		}
		for _, reg := range elidedTuples {
			if active.stack[reg] != nil {
				t.Fatal("reference-bearing child retained in an elided tuple slot")
			}
		}
		if child.stack[0] != nil || child.stack[1] != nil {
			t.Fatal("returned child retained pointer results")
		}
	}
	if *retained[0].(*int) != 7 || *retained[1].(*int) != 8 {
		t.Fatal("retained results changed after frame reuse")
	}
}

func TestCallSpecializerRegistry(t *testing.T) {
	shape := callSpecializerShape{2, 2}
	original := callSpecializers[shape]
	called := false
	registerCallSpecializer(shape, func(interp *Interp, fn *function, args, dests []register, result register) func(*frame) {
		called = true
		return original(interp, fn, args, dests, result)
	})
	defer registerCallSpecializer(shape, original)
	interp := loadTuple(t)
	if got := runTuple(t, interp, "TwoArgCalls", 7); !reflect.DeepEqual(got, Tuple{14, 16}) {
		t.Fatalf("TwoArgCalls = %v; want [14 16]", got)
	}
	if !called {
		t.Fatal("registered call specializer was not used")
	}
}

func TestTypesMayRef(t *testing.T) {
	intVar := types.NewVar(token.NoPos, nil, "", types.Typ[types.Int])
	strField := types.NewVar(token.NoPos, nil, "s", types.Typ[types.String])
	intField := types.NewVar(token.NoPos, nil, "n", types.Typ[types.Int])
	namedInt := types.NewNamed(types.NewTypeName(token.NoPos, nil, "N", nil), types.Typ[types.Int], nil)
	cases := []struct {
		typ  types.Type
		want bool
	}{
		{nil, true},
		{types.Typ[types.Int], false},
		{types.Typ[types.Bool], false},
		{types.Typ[types.Float64], false},
		{types.Typ[types.Complex128], false},
		{namedInt, false},
		{types.Typ[types.String], true},
		{types.Typ[types.UnsafePointer], true},
		{types.NewPointer(types.Typ[types.Int]), true},
		{types.NewSlice(types.Typ[types.Int]), true},
		{types.NewMap(types.Typ[types.Int], types.Typ[types.Int]), true},
		{types.NewChan(types.SendRecv, types.Typ[types.Int]), true},
		{types.NewSignatureType(nil, nil, nil, nil, nil, false), true},
		{types.NewInterfaceType(nil, nil), true},
		{types.NewArray(types.Typ[types.Int], 0), false},
		{types.NewArray(types.NewPointer(types.Typ[types.Int]), 1), true},
		{types.NewStruct([]*types.Var{intField}, nil), false},
		{types.NewStruct([]*types.Var{strField}, nil), true},
		{types.NewTuple(intVar), true},
		{types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), types.NewInterfaceType(nil, nil)), true},
	}
	for _, test := range cases {
		if got := typesMayRef(test.typ); got != test.want {
			t.Errorf("typesMayRef(%v) = %v, want %v", test.typ, got, test.want)
		}
	}
}

func TestFramePanicStack(t *testing.T) {
	interp := loadFrame(t, 0)
	runFrame(t, interp, "Crash", 1)
	_, err := interp.RunFunc("Crash", -1)
	panicked, ok := err.(FatalError)
	if !ok {
		t.Fatalf("panic = %v; want FatalError", err)
	}
	stack := string(panicked.Stack())
	for _, name := range []string{"main.Crash", "main.crashLeaf", "frame.go:"} {
		if !strings.Contains(stack, name) {
			t.Errorf("panic stack missing %q:\n%s", name, stack)
		}
	}
	runFrame(t, interp, "Crash", 2)
	if string(panicked.Stack()) != stack {
		t.Error("retained panic stack changed after another call")
	}
}

func loadTupleCompiler(t *testing.T) (*Interp, *Compiler) {
	t.Helper()
	ctx := NewContext(SupportMultipleInterp)
	ctx.SetLeastCallForEnablePool(0)
	c, interp, err := loadTestCompiler(ctx, "tuple.go", tupleSource)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(interp.UnsafeRelease)
	return interp, c
}

func loadFrameCompiler(t testing.TB, mode Mode) (*Interp, *Compiler) {
	t.Helper()
	ctx := NewContext(SupportMultipleInterp | mode)
	ctx.SetLeastCallForEnablePool(0)
	c, interp, err := loadTestCompiler(ctx, "frame.go", frameSource)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(interp.UnsafeRelease)
	return interp, c
}

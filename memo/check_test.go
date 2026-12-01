/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package memo

import (
	"go/types"
	"testing"
	"weak"

	"github.com/goplus/ixgo"
)

func TestEligibility(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("check.go", `package main
var count int
func scalar(n int) int {if n<2{return n};return scalar(n-1)+scalar(n-2)}
func effect(n int) int {count++;if n<2{return n};return effect(n-1)}
func acc(x int,a,b,p *int) {if x<2 {*p+=x;return};other(x-1,a,b,p);other(x-2,a,b,p)}
func other(x int,a,b,p *int) {acc(x,a,b,p)}
func bad(x int,a,b,p *int) {*a+=1;acc(x,a,b,p)}
func floating(x float64,a,b,p *float64) {*p+=x}
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		scalar, acc bool
	}{
		{"scalar", true, false}, {"effect", false, false}, {"acc", false, true}, {"other", false, true}, {"bad", false, false}, {"floating", false, false},
	} {
		fn := pkg.Func(tc.name)
		if scalarEligible(fn) != tc.scalar || accumulatorEligible(fn) != tc.acc {
			t.Fatal(tc.name)
		}
	}
	if scalarEligible(nil) || accumulatorEligible(nil) {
		t.Fatal("nil function accepted")
	}
}

func TestStateEligibility(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("state.go", `package main
type Amount float64
func defined(x Amount,p *Amount) {*p *= x}
var global float64
func arithmetic(n int,x float64,p *float64) {if n==0 {*p=(*p-x)*x/x;return};arithmetic(n-1,x,p)}
func bits(x uint64,p *uint64) {*p=(*p^x)>>2}
func multiple(x int,a,b *int) {*a *= x;*b *= x}
func external(x float64,p *float64) {*p += global}
func convert(x int,p *float64) {*p *= float64(x)}
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"arithmetic", "bits", "convert", "defined"} {
		if analyzeState(pkg.Func(name)) == nil {
			t.Fatal("state rejected", name)
		}
	}
	for _, name := range []string{"multiple", "external"} {
		if analyzeState(pkg.Func(name)) != nil {
			t.Fatal("unsafe state accepted", name)
		}
	}
}

func TestReceiverMemoNeedsRecursiveGraph(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("receiver_profit.go", `package main
 type T struct{}
 func(T)Next(x int)int{return x+1}
 func(t T)Chain(x int)int{return t.Next(x)}
 func(t T)Wrap(n int)int{return t.Rec(n)}
 func(t T)Help(n int)int{return n+2}
 func(t T)Rec(n int)int{if n<2{return t.Help(n)-2};return t.Rec(n-1)+t.Rec(n-2)}
 func(t T)A(n int)int{if n==0{return 1};return t.B(n-1)}
 func(t T)B(n int)int{return t.A(n)}`)
	if err != nil {
		t.Fatal(err)
	}
	named := pkg.Type("T").Type()
	for _, tc := range []struct {
		name string
		want bool
	}{{"Next", false}, {"Chain", false}, {"Wrap", false}, {"Rec", true}, {"A", true}, {"B", true}} {
		selection := types.NewMethodSet(named).Lookup(nil, tc.name)
		if selection == nil {
			t.Fatal("missing method", tc.name)
		}
		fn := pkg.Prog.MethodValue(selection)
		plan := analyzeReceiver(fn)
		if plan == nil {
			t.Fatal("missing analyzed plan", tc.name)
		}
		if got := recursiveReceiverRootCycle(fn, plan.Functions); got != tc.want {
			t.Fatalf("%s recursive=%v want %v", tc.name, got, tc.want)
		}
		installer := &recordMemoInstaller{}
		install(installer, fn)
		if installer.receiver != tc.want {
			t.Fatalf("%s installed=%v", tc.name, installer.receiver)
		}
	}
	selection := types.NewMethodSet(named).Lookup(nil, "Help")
	fn := pkg.Prog.MethodValue(selection)
	plan := analyzeReceiver(fn)
	if plan == nil || recursiveReceiverRootCycle(fn, plan.Functions) {
		t.Fatal("expected acyclic helper plan")
	}
	installer := &recordMemoInstaller{}
	install(installer, fn)
	if !installer.receiver {
		t.Fatal("recursive receiver helper tracking disabled")
	}
}

type recordMemoInstaller struct{ receiver bool }

func (*recordMemoInstaller) InstallScalarMemo()                           {}
func (p *recordMemoInstaller) InstallReceiverMemo(*ixgo.MemoReceiverPlan) { p.receiver = true }
func (*recordMemoInstaller) InstallAccumulatorMemo(int, bool)             {}

func TestReceiverEligibilityGuards(t *testing.T) {
	if recursiveReceiverHelper(nil) || recursiveReceiverRootCycle(nil, nil) {
		t.Fatal("nil function accepted")
	}
	pkg, err := ixgo.NewContext(0).LoadFile("guards.go", `package main;func Plain(x int)int{return x}`)
	if err != nil {
		t.Fatal(err)
	}
	if recursiveReceiverHelper(pkg.Func("Plain")) {
		t.Fatal("ordinary function accepted")
	}
}

func TestReceiverHelperCache(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("helper_cache.go", `package main
 type Base struct{}
 func(Base)Value(x int)int{return x}
 type S struct{Base;V int;W int}
 func(p *S)h(x int){p.V=p.V*3+x;p.W^=x}
 func(p *S)g(x int){p.h(x)}
 func(p *S)A(n int)int{p.g(n);if n==0{return p.W};return p.B(n-1)+p.B(n-1)}
 func(p *S)B(n int)int{p.g(n);if n==0{return p.W};return p.A(n-1)+p.A(n-1)}
 func(p *S)Wrap(n int)int{return p.A(n)}
 type Other struct{}
 func(Other)Next(x int)int{return x+1}`)
	if err != nil {
		t.Fatal(err)
	}
	methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
	for _, tc := range []struct {
		name string
		want bool
	}{{"h", true}, {"g", true}, {"A", true}, {"B", true}, {"Wrap", false}} {
		fn := pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, tc.name))
		installer := &recordMemoInstaller{}
		install(installer, fn)
		if installer.receiver != tc.want {
			t.Fatalf("%s installed=%v want=%v", tc.name, installer.receiver, tc.want)
		}
		for j := 0; j < 4; j++ {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if got := recursiveReceiverHelper(fn); got != tc.want {
					t.Errorf("cached %s=%v", tc.name, got)
				}
			})
		}
	}
	other := pkg.Prog.MethodValue(types.NewMethodSet(pkg.Type("Other").Type()).Lookup(nil, "Next"))
	if recursiveReceiverHelper(other) {
		t.Fatal("cache crossed receiver types")
	}
}

func TestReceiverCacheCanonicalPointer(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("pointer_keys.go", `package main;type S struct{V int};func(p *S)One(x int)int{return p.V+x};func(p *S)Two(x int)int{return p.V-x}`)
	if err != nil {
		t.Fatal(err)
	}
	methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
	for _, name := range []string{"One", "Two"} {
		fn := pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, name))
		if recursiveReceiverHelper(fn) {
			t.Fatal("acyclic method accepted")
		}
	}
	receiverEligibility.Lock()
	defer receiverEligibility.Unlock()
	byType := receiverEligibility.byProgram[weak.Make(pkg.Prog)]
	if len(byType) != 1 {
		t.Fatalf("pointer receiver cache entries=%d want 1", len(byType))
	}
}

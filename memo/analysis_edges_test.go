/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package memo

import (
	"go/types"
	"testing"

	"github.com/goplus/ixgo"
	"golang.org/x/tools/go/ssa"
)

func TestScalarForwardedParameterSafety(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("scalar_edges.go", `package main
 func forward(n,k int)int{if n==0{return 0};return forward(n-1,k)}
 func changed(n,k int)int{if n==0{return 0};return changed(n-1,k+1)}
 func observed(n,k int)int{if n==0{return k};return observed(n-1,k)}
 func wrongResult(n int)float64{if n==0{return 0};return wrongResult(n-1)}
 `)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want bool
	}{{"forward", true}, {"changed", false}, {"observed", false}, {"wrongResult", false}} {
		if got := scalarEligible(pkg.Func(tc.name)); got != tc.want {
			t.Errorf("%s eligible=%v want=%v", tc.name, got, tc.want)
		}
	}
}

func TestOutputAnalysisSafetyEdges(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("output_edges.go", `package main
 var global int
 var globalArray [2]int
 type P *int
 func loop(n int,p *int){for j:=0;j<n;j++{*p+=j}}
 func localBad(n int,p *int){a:=[1]string{};a[0]="bad";if n>0{localBad(n-1,p)};*p+=len(a[0])}
 func remoteIndex(n int,p *int){*p+=globalArray[n]}
 func channel(n int,p *int){c:=make(chan int);*p+= <-c}
 func writeInput(n int,p,q *int){*p+=n;*q=n}
 func pointerPhi(n int,p,q,s *int){r:=q;if n>0{r=s};*p+=*r}
 func pointerCompare(n int,p,q,s *int){if q==s{*p+=n}}
 func convertPointer(n int,p,q *int){r:=P(q);*p+=*r}
 func duplicate(n int,p *int){callee(n,p,p)}
 func callee(n int,p,q *int){*p+=n;*q+=n}
 func result(n int,p *int)int{*p+=n;return n}
 `)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"loop", "localBad", "remoteIndex", "channel", "writeInput", "pointerPhi", "pointerCompare", "convertPointer", "duplicate", "result"} {
		if analyzeAccumulator(pkg.Func(name)) != nil || analyzeState(pkg.Func(name)) != nil {
			t.Errorf("unsafe output accepted: %s", name)
		}
	}
	for _, tc := range []struct {
		typ  types.Type
		want bool
	}{{types.NewArray(types.Typ[types.Int], 2), true}, {types.NewArray(types.NewArray(types.Typ[types.Int], 2), 2), true}, {types.NewArray(types.Typ[types.String], 2), false}, {types.NewSlice(types.Typ[types.Int]), false}} {
		if got := localNumericType(tc.typ, true); got != tc.want {
			t.Errorf("localNumericType(%v)=%v", tc.typ, got)
		}
	}
}

func TestReceiverAnalysisSafetyEdges(t *testing.T) {
	pkg, err := ixgo.NewContext(0).LoadFile("receiver_edges.go", `package main
 var global int
 var globalArray [2]int
 type Number int
 func(p *Number)Bad()int{return int(*p)}
 type Value struct{V int}
 func(v Value)Bad()int{return v.V}
 type S struct{V int;Flag bool;Text string}
 func(p *S)Loop(n int){for j:=0;j<n;j++{p.V+=j}}
 func(p *S)LocalBad(n int){a:=[1]string{};a[0]="bad";p.V+=len(a[0])}
 func(p *S)RemoteIndex(n int){p.V+=globalArray[n]}
 func(p *S)ChannelParameter(c chan int){p.V+= <-c}
 func(p *S)ReadGlobal(n int){p.V+=global+n}
 func(p *S)WriteInput(n int,q *int){*q=n;p.V+=n}
 func(p *S)ReadInput(n int,q *int){p.V+=*q+n}
 func(p *S)NonNumeric(n int)bool{return p.Flag}
 func(p *S)StringField(n int)int{return len(p.Text)+n}
 func(p *S)BoolStore(n int){p.Flag=n>0}
 func(p *S)OtherReceiver(n int){(*S)(nil).ReadInput(n,nil)}
 func(p *S)FieldPointer(n int){p.ReadInput(n,&p.V)}
 func(p *S)Convert(n int)float64{return float64(n)}
 func(p *S)StringResult(n int)string{return string(rune(n))}
 func(p *S)Phi(n int)int{x:=1;if n>0{x=2};return x}
 func(p *S)Escape(n int)*S{return p}
 `)
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []string{"Number", "Value"} {
		recvType := pkg.Type(typ).Type()
		if typ == "Number" {
			recvType = types.NewPointer(recvType)
		}
		methods := types.NewMethodSet(recvType)
		if analyzeReceiver(pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, "Bad"))) != nil {
			t.Error("invalid receiver accepted", typ)
		}
	}
	methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
	for _, name := range []string{"Loop", "LocalBad", "RemoteIndex", "ChannelParameter", "ReadGlobal", "WriteInput", "NonNumeric", "StringField", "BoolStore", "OtherReceiver", "FieldPointer", "StringResult", "Escape"} {
		fn := pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, name))
		if analyzeReceiver(fn) != nil {
			t.Errorf("unsafe receiver accepted: %s", name)
		}
	}
	for _, name := range []string{"ReadInput", "Convert", "Phi"} {
		if analyzeReceiver(pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, name))) == nil {
			t.Errorf("safe receiver rejected: %s", name)
		}
	}
	if receiverOf(nil) != emptyreceiver || receiverOf(pkg.Func("init")) != emptyreceiver {
		t.Error("ordinary function receiver state")
	}
}

func TestReceiverDebugTransformAnalysis(t *testing.T) {
	ctx := ixgo.NewContext(0)
	ctx.BuilderMode = ssa.GlobalDebug
	pkg, err := ctx.LoadFile("receiver_debug.go", `package main
 type S struct{V int}
 func(p *S)Add(n int){p.V+=n}
 func(p *S)Neg(n int){p.V= -p.V}
 func(p *S)Invert(n int){p.V= ^p.V}
 func(p *S)Double(n int){p.V=p.V+p.V}
 func(p *S)Assign(n int){p.V=n}
 func(p *S)Reverse(n int){p.V=n-p.V}
 func(p *S)Float(n int)float64{return float64(p.V)}
 `)
	if err != nil {
		t.Fatal(err)
	}
	methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
	for _, tc := range []struct {
		name            string
		affine, bitwise bool
	}{{"Add", true, false}, {"Neg", true, false}, {"Invert", false, true}, {"Double", false, false}, {"Assign", false, false}, {"Reverse", false, false}, {"Float", false, false}} {
		plan := analyzeReceiver(pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, tc.name)))
		if plan == nil || len(plan.receiver.Fields) != 1 {
			t.Fatal("missing field plan", tc.name)
		}
		if plan.receiver.Affine[0] != tc.affine || plan.receiver.Bitwise[0] != tc.bitwise {
			t.Errorf("%s affine=%v bitwise=%v", tc.name, plan.receiver.Affine, plan.receiver.Bitwise)
		}
	}
}

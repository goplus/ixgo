/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package memo

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/buildtag"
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
	byType := receiverEligibility.byProgram[weak.Make(pkg.Prog)].byType
	if len(byType) != 1 {
		t.Fatalf("pointer receiver cache entries=%d want 1", len(byType))
	}
}

func buildReceiverPackage(t *testing.T) *ssa.Package {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "cache.go", `package cache
 type S struct{V int}
 func(p *S)Helper(x int){p.V=p.V*3+x}
 func(p *S)Rec(n int){p.Helper(n);if n>0{p.Rec(n-1);p.Rec(n-1)}}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, _, err := ssautil.BuildPackage(&types.Config{}, fset, types.NewPackage("cache", "cache"), []*ast.File{file}, ssa.SanityCheckFunctions)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func populateReceiverCache(t *testing.T) weak.Pointer[ssa.Program] {
	t.Helper()
	pkg := buildReceiverPackage(t)
	methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
	fn := pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, "Helper"))
	if !recursiveReceiverHelper(fn) {
		t.Fatal("helper rejected")
	}
	return weak.Make(pkg.Prog)
}

func TestReceiverProgramCleanup(t *testing.T) {
	if buildtag.LLGo {
		t.Skip("LLGo finalizer scheduling is not deterministic enough for this test")
	}
	program := populateReceiverCache(t)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		receiverEligibility.Lock()
		_, present := receiverEligibility.byProgram[program]
		receiverEligibility.Unlock()
		if !present {
			return
		}
		runtime.Gosched()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("program cleanup did not remove receiver type graph")
}

func TestReceiverConcurrentFirstBuild(t *testing.T) {
	for j := 0; j < 8; j++ {
		t.Run(fmt.Sprint(j), func(t *testing.T) {
			t.Parallel()
			pkg := buildReceiverPackage(t)
			methods := types.NewMethodSet(types.NewPointer(pkg.Type("S").Type()))
			fn := pkg.Prog.MethodValue(methods.Lookup(pkg.Pkg, "Helper"))
			var wg sync.WaitGroup
			for k := 0; k < 8; k++ {
				wg.Go(func() {
					if !recursiveReceiverHelper(fn) {
						t.Error("helper rejected on first build")
					}
				})
			}
			wg.Wait()
		})
	}
}

type observedReceiverInstaller struct {
	ixgo.MemoInstaller
	installs *int
}

func (p observedReceiverInstaller) InstallReceiverMemo(plan *ixgo.MemoReceiverPlan) {
	*p.installs++
	p.MemoInstaller.InstallReceiverMemo(plan)
}

func TestReceiverGenericAliasExecution(t *testing.T) {
	for _, variant := range []string{"ordinary", "generic", "alias"} {
		t.Run(variant, func(t *testing.T) {
			src := `package main
 type S struct{V int;W int}
 func(p *S)h(x int){p.V=p.V*3+x;p.W^=x}
 func(p *S)g(x int){p.h(x)}
 func(p *S)A(n int)int{p.g(n);if n==0{return p.W};return p.B(n-1)+p.B(n-1)}
 func(p *S)B(n int)int{p.g(n+1);if n==0{return p.W};return p.A(n-1)+p.A(n-1)}
 func(p *S)Wrap(n int)int{return p.A(n)}
 func Run(n int)int{p:=&S{V:2,W:7};r:=p.Wrap(n);return r+p.V*13+p.W}`
			if variant == "generic" {
				src = strings.ReplaceAll(src, "type S struct", "type S[T ~int] struct")
				src = strings.ReplaceAll(src, "*S)", "*S[T])")
				src = strings.ReplaceAll(src, "&S{", "&S[int]{")
			}
			if variant == "alias" {
				src = strings.ReplaceAll(src, "type S struct", "type Alias = S\ntype S struct")
				src = strings.ReplaceAll(src, "*S)", "*Alias)")
			}
			baseline, err := ixgo.NewContext(ixgo.DisableMemo).LoadInterp("variants.go", src)
			if err != nil {
				t.Fatal(err)
			}
			defer baseline.UnsafeRelease()
			defer ixgo.RegisterMemoPlugin(install)
			for _, mode := range []ixgo.Mode{0, ixgo.ExperimentalSupportGC} {
				for _, disabled := range []ixgo.Mode{0, ixgo.DisableMemo} {
					for _, pool := range []int{0, 100000} {
						installs := 0
						ixgo.RegisterMemoPlugin(func(p ixgo.MemoInstaller, fn *ssa.Function) { install(observedReceiverInstaller{p, &installs}, fn) })
						ctx := ixgo.NewContext(mode | disabled)
						ctx.SetLeastCallForEnablePool(pool)
						i, err := ctx.LoadInterp("variants.go", src)
						if err != nil {
							t.Fatal(err)
						}
						for repeat := 0; repeat < 3; repeat++ {
							for _, n := range []int{0, 1, 5} {
								want, err := baseline.RunFunc("Run", n)
								if err != nil {
									t.Fatal(err)
								}
								got, err := i.RunFunc("Run", n)
								if err != nil || got != want {
									t.Fatalf("mode=%v n=%d got=%v err=%v want=%v", mode|disabled, n, got, err, want)
								}
							}
						}
						if disabled == 0 && installs != 4 {
							t.Fatalf("%s mode=%v receiver installs=%d want 4", variant, mode, installs)
						}
						if disabled != 0 && installs != 0 {
							t.Fatal("disabled memo installed")
						}
						i.UnsafeRelease()
					}
				}
			}
		})
	}
}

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
 func(p *S)BoolResult(n int)bool{return p.Flag}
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
	for _, name := range []string{"Loop", "LocalBad", "RemoteIndex", "ChannelParameter", "ReadGlobal", "WriteInput", "BoolResult", "StringField", "BoolStore", "OtherReceiver", "FieldPointer", "StringResult", "Escape"} {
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

type observedScalarInstaller struct {
	ixgo.MemoInstaller
	installs *int
}

func (p observedScalarInstaller) InstallScalarMemo() {
	(*p.installs)++
	p.MemoInstaller.InstallScalarMemo()
}

// The optimizer must not hide calls from instrumentation or the interactive evaluator.
func TestMemoCompilationModes(t *testing.T) {
	var installs int
	ixgo.RegisterMemoPlugin(func(p ixgo.MemoInstaller, fn *ssa.Function) {
		if fn.Name() == "fib" {
			install(observedScalarInstaller{p, &installs}, fn)
		}
	})
	t.Cleanup(func() { ixgo.RegisterMemoPlugin(install) })
	for _, tc := range []struct {
		name  string
		mode  ixgo.Mode
		setup func(*ixgo.Context)
		want  int
	}{
		{"normal", 0, nil, 1}, {"cliGC", ixgo.ExperimentalSupportGC, nil, 1}, {"disabled", ixgo.DisableMemo, nil, 0}, {"tracing", ixgo.EnableTracing, nil, 0},
		{"debug", 0, func(c *ixgo.Context) { c.SetDebug(func(*ixgo.DebugInfo) {}) }, 0},
		{"hook", 0, func(c *ixgo.Context) { c.SetFuncHook(func(*ixgo.FuncInfo) {}, nil) }, 0},
		{"tracked", 0, func(c *ixgo.Context) {
			tr := ixgo.NewExecutionTracker(nil)
			t.Cleanup(tr.Close)
			c.SetExecutionTracker(tr)
		}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installs = 0
			c := ixgo.NewContext(tc.mode)
			if tc.setup != nil {
				tc.setup(c)
			}
			_, err := c.LoadInterp("modes.go", `package main;func fib(n int)int{if n<2{return n};return fib(n-1)+fib(n-2)}`)
			if err != nil || installs != tc.want {
				t.Fatalf("memo installs=%d, want %d; compile error: %v", installs, tc.want, err)
			}
		})
	}
}

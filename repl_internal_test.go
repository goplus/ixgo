package ixgo

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/ssa"
)

func TestReplEvalOwnership(t *testing.T) {
	r := NewRepl(NewContext(0))
	if err := r.beginEval(0); err == nil || !strings.Contains(err.Error(), "cannot identify") {
		t.Fatalf("beginEval(0) = %v", err)
	}
	if err := r.beginEval(GoroutineID()); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		v, _ := r.ctx.override.Load("main." + replEval)
		v.(reflect.Value).Interface().(func(...interface{}))(99)
		_, _, err := r.Eval("42")
		done <- err
	}()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "already in progress") {
		t.Fatalf("concurrent Eval = %v", err)
	}
	if len(r.lastEval) != 0 {
		t.Fatalf("background callback recorded %v", r.lastEval)
	}
	for _, arg := range []interface{}{nil, "not a call", (*ssa.Call)(nil)} {
		r.ctx.evalCallFn(nil, arg)
	}
}

func TestReplMissingInitLayout(t *testing.T) {
	for _, tc := range []struct {
		previous, current *Compiler
	}{
		{nil, &Compiler{}},
		{&Compiler{}, &Compiler{replInit: &replInitLayout{}}},
	} {
		r := &Repl{compiler: tc.previous}
		if err := r.runInit(tc.current, nil, nil); err == nil || !strings.Contains(err.Error(), "missing REPL initialization layout") {
			t.Fatalf("runInit = %v", err)
		}
	}
}

func TestReplCompileInitBoundaryErrors(t *testing.T) {
	for _, tc := range []struct {
		name, declarations, want string
	}{
		{"missing", "", "missing REPL initialization boundary"},
		{"duplicate", "var _ = " + replInitMarker + "()\nvar _ = " + replInitMarker + "()", "multiple REPL initialization boundaries"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(0)
			ctx.SetEvalMode(true)
			pkg, err := ctx.LoadFile("main.go", "package main\nfunc "+replInitMarker+"() int { return 0 }\n"+tc.declarations)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := NewCompiler(ctx, pkg, nil).NewInterp(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewInterp() = %v; want %q", err, tc.want)
			}
		})
	}
}

func TestReplRejectsInvalidInitLayout(t *testing.T) {
	r := NewRepl(NewContext(0))
	for _, input := range []string{"var count int", "func init() { count++ }"} {
		if _, _, err := r.Eval(input); err != nil {
			t.Fatal(err)
		}
	}
	// An incremental revision must still contain the previously executed init.
	pkg, err := r.ctx.LoadFile("main.go", "package main\n"+
		"func "+replInitMarker+"() int { return 0 }\nvar _ = "+replInitMarker+"()")
	if err != nil {
		t.Fatal(err)
	}
	c := NewCompiler(r.ctx, pkg, nil)
	i, err := c.NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.runInit(c, i, pkg); err == nil || !strings.Contains(err.Error(), "invalid REPL initializer layout") {
		t.Fatalf("runInit = %v", err)
	}
	// Guard against an expected init call being unreachable from the resume PC.
	resume := *c.replInit
	resume.calls = []int{len(c.replFunctions[pkg.Func("init")].Instrs)}
	if _, err := r.runFuncEx(c, i, pkg, "init", nil, &resume); err == nil || !strings.Contains(err.Error(), "skipped 0 of 1 previous init calls") {
		t.Fatalf("runFuncEx = %v", err)
	}
}

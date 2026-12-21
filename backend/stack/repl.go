package stack

import (
	"reflect"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/replstate"
	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

type replRunState struct {
	*compilation
	*replstate.State
	pkg     *ssa.Package
	layouts map[string]replstate.Layout
	capture func([]reflect.Type, []any)
}

func runREPL(ctx *ixgo.Context, pkg *ssa.Package, prev *replRunState, config interp.Config, resolve func(string) (reflect.Value, bool), hook func(*ssa.Function) (interp.Instruction, interp.Instruction), capture func([]reflect.Type, []any)) (*interp.Interp, *replRunState, error) {
	var last *replstate.State
	if prev != nil {
		last = prev.State
	}
	st := &replRunState{State: replstate.Next(last), pkg: pkg, capture: capture, layouts: make(map[string]replstate.Layout)}
	c := &Compiler{ctx: ctx, Config: config, ResolveHost: resolve, funcHook: hook}
	b, err := c.compileState(pkg, st)
	if err != nil {
		return nil, nil, err
	}
	st.compilation = b
	err = st.Run(last, pkg, b.runtime, func(fn *ssa.Function) *interp.Function {
		if fn == nil || fn.Pkg == nil || (fn.Pkg != pkg && (reg.HasDirectCalls(fn.Pkg.Pkg.Path()) || ctx.SourcePackage(fn.Pkg.Pkg.Path()) == nil)) {
			return nil
		}
		return b.functions[fn]
	}, st.layouts, func(f *interp.Function, pc int) { f.Instructions[pc] = func(*interp.Frame) {} })
	if err != nil {
		return nil, nil, err
	}
	return b.runtime, st, nil
}

func (b *compilation) captureReplCall(call *ssa.Call, vs ...any) {
	if b.repl.capture == nil {
		return
	}
	results := replstate.CallResults(call)
	if results == nil || len(vs) == 0 {
		return
	}
	ts := make([]reflect.Type, len(vs))
	for i := range ts {
		ts[i] = b.runtimeType(results.At(i).Type())
	}
	b.repl.capture(ts, vs)
}

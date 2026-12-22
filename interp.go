package ixgo

import (
	"context"
	"fmt"
	"strings"

	core "github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

type Value = core.Value
type Tuple = core.Tuple
type Function = core.Function
type value = core.Value
type register = core.Register

// InterpConfig is the configuration shared by the root facade and core Interp.
type InterpConfig = core.Config

type Interp struct {
	*core.Interp
	ctx     *Context
	mainpkg *ssa.Package
	symbols map[string]Value
}

func newInterpFacade(ctx *Context, pkg *ssa.Package, coreInterp *core.Interp) *Interp {
	return &Interp{Interp: coreInterp, ctx: ctx, mainpkg: pkg}
}
func (i *Interp) GetSymbol(name string) (Value, bool) {
	if v, ok := i.symbols[name]; ok {
		return v, true
	}
	return i.Interp.GetSymbol(name)
}
func (i *Interp) SetSymbol(name string, v Value) {
	if i.symbols == nil {
		i.symbols = make(map[string]Value)
	}
	i.symbols[name] = v
}
func (i *Interp) runProgram(ctx context.Context, input string, args []string) (int, error) {
	return i.Interp.RunProgram(ctx, func() func() {
		return installCommandState(input, args, false).restore
	})
}
func NewInterp(ctx *Context, pkg *ssa.Package) (*Interp, error) { return newInterp(ctx, pkg, nil) }
func newInterp(ctx *Context, pkg *ssa.Package, settings *InterpConfig) (*Interp, error) {
	_, backend, err := registeredBackends.selectBackend(ctx.Backend)
	if err != nil {
		return nil, err
	}
	config := ctx.interpConfig()
	if settings != nil {
		config = *settings
		if config.CallForPool == 0 {
			config.CallForPool = ctx.callForPool
		}
		if config.Output == nil {
			config.Output = ctx.output
		}
		if config.ExecutionTracker == nil {
			config.ExecutionTracker = ctx.execution
		}
		ctx.bindDiagnostics(&config)
	}
	if config.NewPanic == nil {
		config.NewPanic = newScriptPanic
	}
	r, err := backend.Compile(ctx, pkg, ctx.compileOptions(config, ctx.LookupExternal))
	if err != nil {
		return nil, err
	}
	return newInterpFacade(ctx, pkg, r), nil
}

type frame = core.Frame
type function = core.Function

func (ctx *Context) interpConfig() core.Config {
	config := core.Config{CallForPool: ctx.callForPool, DisableRecover: ctx.Mode&DisableRecover != 0, DisableDynamicFuncCallAnalysis: ctx.Mode&DisableDynamicFuncCallAnalysis != 0, EnablePrintAny: ctx.Mode&EnablePrintAny != 0, EnableTracing: ctx.Mode&EnableTracing != 0, ExecutionTracker: ctx.execution, Output: ctx.output, NewPanic: newScriptPanic}
	ctx.bindDiagnostics(&config)
	return config
}

func newScriptPanic(fr *core.Frame, value Value) error {
	var stack strings.Builder
	for ; fr != nil && fr.Function != nil; fr = fr.Caller {
		fn := fr.Function
		pos := fn.PositionForPC(fr.PC - 1)
		fmt.Fprintf(&stack, "%s()\n\t%s:%d\n", fn.Metadata.RuntimeName, pos.Filename, pos.Line)
	}
	return PanicError{Value: value, stack: []byte(stack.String())}
}

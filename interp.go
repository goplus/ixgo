package ixgo

import (
	"fmt"
	"reflect"
	"strings"

	core "github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

// Compiler is the common facade for the interpreter backend selected by Context.Backend.
type Compiler interface {
	MainPkg() *ssa.Package
	GetSymbol(string) (ssa.Member, bool)
	NewInterp() (*Interp, error)
	NewInterpWithConfig(InterpConfig) (*Interp, error)
}

type compiler struct {
	ctx *Context
	pkg *ssa.Package
}

func NewCompiler(ctx *Context, pkg *ssa.Package) Compiler {
	return &compiler{ctx: ctx, pkg: pkg}
}

func (c *compiler) MainPkg() *ssa.Package { return c.pkg }

func (c *compiler) GetSymbol(key string) (ssa.Member, bool) {
	pkg := c.pkg
	if pkg == nil {
		return nil, false
	}
	if dot := strings.LastIndexByte(key, '.'); dot >= 0 {
		qualifier := key[:dot]
		key = key[dot+1:]
		pkg = c.symbolPackage(qualifier)
		if pkg == nil {
			return nil, false
		}
	}
	m, ok := pkg.Members[key]
	return m, ok
}

func (c *compiler) symbolPackage(qualifier string) *ssa.Package {
	pkg := c.pkg
	if qualifier == pkg.Pkg.Path() || qualifier == pkg.Pkg.Name() {
		return pkg
	}
	var byName *ssa.Package
	ambiguous := false
	for _, p := range pkg.Prog.AllPackages() {
		if p.Pkg.Path() == qualifier {
			return p
		}
		if p.Pkg.Name() == qualifier {
			ambiguous = byName != nil
			byName = p
		}
	}
	if ambiguous {
		return nil
	}
	return byName
}

func (c *compiler) NewInterp() (*Interp, error) {
	return newInterp(c.ctx, c.pkg, nil)
}

func (c *compiler) NewInterpWithConfig(cfg InterpConfig) (*Interp, error) {
	return newInterp(c.ctx, c.pkg, &cfg)
}

type Value = core.Value
type Tuple = core.Tuple
type Function = core.Function
type value = core.Value
type register = core.Register

// InterpConfig is the configuration shared by the root package and core Interp.
type InterpConfig = core.Config

type Interp = core.Interp

func NewInterp(ctx *Context, pkg *ssa.Package) (*Interp, error) {
	return newInterp(ctx, pkg, nil)
}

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
	if config.NewFatal == nil {
		config.NewFatal = newScriptFatal
	}
	r, err := backend.Compile(ctx, pkg, ctx.compileOptions(config, ctx.LookupExternal))
	if err != nil {
		return nil, err
	}
	return r, nil
}

type frame = core.Frame
type function = core.Function

func (ctx *Context) interpConfig() core.Config {
	config := core.Config{CallForPool: ctx.callForPool, DisableRecover: ctx.Mode&DisableRecover != 0, DisableDynamicFuncCallAnalysis: ctx.Mode&DisableDynamicFuncCallAnalysis != 0, EnablePrintAny: ctx.Mode&EnablePrintAny != 0, EnableTracing: ctx.Mode&EnableTracing != 0, ExecutionTracker: ctx.execution, Output: ctx.output, NewPanic: newScriptPanic, NewFatal: newScriptFatal}
	ctx.bindDiagnostics(&config)
	return config
}

func scriptStack(fr *core.Frame) []byte {
	var stack strings.Builder
	for ; fr != nil && fr.Function != nil; fr = fr.Caller {
		fn := fr.Function
		pos := fn.PositionForPC(fr.PC - 1)
		fmt.Fprintf(&stack, "%s()\n\t%s:%d\n", fn.Metadata.RuntimeName, pos.Filename, pos.Line)
	}
	return []byte(stack.String())
}

func newScriptPanic(fr *core.Frame, value Value) error {
	return PanicError{Value: value, stack: scriptStack(fr)}
}

func newScriptFatal(fr *core.Frame, value Value) error {
	return FatalError{Value: value, stack: scriptStack(fr)}
}

type ExecutionTracker = core.ExecutionTracker
type ExecutionPosition = core.ExecutionPosition
type ExecutionOptions = core.ExecutionOptions
type ExecutionFrame = core.ExecutionFrame

func NewExecutionTracker(hook func(ExecutionPosition), options ...ExecutionOptions) *ExecutionTracker {
	return core.NewExecutionTracker(hook, options...)
}

func (ctx *Context) compileOptions(config InterpConfig, resolve func(string) (reflect.Value, bool)) CompileOptions {
	opts := CompileOptions{Config: config, ResolveHost: resolve}
	entry, leave := ctx.entryFunc, ctx.leaveFunc
	if entry != nil || leave != nil {
		opts.FuncHook = func(fn *ssa.Function) (onEntry, onLeave core.Instruction) {
			bind := func(hook func(*FuncInfo)) core.Instruction {
				return func(fr *Frame) { hook(&FuncInfo{Function: fn, Frame: fr, fset: fn.Prog.Fset}) }
			}
			if entry != nil {
				onEntry = bind(entry)
			}
			if leave != nil {
				onLeave = bind(leave)
			}
			return
		}
	}
	return opts
}

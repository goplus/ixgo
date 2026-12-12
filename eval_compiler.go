package ixgo

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// EvalCompiler compiles one revision of an evaluation session and retains the
// function bindings and initialization boundary needed for incremental execution.
// It is single-use for compilation.
type EvalCompiler struct {
	compiler   *Compiler
	boundary   string
	funcs      map[*ssa.Function]*function
	initLayout *evalInitLayout
}

// NewEvalCompiler creates a compiler for one evaluation revision. boundary names
// the package initializer marker; an empty name disables boundary collection.
// To allow unused imports, call SetEvalMode before loading the package.
func NewEvalCompiler(ctx *Context, pkg *ssa.Package, boundary string) *EvalCompiler {
	return &EvalCompiler{compiler: NewCompiler(ctx, pkg, nil), boundary: boundary}
}

// MainPkg returns the source package being compiled.
func (c *EvalCompiler) MainPkg() *ssa.Package {
	return c.compiler.MainPkg()
}

// GetSymbol looks up an SSA member by name, optionally qualified by package
// name or import path. It does not require a compiled interpreter.
func (c *EvalCompiler) GetSymbol(key string) (ssa.Member, bool) {
	return c.compiler.GetSymbol(key)
}

func (c *EvalCompiler) collect(index *functionIndex) error {
	var layout *evalInitLayout
	if f := index.recordFor(c.MainPkg().Func("init")); c.boundary != "" && f != nil && f.started {
		var err error
		layout, err = buildEvalInitLayout(f, c.boundary)
		if err != nil {
			return err
		}
	}
	c.initLayout = layout
	c.funcs = make(map[*ssa.Function]*function, len(index.funcs))
	for fn, f := range index.funcs {
		if f != nil && f.started {
			c.funcs[fn] = f.fn
		}
	}
	return nil
}

// NewInterp compiles the package and creates an interpreter with fresh globals.
func (c *EvalCompiler) NewInterp() (*Interp, error) {
	return c.NewInterpWithPrevious(nil)
}

// NewInterpWithPrevious compiles the next revision of a package in the same
// eval session and shares storage for matching globals. Those globals must
// retain their types. A nil previous starts with fresh storage.
func (c *EvalCompiler) NewInterpWithPrevious(previous *Interp) (*Interp, error) {
	if c.MainPkg() == nil {
		return nil, fmt.Errorf("ixgo: missing package for evaluation")
	}
	if err := c.compiler.beginCompile(); err != nil {
		return nil, err
	}
	var globals map[string]interface{}
	if previous != nil {
		globals = previous.globals
	}
	return c.compiler.buildInterp(globals, c.collect)
}

// CompiledFunc returns the callable binding of an SSA function in an evaluator.
// Use the interpreter produced by this compiler.
func (c *EvalCompiler) CompiledFunc(i *Interp, fn *ssa.Function) (Value, bool) {
	if fn.Signature.TypeParams().Len() != 0 {
		return nil, false
	}
	if f := c.funcs[fn]; f != nil && f.Interp == i {
		return f.makeFunction(i.toType(fn.Type()), nil).Interface(), true
	}
	if ext, ok := findExternFunc(i, fn); ok {
		return ext.Interface(), true
	}
	return nil, false
}

// evalInitLayout describes the source boundary and declared init calls in a
// compiled package initializer.
type evalInitLayout struct {
	start, block int
	calls        []evalInitCall
}

type evalInitCall struct {
	pc   int
	name string
}

func buildEvalInitLayout(f *compileFunction, boundary string) (*evalInitLayout, error) {
	var layout *evalInitLayout
	var calls []evalInitCall
	for pc, instr := range f.ssaInstrs {
		call, ok := instr.(*ssa.Call)
		if !ok {
			continue
		}
		callee := call.Call.StaticCallee()
		if callee == nil || callee.Pkg != f.Fn.Pkg {
			continue
		}
		switch name := callee.Name(); {
		case name == boundary:
			if layout != nil {
				return nil, fmt.Errorf("multiple incremental initialization boundaries")
			}
			layout = &evalInitLayout{start: pc + 1, block: instr.Block().Index}
		case strings.HasPrefix(name, "init#"):
			calls = append(calls, evalInitCall{pc: pc, name: name})
		}
	}
	if layout != nil {
		layout.calls = calls
	}
	return layout, nil
}

// RunIncrementalInit runs the package initializer for an append-only session.
// For incremental revisions, define a no-op function with the name passed
// to NewEvalCompiler and an int result. Call it once from a package-level
// blank variable initializer between the old and new declarations.
// Previous must be the last successful revision; share its global storage via
// NewInterpWithPrevious. A nil previous runs the complete initializer.
func (c *EvalCompiler) RunIncrementalInit(previous *EvalCompiler) error {
	if previous == nil {
		_, err := c.RunIncremental(c.MainPkg(), "init", nil, 0)
		return err
	}
	if c.initLayout == nil {
		return fmt.Errorf("current revision is missing an incremental initialization boundary")
	}
	if previous.initLayout == nil {
		return fmt.Errorf("previous revision is missing an incremental initialization boundary")
	}
	layout := *c.initLayout
	n := len(previous.initLayout.calls)
	if len(layout.calls) < n {
		return fmt.Errorf("incremental init call count decreased from %d to %d", n, len(layout.calls))
	}
	layout.calls = layout.calls[:n]
	for j, call := range layout.calls {
		if call.name != previous.initLayout.calls[j].name || call.pc < layout.start {
			return fmt.Errorf("incremental init call %d changed or precedes the boundary", j+1)
		}
	}
	_, err := c.runIncremental(c.MainPkg(), "init", nil, 0, &layout)
	return err
}

// FunctionState holds the execution state of an incremental package function.
type FunctionState struct {
	fr *frame
	pc int
}

// RunIncremental executes a REPL-style fragment compiled as a package function
// with no arguments or results. Use Interp.RunFunc for a complete function call
// with normal exit checks, defer/recover handling, and frame cleanup.
//
// A non-nil previous must come from the prior revision of the same function.
// Revisions must preserve the layout and types of the old register prefix;
// they may append registers. Execution resumes rewind instructions before
// the prior revision's final instruction. The resume point must be valid with
// a fresh frame's block and predecessor state; only the register values and
// instruction position are restored.
func (c *EvalCompiler) RunIncremental(pkg *ssa.Package, name string, previous *FunctionState, rewind int) (state *FunctionState, err error) {
	return c.runIncremental(pkg, name, previous, rewind, nil)
}

func (c *EvalCompiler) runIncremental(pkg *ssa.Package, name string, previous *FunctionState, rewind int, initLayout *evalInitLayout) (state *FunctionState, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case exitPanic:
			err = ExitError(int(p))
		case error:
			err = p
		default:
			err = fmt.Errorf("%v", p)
		}
	}()
	fn := pkg.Func(name)
	if fn == nil {
		return nil, fmt.Errorf("no function %v", name)
	}
	pfn := c.funcs[fn]
	if pfn == nil || pfn.Interp == nil || pfn.narg != 0 || pfn.nres != 0 || pfn.nenv != 0 {
		return nil, fmt.Errorf("no executable function %v", name)
	}
	i := pfn.Interp
	fr := pfn.allocFrame(rootFrame())
	var skip []evalInitCall
	if initLayout != nil {
		skip = initLayout.calls
		fr.ipc = int32(initLayout.start)
		fr.block = int32(initLayout.block)
	} else if previous != nil {
		if previous.fr == nil || previous.fr.pfn == nil || previous.fr.pfn.Interp == nil {
			return nil, fmt.Errorf("invalid previous frame for %v", name)
		}
		if rewind < 0 || rewind > previous.pc || previous.pc-rewind >= len(pfn.Instrs) {
			return nil, fmt.Errorf("invalid resume position for %v", name)
		}
		// Restore user registers after the optional execution-tracking slot.
		dst, src := fr.stack, previous.fr.stack
		if i.execution != nil {
			dst = dst[int(fr.pfn.executionReg())+1:]
		}
		if previous.fr.pfn.Interp.execution != nil {
			src = src[int(previous.fr.pfn.executionReg())+1:]
		}
		if len(dst) < len(src) {
			return nil, fmt.Errorf("incompatible resume frame for %v: %d registers, previous frame has %d", name, len(dst), len(src))
		}
		copy(dst, src)
		fr.ipc = int32(previous.pc - rewind)
	}
	if tracker := i.execution; tracker != nil {
		tracker.enter(fr)
		defer tracker.leave(fr)
	}
	var pc, skipped int
	for fr.ipc != -1 {
		if skipped < len(skip) && int(fr.ipc) == skip[skipped].pc {
			skipped++
			fr.ipc++
			continue
		}
		fn := fr.pfn.Instrs[fr.ipc]
		pc = int(fr.ipc)
		fr.ipc++
		fn(fr)
	}
	if skipped != len(skip) {
		return nil, fmt.Errorf("initializer layout changed: skipped %d of %d calls", skipped, len(skip))
	}
	return &FunctionState{fr: fr, pc: pc}, nil
}

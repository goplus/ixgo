/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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
	"go/ast"
	"go/token"
	"go/types"

	core "github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

// SetDebug enables debug metadata and sets the callback for subsequent
// compilations.
func (ctx *Context) SetDebug(fn func(*DebugInfo)) {
	ctx.debugFunc = fn
	ctx.enableDebug()
}

// SetExecutionTracker binds a tracker to subsequently compiled interpreters.
// Set it before loading code, never concurrently with compilation. Nil disables
// tracking but leaves existing debug metadata enabled. SetDebug and SetFuncHook
// remain independent.
func (ctx *Context) SetExecutionTracker(tracker *ExecutionTracker) {
	ctx.execution = tracker
	if tracker != nil {
		ctx.enableDebug()
	}
}

func (ctx *Context) enableDebug() {
	ctx.BuilderMode |= ssa.GlobalDebug
	if ctx.Builder != nil {
		ctx.Builder.Reset()
	}
}

// FuncInfo describes an interpreted function invocation. Its embedded Frame is
// valid only during the hook callback and must not be retained.
type FuncInfo struct {
	*ssa.Function
	*Frame
	fset *token.FileSet
}

// Position returns the function declaration position, not the call or exit site.
func (i *FuncInfo) Position() token.Position {
	return i.fset.Position(i.Pos())
}

// SetFuncHook sets callbacks invoked when an interpreted function is entered
// and when it exits. Either callback may be nil. The leave callback runs after
// user defers, including when the function unwinds due to panic, runtime.Goexit,
// or os.Exit. These are interpreter exit notifications; they do not imply that
// real Go executes defers on os.Exit.
//
// Hooks are captured when functions are compiled by NewInterp. Set them before
// compilation; later changes do not affect already compiled functions. Do not
// call SetFuncHook concurrently with compilation. Callbacks may run concurrently
// from interpreted goroutines and must synchronize any shared state. FuncInfo
// and its embedded Frame must not be retained after the callback returns.
//
// A non-nil leave callback adds an internal defer and enables panic unwinding
// for each interpreted function, adding execution overhead. Functions compiled
// without hooks retain their usual execution paths.
func (ctx *Context) SetFuncHook(entry func(*FuncInfo), leave func(*FuncInfo)) {
	ctx.entryFunc = entry
	ctx.leaveFunc = leave
}

// SetPanic sets the panic callback for subsequently created interpreters.
func (ctx *Context) SetPanic(fn func(*PanicInfo)) {
	ctx.panicFunc = fn
}

func (ctx *Context) bindDiagnostics(config *InterpConfig) {
	if debug := ctx.debugFunc; debug != nil && config.Debug == nil {
		config.Debug = func(ref core.DebugRef) {
			info := &DebugInfo{function: ref.Function, pos: ref.Pos, object: ref.Object, Expr: ref.Expr, IsAddr: ref.IsAddr, fset: ref.FileSet}
			if v, ok := ref.Object.(*types.Var); ok {
				info.toValue = func() (*types.Var, interface{}, bool) { return v, ref.Value, true }
			}
			debug(info)
		}
	}
	if onPanic := ctx.panicFunc; onPanic != nil && config.PanicFunc == nil {
		config.PanicFunc = func(fr *Frame, source core.Source, err error) error {
			info := &PanicInfo{Frame: fr, funcInstr: source, Error: err}
			if fr != nil && fr.Function != nil {
				info.parent, info.fset = fr.Function, fr.Function.Metadata.FileSet
			}
			if source == nil {
				var pos token.Pos
				if info.parent != nil {
					pc := int(fr.PC) - 1
					if pc >= 0 && pc < len(info.parent.Metadata.SourcePositions) {
						pos = info.parent.Metadata.SourcePositions[pc]
					}
				}
				info.funcInstr = obj.Source{Position: pos, Text: "panic"}
			}
			onPanic(info)
			return info.Error
		}
	}
}

type Frame = frame

type PanicInfo struct {
	funcInstr
	*Frame
	parent *function
	fset   *token.FileSet
	Error  error // PanicError / FatalError / PlainError / RuntimeError
}

// FileSet returns the source file set for this diagnostic. Use it to resolve
// Pos and Parent().Pos(). A loaded bytecode program has its own file set.
// The returned file set should be treated as read-only. FileSet returns nil
// if no file set is available.
func (i *PanicInfo) FileSet() *token.FileSet {
	if i == nil {
		return nil
	}
	return i.fset
}

func (i *PanicInfo) Position() token.Position {
	if i == nil || i.fset == nil || i.funcInstr == nil {
		return token.Position{}
	}
	return i.fset.Position(i.Pos())
}

// FunctionInfo describes a function for diagnostics.
type FunctionInfo interface {
	Name() string
	String() string
	Type() types.Type
	// Pos returns the function declaration position, or token.NoPos if it is
	// unavailable. For functions returned by PanicInfo.Parent, use PanicInfo.FileSet
	// to resolve the position.
	Pos() token.Pos
}

// functionInfo describes the executable without consulting SSA.
type functionInfo struct{ fn *function }

func (f functionInfo) Name() string     { return functionInfoName(f.fn) }
func (f functionInfo) String() string   { return functionInfoString(f.fn) }
func (f functionInfo) Type() types.Type { return functionInfoType(f.fn) }
func (f functionInfo) Pos() token.Pos   { return functionInfoPos(f.fn) }

func functionInfoName(f *function) string {
	if f == nil {
		return ""
	}
	return f.Metadata.ShortName
}

func functionInfoString(f *function) string {
	if f == nil {
		return ""
	}
	return f.Metadata.Name
}

func functionInfoType(f *function) types.Type {
	if f == nil || f.Metadata.Signature == nil {
		return nil
	}
	return f.Metadata.Signature
}

func functionInfoPos(f *function) token.Pos {
	if f == nil {
		return token.NoPos
	}
	return f.Metadata.Entry
}

// Parent returns the executable function metadata associated with the diagnostic,
// or nil if unknown. The result is never an SSA object.
func (i *PanicInfo) Parent() FunctionInfo {
	if i == nil || i.parent == nil {
		return nil
	}
	return functionInfo{fn: i.parent}
}

// FunctionName identifies the executing function without exposing compiler objects.
func (i *PanicInfo) FunctionName() string {
	if i == nil {
		return ""
	}
	if source, ok := i.funcInstr.(interface{ FunctionName() string }); ok {
		if name := source.FunctionName(); name != "" {
			return name
		}
	}
	if fn := i.Parent(); fn != nil {
		return fn.String()
	}
	return ""
}

type funcInstr interface {
	Pos() token.Pos
	String() string
}

type DebugInfo struct {
	function string
	pos      token.Pos
	object   types.Object
	Expr     ast.Expr
	IsAddr   bool
	fset     *token.FileSet
	toValue  func() (*types.Var, interface{}, bool)
}

func (i *DebugInfo) FunctionName() string {
	if i == nil {
		return ""
	}
	return i.function
}
func (i *DebugInfo) Pos() token.Pos {
	if i == nil {
		return token.NoPos
	}
	return i.pos
}
func (i *DebugInfo) Object() types.Object {
	if i == nil {
		return nil
	}
	return i.object
}
func (i *DebugInfo) Position() token.Position {
	if i == nil || i.fset == nil {
		return token.Position{}
	}
	return i.fset.Position(i.Pos())
}
func (i *DebugInfo) AsVar() (*types.Var, interface{}, bool) {
	if i != nil && i.toValue != nil {
		return i.toValue()
	}
	return nil, nil, false
}
func (i *DebugInfo) AsFunc() (*types.Func, bool) { v, ok := i.Object().(*types.Func); return v, ok }
func (i *DebugInfo) Name() string {
	if o := i.Object(); o != nil {
		return o.Name()
	}
	return ""
}
func (i *DebugInfo) String() string {
	if o := i.Object(); o != nil {
		return o.String()
	}
	return ""
}

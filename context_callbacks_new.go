//go:build !ixgo_legacy_stack

package ixgo

import (
	"go/token"
	"go/types"
	"reflect"

	core "github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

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

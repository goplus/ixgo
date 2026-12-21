package ixgo

import (
	"github.com/goplus/ixgo/internal/ssamemo"
	"golang.org/x/tools/go/ssa"
)

type MemoInstaller = ssamemo.MemoInstaller
type MemoReceiverPlan = ssamemo.MemoReceiverPlan
type MemoReceiverUpdate = ssamemo.MemoReceiverUpdate
type MemoReceiverState = ssamemo.MemoReceiverState

// MemoPlugin is called for each eligible function when an optional memo package is registered.
type MemoPlugin func(MemoInstaller, *ssa.Function)

var memoPlugin MemoPlugin

// RegisterMemoPlugin enables an optional optimizer package.
// Register before compiling; passing nil disables the optimizer.
// The plugin API is experimental and may change without notice.
func RegisterMemoPlugin(plugin MemoPlugin) { memoPlugin = plugin }

// MemoOptimizer returns the plugin for a subsequent backend compilation.
func (ctx *Context) MemoOptimizer() MemoPlugin {
	if ctx.Mode&(DisableMemo|EnableTracing) != 0 || ctx.BuilderMode&ssa.GlobalDebug != 0 || ctx.execution != nil || ctx.evalMode {
		return nil
	}
	if ctx.entryFunc != nil || ctx.leaveFunc != nil || ctx.debugFunc != nil || ctx.evalCallFn != nil {
		return nil
	}
	return memoPlugin
}

//go:build !ixgo_legacy_stack

package ixgo

import core "github.com/goplus/ixgo/internal/interp"

type ExecutionTracker = core.ExecutionTracker
type ExecutionPosition = core.ExecutionPosition
type ExecutionOptions = core.ExecutionOptions
type ExecutionFrame = core.ExecutionFrame

func NewExecutionTracker(hook func(ExecutionPosition), options ...ExecutionOptions) *ExecutionTracker {
	return core.NewExecutionTracker(hook, options...)
}

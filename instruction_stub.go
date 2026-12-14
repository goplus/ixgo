//go:build !instruction

package ixgo

import "go/types"

const instructionSupported = false

// typedInstruction is empty in the default build; descriptions are available
// in the instruction-tagged build.
type typedInstruction struct{}

func bindRuntimeRegisters(*typedInstruction) {}

func makeInstruction(*Interp, typedInstruction, ...func(*DebugInfo)) func(*frame) { return nil }

type dispatchInstruction struct{}

func runBytecodeDispatch(*frame) { panic("instruction backend requires the instruction build tag") }

type numericPlan struct{}

type numericFrameStorage struct{}

type bytecodeExecution struct{}

func (*function) hasBytecodeDispatch() bool    { return false }
func (*function) clearBytecodeExecution()      {}
func (*function) setBytecodeRecover(int32)     {}
func (*function) bytecodeRecoverOffset() int32 { return 0 }

type bytecodeBindings struct{}

func (*bytecodeBindings) hasLoadedBytecode() bool                    { return false }
func (*bytecodeBindings) lookupBytecodeMethod(*types.Func) *function { return nil }

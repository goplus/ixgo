//go:build !instruction

package ixgo

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

const instructionSupported = false

// typedInstruction is empty in the default build; descriptions are available
// in the instruction-tagged build.
type typedInstruction struct{}

func describeCallResults(*compileFunction, ssa.Value) []register { return nil }
func bindRuntimeRegisters(*typedInstruction)                     {}

func describeInstruction(*compileFunction, ssa.Instruction, []*ssa.Value, []register) typedInstruction {
	return typedInstruction{}
}

func makeInstruction(*Interp, typedInstruction, ...func(*DebugInfo)) func(*frame) { return nil }

func planInstructionLayout(*compileFunction, *visitor) {}

func compileInstruction(*compileFunction, ssa.Instruction) (typedInstruction, func(*frame)) {
	panic("instruction backend requires the instruction build tag")
}

type dispatchInstruction struct{}

func finishDispatch(*compileFunction) {}
func runBytecodeDispatch(*frame)      { panic("instruction backend requires the instruction build tag") }

type numericPlan struct{}

type numericFrameStorage struct{}

type bytecodeExecution struct{}

func (*Compiler) captureBytecodeOrigin(*Interp) {}

func (*Compiler) bindBytecodeMembers(*Interp, []*ssa.Package) {}

func captureBytecodeExport(*compileFunction, []register, []int) {}

func (*function) hasBytecodeDispatch() bool    { return false }
func (*function) clearBytecodeExecution()      {}
func (*function) setBytecodeRecover(int32)     {}
func (*function) bytecodeRecoverOffset() int32 { return 0 }

type bytecodeOrigin struct{}

func (*bytecodeOrigin) beginSourceBytecodeCompile()                    {}
func (*bytecodeOrigin) finishSourceBytecodeCompile(string, bool, Mode) {}

func (o *bytecodeOrigin) hasLoadedBytecode() bool { return false }

func (*bytecodeOrigin) lookupBytecodeMethod(*types.Func) *function { return nil }

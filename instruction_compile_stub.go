//go:build !instruction

package ixgo

import "golang.org/x/tools/go/ssa"

func describeCallResults(*compileFunction, ssa.Value) []register { return nil }

func describeInstruction(*compileFunction, ssa.Instruction, []*ssa.Value, []register) typedInstruction {
	return typedInstruction{}
}

func planInstructionLayout(*compileFunction, *visitor) {}

func compileInstruction(*compileFunction, ssa.Instruction) (typedInstruction, func(*frame)) {
	panic("instruction backend requires the instruction build tag")
}

func finishDispatch(*compileFunction) {}

func (*Compiler) captureBytecodeSnapshot(*Interp) {}

func (*Compiler) bindBytecodeMembers(*Interp, []*ssa.Package) {}

func captureBytecodeExport(*compileFunction, []register, []int) {}

type bytecodeSnapshot struct{}

func (*bytecodeSnapshot) beginSourceBytecodeCompile()                    {}
func (*bytecodeSnapshot) finishSourceBytecodeCompile(string, bool, Mode) {}

type bytecodeExportInfo struct{}

func (*function) clearBytecodeExport() {}

// Package ssatrace formats SSA instructions for interpreter tracing.
package ssatrace

import (
	"fmt"

	"golang.org/x/tools/go/ssa"
)

// Text formats instr as a trace line.
func Text(instr ssa.Instruction) string {
	if v, ok := instr.(ssa.Value); ok {
		return fmt.Sprintf("\t%-20T %v = %-40v\t%v\n", instr, v.Name(), instr, v.Type())
	}
	return fmt.Sprintf("\t%-20T %v\n", instr, instr)
}

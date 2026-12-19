package bytecode

import (
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/gcliveness"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

func buildGCPlan(fn *ssa.Function, emitted []ssa.Instruction, regs map[ssa.Value]obj.Register) *bc.GCPlan {
	return gcliveness.Build(fn, emitted, regs, nil)
}

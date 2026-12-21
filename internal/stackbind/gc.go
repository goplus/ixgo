package stackbind

import (
	"maps"
	"slices"

	"github.com/goplus/ixgo/internal/gcliveness"
	"github.com/goplus/ixgo/internal/ssaliveness"
	"golang.org/x/tools/go/ssa"
)

func (c *compiler) bindGC(fn *ssa.Function, instructions []ssa.Instruction, namedResults []register) {
	regs := c.registers
	if len(namedResults) != 0 {
		// Deferred returns reload named result cells after running defers.
		regs = maps.Clone(regs)
		for v, r := range regs {
			if slices.Contains(namedResults, r) {
				delete(regs, v)
			}
		}
	}
	plan := ssaliveness.Build(fn, instructions, regs, c.gcExtraUses)
	c.GCRegsForPC = gcliveness.Cache(plan)
	c.ReleaseOnChannel = true
}

func (c *compiler) gcExtraUses(in ssa.Instruction) []ssa.Value {
	call, ok := in.(ssa.CallInstruction)
	if !ok {
		return nil
	}
	roots := ssaliveness.UintptrCallRoots(call.Common())
	closure, ok := call.Common().Value.(*ssa.MakeClosure)
	if !ok {
		return roots
	}
	if _, sync := in.(*ssa.Call); sync && (c.options.Observe != nil || c.options.EvalCall != nil || c.options.Debug != nil) {
		return roots
	}
	// Lowered closure calls read the binding registers directly.
	return append(roots, closure.Bindings...)
}

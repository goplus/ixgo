package stackbind

import (
	"github.com/goplus/ixgo/internal/gcliveness"
	"golang.org/x/tools/go/ssa"
)

func (c *compiler) uintptrRootRegs(call *ssa.CallCommon) []register {
	if c.options.GC {
		return c.regs(gcliveness.UintptrCallRoots(call))
	}
	return nil
}

func captureRoots(fr *frame, regs []register) []value {
	if len(regs) == 0 {
		return nil
	}
	roots := make([]value, len(regs))
	for j, r := range regs {
		roots[j] = fr.Get(r)
	}
	return roots
}

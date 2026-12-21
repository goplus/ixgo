package bytecode

import (
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/gcliveness"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

func (f *functionCompiler) buildGCPlan() (*bc.GCPlan, map[int][]obj.Register) {
	var values map[ssa.Instruction][]ssa.Value
	var roots map[int][]obj.Register
	for pc, in := range f.sourceInstrs {
		call, ok := in.(ssa.CallInstruction)
		if !ok {
			continue
		}
		vs := gcliveness.UintptrCallRoots(call.Common())
		if len(vs) == 0 {
			continue
		}
		if roots == nil {
			roots = make(map[int][]obj.Register)
			values = make(map[ssa.Instruction][]ssa.Value)
		}
		values[in] = vs
		for _, v := range vs {
			roots[pc] = append(roots[pc], f.reg(v))
		}
	}
	var extraUses func(ssa.Instruction) []ssa.Value
	if roots != nil {
		extraUses = func(in ssa.Instruction) []ssa.Value { return values[in] }
	}
	return gcliveness.Build(f.fn, f.sourceInstrs, f.regs, extraUses), roots
}

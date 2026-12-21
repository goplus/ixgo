package bytecode

import (
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/internal/ssaliveness"
	"golang.org/x/tools/go/ssa"
	"maps"
)

func (f *functionCompiler) buildGCPlan() (*bc.GCPlan, map[int][]obj.Register) {
	var values map[ssa.Instruction][]ssa.Value
	var roots map[int][]obj.Register
	for pc, in := range f.sourceInstrs {
		call, ok := in.(ssa.CallInstruction)
		if !ok {
			continue
		}
		vs := ssaliveness.UintptrCallRoots(call.Common())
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
	regs := f.regs
	if len(f.deferredResults) != 0 {
		regs = maps.Clone(regs)
		for _, alloc := range f.deferredResults {
			if alloc != nil {
				delete(regs, alloc)
			}
		}
	}
	return ssaliveness.Build(f.fn, f.sourceInstrs, regs, extraUses), roots
}

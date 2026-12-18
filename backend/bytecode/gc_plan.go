package bytecode

import (
	"go/types"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

// buildGCPlan mirrors the source compiler's SSA liveness plan after lowering.
// The plan contains only registers and SSA block positions, so it is portable.
func buildGCPlan(fn *ssa.Function, emitted []ssa.Instruction, regs map[ssa.Value]obj.Register) *bc.GCPlan {
	regFor := func(v ssa.Value) obj.Register {
		if v == nil {
			return -1
		}
		if r, ok := regs[v]; ok && hasReferences(v.Type()) {
			return r
		}
		return -1
	}
	plan := &bc.GCPlan{Points: make([]bc.GCPoint, len(emitted))}
	for _, r := range regs {
		if r >= 0 {
			// The type check is recovered through the value map below.
			for v, vr := range regs {
				if vr == r && regFor(v) >= 0 {
					plan.Registers = append(plan.Registers, r)
					break
				}
			}
		}
	}
	slices.Sort(plan.Registers)
	plan.Registers = slices.Compact(plan.Registers)

	liveIn := make([]map[obj.Register]bool, len(fn.Blocks))
	liveOut := make([]map[obj.Register]bool, len(fn.Blocks))
	for i := range fn.Blocks {
		liveIn[i] = make(map[obj.Register]bool)
		liveOut[i] = make(map[obj.Register]bool)
	}
	add := func(dst, src map[obj.Register]bool) {
		for r := range src {
			dst[r] = true
		}
	}
	blockOut := func(b *ssa.BasicBlock) map[obj.Register]bool {
		live := make(map[obj.Register]bool)
		for _, succ := range b.Succs {
			add(live, liveIn[succ.Index])
			for pi, pred := range succ.Preds {
				if pred != b {
					continue
				}
				for _, in := range succ.Instrs {
					phi, ok := in.(*ssa.Phi)
					if !ok {
						break
					}
					if pi < len(phi.Edges) {
						if r := regFor(phi.Edges[pi]); r >= 0 {
							live[r] = true
						}
					}
				}
			}
		}
		return live
	}
	transfer := func(live map[obj.Register]bool, in ssa.Instruction) {
		if v, ok := in.(ssa.Value); ok {
			if r := regFor(v); r >= 0 {
				delete(live, r)
			}
		}
		if _, ok := in.(*ssa.Phi); !ok {
			for _, p := range in.Operands(nil) {
				if p != nil {
					if r := regFor(*p); r >= 0 {
						live[r] = true
					}
				}
			}
		}
		if fn.Recover != nil && in.Block() != fn.Recover {
			add(live, liveIn[fn.Recover.Index])
		}
	}
	for changed := true; changed; {
		changed = false
		for i := len(fn.Blocks) - 1; i >= 0; i-- {
			b := fn.Blocks[i]
			next := blockOut(b)
			liveOut[i] = next
			for j := len(b.Instrs) - 1; j >= 0; j-- {
				transfer(next, b.Instrs[j])
			}
			for r := range next {
				if !liveIn[i][r] {
					liveIn[i][r] = true
					changed = true
				}
			}
		}
	}
	regsFor := func(m map[obj.Register]bool) []obj.Register {
		out := make([]obj.Register, 0, len(m))
		for r := range m {
			out = append(out, r)
		}
		slices.Sort(out)
		return out
	}
	plan.Recover = regsFor(liveIn[func() int {
		if fn.Recover == nil {
			return 0
		}
		return fn.Recover.Index
	}()])
	plan.Blocks = make([]bc.GCBlock, len(fn.Blocks))
	for i, b := range fn.Blocks {
		block := bc.GCBlock{LiveOut: regsFor(liveOut[i]), IsRecover: b == fn.Recover, Transfers: make([]bc.GCTransfer, len(b.Instrs))}
		uses := 0
		for j, in := range b.Instrs {
			tr := bc.GCTransfer{Def: -1, UseStart: len(plan.Uses)}
			if v, ok := in.(ssa.Value); ok {
				tr.Def = regFor(v)
			}
			if _, ok := in.(*ssa.Phi); !ok {
				for _, p := range in.Operands(nil) {
					if p != nil {
						if r := regFor(*p); r >= 0 {
							plan.Uses = append(plan.Uses, r)
						}
					}
				}
			}
			tr.UseEnd = len(plan.Uses)
			block.Transfers[j] = tr
			uses++
		}
		_ = uses
		plan.Blocks[i] = block
	}
	for pc, in := range emitted {
		point := bc.GCPoint{Block: -1}
		if in != nil && in.Block() != nil {
			b := in.Block()
			for j, original := range b.Instrs {
				if original == in {
					point = bc.GCPoint{Block: b.Index, Instr: j}
					break
				}
			}
		}
		plan.Points[pc] = point
	}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if mc, ok := in.(*ssa.MakeClosure); ok {
				if result := regFor(mc); result >= 0 {
					cap := bc.GCCapture{Result: int(result)}
					for _, bind := range mc.Bindings {
						if r := regFor(bind); r >= 0 {
							cap.Binds = append(cap.Binds, int(r))
						}
					}
					plan.Captures = append(plan.Captures, cap)
				}
			}
		}
	}
	return plan
}

func hasReferences(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return false
	case *types.Pointer, *types.Map, *types.Slice, *types.Chan, *types.Signature, *types.Interface:
		return true
	case *types.Array:
		return hasReferences(u.Elem())
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if hasReferences(u.Field(i).Type()) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

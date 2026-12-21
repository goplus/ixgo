package ssaliveness

import (
	"go/types"
	"maps"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

// Build describes live references at emitted instruction boundaries.
// ExtraUses accounts for operands read by lowering that are not explicit in SSA.
func Build(fn *ssa.Function, emitted []ssa.Instruction, regs map[ssa.Value]obj.Register, extraUses func(ssa.Instruction) []ssa.Value) *bc.GCPlan {
	plan := &bc.GCPlan{Points: make([]bc.GCPoint, len(emitted))}
	gcRegs := make(map[ssa.Value]obj.Register)
	for v, r := range regs {
		switch v.(type) {
		case *ssa.Const, *ssa.Global, *ssa.Function, *ssa.Builtin:
			continue
		}
		if hasReferences(v.Type()) {
			gcRegs[v] = r
			plan.Registers = append(plan.Registers, r)
		}
	}
	slices.Sort(plan.Registers)
	regFor := func(v ssa.Value) obj.Register {
		if r, ok := gcRegs[v]; ok {
			return r
		}
		return -1
	}
	liveIn := make([]map[obj.Register]bool, len(fn.Blocks))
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
	// A direct-result call has already filled its elided extract registers.
	emittedExtracts := make(map[*ssa.Extract]bool)
	for _, in := range emitted {
		if ex, ok := in.(*ssa.Extract); ok {
			emittedExtracts[ex] = true
		}
	}
	definition := func(in ssa.Instruction) obj.Register {
		if ex, ok := in.(*ssa.Extract); ok && !emittedExtracts[ex] {
			return -1
		}
		if v, ok := in.(ssa.Value); ok {
			return regFor(v)
		}
		return -1
	}
	var operands []*ssa.Value
	uses := func(in ssa.Instruction, use func(obj.Register)) {
		if _, ok := in.(*ssa.Phi); ok {
			return
		}
		operands = in.Operands(operands[:0])
		for _, p := range operands {
			if p != nil {
				if r := regFor(*p); r >= 0 {
					use(r)
				}
			}
		}
		if extraUses != nil {
			for _, v := range extraUses(in) {
				if r := regFor(v); r >= 0 {
					use(r)
				}
			}
		}
	}
	transfer := func(live map[obj.Register]bool, in ssa.Instruction) {
		if r := definition(in); r >= 0 {
			delete(live, r)
		}
		uses(in, func(r obj.Register) { live[r] = true })
		if fn.Recover != nil && in.Block() != fn.Recover {
			add(live, liveIn[fn.Recover.Index])
		}
	}
	for changed := true; changed; {
		changed = false
		for i := len(fn.Blocks) - 1; i >= 0; i-- {
			b := fn.Blocks[i]
			next := blockOut(b)
			for j := len(b.Instrs) - 1; j >= 0; j-- {
				transfer(next, b.Instrs[j])
			}
			if !maps.Equal(liveIn[i], next) {
				liveIn[i] = next
				changed = true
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
	if fn.Recover != nil {
		plan.Recover = regsFor(liveIn[fn.Recover.Index])
	}
	plan.Blocks = make([]bc.GCBlock, len(fn.Blocks))
	for i, b := range fn.Blocks {
		block := bc.GCBlock{LiveOut: regsFor(blockOut(b)), IsRecover: b == fn.Recover, Transfers: make([]bc.GCTransfer, len(b.Instrs))}
		for j, in := range b.Instrs {
			tr := bc.GCTransfer{Def: definition(in), UseStart: len(plan.Uses)}
			uses(in, func(r obj.Register) { plan.Uses = append(plan.Uses, r) })
			tr.UseEnd = len(plan.Uses)
			block.Transfers[j] = tr
		}
		plan.Blocks[i] = block
	}
	// Emitted instructions retain block order after elision.
	cursors := make([]int, len(fn.Blocks))
	for pc, in := range emitted {
		point := bc.GCPoint{Block: -1}
		if in != nil && in.Block() != nil {
			b := in.Block()
			for cursors[b.Index] < len(b.Instrs) {
				j := cursors[b.Index]
				cursors[b.Index]++
				if b.Instrs[j] == in {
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
		return u.Kind() == types.String || u.Kind() == types.UnsafePointer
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

package bytecodebind

import (
	"reflect"
	"testing"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func coalescePlan(initial int, code ...ex.NumberInstruction) *ex.NumericCode {
	return &ex.NumericCode{
		Initial:  make([]uint64, initial),
		Code:     code,
		Fallback: make(ex.Code, len(code)),
	}
}

func TestCoalesceNumericEarlyReturns(t *testing.T) {
	coalesceNumeric(&ex.NumericCode{}, nil)
	coalesceNumeric(coalescePlan(1, ex.NumberInstruction{Op: ex.NumberFastHost}), nil)
	coalesceNumeric(coalescePlan(1, ex.NumberInstruction{Op: ex.NumberNop}), nil)
	coalesceNumeric(coalescePlan(1, ex.NumberInstruction{Op: ex.NumberNop}), []obj.PC{5})

	// Phi outside every block.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberPhi},
		ex.NumberInstruction{Op: ex.NumberNop},
		ex.NumberInstruction{Op: ex.NumberNop},
	), []obj.PC{1})

	// Phi predecessor out of range.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 1}}},
	), []obj.PC{0})

	// Self-loop phi.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 0}}},
	), []obj.PC{0})
}

func TestCoalesceNumericSuccessors(t *testing.T) {
	// A block whose terminator is a plain instruction falls through to the
	// next block; a phi-only block has no terminator.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberAdd, Dst: 0, X: 1, Y: 1},
		ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{
			Pred:   0,
			Narrow: []ex.NumberMove{{Dst: 0, Src: 1}},
		}}},
	), []obj.PC{0, 1})

	// Duplicate branch successors are deduplicated.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{
			Pred:   1,
			Narrow: []ex.NumberMove{{Dst: 0, Src: 1}},
		}}},
		ex.NumberInstruction{Op: ex.NumberIf, X: 0, Blocks: [2]int32{0, 0}},
	), []obj.PC{0, 1})

	// Out-of-range branch successors abort coalescing.
	coalesceNumeric(coalescePlan(2,
		ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{
			Pred:   1,
			Narrow: []ex.NumberMove{{Dst: 0, Src: 1}},
		}}},
		ex.NumberInstruction{Op: ex.NumberIf, X: 0, Blocks: [2]int32{5, 0}},
	), []obj.PC{0, 1})
}

func TestCoalesceSkipsSelfLoopPhiOnly(t *testing.T) {
	// A self-loop phi in block 1 must not disable coalescing of the ordinary
	// phi in block 2.
	plan := &ex.NumericCode{
		Initial:  make([]uint64, 4),
		Fallback: make(ex.Code, 5),
		Code: []ex.NumberInstruction{
			{Op: ex.NumberJump, Blocks: [2]int32{1, 0}, PCs: [2]obj.PC{1, 0}},
			{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 1, Narrow: []ex.NumberMove{{Dst: 2, Src: 3}}}}},
			{Op: ex.NumberIf, X: 0, Blocks: [2]int32{1, 2}},
			{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 1, Narrow: []ex.NumberMove{{Dst: 0, Src: 1}}}}},
			{Op: ex.NumberReturn, ReturnRegs: []obj.Register{0}},
		},
	}
	coalesceNumeric(plan, []obj.PC{0, 1, 3})
	if plan.Code[3].Op != ex.NumberNop {
		t.Fatalf("ordinary phi was not coalesced: %+v", plan.Code[3])
	}
}

func TestCoalesceHostRemap(t *testing.T) {
	fast := ex.NumericHostCall(func(a0, a1 uint64) uint64 { return a0 })
	plan := &ex.NumericCode{
		Hosts: []ex.NumericHostSite{{
			Args:      []ex.NumericHostArg{{Type: reflect.TypeFor[int](), Offset: 1, Slot: 0}},
			Fast:      fast,
			FastOff:   [2]int32{1, -1},
			Result:    reflect.TypeFor[int](),
			Kind:      reflect.Int,
			ArgRegs:   []obj.Register{0},
			ResultReg: 0,
		}},
		Initial:  make([]uint64, 3),
		Fallback: make(ex.Code, 4),
		Code: []ex.NumberInstruction{
			{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 1, Narrow: []ex.NumberMove{{Dst: 0, Src: 1}}}}},
			{Op: ex.NumberHost, Dst: 1, X: 0},
			{Op: ex.NumberJump, Blocks: [2]int32{0, 0}, PCs: [2]obj.PC{0, 0}},
			{Op: ex.NumberReturn, ReturnRegs: []obj.Register{0}},
		},
	}
	coalesceNumeric(plan, []obj.PC{0, 1, 3})
	site := &plan.Hosts[0]
	if site.Args[0].Offset != 0 || site.FastOff[0] != 0 || plan.Code[1].Dst != 0 {
		t.Fatalf("host remap = args %+v fastoff %v dst %d", site.Args, site.FastOff, plan.Code[1].Dst)
	}
}

func TestFitPhiScratch(t *testing.T) {
	plan := &ex.NumericCode{}
	edge := ex.NumberEdge{
		Narrow:   make([]ex.NumberMove, 3),
		Complex:  make([]ex.NumberMove, 2),
		Objects:  make([]ex.NumberMove, 4),
		Parallel: false,
	}
	fitPhiScratch(plan, &edge)
	if plan.Scratch != 0 || plan.ComplexScratch != 0 || plan.ObjectScratch != 0 {
		t.Fatalf("non-parallel scratch grew: %+v", plan)
	}
	edge.Parallel = true
	fitPhiScratch(plan, &edge)
	if plan.Scratch != 3 || plan.ComplexScratch != 2 || plan.ObjectScratch != 4 {
		t.Fatalf("parallel scratch = %d/%d/%d", plan.Scratch, plan.ComplexScratch, plan.ObjectScratch)
	}
}

func TestCoalesceInterferenceBoundary(t *testing.T) {
	for _, size := range []int{64, 65} {
		for _, conflict := range []bool{false, true} {
			src := obj.Register(size - 1)
			// Keeping src live past the phi prevents merging it with register 0.
			results := []obj.Register{0}
			if conflict {
				results = append(results, src)
			}
			plan := coalescePlan(size, ex.NumberInstruction{Op: ex.NumberJump, Blocks: [2]int32{1}, PCs: [2]obj.PC{1}},
				ex.NumberInstruction{Op: ex.NumberPhi, Edges: []ex.NumberEdge{{Pred: 0, Narrow: []ex.NumberMove{{Dst: 0, Src: src}}}}},
				ex.NumberInstruction{Op: ex.NumberReturn, ReturnRegs: results})
			coalesceNumeric(plan, []obj.PC{0, 1})
			if merged := plan.Code[1].Op == ex.NumberNop; merged == conflict {
				t.Errorf("size=%d conflict=%t: merged=%t", size, conflict, merged)
			}
		}
	}
}

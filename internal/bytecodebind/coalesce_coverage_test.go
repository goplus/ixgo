package bytecodebind

import (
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

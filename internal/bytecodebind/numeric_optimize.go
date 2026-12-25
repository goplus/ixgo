package bytecodebind

import (
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// optimizeNumericBranches improves loop layout after phi coalescing:
//   - a jump to a conditional branch is replaced by a copy of that branch,
//     rotating loops so the latch branches directly;
//   - an arithmetic instruction followed only by a branch on its result is
//     fused into one instruction.
func optimizeNumericBranches(plan *ex.NumericCode) {
	code := plan.Code
	if len(code) == 0 {
		return
	}
	// Tail duplication. After coalescing, removed phis are Nops, so scanning
	// past Nops locates the first executable instruction of the target block.
	for i := range code {
		d := &code[i]
		if d.Op != ex.NumberJump {
			continue
		}
		t := int(d.PCs[0])
		if t < 0 || t >= len(code) {
			continue
		}
		for t < len(code) && code[t].Op == ex.NumberNop {
			t++
		}
		if t >= len(code) || t == i {
			continue
		}
		b := &code[t]
		if !isConditionalBranch(b.Op) {
			continue
		}
		if blockHasPhi(code, int(b.PCs[0])) || blockHasPhi(code, int(b.PCs[1])) {
			continue
		}
		d.Op, d.Dst, d.X, d.Y, d.Z = b.Op, b.Dst, b.X, b.Y, b.Z
		d.PCs, d.Blocks = b.PCs, b.Blocks
	}
	// Mark instructions reachable as branch targets.
	targeted := make([]bool, len(code))
	targeted[0] = true
	for i := range code {
		d := &code[i]
		switch {
		case d.Op == ex.NumberJump:
			if pc := int(d.PCs[0]); pc >= 0 && pc < len(targeted) {
				targeted[pc] = true
			}
		case isConditionalBranch(d.Op):
			for _, pc := range d.PCs {
				if int(pc) >= 0 && int(pc) < len(targeted) {
					targeted[pc] = true
				}
			}
		}
	}
	// Fuse arithmetic with the immediately following branch on its result.
	for i := 0; i+1 < len(code); i++ {
		a, b := &code[i], &code[i+1]
		if targeted[i+1] || b.X != a.Dst || b.Y == a.Dst {
			continue
		}
		var fused ex.NumberOp
		switch a.Op {
		case ex.NumberAdd:
			switch b.Op {
			case ex.NumberBranchLess:
				fused = ex.NumberBranchLessAdd
			case ex.NumberBranchEqual:
				fused = ex.NumberBranchEqualAdd
			case ex.NumberBranchLeq:
				fused = ex.NumberBranchLeqAdd
			case ex.NumberBranchGtr:
				fused = ex.NumberBranchGtrAdd
			case ex.NumberBranchGeq:
				fused = ex.NumberBranchGeqAdd
			case ex.NumberBranchNotEqual:
				fused = ex.NumberBranchNotEqualAdd
			default:
				continue
			}
		case ex.NumberFloat64Add:
			switch b.Op {
			case ex.NumberBranchFloat64Less:
				fused = ex.NumberBranchFloat64LessAdd
			case ex.NumberBranchFloat64Leq:
				fused = ex.NumberBranchFloat64LeqAdd
			case ex.NumberBranchFloat64Gtr:
				fused = ex.NumberBranchFloat64GtrAdd
			case ex.NumberBranchFloat64Geq:
				fused = ex.NumberBranchFloat64GeqAdd
			case ex.NumberBranchFloat64Equal:
				fused = ex.NumberBranchFloat64EqualAdd
			case ex.NumberBranchFloat64NotEqual:
				fused = ex.NumberBranchFloat64NotEqualAdd
			default:
				continue
			}
		default:
			continue
		}
		a.Op, a.Z = fused, b.Y
		a.PCs, a.Blocks = b.PCs, b.Blocks
		b.Op = ex.NumberNop
		b.X, b.Y, b.Z = 0, 0, 0
		b.PCs, b.Blocks = [2]obj.PC{}, [2]int32{}
	}
}

func isConditionalBranch(op ex.NumberOp) bool {
	switch op {
	case ex.NumberIf,
		ex.NumberBranchLess, ex.NumberBranchEqual,
		ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
		ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
		ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual,
		ex.NumberBranchLessAdd, ex.NumberBranchEqualAdd,
		ex.NumberBranchLeqAdd, ex.NumberBranchGtrAdd, ex.NumberBranchGeqAdd, ex.NumberBranchNotEqualAdd,
		ex.NumberBranchFloat64LessAdd, ex.NumberBranchFloat64LeqAdd, ex.NumberBranchFloat64GtrAdd,
		ex.NumberBranchFloat64GeqAdd, ex.NumberBranchFloat64EqualAdd, ex.NumberBranchFloat64NotEqualAdd:
		return true
	}
	return false
}

// blockHasPhi reports whether the block beginning at pc has a live phi. Phis
// removed by coalescing are Nops and do not constrain predecessor identity.
func blockHasPhi(code []ex.NumberInstruction, pc int) bool {
	for pc >= 0 && pc < len(code) {
		switch code[pc].Op {
		case ex.NumberPhi:
			return true
		case ex.NumberNop:
			pc++
		default:
			return false
		}
	}
	return false
}

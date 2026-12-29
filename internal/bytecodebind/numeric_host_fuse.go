package bytecodebind

import (
	"reflect"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// numericNarrowUses counts reads of narrow scalar registers across the numeric
// plan. Operands are numeric offsets, so callers must not use fallback register
// numbers for single-use decisions.
func numericNarrowUses(plan *ex.NumericCode) []int {
	uses := make([]int, len(plan.Initial))
	addUse := func(r obj.Register) {
		if r >= 0 && int(r) < len(uses) {
			uses[r]++
		}
	}
	addMoves := func(moves []ex.NumberMove) {
		for _, m := range moves {
			addUse(m.Src)
		}
	}
	for i := range plan.Code {
		d := &plan.Code[i]
		switch d.Op {
		case ex.NumberNop, ex.NumberLoadScalar, ex.NumberJump, ex.NumberAlloc,
			ex.NumberObjectDeref, ex.NumberFieldAddr, ex.NumberSlice, ex.NumberRange,
			ex.NumberObjectLen, ex.NumberNext, ex.NumberObjectDerefScalar,
			ex.NumberObjectCompare, ex.NumberFieldLoadScalar,
			ex.NumberComplexAdd, ex.NumberComplexSub, ex.NumberComplexMul, ex.NumberComplexDiv,
			ex.NumberComplexNeg, ex.NumberComplexPos, ex.NumberComplexEqual, ex.NumberComplexNotEqual:
		case ex.NumberStoreScalar:
			addUse(d.Y)
		case ex.NumberAdd, ex.NumberSub, ex.NumberMul, ex.NumberLess, ex.NumberEqual,
			ex.NumberLeq, ex.NumberGtr, ex.NumberGeq, ex.NumberNotEqual,
			ex.NumberFloat64Add, ex.NumberFloat64Sub, ex.NumberFloat64Mul, ex.NumberFloat64Div,
			ex.NumberFloat64Less, ex.NumberFloat64Leq, ex.NumberFloat64Gtr, ex.NumberFloat64Geq,
			ex.NumberFloat64Equal, ex.NumberFloat64NotEqual,
			ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual:
			addUse(d.X)
			addUse(d.Y)
		case ex.NumberFloat64Neg, ex.NumberFloat64Pos, ex.NumberIntToFloat64, ex.NumberFloat64ToInt,
			ex.NumberIf:
			addUse(d.X)
		case ex.NumberScalar:
			addUse(d.X)
			if i < len(plan.Fallback) && plan.Fallback[i].Op == obj.OpBinOp {
				addUse(d.Y)
			}
		case ex.NumberHost:
			if site := &plan.Hosts[d.X]; len(site.Args) != 0 {
				for _, arg := range site.Args {
					addUse(arg.Offset)
				}
			}
		case ex.NumberHostAddFloat64, ex.NumberHostAddInt:
			if site := &plan.Hosts[d.X]; len(site.Args) != 0 {
				for _, arg := range site.Args {
					addUse(arg.Offset)
				}
			}
			addUse(d.Y)
		case ex.NumberPhi:
			for _, e := range d.Edges {
				addMoves(e.Narrow)
			}
		case ex.NumberReturn:
			for j, r := range d.ReturnRegs {
				if j < len(d.ReturnObjs) && d.ReturnObjs[j] >= 0 {
					continue
				}
				addUse(r)
			}
		case ex.NumberCall, ex.NumberCallLeaf:
			addMoves(d.CallArgs.Narrow)
		case ex.NumberBranchLessAdd, ex.NumberBranchEqualAdd,
			ex.NumberBranchLeqAdd, ex.NumberBranchGtrAdd, ex.NumberBranchGeqAdd, ex.NumberBranchNotEqualAdd,
			ex.NumberBranchFloat64LessAdd, ex.NumberBranchFloat64LeqAdd, ex.NumberBranchFloat64GtrAdd,
			ex.NumberBranchFloat64GeqAdd, ex.NumberBranchFloat64EqualAdd, ex.NumberBranchFloat64NotEqualAdd:
			addUse(d.X)
			addUse(d.Y)
			addUse(d.Z)
		case ex.NumberMakeMap:
			if op := &plan.ObjectOps[d.Obj]; op.Src >= 0 {
				addUse(obj.Register(op.Src))
			}
		case ex.NumberStore:
			if op := &plan.ObjectOps[d.Obj]; op.Flags&ex.ObjectSrc2IsObject == 0 {
				addUse(obj.Register(op.Src2))
			}
		case ex.NumberMapUpdate:
			op := &plan.ObjectOps[d.Obj]
			if op.Flags&ex.ObjectKeyIsObject == 0 {
				addUse(obj.Register(op.Key))
			}
			if op.Flags&ex.ObjectValIsObject == 0 {
				addUse(obj.Register(op.Val))
			}
		case ex.NumberIndexAddr, ex.NumberSliceLoad:
			addUse(obj.Register(plan.ObjectOps[d.Obj].Src2))
		default:
			addUse(d.X)
			addUse(d.Y)
			if d.Op >= ex.NumberBranchLessAdd && d.Op <= ex.NumberBranchFloat64NotEqualAdd {
				addUse(d.Z)
			}
		}
	}
	return uses
}

// fuseNumericHost folds a fast host call followed by an addition of its result
// into one instruction. The host result register must have a single use.
func fuseNumericHost(plan *ex.NumericCode) {
	code := plan.Code
	if len(code) < 2 || len(plan.Hosts) == 0 {
		return
	}
	uses := numericNarrowUses(plan)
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
	for i := 0; i+1 < len(code); i++ {
		host := &code[i]
		if host.Op != ex.NumberHost || host.Dst < 0 || int(host.Dst) >= len(uses) || targeted[i+1] {
			continue
		}
		site := &plan.Hosts[host.X]
		if (site.Fast == nil && site.FastDirect == nil) || site.Result == nil {
			continue
		}
		next := &code[i+1]
		var fused ex.NumberOp
		switch {
		case next.Op == ex.NumberFloat64Add && site.Result.Kind() == reflect.Float64:
			fused = ex.NumberHostAddFloat64
		case next.Op == ex.NumberAdd && site.Result.Kind() == reflect.Int:
			fused = ex.NumberHostAddInt
		default:
			continue
		}
		if uses[host.Dst] != 1 {
			continue
		}
		var acc obj.Register
		switch {
		case next.X == host.Dst && next.Y != host.Dst:
			acc = next.Y
		case next.Y == host.Dst && next.X != host.Dst:
			acc = next.X
		default:
			continue
		}
		host.Op = fused
		host.Dst = next.Dst
		host.Y = acc
		next.Op = ex.NumberNop
		next.Dst, next.X, next.Y, next.Z = 0, 0, 0, 0
		next.PCs, next.Blocks = [2]obj.PC{}, [2]int32{}
	}
}

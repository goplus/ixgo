package bytecodebind

import (
	"reflect"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// fuseNumericHost folds a fast host call followed by an addition of its result
// into one instruction. The host result register must have a single use.
func fuseNumericHost(plan *ex.NumericCode) {
	code := plan.Code
	if len(code) < 2 {
		return
	}
	uses := make([]int, len(plan.Initial))
	addUse := func(r obj.Register) {
		if r >= 0 && int(r) < len(uses) {
			uses[r]++
		}
	}
	for i := range code {
		d := &code[i]
		switch d.Op {
		case ex.NumberNop, ex.NumberLoadScalar, ex.NumberJump:
		case ex.NumberStoreScalar:
			addUse(d.Y)
		case ex.NumberHost:
			if site := &plan.Hosts[d.X]; len(site.Args) != 0 {
				for _, arg := range site.Args {
					addUse(arg.Offset)
				}
			}
		case ex.NumberScalar:
			addUse(d.X)
			if plan.Fallback[i].Op == obj.OpBinOp {
				addUse(d.Y)
			}
		case ex.NumberIf:
			addUse(d.X)
		case ex.NumberPhi:
			for _, e := range d.Edges {
				for _, m := range e.Narrow {
					addUse(m.Src)
				}
			}
		case ex.NumberReturn:
			for _, r := range d.ReturnRegs {
				addUse(r)
			}
		case ex.NumberCall, ex.NumberCallLeaf:
			for _, m := range d.CallArgs.Narrow {
				addUse(m.Src)
			}
		case ex.NumberHostAddFloat64, ex.NumberHostAddInt:
		case ex.NumberObjectDeref, ex.NumberAlloc, ex.NumberFieldAddr, ex.NumberSlice,
			ex.NumberRange, ex.NumberObjectLen, ex.NumberNext, ex.NumberObjectDerefScalar,
			ex.NumberObjectCompare, ex.NumberSliceLoad, ex.NumberFieldLoadScalar:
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
		case ex.NumberIndexAddr:
			addUse(obj.Register(plan.ObjectOps[d.Obj].Src2))
		default:
			addUse(d.X)
			addUse(d.Y)
			if d.Op >= ex.NumberBranchLessAdd && d.Op <= ex.NumberBranchFloat64NotEqualAdd {
				addUse(d.Z)
			}
		}
	}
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
		if site.Fast == nil || site.Result == nil {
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

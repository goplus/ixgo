package bytecodebind

import (
	"math/bits"
	"sort"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// regSet is a fixed-size bitset over numeric registers. Narrow and complex
// registers share one index space with complex indices offset by numNarrow.
type regSet []uint64

func newRegSet(n int) regSet { return make(regSet, (n+63)/64) }

func (s regSet) add(i int)           { s[i>>6] |= 1 << (uint(i) & 63) }
func (s regSet) remove(i int)        { s[i>>6] &^= 1 << (uint(i) & 63) }
func (s regSet) contains(i int) bool { return s[i>>6]&(1<<(uint(i)&63)) != 0 }

func (s regSet) clone() regSet { return append(regSet(nil), s...) }

func (s regSet) equal(o regSet) bool {
	for i := range s {
		if s[i] != o[i] {
			return false
		}
	}
	return true
}

func (s regSet) or(o regSet) {
	for i := range s {
		s[i] |= o[i]
	}
}

func (s regSet) forEach(fn func(int)) {
	for wi, w := range s {
		for w != 0 {
			b := bits.TrailingZeros64(w)
			fn(wi<<6 + b)
			w &= w - 1
		}
	}
}

// fitPhiScratch grows the activation scratch regions needed by a parallel phi
// edge. Coalescing can turn a formerly sequential edge into a parallel move,
// so callers must apply this after recomputing Parallel.
func fitPhiScratch(plan *ex.NumericCode, e *ex.NumberEdge) {
	if !e.Parallel {
		return
	}
	plan.Scratch = max(plan.Scratch, len(e.Narrow))
	plan.ComplexScratch = max(plan.ComplexScratch, len(e.Complex))
	if len(e.Objects) != 0 {
		plan.ObjectScratch = max(plan.ObjectScratch, len(e.Objects))
	}
}

// coalesceNumeric merges phi destinations with their incoming registers when
// their live ranges do not interfere, removing loop-carried register copies.
// The register indices are purely internal to NumericCode, so remapping them
// keeps the boxed fallback and all execution PCs unchanged.
func coalesceNumeric(plan *ex.NumericCode, blocks []obj.PC) {
	narrow := len(plan.Initial)
	wide := len(plan.InitialComplex)
	total := narrow + wide
	if total == 0 || len(plan.Code) == 0 {
		return
	}
	// Without phi moves there are no register pairs to coalesce.
	hasMoves := false
	for pc := range plan.Code {
		d := &plan.Code[pc]
		if d.Op != ex.NumberPhi {
			continue
		}
		for _, e := range d.Edges {
			if len(e.Narrow) != 0 || len(e.Complex) != 0 {
				hasMoves = true
				break
			}
		}
		if hasMoves {
			break
		}
	}
	if !hasMoves {
		return
	}
	n := len(plan.Code)

	defs := make([][]int, n)
	uses := make([][]int, n)
	addDef := func(pc, id int) { defs[pc] = append(defs[pc], id) }
	addUse := func(pc, id int) { uses[pc] = append(uses[pc], id) }

	for pc := range plan.Code {
		d := &plan.Code[pc]
		switch d.Op {
		case ex.NumberPhi:
		case ex.NumberAdd, ex.NumberSub, ex.NumberMul, ex.NumberLess, ex.NumberEqual,
			ex.NumberLeq, ex.NumberGtr, ex.NumberGeq, ex.NumberNotEqual:
			addDef(pc, int(d.Dst))
			addUse(pc, int(d.X))
			addUse(pc, int(d.Y))
		case ex.NumberFloat64Add, ex.NumberFloat64Sub, ex.NumberFloat64Mul, ex.NumberFloat64Div,
			ex.NumberFloat64Less, ex.NumberFloat64Leq, ex.NumberFloat64Gtr, ex.NumberFloat64Geq,
			ex.NumberFloat64Equal, ex.NumberFloat64NotEqual:
			addDef(pc, int(d.Dst))
			addUse(pc, int(d.X))
			addUse(pc, int(d.Y))
		case ex.NumberFloat64Neg, ex.NumberFloat64Pos, ex.NumberIntToFloat64, ex.NumberFloat64ToInt:
			addDef(pc, int(d.Dst))
			addUse(pc, int(d.X))
		case ex.NumberLoadScalar:
			addDef(pc, int(d.Dst))
		case ex.NumberStoreScalar:
			addUse(pc, int(d.Y))
		case ex.NumberScalar:
			addDef(pc, int(d.Dst))
			addUse(pc, int(d.X))
			if plan.Fallback[pc].Op == obj.OpBinOp {
				addUse(pc, int(d.Y))
			}
		case ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual:
			addUse(pc, int(d.X))
			addUse(pc, int(d.Y))
		case ex.NumberIf:
			addUse(pc, int(d.X))
		case ex.NumberJump, ex.NumberNop:
		case ex.NumberComplexAdd, ex.NumberComplexSub, ex.NumberComplexMul, ex.NumberComplexDiv:
			addDef(pc, narrow+int(d.Dst))
			addUse(pc, narrow+int(d.X))
			addUse(pc, narrow+int(d.Y))
		case ex.NumberComplexNeg, ex.NumberComplexPos:
			addDef(pc, narrow+int(d.Dst))
			addUse(pc, narrow+int(d.X))
		case ex.NumberComplexEqual, ex.NumberComplexNotEqual:
			addDef(pc, int(d.Dst))
			addUse(pc, narrow+int(d.X))
			addUse(pc, narrow+int(d.Y))
		case ex.NumberReturn:
			for j, r := range d.ReturnRegs {
				if j < len(d.ReturnObjs) && d.ReturnObjs[j] >= 0 {
					continue
				}
				if r < 0 {
					addUse(pc, narrow+int(^r))
				} else {
					addUse(pc, int(r))
				}
			}
		case ex.NumberHost:
			site := &plan.Hosts[d.X]
			for _, arg := range site.Args {
				addUse(pc, int(arg.Offset))
			}
			if d.Dst >= 0 {
				addDef(pc, int(d.Dst))
			}
		case ex.NumberCall:
			for _, m := range d.CallArgs.Narrow {
				addUse(pc, int(m.Src))
			}
			for _, m := range d.CallArgs.Complex {
				addUse(pc, narrow+int(m.Src))
			}
			for _, m := range d.ReturnDests {
				if m.Dst < 0 {
					addDef(pc, narrow+int(^m.Dst))
				} else {
					addDef(pc, int(m.Dst))
				}
			}
			for _, m := range d.CallResults.Narrow {
				addDef(pc, int(m.Dst))
			}
			for _, m := range d.CallResults.Complex {
				addDef(pc, narrow+int(m.Dst))
			}
		case ex.NumberCallLeaf:
			for _, m := range d.CallArgs.Narrow {
				addUse(pc, int(m.Src))
			}
			for _, m := range d.CallArgs.Complex {
				addUse(pc, narrow+int(m.Src))
			}
			for _, m := range d.CallResults.Narrow {
				addDef(pc, int(m.Dst))
			}
			for _, m := range d.CallResults.Complex {
				addDef(pc, narrow+int(m.Dst))
			}
		case ex.NumberObjectDeref, ex.NumberAlloc, ex.NumberFieldAddr, ex.NumberSlice, ex.NumberRange:
		case ex.NumberObjectLen:
			addDef(pc, int(plan.ObjectOps[d.Obj].Dst))
		case ex.NumberMakeMap:
			if op := &plan.ObjectOps[d.Obj]; op.Src >= 0 {
				addUse(pc, int(op.Src))
			}
		case ex.NumberStore:
			if op := &plan.ObjectOps[d.Obj]; op.Flags&ex.ObjectSrc2IsObject == 0 {
				addUse(pc, int(op.Src2))
			}
		case ex.NumberMapUpdate:
			op := &plan.ObjectOps[d.Obj]
			if op.Flags&ex.ObjectKeyIsObject == 0 {
				addUse(pc, int(op.Key))
			}
			if op.Flags&ex.ObjectValIsObject == 0 {
				addUse(pc, int(op.Val))
			}
		case ex.NumberNext:
			op := &plan.ObjectOps[d.Obj]
			if op.OK >= 0 {
				addDef(pc, int(op.OK))
			}
			if op.Key >= 0 && op.Flags&ex.ObjectKeyIsObject == 0 {
				addDef(pc, int(op.Key))
			}
			if op.Val >= 0 && op.Flags&ex.ObjectValIsObject == 0 {
				addDef(pc, int(op.Val))
			}
		case ex.NumberIndexAddr:
			addUse(pc, int(plan.ObjectOps[d.Obj].Src2))
		case ex.NumberSliceLoad:
			op := &plan.ObjectOps[d.Obj]
			addDef(pc, int(op.Dst))
			addUse(pc, int(op.Src2))
		case ex.NumberObjectDerefScalar, ex.NumberObjectCompare, ex.NumberFieldLoadScalar:
			addDef(pc, int(plan.ObjectOps[d.Obj].Dst))
		default:
			return
		}
	}

	// Map PCs to blocks and find each block's terminator successors.
	nb := len(blocks)
	if nb == 0 {
		return
	}
	order := make([]int, nb)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return blocks[order[i]] < blocks[order[j]] })
	blockStart := make([]int, nb)
	blockEnd := make([]int, nb)
	for idx, b := range order {
		start := int(blocks[b])
		end := n
		if idx+1 < nb {
			if next := int(blocks[order[idx+1]]); next < end {
				end = next
			}
		}
		if start < 0 || start > n || end < start {
			return
		}
		blockStart[b], blockEnd[b] = start, end
	}
	pcBlock := make([]int, n)
	for i := range pcBlock {
		pcBlock[i] = -1
	}
	for b := 0; b < nb; b++ {
		for pc := blockStart[b]; pc < blockEnd[b]; pc++ {
			pcBlock[pc] = b
		}
	}

	phiDefs := make([]regSet, nb)
	phiUses := make([]map[int]regSet, nb)
	for b := 0; b < nb; b++ {
		phiDefs[b] = newRegSet(total)
		phiUses[b] = make(map[int]regSet)
	}
	phiDests := make([]int, total)
	for i := range phiDests {
		phiDests[i] = -1
	}
	type phiMoveGroup struct {
		pc   int
		dst  int
		srcs []int
	}
	var groups []phiMoveGroup
	for pc := range plan.Code {
		d := &plan.Code[pc]
		if d.Op != ex.NumberPhi {
			continue
		}
		b := pcBlock[pc]
		if b < 0 {
			continue
		}
		byDst := make(map[int][]int)
		skipGroups := false
		for _, e := range d.Edges {
			pred := int(e.Pred)
			if pred < 0 || pred >= nb {
				return
			}
			if e.Pred == int32(b) {
				// Keep this phi's defs and uses for liveness, but do not
				// coalesce a self-loop phi.
				skipGroups = true
			}
			for _, m := range e.Narrow {
				dst, src := int(m.Dst), int(m.Src)
				phiDefs[b].add(dst)
				phiDests[dst] = pc
				u := phiUses[b][pred]
				if u == nil {
					u = newRegSet(total)
					phiUses[b][pred] = u
				}
				u.add(src)
				if dst != src {
					byDst[dst] = append(byDst[dst], src)
				}
			}
			for _, m := range e.Complex {
				dst, src := narrow+int(m.Dst), narrow+int(m.Src)
				phiDefs[b].add(dst)
				phiDests[dst] = pc
				u := phiUses[b][pred]
				if u == nil {
					u = newRegSet(total)
					phiUses[b][pred] = u
				}
				u.add(src)
				if dst != src {
					byDst[dst] = append(byDst[dst], src)
				}
			}
		}
		if skipGroups {
			continue
		}
		for dst, srcs := range byDst {
			groups = append(groups, phiMoveGroup{pc: pc, dst: dst, srcs: srcs})
		}
	}
	if len(groups) == 0 {
		return
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].pc != groups[j].pc {
			return groups[i].pc < groups[j].pc
		}
		return groups[i].dst < groups[j].dst
	})

	succs := make([][]int, nb)
	for b := 0; b < nb; b++ {
		var term *ex.NumberInstruction
		for pc := blockEnd[b] - 1; pc >= blockStart[b]; pc-- {
			d := &plan.Code[pc]
			if d.Op == ex.NumberPhi || d.Op == ex.NumberNop {
				continue
			}
			term = d
			break
		}
		if term == nil {
			continue
		}
		switch term.Op {
		case ex.NumberReturn:
		case ex.NumberJump:
			succs[b] = append(succs[b], int(term.Blocks[0]))
		case ex.NumberIf,
			ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual:
			succs[b] = append(succs[b], int(term.Blocks[0]), int(term.Blocks[1]))
		default:
			if end := blockEnd[b]; end < n && pcBlock[end] >= 0 {
				succs[b] = append(succs[b], pcBlock[end])
			}
		}
		// Deduplicate successors.
		if len(succs[b]) == 2 && succs[b][0] == succs[b][1] {
			succs[b] = succs[b][:1]
		}
		for _, s := range succs[b] {
			if s < 0 || s >= nb {
				return
			}
		}
	}

	blockLiveIn := func(b int, live, liveOut regSet) {
		copy(live, liveOut)
		for pc := blockEnd[b] - 1; pc >= blockStart[b]; pc-- {
			if plan.Code[pc].Op == ex.NumberPhi {
				continue
			}
			for _, d := range defs[pc] {
				live.remove(d)
			}
			for _, u := range uses[pc] {
				live.add(u)
			}
		}
	}

	liveOut := make([]regSet, nb)
	liveAfter := make([]regSet, nb)
	for b := 0; b < nb; b++ {
		liveOut[b] = newRegSet(total)
		liveAfter[b] = newRegSet(total)
	}
	for b := 0; b < nb; b++ {
		blockLiveIn(b, liveAfter[b], liveOut[b])
	}
	out := newRegSet(total)
	for changed := true; changed; {
		changed = false
		for idx := nb - 1; idx >= 0; idx-- {
			b := order[idx]
			clear(out)
			for _, s := range succs[b] {
				for w, word := range liveAfter[s] {
					out[w] |= word &^ phiDefs[s][w]
				}
				if u, ok := phiUses[s][b]; ok {
					out.or(u)
				}
			}
			if !out.equal(liveOut[b]) {
				copy(liveOut[b], out)
				blockLiveIn(b, liveAfter[b], out)
				changed = true
			}
		}
	}

	// Small register files fit an entire interference row in one word.
	// Larger files retain sparse rows to bound the cost of empty rows.
	var small [64]uint64
	var interf []map[int]struct{}
	if total > len(small) {
		interf = make([]map[int]struct{}, total)
	}
	addInterf := func(r1, r2 int) {
		if r1 == r2 {
			return
		}
		if interf == nil {
			small[r1] |= 1 << uint(r2)
			small[r2] |= 1 << uint(r1)
			return
		}
		if interf[r1] == nil {
			interf[r1] = make(map[int]struct{})
		}
		interf[r1][r2] = struct{}{}
		if interf[r2] == nil {
			interf[r2] = make(map[int]struct{})
		}
		interf[r2][r1] = struct{}{}
	}
	interferes := func(r1, r2 int) bool {
		if interf == nil {
			return small[r1]&(1<<uint(r2)) != 0
		}
		_, ok := interf[r1][r2]
		return ok
	}
	for b := 0; b < nb; b++ {
		live := liveOut[b].clone()
		for pc := blockEnd[b] - 1; pc >= blockStart[b]; pc-- {
			d := &plan.Code[pc]
			if d.Op == ex.NumberPhi {
				continue
			}
			for _, def := range defs[pc] {
				live.forEach(func(v int) { addInterf(def, v) })
			}
			for _, def := range defs[pc] {
				live.remove(def)
			}
			for _, u := range uses[pc] {
				live.add(u)
			}
		}
		for pc := blockStart[b]; pc < blockEnd[b]; pc++ {
			d := &plan.Code[pc]
			if d.Op != ex.NumberPhi {
				continue
			}
			dests := make(map[int]bool)
			for _, e := range d.Edges {
				for _, m := range e.Narrow {
					dests[int(m.Dst)] = true
				}
				for _, m := range e.Complex {
					dests[narrow+int(m.Dst)] = true
				}
			}
			for dst := range dests {
				live.forEach(func(v int) { addInterf(dst, v) })
			}
		}
	}

	// Def counts ensure each merged register has a single SSA definition.
	defCount := make([]int, total)
	for pc := range plan.Code {
		if plan.Code[pc].Op == ex.NumberPhi {
			continue
		}
		for _, def := range defs[pc] {
			if def >= 0 && def < total {
				defCount[def]++
			}
		}
	}
	for pc := range plan.Code {
		d := &plan.Code[pc]
		if d.Op != ex.NumberPhi {
			continue
		}
		seen := make(map[int]bool)
		for _, e := range d.Edges {
			for _, m := range e.Narrow {
				seen[int(m.Dst)] = true
			}
			for _, m := range e.Complex {
				seen[narrow+int(m.Dst)] = true
			}
		}
		for dst := range seen {
			defCount[dst]++
		}
	}
	// Argument registers are written from the caller after plan.Initial is
	// copied, and callers captured their ArgRegs offsets at bind time, so they
	// must never participate in coalescing.
	argReg := make([]bool, total)
	for j, r := range plan.ArgRegs {
		if j < len(plan.ArgObjs) && plan.ArgObjs[j] >= 0 {
			continue
		}
		id := -1
		if r < 0 {
			id = narrow + int(^r)
		} else {
			id = int(r)
		}
		if id >= 0 && id < total {
			argReg[id] = true
			defCount[id]++
		}
	}

	parent := make([]int, total)
	members := make([][]int, total)
	for i := range parent {
		parent[i] = i
		members[i] = []int{i}
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}

	entryLive := liveAfter[0]
	initialOf := func(id int) (uint64, complex128) {
		if id < narrow {
			if id < len(plan.Initial) {
				return plan.Initial[id], 0
			}
			return 0, 0
		}
		wi := id - narrow
		if wi < len(plan.InitialComplex) {
			return 0, plan.InitialComplex[wi]
		}
		return 0, 0
	}

	for _, g := range groups {
		if g.dst < 0 || g.dst >= total || defCount[g.dst] != 1 {
			continue
		}
		ok := true
		cand := []int{g.dst}
		seen := map[int]bool{g.dst: true}
		for _, s := range g.srcs {
			if s < 0 || s >= total || defCount[s] > 1 {
				ok = false
				break
			}
			if !seen[s] {
				seen[s] = true
				cand = append(cand, s)
			}
		}
		if !ok {
			continue
		}
		roots := make([]int, 0, len(cand))
		rootSeen := make(map[int]bool)
		for _, id := range cand {
			r := find(id)
			if !rootSeen[r] {
				rootSeen[r] = true
				roots = append(roots, r)
			}
		}
		if len(roots) <= 1 {
			continue
		}
		// Check interference and phi-destination conflicts across roots.
		var all []int
		for _, r := range roots {
			all = append(all, members[r]...)
		}
		for _, id := range all {
			if argReg[id] {
				ok = false
				break
			}
		}
		for i := 0; i < len(all) && ok; i++ {
			for j := i + 1; j < len(all); j++ {
				if interferes(all[i], all[j]) {
					ok = false
					break
				}
			}
		}
		if !ok {
			continue
		}
		phiSeen := make(map[int]bool)
		for _, id := range all {
			if pc := phiDests[id]; pc >= 0 {
				if phiSeen[pc] {
					ok = false
					break
				}
				phiSeen[pc] = true
			}
		}
		if !ok {
			continue
		}
		var initBits uint64
		var initComplex complex128
		haveInit := false
		for _, id := range all {
			if !entryLive.contains(id) {
				continue
			}
			bitsVal, complexVal := initialOf(id)
			if !haveInit {
				initBits, initComplex, haveInit = bitsVal, complexVal, true
			} else if bitsVal != initBits || complexVal != initComplex {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		root := roots[0]
		for _, r := range roots[1:] {
			parent[r] = root
			members[root] = append(members[root], members[r]...)
			members[r] = nil
		}
	}

	// Build final remapping tables and pick canonical initial values.
	narrowMap := make([]int, narrow)
	wideMap := make([]int, wide)
	for i := range narrowMap {
		narrowMap[i] = i
	}
	for i := range wideMap {
		wideMap[i] = i
	}
	for i := 0; i < total; i++ {
		if parent[i] != i {
			continue
		}
		ms := members[i]
		if len(ms) <= 1 {
			continue
		}
		canonical := ms[0]
		for _, m := range ms[1:] {
			if m < canonical {
				canonical = m
			}
		}
		// Choose the initial value of an entry-live member, if any.
		var initBits uint64
		var initComplex complex128
		haveInit := false
		conflict := false
		for _, m := range ms {
			if !entryLive.contains(m) {
				continue
			}
			bitsVal, complexVal := initialOf(m)
			if !haveInit {
				initBits, initComplex, haveInit = bitsVal, complexVal, true
			} else if bitsVal != initBits || complexVal != initComplex {
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		for _, m := range ms {
			if m < narrow {
				narrowMap[m] = canonical
			} else {
				wideMap[m-narrow] = canonical - narrow
			}
		}
		if haveInit {
			if canonical < narrow {
				plan.Initial[canonical] = initBits
			} else if wi := canonical - narrow; wi < len(plan.InitialComplex) {
				plan.InitialComplex[wi] = initComplex
			}
		}
	}

	mapNarrow := func(r obj.Register) obj.Register {
		if r >= 0 && int(r) < narrow {
			return obj.Register(narrowMap[int(r)])
		}
		return r
	}
	mapWide := func(r obj.Register) obj.Register {
		if r >= 0 && int(r) < wide {
			return obj.Register(wideMap[int(r)])
		}
		return r
	}
	remapMoves := func(moves []ex.NumberMove, mapReg func(obj.Register) obj.Register) []ex.NumberMove {
		out := moves[:0]
		for _, m := range moves {
			dst, src := mapReg(m.Dst), mapReg(m.Src)
			if dst != src {
				out = append(out, ex.NumberMove{Dst: dst, Src: src})
			}
		}
		return out
	}
	hasCycle := func(moves []ex.NumberMove) bool {
		for i, m := range moves {
			for j, n := range moves {
				if i != j && m.Dst == n.Src {
					return true
				}
			}
		}
		return false
	}

	for pc := range plan.Code {
		d := &plan.Code[pc]
		switch d.Op {
		case ex.NumberPhi:
			edges := d.Edges[:0]
			for _, e := range d.Edges {
				e.Narrow = remapMoves(e.Narrow, mapNarrow)
				e.Complex = remapMoves(e.Complex, mapWide)
				if len(e.Narrow) == 0 && len(e.Complex) == 0 && len(e.Objects) == 0 {
					continue
				}
				objCycle := false
				for i, m := range e.Objects {
					for j, n := range e.Objects {
						if i != j && m.Dst == n.Src {
							objCycle = true
							break
						}
					}
					if objCycle {
						break
					}
				}
				e.Parallel = hasCycle(e.Narrow) || hasCycle(e.Complex) || objCycle
				fitPhiScratch(plan, &e)
				edges = append(edges, e)
			}
			d.Edges = edges
			if len(d.Edges) == 0 {
				d.Op = ex.NumberNop
			}
		case ex.NumberReturn:
			for j, r := range d.ReturnRegs {
				if j < len(d.ReturnObjs) && d.ReturnObjs[j] >= 0 {
					continue
				}
				if r < 0 {
					d.ReturnRegs[j] = ^mapWide(^r)
				} else {
					d.ReturnRegs[j] = mapNarrow(r)
				}
			}
		case ex.NumberHost:
			d.Dst = mapNarrow(d.Dst)
			site := &plan.Hosts[d.X]
			for j := range site.Args {
				site.Args[j].Offset = mapNarrow(site.Args[j].Offset)
			}
			for j, off := range site.FastOff {
				if off >= 0 {
					site.FastOff[j] = int32(mapNarrow(obj.Register(off)))
				}
			}
		case ex.NumberCall:
			for j := range d.CallArgs.Narrow {
				d.CallArgs.Narrow[j].Src = mapNarrow(d.CallArgs.Narrow[j].Src)
			}
			for j := range d.CallArgs.Complex {
				d.CallArgs.Complex[j].Src = mapWide(d.CallArgs.Complex[j].Src)
			}
			for j := range d.ReturnDests {
				m := &d.ReturnDests[j]
				if m.Dst < 0 {
					m.Dst = ^mapWide(^m.Dst)
				} else {
					m.Dst = mapNarrow(m.Dst)
				}
			}
			for j := range d.CallResults.Narrow {
				d.CallResults.Narrow[j].Dst = mapNarrow(d.CallResults.Narrow[j].Dst)
			}
			for j := range d.CallResults.Complex {
				d.CallResults.Complex[j].Dst = mapWide(d.CallResults.Complex[j].Dst)
			}
		case ex.NumberCallLeaf:
			for j := range d.CallArgs.Narrow {
				d.CallArgs.Narrow[j].Src = mapNarrow(d.CallArgs.Narrow[j].Src)
			}
			for j := range d.CallArgs.Complex {
				d.CallArgs.Complex[j].Src = mapWide(d.CallArgs.Complex[j].Src)
			}
			for j := range d.CallResults.Narrow {
				d.CallResults.Narrow[j].Dst = mapNarrow(d.CallResults.Narrow[j].Dst)
			}
			for j := range d.CallResults.Complex {
				d.CallResults.Complex[j].Dst = mapWide(d.CallResults.Complex[j].Dst)
			}
		case ex.NumberLoadScalar:
			d.Dst = mapNarrow(d.Dst)
		case ex.NumberStoreScalar:
			d.Y = mapNarrow(d.Y)
		case ex.NumberAdd, ex.NumberSub, ex.NumberMul, ex.NumberLess, ex.NumberEqual,
			ex.NumberLeq, ex.NumberGtr, ex.NumberGeq, ex.NumberNotEqual,
			ex.NumberFloat64Add, ex.NumberFloat64Sub, ex.NumberFloat64Mul, ex.NumberFloat64Div,
			ex.NumberFloat64Less, ex.NumberFloat64Leq, ex.NumberFloat64Gtr, ex.NumberFloat64Geq,
			ex.NumberFloat64Equal, ex.NumberFloat64NotEqual, ex.NumberFloat64Neg, ex.NumberFloat64Pos,
			ex.NumberScalar, ex.NumberIf, ex.NumberJump, ex.NumberNop,
			ex.NumberIntToFloat64, ex.NumberFloat64ToInt,
			ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual:
			d.Dst, d.X, d.Y = mapNarrow(d.Dst), mapNarrow(d.X), mapNarrow(d.Y)
		case ex.NumberComplexAdd, ex.NumberComplexSub, ex.NumberComplexMul, ex.NumberComplexDiv,
			ex.NumberComplexNeg, ex.NumberComplexPos:
			d.Dst, d.X, d.Y = mapWide(d.Dst), mapWide(d.X), mapWide(d.Y)
		case ex.NumberComplexEqual, ex.NumberComplexNotEqual:
			d.Dst = mapNarrow(d.Dst)
			d.X, d.Y = mapWide(d.X), mapWide(d.Y)
		case ex.NumberObjectDeref, ex.NumberAlloc, ex.NumberFieldAddr, ex.NumberSlice, ex.NumberRange:
		case ex.NumberObjectLen:
			op := &plan.ObjectOps[d.Obj]
			op.Dst = int32(mapNarrow(obj.Register(op.Dst)))
		case ex.NumberMakeMap:
			if op := &plan.ObjectOps[d.Obj]; op.Src >= 0 {
				op.Src = int32(mapNarrow(obj.Register(op.Src)))
			}
		case ex.NumberStore:
			if op := &plan.ObjectOps[d.Obj]; op.Flags&ex.ObjectSrc2IsObject == 0 {
				op.Src2 = int32(mapNarrow(obj.Register(op.Src2)))
			}
		case ex.NumberMapUpdate:
			op := &plan.ObjectOps[d.Obj]
			if op.Flags&ex.ObjectKeyIsObject == 0 {
				op.Key = int32(mapNarrow(obj.Register(op.Key)))
			}
			if op.Flags&ex.ObjectValIsObject == 0 {
				op.Val = int32(mapNarrow(obj.Register(op.Val)))
			}
		case ex.NumberNext:
			op := &plan.ObjectOps[d.Obj]
			if op.OK >= 0 {
				op.OK = int32(mapNarrow(obj.Register(op.OK)))
			}
			if op.Key >= 0 && op.Flags&ex.ObjectKeyIsObject == 0 {
				op.Key = int32(mapNarrow(obj.Register(op.Key)))
			}
			if op.Val >= 0 && op.Flags&ex.ObjectValIsObject == 0 {
				op.Val = int32(mapNarrow(obj.Register(op.Val)))
			}
		case ex.NumberIndexAddr:
			op := &plan.ObjectOps[d.Obj]
			op.Src2 = int32(mapNarrow(obj.Register(op.Src2)))
		case ex.NumberSliceLoad:
			op := &plan.ObjectOps[d.Obj]
			op.Dst = int32(mapNarrow(obj.Register(op.Dst)))
			op.Src2 = int32(mapNarrow(obj.Register(op.Src2)))
		case ex.NumberObjectDerefScalar, ex.NumberObjectCompare, ex.NumberFieldLoadScalar:
			op := &plan.ObjectOps[d.Obj]
			op.Dst = int32(mapNarrow(obj.Register(op.Dst)))
		default:
			panic("bytecodebind: unsupported numeric op in coalesce remap")
		}
	}
	// ArgRegs is intentionally left unchanged: argReg members were excluded
	// above, so mapNarrow/mapWide are identity on every argument register.
}

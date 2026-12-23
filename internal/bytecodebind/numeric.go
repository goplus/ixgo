/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package bytecodebind

import (
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"unsafe"

	bc "github.com/goplus/ixgo/internal/bytecode"
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

type numberPointer struct {
	index int32
	elem  reflect.Type
}

type numberLayout struct {
	plan          *ex.NumericCode
	kinds         []reflect.Type
	offsets       []obj.Register
	ptrs          map[obj.Register]numberPointer
	leaf, canCall bool
}

// numericPointer exposes a stable pointer to a scalar global as a raw
// machine-word address. Only fixed-size signed/unsigned integers and float64
// share the numeric register bit representation.
func numericPointer(v any) (unsafe.Pointer, reflect.Type, bool) {
	switch p := v.(type) {
	case *float64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[float64](), true
		}
	case *int64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[int64](), true
		}
	case *uint64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[uint64](), true
		}
	case *int:
		if p != nil && unsafe.Sizeof(int(0)) == 8 {
			return unsafe.Pointer(p), reflect.TypeFor[int](), true
		}
	case *uint:
		if p != nil && unsafe.Sizeof(uint(0)) == 8 {
			return unsafe.Pointer(p), reflect.TypeFor[uint](), true
		}
	}
	return nil, nil, false
}

func bindNumeric(p *bc.Program, funcs []*interp.Function, dec *bc.TypeIndex) {
	// Resolve register layouts before instructions so recursive edges can use
	// their targets' layouts regardless of compilation order.
	layouts := make(map[*interp.Function]*numberLayout)
	for j, f := range funcs {
		if layout := numericLayout(&p.Functions[j], f, dec); layout != nil {
			layouts[f] = layout
		}
	}
	callers := make(map[*ex.NumericCode][]*ex.NumericCode)
	rejected := make(map[*ex.NumericCode]bool)
	var queue []*ex.NumericCode
	for _, f := range funcs {
		layout := layouts[f]
		if layout == nil {
			continue
		}
		plan := layout.plan
		if !bindNumberInstructions(f, layout, layouts) {
			rejected[plan] = true
			queue = append(queue, plan)
			continue
		}
		fuseNumericBranches(plan)
		coalesceNumeric(plan, f.Blocks)
		optimizeNumericBranches(plan)
		fuseNumericHost(plan)
		buildNumberFast(plan)
		for _, d := range plan.Code {
			if d.Callee != nil {
				callers[d.Callee] = append(callers[d.Callee], plan)
			}
		}
	}
	// Reject every caller of an unsupported body, including cycles containing it.
	for j := 0; j < len(queue); j++ {
		for _, caller := range callers[queue[j]] {
			if !rejected[caller] {
				rejected[caller] = true
				queue = append(queue, caller)
			}
		}
	}
	for f, layout := range layouts {
		if !rejected[layout.plan] {
			f.Dispatch = layout.plan
			// Numeric plans keep their constants in the immutable plan, so a
			// recycled frame only needs its execution state cleared.
			f.CleanupMode = interp.CleanupSkipLocals
		}
	}
}

func numericType(t types.Type) reflect.Type {
	switch types.Unalias(t) {
	case types.Typ[types.Bool]:
		return reflect.TypeFor[bool]()
	case types.Typ[types.Int]:
		return reflect.TypeFor[int]()
	case types.Typ[types.Int8]:
		return reflect.TypeFor[int8]()
	case types.Typ[types.Int16]:
		return reflect.TypeFor[int16]()
	case types.Typ[types.Int32]:
		return reflect.TypeFor[int32]()
	case types.Typ[types.Int64]:
		return reflect.TypeFor[int64]()
	case types.Typ[types.Uint]:
		return reflect.TypeFor[uint]()
	case types.Typ[types.Uint8]:
		return reflect.TypeFor[uint8]()
	case types.Typ[types.Uint16]:
		return reflect.TypeFor[uint16]()
	case types.Typ[types.Uint32]:
		return reflect.TypeFor[uint32]()
	case types.Typ[types.Uint64]:
		return reflect.TypeFor[uint64]()
	case types.Typ[types.Uintptr]:
		return reflect.TypeFor[uintptr]()
	case types.Typ[types.Float32]:
		return reflect.TypeFor[float32]()
	case types.Typ[types.Float64]:
		return reflect.TypeFor[float64]()
	case types.Typ[types.Complex64]:
		return reflect.TypeFor[complex64]()
	case types.Typ[types.Complex128]:
		return reflect.TypeFor[complex128]()
	}
	return nil
}

func numericLayout(f *bc.Function, fn *interp.Function, dec *bc.TypeIndex) *numberLayout {
	if fn.HostBound || f.Numeric == nil || f.Recover || f.Env != 0 || len(f.Numeric.Results) != f.Results {
		return nil
	}
	code, ok := fn.Dispatch.(ex.Code)
	if !ok || len(code) != len(f.Code) {
		return nil
	}
	plan := &ex.NumericCode{Fallback: code, Code: make([]ex.NumberInstruction, len(code))}
	kinds := make([]reflect.Type, len(fn.Stack))
	for r, id := range f.Numeric.Types {
		if r < 0 || int(r) >= len(kinds) {
			return nil
		}
		t, err := dec.Type(id)
		if err != nil {
			return nil
		}
		kinds[r] = numericType(t)
	}
	offsets := make([]obj.Register, len(kinds))
	var ptrs map[obj.Register]numberPointer
	for j, v := range fn.Stack {
		if v != nil {
			t := reflect.TypeOf(v)
			if kinds[j] != nil && kinds[j] != t {
				return nil
			}
			if ex.NumericType(t) && t.PkgPath() == "" {
				kinds[j] = t
			}
		}
		switch t := kinds[j]; {
		case t == nil:
			if ptr, elem, ok := numericPointer(v); ok {
				if ptrs == nil {
					ptrs = make(map[obj.Register]numberPointer)
				}
				index := int32(len(plan.Memory))
				plan.Memory = append(plan.Memory, ptr)
				ptrs[obj.Register(j)] = numberPointer{index: index, elem: elem}
			}
		case t.Kind() == reflect.Complex128:
			offsets[j] = ^obj.Register(len(plan.InitialComplex))
			z, _ := v.(complex128)
			plan.InitialComplex = append(plan.InitialComplex, z)
		default:
			offsets[j] = obj.Register(len(plan.Initial))
			var bits uint64
			if v != nil {
				bits = ex.NumericBits(v)[0]
			}
			plan.Initial = append(plan.Initial, bits)
		}
	}
	for j, id := range f.Numeric.Results {
		t, err := dec.Type(id)
		if err != nil {
			return nil
		}
		k := numericType(t)
		if k == nil || k != kinds[j] {
			return nil
		}
		plan.Results = append(plan.Results, k)
	}
	plan.Args = kinds[f.Results : f.Results+f.Args]
	for j, k := range plan.Args {
		if k == nil {
			return nil
		}
		plan.ArgRegs = append(plan.ArgRegs, offsets[f.Results+j])
	}
	canCall := true
	leaf := len(fn.Blocks) == 1 && len(code) <= 8 && code[len(code)-1].Op == obj.OpReturn
	for pc, d := range code {
		// These operations may panic. Keep real interpreter frames for calls
		// into such bodies so panic reporting can see the callee.
		if d.Direct != nil || (d.Op == obj.OpCall && d.Body == nil && d.Host.IsValid()) {
			// A host call can panic or call back; retain its real caller frame.
			canCall = false
		}
		switch d.Token {
		case token.QUO, token.REM, token.SHL, token.SHR:
			canCall = false
		}
		if pc != len(code)-1 && d.Op != obj.OpBinOp && d.Op != obj.OpUnOp {
			leaf = false
		}
	}
	return &numberLayout{plan: plan, kinds: kinds, offsets: offsets, ptrs: ptrs, leaf: leaf && canCall, canCall: canCall}
}

func bindNumberInstructions(fn *interp.Function, layout *numberLayout, layouts map[*interp.Function]*numberLayout) bool {
	plan, kinds, offsets := layout.plan, layout.kinds, layout.offsets
	written := make([]bool, len(fn.Stack))
	for r := 0; r < fn.Args+fn.Results; r++ {
		written[r] = true
	}
	for _, in := range plan.Fallback {
		if in.Result >= 0 {
			written[in.Result] = true
		}
		for _, r := range in.Dests {
			if r >= 0 {
				written[r] = true
			}
		}
	}
	for pc, d := range plan.Fallback {
		n := &plan.Code[pc]
		switch d.Op {
		case obj.OpBinOp, obj.OpUnOp:
			if d.Scalar == nil {
				if d.Op != obj.OpUnOp || d.Token != token.ILLEGAL || d.Result < 0 || len(d.Args) != 1 {
					return false
				}
				ptr, ok := layout.ptrs[d.Args[0]]
				if !ok || written[d.Args[0]] || kinds[d.Result] != ptr.elem || offsets[d.Result] < 0 {
					return false
				}
				n.Op, n.Dst, n.X = ex.NumberLoadScalar, offsets[d.Result], obj.Register(ptr.index)
				continue
			}
			if kinds[d.Args[0]] != d.ScalarTypes[0] || kinds[d.Result] != d.ScalarResult {
				return false
			}
			n.Op, n.Scalar, n.Dst, n.X = ex.NumberScalar, d.Scalar, offsets[d.Result], offsets[d.Args[0]]
			if d.Op == obj.OpBinOp {
				if kinds[d.Args[1]] != d.ScalarTypes[1] {
					return false
				}
				n.Y = offsets[d.Args[1]]
				if d.ScalarTypes[0].Kind() == reflect.Int && d.ScalarTypes[1].Kind() == reflect.Int {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberAdd
					case token.SUB:
						n.Op = ex.NumberSub
					case token.MUL:
						n.Op = ex.NumberMul
					case token.LSS:
						n.Op = ex.NumberLess
					case token.EQL:
						n.Op = ex.NumberEqual
					}
				}
			}
			if n.X < 0 {
				n.X = ^n.X
				if d.Op == obj.OpBinOp {
					n.Y = ^n.Y
				}
				switch d.Token {
				case token.ADD:
					n.Op = ex.NumberComplexAdd
					if d.Op == obj.OpUnOp {
						n.Op = ex.NumberComplexPos
					}
				case token.SUB:
					n.Op = ex.NumberComplexSub
					if d.Op == obj.OpUnOp {
						n.Op = ex.NumberComplexNeg
					}
				case token.MUL:
					n.Op = ex.NumberComplexMul
				case token.QUO:
					n.Op = ex.NumberComplexDiv
				case token.EQL:
					n.Op = ex.NumberComplexEqual
				case token.NEQ:
					n.Op = ex.NumberComplexNotEqual
				default:
					return false
				}
				if n.Dst < 0 {
					n.Dst = ^n.Dst
				}
			} else if d.ScalarTypes[0].Kind() == reflect.Float64 {
				if d.Op == obj.OpUnOp {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberFloat64Pos
					case token.SUB:
						n.Op = ex.NumberFloat64Neg
					}
				} else if d.ScalarTypes[1].Kind() == reflect.Float64 {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberFloat64Add
					case token.SUB:
						n.Op = ex.NumberFloat64Sub
					case token.MUL:
						n.Op = ex.NumberFloat64Mul
					case token.QUO:
						n.Op = ex.NumberFloat64Div
					case token.LSS:
						n.Op = ex.NumberFloat64Less
					case token.LEQ:
						n.Op = ex.NumberFloat64Leq
					case token.GTR:
						n.Op = ex.NumberFloat64Gtr
					case token.GEQ:
						n.Op = ex.NumberFloat64Geq
					case token.EQL:
						n.Op = ex.NumberFloat64Equal
					case token.NEQ:
						n.Op = ex.NumberFloat64NotEqual
					}
				}
			}
		case obj.OpJump, obj.OpIf:
			n.Op = ex.NumberJump
			n.Blocks[0], n.PCs[0] = d.Targets[0], fn.Blocks[d.Targets[0]]
			if d.Op == obj.OpIf {
				n.Op, n.X = ex.NumberIf, offsets[d.Args[0]]
				if kinds[d.Args[0]] != reflect.TypeFor[bool]() {
					return false
				}
				n.Blocks[1], n.PCs[1] = d.Targets[1], fn.Blocks[d.Targets[1]]
			}
		case obj.OpPhi:
			seen := make(map[obj.Register]bool, len(d.Dests))
			for _, dst := range d.Dests {
				if seen[dst] {
					return false
				}
				seen[dst] = true
			}
			n.Op = ex.NumberPhi
			for j, pred := range d.Phi.Preds {
				e := ex.NumberEdge{Pred: pred}
				row := d.Phi.Row(j, len(d.Dests))
				for k, dst := range d.Dests {
					src := row[k]
					if kinds[dst] == nil || kinds[dst] != kinds[src] {
						return false
					}
					if dst == src {
						continue
					}
					moves := &e.Narrow
					dst, src := offsets[dst], offsets[src]
					if dst < 0 {
						moves = &e.Complex
						dst, src = ^dst, ^src
					}
					for _, m := range *moves {
						if m.Dst == src {
							e.Parallel = true
							break
						}
					}
					*moves = append(*moves, ex.NumberMove{Dst: dst, Src: src})
				}
				if e.Parallel {
					plan.Scratch = max(plan.Scratch, len(e.Narrow))
					plan.ComplexScratch = max(plan.ComplexScratch, len(e.Complex))
				}
				n.Edges = append(n.Edges, e)
			}
		case obj.OpReturn:
			n.Op, n.ReturnRegs = ex.NumberReturn, slices.Clone(d.Args)
			for j, r := range n.ReturnRegs {
				if plan.Results[j] != kinds[r] {
					return false
				}
				n.ReturnRegs[j] = offsets[r]
			}
		case obj.OpConvert:
			if len(d.Args) != 1 || d.Result < 0 || d.OperandType == nil || d.Type == nil ||
				kinds[d.Args[0]] != d.OperandType || kinds[d.Result] != d.Type ||
				offsets[d.Args[0]] < 0 || offsets[d.Result] < 0 {
				return false
			}
			switch {
			case d.OperandType.Kind() == reflect.Int && d.Type.Kind() == reflect.Float64:
				n.Op = ex.NumberIntToFloat64
			case d.OperandType.Kind() == reflect.Float64 && d.Type.Kind() == reflect.Int:
				n.Op = ex.NumberFloat64ToInt
			default:
				return false
			}
			n.Dst, n.X = offsets[d.Result], offsets[d.Args[0]]
		case obj.OpStore:
			if len(d.Args) != 2 || d.Args[1] < 0 {
				return false
			}
			ptr, ok := layout.ptrs[d.Args[0]]
			if !ok || written[d.Args[0]] || kinds[d.Args[1]] != ptr.elem || offsets[d.Args[1]] < 0 {
				return false
			}
			n.Op, n.X, n.Y = ex.NumberStoreScalar, obj.Register(ptr.index), offsets[d.Args[1]]
		case obj.OpCall:
			if d.Direct != nil || (d.Body == nil && d.Host.IsValid() && d.Call == nil) {
				if d.Dests != nil {
					return false
				}
				site := ex.NumericHostSite{Direct: d.Direct, ArgRegs: d.Args, ResultReg: d.Result, FastOff: [2]int32{-1, -1}}
				resultOffset := obj.Register(-1)
				if d.Result >= 0 && kinds[d.Result] != nil {
					if offsets[d.Result] < 0 {
						return false
					}
					site.Result = kinds[d.Result]
					site.Kind = site.Result.Kind()
					site.ResultReg = d.Result
					resultOffset = offsets[d.Result]
				}
				if d.Direct == nil {
					ht := d.Host.Type()
					results := 0
					if site.Result != nil {
						results = 1
					}
					if ht.IsVariadic() || ht.NumIn() != len(d.Args) || ht.NumOut() != results {
						return false
					}
					for j, r := range d.Args {
						if kinds[r] == nil || offsets[r] < 0 || ht.In(j) != kinds[r] {
							return false
						}
					}
					if site.Result != nil && ht.Out(0) != site.Result {
						return false
					}
				}
				allArgs := make([]ex.NumericHostArg, 0, len(d.Args))
				for j, r := range d.Args {
					if kinds[r] == nil || offsets[r] < 0 {
						return false
					}
					arg := ex.NumericHostArg{Type: kinds[r], Offset: offsets[r], Slot: r, Index: int32(j)}
					if written[r] || fn.Stack[r] == nil {
						site.Args = append(site.Args, arg)
						if j < len(site.FastOff) {
							site.FastOff[j] = int32(offsets[r])
						}
					} else if d.Direct == nil {
						arg.Const = true
						arg.Bits = ex.NumericBits(fn.Stack[r])[0]
						site.ConstArgs[j] = arg.Bits
						site.HasConst = true
					}
					allArgs = append(allArgs, arg)
				}
				if d.Direct == nil {
					fast, ok := bindNumericHostCall(d.Host, site.Result, allArgs)
					if !ok {
						return false
					}
					site.Fast = fast
				}
				site.PC = obj.PC(pc + 1)
				n.Op, n.X, n.Dst = ex.NumberHost, obj.Register(len(plan.Hosts)), resultOffset
				plan.Hosts = append(plan.Hosts, site)
				continue
			}
			target := layouts[d.Body]
			if target == nil || !target.canCall {
				return false
			}
			callee := target.plan
			n.Op, n.Callee = ex.NumberCall, callee
			dests := d.Dests
			if dests == nil && d.Result >= 0 {
				if len(callee.Results) > 1 {
					return false
				}
				if len(callee.Results) == 1 {
					dests = []obj.Register{d.Result}
				}
			}
			for j, r := range d.Args {
				if kinds[r] != callee.Args[j] {
					return false
				}
				appendNumberMove(&n.CallArgs, callee.ArgRegs[j], offsets[r])
			}
			for j, r := range dests {
				if r < 0 {
					continue
				}
				if kinds[r] != callee.Results[j] {
					return false
				}
				if target.leaf {
					// The leaf may be bound later, so use its boxed return operands.
					ret := callee.Fallback[len(callee.Fallback)-1]
					src := ret.Args[j]
					if target.kinds[src] != callee.Results[j] {
						return false
					}
					appendNumberMove(&n.CallResults, offsets[r], target.offsets[src])
				} else {
					n.ReturnDests = append(n.ReturnDests, ex.NumberMove{Dst: offsets[r], Src: obj.Register(j)})
				}
			}
			if target.leaf {
				n.Op = ex.NumberCallLeaf
				plan.Scratch = max(plan.Scratch, len(callee.Initial))
				plan.ComplexScratch = max(plan.ComplexScratch, len(callee.InitialComplex))
			}
		default:
			return false
		}
	}
	return true
}

// fuseNumericBranches folds a comparison consumed only by the following
// conditional branch into a single branch instruction. The original branch
// becomes a Nop so fallback PCs and block targets remain unchanged.
func fuseNumericBranches(plan *ex.NumericCode) {
	if len(plan.Code) < 2 {
		return
	}
	maxReg := -1
	note := func(r obj.Register) {
		if int(r) > maxReg {
			maxReg = int(r)
		}
	}
	for _, in := range plan.Fallback {
		note(in.Result)
		for _, r := range in.Args {
			note(r)
		}
		for _, r := range in.Dests {
			note(r)
		}
		if in.Phi != nil {
			for _, r := range in.Phi.Sources {
				note(r)
			}
		}
	}
	if maxReg < 0 {
		return
	}
	uses := make([]int, maxReg+1)
	for _, in := range plan.Fallback {
		for _, r := range in.Args {
			if r >= 0 {
				uses[r]++
			}
		}
		if in.Phi != nil {
			for _, r := range in.Phi.Sources {
				if r >= 0 {
					uses[r]++
				}
			}
		}
	}
	targeted := make([]bool, len(plan.Code))
	targeted[0] = true
	for _, d := range plan.Code {
		switch d.Op {
		case ex.NumberJump:
			if int(d.PCs[0]) >= 0 && int(d.PCs[0]) < len(targeted) {
				targeted[d.PCs[0]] = true
			}
		case ex.NumberIf:
			for _, pc := range d.PCs {
				if int(pc) >= 0 && int(pc) < len(targeted) {
					targeted[pc] = true
				}
			}
		}
	}
	for i := 0; i+1 < len(plan.Code); i++ {
		cmp, next := &plan.Code[i], &plan.Code[i+1]
		if next.Op != ex.NumberIf || cmp.Dst < 0 || int(cmp.Dst) >= len(uses) || next.X != cmp.Dst || targeted[i+1] || uses[cmp.Dst] != 1 {
			continue
		}
		branch, ok := numericBranch(cmp.Op)
		if !ok {
			continue
		}
		cmp.Op = branch
		cmp.Blocks, cmp.PCs = next.Blocks, next.PCs
		next.Op = ex.NumberNop
		next.X, next.Y = 0, 0
	}
}

func buildNumberFast(plan *ex.NumericCode) {
	fastIdx := make([]int32, len(plan.Code))
	for i := range fastIdx {
		fastIdx[i] = -1
	}
	fast := make([]ex.NumberFast, 0, len(plan.Code))
	for i, d := range plan.Code {
		if d.Op == ex.NumberNop {
			continue
		}
		f := ex.NumberFast{Op: d.Op, Dst: int32(d.Dst), X: int32(d.X), Y: int32(d.Y), Z: int32(d.Z)}
		switch d.Op {
		case ex.NumberPhi:
			f.Op, f.X = ex.NumberPhi, int32(i)
		case ex.NumberHost:
			if site := &plan.Hosts[d.X]; site.Fast != nil {
				f.Op, f.X = ex.NumberFastHost, int32(d.X)
				plan.HasFastHost = true
			} else {
				f.Op, f.X = ex.NumberFastSlow, int32(i)
			}
		case ex.NumberHostAddFloat64, ex.NumberHostAddInt:
			plan.HasFastHost = true
		case ex.NumberScalar, ex.NumberReturn, ex.NumberCall, ex.NumberCallLeaf:
			f.Op, f.X = ex.NumberFastSlow, int32(i)
		}
		fastIdx[i] = int32(len(fast))
		fast = append(fast, f)
	}
	next := int32(len(fast))
	codeToFast := make([]int32, len(plan.Code)+1)
	codeToFast[len(plan.Code)] = next
	for i := len(plan.Code) - 1; i >= 0; i-- {
		if fastIdx[i] >= 0 {
			next = fastIdx[i]
		}
		codeToFast[i] = next
	}
	fastCode := make([]int32, len(fast))
	for i, fi := range fastIdx {
		if fi >= 0 {
			if d := plan.Code[i]; d.Op == ex.NumberHostAddFloat64 || d.Op == ex.NumberHostAddInt {
				fastCode[fi] = int32(i + 1)
			} else {
				fastCode[fi] = int32(i)
			}
		}
	}
	for i, d := range plan.Code {
		fi := fastIdx[i]
		if fi < 0 {
			continue
		}
		f := &fast[fi]
		switch d.Op {
		case ex.NumberJump:
			f.Target0 = codeToFast[d.PCs[0]]
			f.Block0 = d.Blocks[0]
		case ex.NumberIf, ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual,
			ex.NumberBranchLessAdd, ex.NumberBranchEqualAdd,
			ex.NumberBranchFloat64LessAdd, ex.NumberBranchFloat64LeqAdd, ex.NumberBranchFloat64GtrAdd,
			ex.NumberBranchFloat64GeqAdd, ex.NumberBranchFloat64EqualAdd, ex.NumberBranchFloat64NotEqualAdd:
			f.Target0 = codeToFast[d.PCs[0]]
			f.Target1 = codeToFast[d.PCs[1]]
			f.Block0, f.Block1 = d.Blocks[0], d.Blocks[1]
		}
	}
	plan.Fast = fast
	plan.FastCode = fastCode
}

func numericBranch(op ex.NumberOp) (ex.NumberOp, bool) {
	switch op {
	case ex.NumberLess:
		return ex.NumberBranchLess, true
	case ex.NumberEqual:
		return ex.NumberBranchEqual, true
	case ex.NumberFloat64Less:
		return ex.NumberBranchFloat64Less, true
	case ex.NumberFloat64Leq:
		return ex.NumberBranchFloat64Leq, true
	case ex.NumberFloat64Gtr:
		return ex.NumberBranchFloat64Gtr, true
	case ex.NumberFloat64Geq:
		return ex.NumberBranchFloat64Geq, true
	case ex.NumberFloat64Equal:
		return ex.NumberBranchFloat64Equal, true
	case ex.NumberFloat64NotEqual:
		return ex.NumberBranchFloat64NotEqual, true
	}
	return 0, false
}

// Negative indices encode complex registers as the complement of their index.
// Calls resolve the class at bind time, so their move loops use direct indexing.
func appendNumberMove(m *ex.NumberMoves, dst, src obj.Register) {
	if dst < 0 {
		m.Complex = append(m.Complex, ex.NumberMove{Dst: ^dst, Src: ^src})
	} else {
		m.Narrow = append(m.Narrow, ex.NumberMove{Dst: dst, Src: src})
	}
}

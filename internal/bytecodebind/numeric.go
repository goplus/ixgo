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

	bc "github.com/goplus/ixgo/internal/bytecode"
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

type numberLayout struct {
	plan          *ex.NumericCode
	kinds         []reflect.Type
	offsets       []obj.Register
	leaf, canCall bool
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
		if d.Direct != nil {
			// A host adapter can panic or call back; retain its real caller frame.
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
	return &numberLayout{plan: plan, kinds: kinds, offsets: offsets, leaf: leaf && canCall, canCall: canCall}
}

func bindNumberInstructions(fn *interp.Function, layout *numberLayout, layouts map[*interp.Function]*numberLayout) bool {
	plan, kinds, offsets := layout.plan, layout.kinds, layout.offsets
	var written []bool
	for pc, d := range plan.Fallback {
		n := &plan.Code[pc]
		switch d.Op {
		case obj.OpBinOp, obj.OpUnOp:
			if d.Scalar == nil || kinds[d.Args[0]] != d.ScalarTypes[0] || kinds[d.Result] != d.ScalarResult {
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
		case obj.OpCall:
			if d.Direct != nil {
				if d.Dests != nil || d.Result < 0 || kinds[d.Result] == nil || offsets[d.Result] < 0 {
					return false
				}
				if written == nil {
					// Frame constants are already boxed. Exclude all slots a call or
					// instruction can overwrite, including parallel Phi destinations.
					written = make([]bool, len(fn.Stack))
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
				}
				site := ex.NumericHostSite{Result: kinds[d.Result]}
				for _, r := range d.Args {
					if kinds[r] == nil || offsets[r] < 0 {
						return false
					}
					if written[r] || fn.Stack[r] == nil {
						site.Args = append(site.Args, ex.NumericHostArg{Type: kinds[r], Offset: offsets[r], Slot: r})
					}
				}
				n.Op, n.X, n.Dst = ex.NumberHost, obj.Register(len(plan.Hosts)), offsets[d.Result]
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

// Negative indices encode complex registers as the complement of their index.
// Calls resolve the class at bind time, so their move loops use direct indexing.
func appendNumberMove(m *ex.NumberMoves, dst, src obj.Register) {
	if dst < 0 {
		m.Complex = append(m.Complex, ex.NumberMove{Dst: ^dst, Src: ^src})
	} else {
		m.Narrow = append(m.Narrow, ex.NumberMove{Dst: dst, Src: src})
	}
}

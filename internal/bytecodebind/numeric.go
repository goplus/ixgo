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

// Bind leaves first so a forward reference has the same cost as a backward one.
func bindNumeric(p *bc.Program, funcs []*interp.Function, dec *bc.TypeDecoder) {
	leaves := make(map[*interp.Function]*ex.NumericCode)
	for j, f := range funcs {
		if wire := &p.Functions[j]; len(f.Blocks) != 1 || len(wire.Code) > 8 || wire.Code[len(wire.Code)-1].Op != obj.OpReturn {
			continue
		}
		if plan := numericPlan(&p.Functions[j], f, dec, nil); plan != nil {
			leaf := true
			for pc, d := range plan.Code[:len(plan.Code)-1] {
				tok := f.Dispatch.(ex.Code)[pc].Token
				leaf = leaf && d.Op < ex.NumberJump && tok != token.QUO && tok != token.REM && tok != token.SHL && tok != token.SHR
			}
			if leaf {
				leaves[f] = plan
			}
		}
	}
	for j, f := range funcs {
		plan := leaves[f]
		if plan == nil {
			plan = numericPlan(&p.Functions[j], f, dec, leaves)
		}
		if plan != nil {
			f.Dispatch = plan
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

func numericPlan(f *bc.Function, fn *interp.Function, dec *bc.TypeDecoder, leaves map[*interp.Function]*ex.NumericCode) *ex.NumericCode {
	if f.Numeric == nil || f.Recover || f.Env != 0 || len(f.Numeric.Results) != f.Results {
		return nil
	}
	code := fn.Dispatch.(ex.Code)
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
	for pc, d := range code {
		n := &plan.Code[pc]
		switch d.Op {
		case obj.OpBinOp, obj.OpUnOp:
			if d.Scalar == nil || kinds[d.Args[0]] != d.ScalarTypes[0] || kinds[d.Result] != d.ScalarResult {
				return nil
			}
			n.Op, n.Scalar, n.Dst, n.X = ex.NumberScalar, d.Scalar, offsets[d.Result], offsets[d.Args[0]]
			if d.Op == obj.OpBinOp {
				if kinds[d.Args[1]] != d.ScalarTypes[1] {
					return nil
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
					return nil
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
					return nil
				}
				n.Blocks[1], n.PCs[1] = d.Targets[1], fn.Blocks[d.Targets[1]]
			}
		case obj.OpPhi:
			seen := make(map[obj.Register]bool, len(d.Dests))
			for _, dst := range d.Dests {
				if seen[dst] {
					return nil
				}
				seen[dst] = true
			}
			n.Op = ex.NumberPhi
			for j, pred := range d.Preds {
				e := ex.NumberEdge{Pred: pred}
				for k, dst := range d.Dests {
					src := d.Edges[k][j]
					if kinds[dst] == nil || kinds[dst] != kinds[src] {
						return nil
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
					return nil
				}
				n.ReturnRegs[j] = offsets[r]
			}
		case obj.OpCall:
			leaf := leaves[d.Body]
			if leaf == nil {
				return nil
			}
			n.Op, n.Leaf = ex.NumberCall, leaf
			dests := d.Dests
			if dests == nil {
				switch len(leaf.Results) {
				case 0:
				case 1:
					dests = []obj.Register{d.Result}
				default:
					if d.Result >= 0 {
						return nil
					}
					dests = make([]obj.Register, len(leaf.Results))
					for j := range dests {
						dests[j] = -1
					}
				}
			}
			for j, r := range d.Args {
				if kinds[r] != leaf.Args[j] {
					return nil
				}
				appendNumberMove(&n.CallArgs, leaf.ArgRegs[j], offsets[r])
			}
			for j, r := range dests {
				if r >= 0 {
					if kinds[r] != leaf.Results[j] {
						return nil
					}
					appendNumberMove(&n.CallResults, offsets[r], leaf.Code[len(leaf.Code)-1].ReturnRegs[j])
				}
			}
			plan.Scratch = max(plan.Scratch, len(leaf.Initial))
			plan.ComplexScratch = max(plan.ComplexScratch, len(leaf.InitialComplex))
		default:
			return nil
		}
	}
	return plan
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

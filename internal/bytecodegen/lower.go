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

package bytecodegen

import (
	"go/constant"
	"go/types"

	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

// Instruction describes the logical operands before frame-specific binding.
type Instruction struct {
	Source   obj.Source
	Op       obj.Opcode
	Result   obj.Register
	Args     []obj.Register
	ArgKinds []obj.OperandKind
}

// DescribeInstruction maps SSA to the shared opcode protocol. register supplies
// the logical register assigned by the source compiler.
func DescribeInstruction(instr ssa.Instruction, operands []*ssa.Value, function string, register func(ssa.Value) obj.Register) Instruction {
	d := Instruction{Op: opcode(instr), Result: -1}
	d.Source.Opcode = uint16(d.Op)
	if instr != nil && function != "" {
		d.Source.Function = function
		if ref, ok := instr.(*ssa.DebugRef); ok {
			if ref.Expr != nil {
				d.Source.Position = ref.Expr.Pos()
			}
		} else {
			d.Source.Position = instr.Pos()
		}
	}
	for _, operand := range operands {
		if operand != nil {
			r := register(*operand)
			kind := obj.OperandRegister
			switch (*operand).(type) {
			case nil:
				kind = obj.OperandAbsent
			case *ssa.Function:
				kind = obj.OperandFunction
			case *ssa.Builtin:
				kind = obj.OperandBuiltin
			default:
				if r < 0 {
					kind = obj.OperandUnallocated
				}
			}
			d.Args = append(d.Args, r)
			d.ArgKinds = append(d.ArgKinds, kind)
		}
	}
	if v, ok := instr.(ssa.Value); ok {
		d.Result = register(v)
	}
	return d
}

func opcode(instr ssa.Instruction) obj.Opcode {
	switch instr.(type) {
	case *ssa.BinOp:
		return obj.OpBinOp
	case *ssa.UnOp:
		return obj.OpUnOp
	case *ssa.Phi:
		return obj.OpPhi
	case *ssa.MakeClosure:
		return obj.OpMakeClosure
	case *ssa.Call:
		return obj.OpCall
	case *ssa.Go:
		return obj.OpGo
	case *ssa.Defer:
		return obj.OpDefer
	case *ssa.ChangeType:
		return obj.OpChangeType
	case *ssa.Convert:
		return obj.OpConvert
	case *ssa.ChangeInterface:
		return obj.OpChangeInterface
	case *ssa.MakeInterface:
		return obj.OpMakeInterface
	case *ssa.SliceToArrayPointer:
		return obj.OpSliceToArrayPointer
	case *ssa.Alloc:
		return obj.OpAlloc
	case *ssa.MakeSlice:
		return obj.OpMakeSlice
	case *ssa.MakeMap:
		return obj.OpMakeMap
	case *ssa.MakeChan:
		return obj.OpMakeChan
	case *ssa.Field:
		return obj.OpField
	case *ssa.FieldAddr:
		return obj.OpFieldAddr
	case *ssa.Lookup:
		return obj.OpLookup
	case *ssa.Index:
		return obj.OpIndex
	case *ssa.IndexAddr:
		return obj.OpIndexAddr
	case *ssa.Slice:
		return obj.OpSlice
	case *ssa.Range:
		return obj.OpRange
	case *ssa.Select:
		return obj.OpSelect
	case *ssa.Send:
		return obj.OpSend
	case *ssa.Store:
		return obj.OpStore
	case *ssa.MapUpdate:
		return obj.OpMapUpdate
	case *ssa.Panic:
		return obj.OpPanic
	case *ssa.TypeAssert:
		return obj.OpTypeAssert
	case *ssa.Extract:
		return obj.OpExtract
	case *ssa.Next:
		return obj.OpNext
	case *ssa.Return:
		return obj.OpReturn
	case *ssa.If:
		return obj.OpIf
	case *ssa.Jump:
		return obj.OpJump
	case *ssa.RunDefers:
		return obj.OpRunDefers
	case *ssa.DebugRef:
		return obj.OpDebugRef
	default:
		return obj.OpInvalid
	}
}

// Phi describes the parallel assignment performed at a block entry.
func Phi(v *ssa.Phi, register func(ssa.Value) obj.Register) (preds []int32, results []obj.Register, edges [][]obj.Register) {
	if block := v.Block(); block != nil {
		preds = make([]int32, len(block.Preds))
		for i, pred := range block.Preds {
			preds[i] = int32(pred.Index)
		}
		for _, instr := range block.Instrs {
			phi, ok := instr.(*ssa.Phi)
			if !ok {
				break
			}
			results = append(results, register(phi))
			regs := make([]obj.Register, len(phi.Edges))
			for i, edge := range phi.Edges {
				regs[i] = register(edge)
			}
			edges = append(edges, regs)
		}
	}
	return
}

// Branch describes the two successors and any constant condition.
func Branch(v *ssa.If) (targets [2]int32, isConstant, condition, basicBool bool) {
	if c, ok := v.Cond.(*ssa.Const); ok {
		isConstant, condition = true, constant.BoolVal(c.Value)
	}
	_, basicBool = v.Cond.Type().(*types.Basic)
	if block := v.Block(); block != nil && len(block.Succs) >= 2 {
		targets = [2]int32{int32(block.Succs[0].Index), int32(block.Succs[1].Index)}
	}
	return
}

// Jump returns the index of the successor block.
func Jump(v *ssa.Jump) int32 {
	if block := v.Block(); block != nil && len(block.Succs) != 0 {
		return int32(block.Succs[0].Index)
	}
	return 0
}

// CallResults plans direct writes to used Extract destinations. It leaves tuple
// calls intact when the tuple itself is used or no result has a destination.
func CallResults(call *ssa.Call, register func(ssa.Value) obj.Register) []obj.Register {
	sig := call.Call.Signature()
	if sig == nil {
		return nil
	}
	nres := sig.Results().Len()
	if nres <= 1 {
		return nil
	}
	refs := call.Referrers()
	dests := make([]obj.Register, nres)
	for i := range dests {
		dests[i] = -1
	}
	if refs != nil {
		for _, ref := range *refs {
			ex, ok := ref.(*ssa.Extract)
			if !ok {
				if _, debug := ref.(*ssa.DebugRef); debug {
					continue
				}
				return nil
			}
			if ex.Referrers() != nil && len(*ex.Referrers()) > 0 {
				dests[ex.Index] = register(ex)
			}
		}
	}
	for _, dest := range dests {
		if dest >= 0 {
			return dests
		}
	}
	return nil
}

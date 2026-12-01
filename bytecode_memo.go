//go:build instruction

package ixgo

import (
	"fmt"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"sort"
)

// describeBytecodeMemo does not consult compiler metadata.
func describeBytecodeMemo(p *function, ids map[*function]uint32) (*bc.MemoDescription, error) {
	src := p.memoDescription
	if src == nil {
		if p.memoFlags != 0 {
			return nil, fmt.Errorf("bytecode memo: missing installation description")
		}
		return nil, nil
	}
	dst := &bc.MemoDescription{Kind: src.Kind, Returns: append([]int(nil), src.Returns...), Output: src.Output, State: src.State}
	if src.Receiver != nil {
		state := cloneMemoReceiverState(src.Receiver.Receiver)
		r := &bc.MemoReceiver{Fields: state.Fields, Additive: state.Additive, Affine: state.Affine, Bitwise: state.Bitwise}
		for fn := range src.Receiver.Functions {
			id, ok := ids[fn]
			if fn == nil || !ok {
				return nil, fmt.Errorf("bytecode memo: receiver function is not in the function table")
			}
			r.Functions = append(r.Functions, id)
		}
		sort.Slice(r.Functions, func(i, j int) bool { return r.Functions[i] < r.Functions[j] })
		dst.Receiver = r
	}
	for _, u := range src.Updates {
		dst.Updates = append(dst.Updates, bc.MemoReceiverUpdate{PC: u.PC, Field: u.Field, Op: u.Op, Operand: int(u.Operand), HasOperand: u.HasOperand})
	}
	return dst, nil
}

// bindBytecodeMemo wraps freshly bound Instrs before bindDispatch and numeric
// planning. The caller must not publish the function until binding completes.
func bindBytecodeMemo(p *function, src *bc.MemoDescription, functions map[uint32]*function) error {
	if src == nil {
		return nil
	}
	if p.memoFlags != 0 || p.memoDescription != nil {
		return fmt.Errorf("bytecode memo: function already has a memo installation")
	}
	if len(p.Instrs) == 0 || len(p.dispatch) != 0 || p.numeric != nil {
		return fmt.Errorf("bytecode memo: bind before dispatch and numeric planning")
	}
	validPC := func(pc int) bool { return pc >= 0 && pc < len(p.Instrs) && p.Instrs[pc] != nil }
	if !validPC(0) || len(src.Returns) == 0 {
		return fmt.Errorf("bytecode memo: missing entry or returns")
	}
	seen := make(map[int]bool, len(src.Returns))
	for _, pc := range src.Returns {
		if !validPC(pc) || seen[pc] || pc >= len(p.Code) || p.Code[pc].Op != obj.OpReturn {
			return fmt.Errorf("bytecode memo: invalid return PC %d", pc)
		}
		seen[pc] = true
	}
	for pc, instruction := range p.Code {
		if instruction.Op == obj.OpReturn && !seen[pc] {
			return fmt.Errorf("bytecode memo: missing return PC %d", pc)
		}
	}
	dst := &memoDescription{Kind: src.Kind, Returns: append([]int(nil), src.Returns...), Output: src.Output, State: src.State}
	switch src.Kind {
	case interpreterMemoScalar:
		if src.Receiver != nil || len(src.Updates) != 0 || p.narg == 0 || p.nres == 0 {
			return fmt.Errorf("bytecode memo: invalid scalar layout")
		}
	case interpreterMemoAccumulator:
		if src.Receiver != nil || len(src.Updates) != 0 || p.nres != 0 || src.Output < 0 || src.Output >= p.narg {
			return fmt.Errorf("bytecode memo: invalid accumulator output %d", src.Output)
		}
	case interpreterMemoReceiver:
		r := src.Receiver
		if r == nil || p.narg == 0 || len(r.Additive) != len(r.Fields) || len(r.Affine) != len(r.Fields) || len(r.Bitwise) != len(r.Fields) || len(r.Functions) == 0 {
			return fmt.Errorf("bytecode memo: invalid receiver layout")
		}
		for i, path := range r.Fields {
			if len(path) == 0 || (r.Affine[i] && r.Bitwise[i]) {
				return fmt.Errorf("bytecode memo: invalid receiver field %d", i)
			}
			for _, field := range path {
				if field < 0 {
					return fmt.Errorf("bytecode memo: negative receiver field")
				}
			}
		}
		plan := &memoReceiverPlan{Receiver: cloneMemoReceiverState(&MemoReceiverState{Fields: r.Fields, Additive: r.Additive, Affine: r.Affine, Bitwise: r.Bitwise}), Functions: make(map[*function]bool, len(r.Functions))}
		for _, id := range r.Functions {
			fn := functions[id]
			if fn == nil || plan.Functions[fn] {
				return fmt.Errorf("bytecode memo: invalid receiver function ID %d", id)
			}
			plan.Functions[fn] = true
		}
		if !plan.Functions[p] {
			return fmt.Errorf("bytecode memo: receiver graph does not contain function")
		}
		dst.Receiver = plan
		seenUpdates := make(map[int]bool, len(src.Updates))
		for _, u := range src.Updates {
			if !validPC(u.PC) || seenUpdates[u.PC] || u.Field < 0 || u.Field >= len(r.Fields) || r.Additive[u.Field] || (!r.Affine[u.Field] && !r.Bitwise[u.Field]) || (u.HasOperand && (u.Operand < 0 || u.Operand >= len(p.stack))) {
				return fmt.Errorf("bytecode memo: invalid receiver update at PC %d", u.PC)
			}
			seenUpdates[u.PC] = true
			switch u.Op {
			case token.ADD, token.SUB, token.SHL, token.AND, token.AND_NOT, token.OR, token.XOR, token.MUL:
			default:
				return fmt.Errorf("bytecode memo: invalid receiver operation %v", u.Op)
			}
			if !u.HasOperand && u.Op != token.SUB && u.Op != token.XOR {
				return fmt.Errorf("bytecode memo: missing update operand")
			}
			dst.Updates = append(dst.Updates, memoReceiverUpdate{PC: u.PC, Field: u.Field, Op: u.Op, Operand: obj.Register(u.Operand), HasOperand: u.HasOperand})
		}
	default:
		return fmt.Errorf("bytecode memo: unknown kind %d", src.Kind)
	}
	switch dst.Kind {
	case interpreterMemoScalar:
		installInterpreterMemoPCs(p, dst.Returns)
	case interpreterMemoAccumulator:
		installInterpreterAccumulatorPCs(p, dst.Output, dst.State, dst.Returns)
	case interpreterMemoReceiver:
		installInterpreterReceiverPCs(p, dst.Receiver, dst.Updates, dst.Returns)
	}
	p.memoDescription = dst
	return nil
}

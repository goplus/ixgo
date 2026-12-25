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

// Package bytecodeexec dispatches linked bytecode in shared interpreter frames.
package bytecodeexec

import (
	"go/token"
	"reflect"
	"slices"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/reg"
	"github.com/visualfc/xtype"
)

// Instruction contains only operands resolved by bytecodebind.
type Instruction struct {
	Skip               bool
	AfterCall          func(*interp.Frame)
	Op                 obj.Opcode
	Source             obj.Source
	Result             obj.Register
	Target, DeferStack obj.Register
	Args, Dests        []obj.Register
	Targets            [2]int32
	Phi                *PhiInputs
	Index              int
	Type, OperandType  reflect.Type
	Flags              uint16
	GC                 bool
	SelectDirs         []reflect.SelectDir
	CommaOK            bool
	MakeSliceCheck     bool
	ZeroField          bool
	Debug              *DebugInstruction
	Token              token.Token
	Scalar             ScalarOp
	ScalarTypes        [2]reflect.Type
	ScalarResult       reflect.Type
	Body               *interp.Function
	Host               reflect.Value
	Direct             reg.DirectCallAdapter
	Call               *CallPlan
	Convert            func(interp.Value) interp.Value
	Compare            Comparer
	CompareDeref       bool
	Next               *NextPlan
	KeyBox, ElemBox    func(reflect.Value) interp.Value
	Trace              *interp.TracePoint
}

// PhiInputs stores one contiguous row of source registers per predecessor.
type PhiInputs struct {
	Preds   []int32
	Sources []obj.Register
}

func (p *PhiInputs) Row(edge, width int) []obj.Register {
	return p.Sources[edge*width : (edge+1)*width]
}

// Code is immutable after binding.
type Code []Instruction

func (code Code) Run(fr *interp.Frame) {
	cancel := fr.Cancellation()
	// Metadata.Trace is the per-function tracing gate and doubles as the
	// caller-resume text in TraceReturn. bytecodebind sets it together with
	// Instruction.Trace for every PC when tracing is enabled; keep the pair in
	// sync so a non-nil gate always has trace points to print.
	traced := fr.Function.Metadata.Trace != nil
	for fr.PC != obj.InvalidPC && !fr.Function.Interp.Exited() && !cancel.Canceled() {
		d := &code[fr.PC]
		fr.PC++
		if d.Skip {
			continue
		}
		if traced && d.Trace != nil {
			interp.TraceBefore(fr, *d.Trace)
		}
		s := fr.Stack
		switch d.Op {
		case obj.OpJump:
			fr.Jump(d.Targets[0])
		case obj.OpIf:
			branch := 1
			condition := s[d.Args[0]]
			b, ok := condition.(bool)
			if !ok {
				b = reflect.ValueOf(condition).Bool()
			}
			if b {
				branch = 0
			}
			fr.Jump(d.Targets[branch])
		case obj.OpPhi:
			for edge, pred := range d.Phi.Preds {
				if pred != fr.Pred {
					continue
				}
				src := d.Phi.Row(edge, len(d.Dests))
				// Parallel assignment reads all inputs before overwriting any of them.
				switch len(src) {
				case 1:
					s[d.Dests[0]] = s[src[0]]
				case 2:
					s[d.Dests[0]], s[d.Dests[1]] = s[src[0]], s[src[1]]
				default:
					fr.Phi = slices.Grow(fr.Phi[:0], len(d.Dests))[:len(d.Dests)]
					for j, r := range src {
						fr.Phi[j] = s[r]
					}
					for j, dst := range d.Dests {
						s[dst] = fr.Phi[j]
					}
					clear(fr.Phi)
				}
				break
			}
		case obj.OpReturn:
			// Read all operands before writing potentially overlapping result slots.
			switch len(d.Args) {
			case 0:
			case 1:
				s[0] = s[d.Args[0]]
			case 2:
				s[0], s[1] = s[d.Args[0]], s[d.Args[1]]
			case 3:
				s[0], s[1], s[2] = s[d.Args[0]], s[d.Args[1]], s[d.Args[2]]
			default:
				fr.Phi = fr.Phi[:0]
				for _, r := range d.Args {
					fr.Phi = append(fr.Phi, s[r])
				}
				copy(s, fr.Phi)
				clear(fr.Phi)
			}
			interp.RunReturn0(fr)
			if traced && d.Trace != nil {
				interp.TraceReturn(fr, *d.Trace)
			}
			return
		case obj.OpBinOp:
			if d.ScalarTypes[0] == reflect.TypeFor[int]() && d.ScalarTypes[1] == d.ScalarTypes[0] {
				x, y := s[d.Args[0]].(int), s[d.Args[1]].(int)
				switch d.Token {
				case token.ADD:
					s[d.Result] = x + y
					continue
				case token.SUB:
					s[d.Result] = x - y
					continue
				case token.MUL:
					s[d.Result] = x * y
					continue
				case token.AND:
					s[d.Result] = x & y
					continue
				case token.OR:
					s[d.Result] = x | y
					continue
				case token.XOR:
					s[d.Result] = x ^ y
					continue
				case token.AND_NOT:
					s[d.Result] = x &^ y
					continue
				case token.SHL:
					s[d.Result] = x << y
					continue
				case token.SHR:
					s[d.Result] = x >> y
					continue
				case token.LSS:
					s[d.Result] = x < y
					continue
				case token.EQL:
					s[d.Result] = x == y
					continue
				}
			}
			if d.Scalar == nil {
				d.runBoxedBinary(fr, s)
			} else {
				s[d.Result] = d.runScalar(s)
			}
		case obj.OpUnOp:
			if d.Token == token.ARROW {
				d.runCollection(fr)
				break
			}
			if d.Scalar != nil {
				s[d.Result] = d.runScalar(s)
				break
			}
			if d.Type != nil && NumericType(d.Type) && d.OperandType != nil && reflect.TypeOf(s[d.Args[0]]) == d.OperandType {
				p := xtype.Pointer(s[d.Args[0]])
				if p == nil {
					fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
				}
				s[d.Result] = derefScalar(p, d.Type)
				break
			}
			v := reflect.ValueOf(s[d.Args[0]])
			if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() {
				fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
			}
			s[d.Result] = v.Elem().Interface()
		case obj.OpStore:
			v := reflect.ValueOf(s[d.Args[0]])
			if !v.IsValid() || v.IsNil() {
				fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
			}
			if src := s[d.Args[1]]; src != nil {
				v.Elem().Set(reflect.ValueOf(src))
			} else {
				v.Elem().SetZero()
			}
		case obj.OpChangeInterface, obj.OpMakeInterface:
			s[d.Result] = s[d.Args[0]]
		case obj.OpExtract:
			s[d.Result] = s[d.Args[0]].(interp.Tuple)[d.Index]
		case obj.OpCall:
			if d.Call != nil && len(d.Call.Roots) != 0 {
				d.runRootedCall(fr)
			} else {
				d.runCall(fr)
			}
			if d.AfterCall != nil {
				d.AfterCall(fr)
			}
		case obj.OpDefer, obj.OpGo:
			d.runAsyncCall(fr)
		case obj.OpMakeChan, obj.OpMakeMap, obj.OpMakeSlice, obj.OpLookup, obj.OpRange,
			obj.OpNext, obj.OpSelect, obj.OpSend, obj.OpMapUpdate:
			d.runCollection(fr)
		case obj.OpAlloc, obj.OpChangeType, obj.OpConvert, obj.OpSlice, obj.OpFieldAddr,
			obj.OpField, obj.OpIndexAddr, obj.OpIndex, obj.OpSliceToArrayPointer, obj.OpTypeAssert,
			obj.OpMakeClosure, obj.OpDebugRef:
			d.runObject(fr)
		case obj.OpPanic:
			fr.RaisePanic(d.Source, s[d.Args[0]])
		case obj.OpRunDefers:
			interp.RunDefers(fr)
		default:
			panic("bytecodeexec: unbound opcode")
		}
	}
}

func (d *Instruction) callTarget(stack []interp.Value) interp.Value {
	if d.Body != nil {
		return d.Body
	}
	if d.Target >= 0 {
		return stack[d.Target]
	}
	return d.Host
}

func (d *Instruction) runScalar(stack []interp.Value) any {
	var operands [2][2]uint64
	for j, r := range d.Args {
		v := stack[r]
		if reflect.TypeOf(v) != d.ScalarTypes[j] {
			panic("bytecodeexec: invalid scalar operand type")
		}
		operands[j] = NumericBits(v)
	}
	bits := d.Scalar(operands[0], operands[1])
	return reflectedNumber(d.ScalarResult, bits)
}

// BindFuncHooks wraps an individual bound body with its compiled prologue.
// The unwind path uses the same defer list as user code.
func BindFuncHooks(fn *interp.Function, code Code, enter, leave interp.Instruction, hasRecover bool, recoverPC obj.PC) {
	if leave != nil {
		fn.RunMode |= interp.RunRecovery
	}
	fn.Dispatch = hookedCode{code: code, start: interp.BindFuncEntry(enter, leave), leave: leave != nil, hasRecover: hasRecover, recoverPC: recoverPC}
}

type hookedCode struct {
	code       Code
	start      interp.Instruction
	leave      bool
	hasRecover bool
	recoverPC  obj.PC
}

func (c hookedCode) Run(fr *interp.Frame) {
	if fr.Function.Interp.Exited() || fr.Cancellation().Canceled() {
		return
	}
	if !c.hasRecover || fr.PC != c.recoverPC {
		c.start(fr)
	}
	c.code.Run(fr)
	if c.leave && fr.PC == obj.InvalidPC {
		interp.RunDefers(fr)
	}
}

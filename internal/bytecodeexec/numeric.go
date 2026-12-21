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

package bytecodeexec

import (
	"reflect"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// NumberOp encodes a resolved operation with fixed register operands.
type NumberOp uint8

const (
	NumberAdd NumberOp = iota
	NumberSub
	NumberMul
	NumberLess
	NumberEqual
	NumberScalar
	NumberComplexAdd
	NumberComplexSub
	NumberComplexMul
	NumberComplexDiv
	NumberComplexNeg
	NumberComplexPos
	NumberComplexEqual
	NumberComplexNotEqual
	NumberJump
	NumberIf
	NumberPhi
	NumberReturn
	NumberCall
	NumberCallLeaf
	NumberHost
)

type NumberMove struct {
	Dst, Src obj.Register
}

type NumberEdge struct {
	Pred            int32
	Narrow, Complex []NumberMove
	Parallel        bool
}

type NumberInstruction struct {
	Op                    NumberOp
	Dst, X, Y             obj.Register
	Blocks                [2]int32
	PCs                   [2]obj.PC
	Edges                 []NumberEdge
	ReturnRegs            []obj.Register // return operands; complement encodes a complex index
	CallArgs, CallResults NumberMoves
	ReturnDests           []NumberMove // destination register and callee result index
	Callee                *NumericCode
	Scalar                ScalarOp
}

// NumberMoves transfers values between caller and callee storage.
type NumberMoves struct{ Narrow, Complex []NumberMove }

type NumericHostArg struct {
	Type         reflect.Type
	Offset, Slot obj.Register
}

type NumericHostSite struct {
	Args   []NumericHostArg
	Result reflect.Type
}

// NumericCode contains unboxed scalar operations and resolved numeric calls.
// Its immutable plan is shared; each activation owns its numeric storage.
type NumericCode struct {
	Hosts                   []NumericHostSite
	Fallback                Code
	Initial                 []uint64
	InitialComplex          []complex128
	Args, Results           []reflect.Type
	ArgRegs                 []obj.Register
	Code                    []NumberInstruction
	Scratch, ComplexScratch int
	scalarMemo              *MemoCode
}

func (p *NumericCode) Run(fr *interp.Frame) {
	if fr.PC != 0 || fr.Block != 0 || fr.Pred != 0 {
		p.runFallback(fr)
		return
	}
	var local [64]uint64
	size := len(p.Initial) + p.Scratch
	var storage []uint64
	if size <= len(local) {
		storage = local[:size]
	} else {
		storage = make([]uint64, size)
	}
	regs, scratch := storage[:len(p.Initial)], storage[len(p.Initial):]
	copy(regs, p.Initial)
	var localComplex [16]complex128
	complexSize := len(p.InitialComplex) + p.ComplexScratch
	var complexStorage []complex128
	if complexSize <= len(localComplex) {
		complexStorage = localComplex[:complexSize]
	} else {
		complexStorage = make([]complex128, complexSize)
	}
	wide, wideScratch := complexStorage[:len(p.InitialComplex)], complexStorage[len(p.InitialComplex):]
	copy(wide, p.InitialComplex)
	for j, typ := range p.Args {
		v := fr.Stack[len(p.Results)+j]
		if reflect.TypeOf(v) != typ {
			p.runFallback(fr)
			return
		}
		if r := p.ArgRegs[j]; r < 0 {
			wide[^r] = v.(complex128)
		} else {
			regs[r] = NumericBits(v)[0]
		}
	}
	var cache numericMemo
	if p.scalarMemo != nil && !fr.Function.Interp.Exited() && !fr.Cancellation().Canceled() {
		cache = make(numericMemo)
	}
	ret := p.run(fr.Function.Interp, fr.Cancellation(), fr, regs, scratch, wide, wideScratch, cache)
	if ret == nil {
		return
	}
	for j, r := range ret.ReturnRegs {
		if r < 0 {
			fr.Stack[j] = wide[^r]
		} else {
			fr.Stack[j] = NumericValue(p.Results[j], regs[r:])
		}
	}
	fr.PC = obj.InvalidPC
}

// run starts a fresh activation. Only the outer activation has an interpreter
// frame; nested activations can only execute non-panicking numeric operations.
func (p *NumericCode) run(i *interp.Interp, cancel interp.Cancellation, fr *interp.Frame, regs, scratch []uint64, wide, wideScratch []complex128, cache numericMemo) *NumberInstruction {
	var pc obj.PC
	var block, pred int32
	for !i.Exited() && !cancel.Canceled() {
		d := &p.Code[pc]
		pc++
		switch d.Op {
		case NumberAdd:
			regs[d.Dst] = uint64(int(regs[d.X]) + int(regs[d.Y]))
		case NumberSub:
			regs[d.Dst] = uint64(int(regs[d.X]) - int(regs[d.Y]))
		case NumberMul:
			regs[d.Dst] = uint64(int(regs[d.X]) * int(regs[d.Y]))
		case NumberLess:
			regs[d.Dst] = bit(int(regs[d.X]) < int(regs[d.Y]))
		case NumberEqual:
			regs[d.Dst] = bit(regs[d.X] == regs[d.Y])
		case NumberScalar:
			if fr != nil {
				fr.PC, fr.Block, fr.Pred = pc, block, pred
			}
			regs[d.Dst] = d.Scalar([2]uint64{regs[d.X]}, [2]uint64{regs[d.Y]})[0]
		case NumberComplexAdd:
			wide[d.Dst] = wide[d.X] + wide[d.Y]
		case NumberComplexSub:
			wide[d.Dst] = wide[d.X] - wide[d.Y]
		case NumberComplexMul:
			wide[d.Dst] = wide[d.X] * wide[d.Y]
		case NumberComplexDiv:
			wide[d.Dst] = wide[d.X] / wide[d.Y]
		case NumberComplexNeg:
			wide[d.Dst] = -wide[d.X]
		case NumberComplexPos:
			wide[d.Dst] = wide[d.X]
		case NumberComplexEqual:
			regs[d.Dst] = bit(wide[d.X] == wide[d.Y])
		case NumberComplexNotEqual:
			regs[d.Dst] = bit(wide[d.X] != wide[d.Y])
		case NumberJump:
			pc, block, pred = d.PCs[0], d.Blocks[0], block
		case NumberIf:
			edge := bit(regs[d.X] == 0)
			pc, block, pred = d.PCs[edge], d.Blocks[edge], block
		case NumberPhi:
			for _, edge := range d.Edges {
				if edge.Pred != pred {
					continue
				}
				movePhi(regs, scratch, edge.Narrow, edge.Parallel)
				if len(edge.Complex) != 0 {
					movePhi(wide, wideScratch, edge.Complex, edge.Parallel)
				}
				break
			}
		case NumberHost:
			site := &p.Hosts[d.X]
			call := &p.Fallback[pc-1]
			fr.PC, fr.Block, fr.Pred = pc, block, pred
			for _, arg := range site.Args {
				fr.Stack[arg.Slot] = NumericValue(arg.Type, regs[arg.Offset:])
			}
			hostbind.InvokeDirect(fr, call.Direct, call.Result, call.Args, nil)
			v := fr.Stack[call.Result]
			if reflect.TypeOf(v) != site.Result {
				panic("bytecodeexec: invalid numeric host result")
			}
			regs[d.Dst] = NumericBits(v)[0]
		case NumberCallLeaf:
			runNumericLeaf(d, regs, scratch, wide, wideScratch)
		case NumberCall:
			var shared numericMemo
			if d.Callee == p {
				shared = cache
			}
			if !runNumericCall(i, cancel, d, regs, wide, shared) {
				if fr != nil {
					fr.PC, fr.Block, fr.Pred = pc, block, pred
				}
				return nil
			}
		case NumberReturn:
			if fr != nil {
				fr.Block, fr.Pred = block, pred
			}
			return d
		}
	}
	if fr != nil {
		fr.PC, fr.Block, fr.Pred = pc, block, pred
	}
	return nil
}

func runNumericCall(i *interp.Interp, cancel interp.Cancellation, call *NumberInstruction, caller []uint64, callerWide []complex128, cache numericMemo) bool {
	p := call.Callee
	var key uint64
	if p.scalarMemo != nil {
		if i.Exited() || cancel.Canceled() {
			return false
		}
		key = caller[call.CallArgs.Narrow[0].Src]
		if cache == nil {
			cache = make(numericMemo)
		} else if result, ok := cache[key]; ok {
			for _, m := range call.ReturnDests {
				caller[m.Dst] = result[m.Src]
			}
			return true
		}
	}
	var local [64]uint64
	size := len(p.Initial) + p.Scratch
	var storage []uint64
	if size <= len(local) {
		storage = local[:size]
	} else {
		storage = make([]uint64, size)
	}
	regs := storage[:len(p.Initial)]
	copy(regs, p.Initial)
	var localComplex [16]complex128
	complexSize := len(p.InitialComplex) + p.ComplexScratch
	var complexStorage []complex128
	if complexSize <= len(localComplex) {
		complexStorage = localComplex[:complexSize]
	} else {
		complexStorage = make([]complex128, complexSize)
	}
	wide := complexStorage[:len(p.InitialComplex)]
	copy(wide, p.InitialComplex)
	for _, m := range call.CallArgs.Narrow {
		regs[m.Dst] = caller[m.Src]
	}
	for _, m := range call.CallArgs.Complex {
		wide[m.Dst] = callerWide[m.Src]
	}
	ret := p.run(i, cancel, nil, regs, storage[len(regs):], wide, complexStorage[len(wide):], cache)
	if ret == nil {
		return false
	}
	if cache != nil && len(cache) < memoCacheLimit {
		cache.save(key, ret.ReturnRegs, regs)
	}
	for _, m := range call.ReturnDests {
		src := ret.ReturnRegs[m.Src]
		if m.Dst < 0 {
			callerWide[^m.Dst] = wide[^src]
		} else {
			caller[m.Dst] = regs[src]
		}
	}
	return true
}

// A straight-line leaf runs in caller-owned scratch. Results are copied from
// that separate region, so they may safely overlap the caller's arguments.
func runNumericLeaf(call *NumberInstruction, caller, regs []uint64, callerWide, wide []complex128) {
	leaf := call.Callee
	copy(regs, leaf.Initial)
	copy(wide, leaf.InitialComplex)
	for _, m := range call.CallArgs.Narrow {
		regs[m.Dst] = caller[m.Src]
	}
	for _, m := range call.CallArgs.Complex {
		wide[m.Dst] = callerWide[m.Src]
	}
	for j := range leaf.Code[:len(leaf.Code)-1] {
		d := &leaf.Code[j]
		switch d.Op {
		case NumberAdd:
			regs[d.Dst] = uint64(int(regs[d.X]) + int(regs[d.Y]))
		case NumberSub:
			regs[d.Dst] = uint64(int(regs[d.X]) - int(regs[d.Y]))
		case NumberMul:
			regs[d.Dst] = uint64(int(regs[d.X]) * int(regs[d.Y]))
		case NumberLess:
			regs[d.Dst] = bit(int(regs[d.X]) < int(regs[d.Y]))
		case NumberEqual:
			regs[d.Dst] = bit(regs[d.X] == regs[d.Y])
		case NumberScalar:
			regs[d.Dst] = d.Scalar([2]uint64{regs[d.X]}, [2]uint64{regs[d.Y]})[0]
		case NumberComplexAdd:
			wide[d.Dst] = wide[d.X] + wide[d.Y]
		case NumberComplexSub:
			wide[d.Dst] = wide[d.X] - wide[d.Y]
		case NumberComplexMul:
			wide[d.Dst] = wide[d.X] * wide[d.Y]
		case NumberComplexDiv:
			wide[d.Dst] = wide[d.X] / wide[d.Y]
		case NumberComplexNeg:
			wide[d.Dst] = -wide[d.X]
		case NumberComplexPos:
			wide[d.Dst] = wide[d.X]
		case NumberComplexEqual:
			regs[d.Dst] = bit(wide[d.X] == wide[d.Y])
		case NumberComplexNotEqual:
			regs[d.Dst] = bit(wide[d.X] != wide[d.Y])
		}
	}
	for _, m := range call.CallResults.Narrow {
		caller[m.Dst] = regs[m.Src]
	}
	for _, m := range call.CallResults.Complex {
		callerWide[m.Dst] = wide[m.Src]
	}
}

func movePhi[T uint64 | complex128](regs, scratch []T, moves []NumberMove, parallel bool) {
	if parallel {
		for j, m := range moves {
			scratch[j] = regs[m.Src]
		}
		for j, m := range moves {
			regs[m.Dst] = scratch[j]
		}
	} else {
		for _, m := range moves {
			regs[m.Dst] = regs[m.Src]
		}
	}
}

func bit(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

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
	"fmt"
	"math"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/reg"
)

func regLoad(base unsafe.Pointer, i obj.Register) uint64 {
	return *(*uint64)(unsafe.Add(base, uintptr(i)<<3))
}

func regStore(base unsafe.Pointer, i obj.Register, v uint64) {
	*(*uint64)(unsafe.Add(base, uintptr(i)<<3)) = v
}

func regLoad32(base unsafe.Pointer, i int32) uint64 {
	return *(*uint64)(unsafe.Add(base, uintptr(i)<<3))
}

func regStore32(base unsafe.Pointer, i int32, v uint64) {
	*(*uint64)(unsafe.Add(base, uintptr(i)<<3)) = v
}

func wideLoad32(base unsafe.Pointer, i int32) complex128 {
	return *(*complex128)(unsafe.Add(base, uintptr(i)<<4))
}

func wideStore32(base unsafe.Pointer, i int32, v complex128) {
	*(*complex128)(unsafe.Add(base, uintptr(i)<<4)) = v
}

func wideLoad(base unsafe.Pointer, i obj.Register) complex128 {
	return *(*complex128)(unsafe.Add(base, uintptr(i)<<4))
}

func wideStore(base unsafe.Pointer, i obj.Register, v complex128) {
	*(*complex128)(unsafe.Add(base, uintptr(i)<<4)) = v
}

// NumberOp encodes a resolved operation with fixed register operands.
type NumberOp uint8

const (
	NumberAdd NumberOp = iota
	NumberSub
	NumberMul
	NumberLess
	NumberEqual
	NumberLeq
	NumberGtr
	NumberGeq
	NumberNotEqual
	NumberScalar
	NumberFloat64Add
	NumberFloat64Sub
	NumberFloat64Mul
	NumberFloat64Div
	NumberFloat64Less
	NumberFloat64Leq
	NumberFloat64Gtr
	NumberFloat64Geq
	NumberFloat64Equal
	NumberFloat64NotEqual
	NumberFloat64Neg
	NumberFloat64Pos
	NumberIntToFloat64
	NumberFloat64ToInt
	NumberLoadScalar
	NumberStoreScalar
	NumberBranchLess
	NumberBranchEqual
	NumberBranchLeq
	NumberBranchGtr
	NumberBranchGeq
	NumberBranchNotEqual
	NumberBranchFloat64Less
	NumberBranchFloat64Leq
	NumberBranchFloat64Gtr
	NumberBranchFloat64Geq
	NumberBranchFloat64Equal
	NumberBranchFloat64NotEqual
	NumberBranchLessAdd
	NumberBranchEqualAdd
	NumberBranchLeqAdd
	NumberBranchGtrAdd
	NumberBranchGeqAdd
	NumberBranchNotEqualAdd
	NumberBranchFloat64LessAdd
	NumberBranchFloat64LeqAdd
	NumberBranchFloat64GtrAdd
	NumberBranchFloat64GeqAdd
	NumberBranchFloat64EqualAdd
	NumberBranchFloat64NotEqualAdd
	NumberNop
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
	NumberHostAddFloat64
	NumberHostAddInt
)

type NumberMove struct {
	Dst, Src obj.Register
}

type NumberEdge struct {
	Pred                     int32
	Narrow, Complex, Objects []NumberMove
	Parallel                 bool
}

type NumberInstruction struct {
	Op                    NumberOp
	Dst, X, Y, Z          obj.Register
	Blocks                [2]int32
	PCs                   [2]obj.PC
	Edges                 []NumberEdge
	ReturnRegs            []obj.Register // return operands; complement encodes a complex index
	ReturnObjs            []int32
	CallArgs, CallResults NumberMoves
	ReturnDests           []NumberMove // destination register and callee result index
	Callee                *NumericCode
	Scalar                ScalarOp
	Obj                   int32
}

// NumberFast is the compact execution form of a numeric instruction. Cold
// operations store their NumberInstruction index in X and use NumberFastSlow.
type NumberFast struct {
	Op               NumberOp
	Dst, X, Y, Z     int32
	Target0, Target1 int32
	Block0, Block1   int32
}

const (
	NumberFastSlow NumberOp = NumberHost + 3
	NumberFastHost NumberOp = NumberHost + 4
)

// Object operation flags stored in NumberObjectOp.Flags.
const (
	ObjectSrc2IsObject uint8 = 1 << iota
	ObjectKeyIsObject
	ObjectValIsObject
	ObjectCompareNotEqual
	ObjectCompareDeref
)

const (
	NumberObjectDeref NumberOp = NumberFastHost + 1 + iota
	NumberObjectLen
	NumberMakeMap
	NumberStore
	NumberMapUpdate
	NumberRange
	NumberNext
	NumberAlloc
	NumberFieldAddr
	NumberSlice
	NumberIndexAddr
	NumberObjectDerefScalar
	NumberObjectCompare
	NumberSliceLoad
	NumberFieldLoadScalar
	NumberFastScalar
	NumberCallSmall
	NumberCallSmallObject
)

// NumberObjectOp holds the operands of a numeric object operation. Object
// operands are indices into the activation's object slots; scalar operands are
// narrow register offsets.
type NumberObjectOp struct {
	PC     int32
	Dst    int32
	Src    int32
	Src2   int32
	Key    int32
	Val    int32
	OK     int32
	Iter   int32
	Index  int32
	Cmp    int32
	Flags  uint8
	Kind1  uint8
	Kind2  uint8
	Type   reflect.Type
	KeyBox func(reflect.Value) interp.Value
	ValBox func(reflect.Value) interp.Value
}

type numericIter struct {
	iter     reflect.MapIter
	key, val reflect.Value
	text     string
	pos      int
	isString bool
	done     bool
}

// NumberMoves transfers values between caller and callee storage.
type NumberMoves struct{ Narrow, Complex, Objects []NumberMove }

type NumericHostArg struct {
	Type         reflect.Type
	Offset, Slot obj.Register
}

// NumericHostCall invokes a bound host function with unboxed scalar arguments.
type NumericHostCall func(a0, a1 uint64) uint64

// NumericDirectHostCall invokes a direct-call adapter with unboxed scalar
// arguments. It boxes dynamic arguments into the activation frame before
// calling the adapter, so it requires a real interpreter frame and may
// allocate interface values for each dynamic argument.
type NumericDirectHostCall func(fr *interp.Frame, a0, a1 uint64) uint64

// BindDirectHostCall wraps a direct-call adapter as an unboxed fast host call.
// dynamicMask marks the arguments loaded from numeric registers; constant
// arguments are already materialized in the frame's stack slots. Dynamic
// arguments are boxed into the frame with reflectedNumber before each call.
func BindDirectHostCall(adapter reg.DirectCallAdapter, argRegs []obj.Register, argTypes []reflect.Type, dynamicMask uint8, resultReg obj.Register, result reflect.Type, kind reflect.Kind) NumericDirectHostCall {
	regs := append([]obj.Register(nil), argRegs...)
	types := append([]reflect.Type(nil), argTypes...)
	return func(fr *interp.Frame, a0, a1 uint64) uint64 {
		bits := [2]uint64{a0, a1}
		for j := 0; j < min(len(regs), len(types), len(bits)); j++ {
			if dynamicMask&(1<<j) == 0 {
				continue
			}
			if r := regs[j]; r >= 0 {
				fr.Stack[r] = reflectedNumber(types[j], [2]uint64{bits[j]})
			}
		}
		adapter(reg.NewDirectCallContext(&fr.Stack, resultReg, regs))
		if result == nil {
			return 0
		}
		return numericHostBits(fr.Stack[resultReg], result, kind)
	}
}

type NumericHostSite struct {
	Args       []NumericHostArg
	Fast       NumericHostCall
	FastDirect NumericDirectHostCall
	FastOff    [2]int32
	ConstArgs  [8]uint64
	Result     reflect.Type
	Kind       reflect.Kind
	Direct     reg.DirectCallAdapter
	ArgRegs    []obj.Register
	ResultReg  obj.Register
	PC         obj.PC
}

// numericObjectArgOK reports whether a boxed object argument can be used as
// the declared object type. A nil value is valid for nilable target types,
// matching objectReflectValue's zero-value convention.
func numericObjectArgOK(v any, typ reflect.Type) bool {
	if typ == nil {
		return true
	}
	if v == nil {
		switch typ.Kind() {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
			return true
		}
		return false
	}
	vt := reflect.TypeOf(v)
	if vt == typ {
		return true
	}
	return typ.Kind() == reflect.Interface && vt.Implements(typ)
}

// numericArgBits converts a boxed argument using its statically known kind,
// avoiding reflection on every numeric activation.
func numericArgBits(v any, typ reflect.Type) (uint64, bool) {
	switch typ.Kind() {
	case reflect.Int:
		x, ok := v.(int)
		return uint64(x), ok
	case reflect.Int64:
		x, ok := v.(int64)
		return uint64(x), ok
	case reflect.Int32:
		x, ok := v.(int32)
		return uint64(int64(x)), ok
	case reflect.Int16:
		x, ok := v.(int16)
		return uint64(int64(x)), ok
	case reflect.Int8:
		x, ok := v.(int8)
		return uint64(int64(x)), ok
	case reflect.Uint:
		x, ok := v.(uint)
		return uint64(x), ok
	case reflect.Uint64:
		x, ok := v.(uint64)
		return x, ok
	case reflect.Uint32:
		x, ok := v.(uint32)
		return uint64(x), ok
	case reflect.Uint16:
		x, ok := v.(uint16)
		return uint64(x), ok
	case reflect.Uint8:
		x, ok := v.(uint8)
		return uint64(x), ok
	case reflect.Uintptr:
		x, ok := v.(uintptr)
		return uint64(x), ok
	case reflect.Float64:
		x, ok := v.(float64)
		return math.Float64bits(x), ok
	case reflect.Float32:
		x, ok := v.(float32)
		return uint64(math.Float32bits(x)), ok
	case reflect.Bool:
		x, ok := v.(bool)
		if x {
			return 1, ok
		}
		return 0, ok
	case reflect.Complex64:
		x, ok := v.(complex64)
		if !ok {
			return 0, false
		}
		return uint64(math.Float32bits(real(x))) | uint64(math.Float32bits(imag(x)))<<32, true
	}
	return 0, false
}

func numericHostBits(v any, result reflect.Type, kind reflect.Kind) uint64 {
	switch kind {
	case reflect.Float64:
		return math.Float64bits(v.(float64))
	case reflect.Float32:
		return uint64(math.Float32bits(v.(float32)))
	case reflect.Int:
		return uint64(v.(int))
	case reflect.Int64:
		return uint64(v.(int64))
	case reflect.Int32:
		return uint64(v.(int32))
	case reflect.Int16:
		return uint64(v.(int16))
	case reflect.Int8:
		return uint64(v.(int8))
	case reflect.Uint:
		return uint64(v.(uint))
	case reflect.Uint64:
		return v.(uint64)
	case reflect.Uint32:
		return uint64(v.(uint32))
	case reflect.Uint16:
		return uint64(v.(uint16))
	case reflect.Uint8:
		return uint64(v.(uint8))
	case reflect.Uintptr:
		return uint64(v.(uintptr))
	case reflect.Bool:
		if v.(bool) {
			return 1
		}
		return 0
	}
	if reflect.TypeOf(v) != result {
		panic("bytecodeexec: invalid numeric host result")
	}
	return NumericBits(v)[0]
}

// NumericCode contains unboxed scalar operations and resolved numeric calls.
// Its immutable plan is shared; each activation owns its numeric storage.
type NumericCode struct {
	Hosts                   []NumericHostSite
	Fallback                Code
	Initial                 []uint64
	InitialComplex          []complex128
	Memory                  []unsafe.Pointer
	Args, Results           []reflect.Type
	ArgTypes                []reflect.Type
	ArgRegs                 []obj.Register
	ArgObjs                 []int32
	Code                    []NumberInstruction
	Fast                    []NumberFast
	FastCode                []int32 // fast index to code PC
	Scratch, ComplexScratch int
	InitialObjects          []any
	ObjectCount             int
	ObjectScratch           int
	Iterators               int
	ObjectOps               []NumberObjectOp
	Comparators             []Comparer
	scalarMemo              *MemoCode
	HasFastHost             bool
}

func (p *NumericCode) Run(fr *interp.Frame) {
	if fr.PC != 0 || fr.Block != 0 || fr.Pred != 0 {
		if fr.RawResult {
			return
		}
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
	var objs []any
	if objTotal := p.ObjectCount + p.ObjectScratch; objTotal > 0 {
		var localObjs [16]any
		if objTotal <= len(localObjs) {
			objs = localObjs[:objTotal]
		} else {
			objs = make([]any, objTotal)
		}
		copy(objs, p.InitialObjects)
	}
	var iters []numericIter
	if p.Iterators > 0 {
		var localIters [4]numericIter
		if p.Iterators <= len(localIters) {
			iters = localIters[:p.Iterators]
		} else {
			iters = make([]numericIter, p.Iterators)
		}
	}
	for j, typ := range p.Args {
		v := fr.Stack[len(p.Results)+j]
		if j < len(p.ArgObjs) && p.ArgObjs[j] >= 0 {
			if j < len(p.ArgTypes) && !numericObjectArgOK(v, p.ArgTypes[j]) {
				if fr.RawResult {
					return
				}
				p.runFallback(fr)
				return
			}
			objs[p.ArgObjs[j]] = v
			continue
		}
		if r := p.ArgRegs[j]; r < 0 {
			x, ok := v.(complex128)
			if !ok {
				if fr.RawResult {
					return
				}
				p.runFallback(fr)
				return
			}
			wide[^r] = x
		} else {
			bits, ok := numericArgBits(v, typ)
			if !ok {
				if fr.RawResult {
					return
				}
				p.runFallback(fr)
				return
			}
			regs[r] = bits
		}
	}
	var cache numericMemo
	if p.scalarMemo != nil && !fr.Function.Interp.Exited() && !fr.Cancellation().Canceled() {
		cache = make(numericMemo)
	}
	ret := p.run(fr.Function.Interp, fr.Cancellation(), fr, fr, regs, scratch, wide, wideScratch, cache, objs, iters)
	if fr.RawResult {
		if ret == nil {
			return
		}
		fr.ScalarBits = 0
		if len(ret.ReturnRegs) == 1 && ret.ReturnRegs[0] >= 0 {
			fr.ScalarBits = regs[ret.ReturnRegs[0]]
		}
		fr.ScalarDone = true
		fr.PC = obj.InvalidPC
		return
	}
	if ret == nil {
		return
	}
	for j, r := range ret.ReturnRegs {
		if j < len(p.Results) && p.Results[j] == nil {
			fr.Stack[j] = objs[ret.ReturnObjs[j]]
		} else if r < 0 {
			fr.Stack[j] = wide[^r]
		} else {
			fr.Stack[j] = NumericValue(p.Results[j], regs[r:])
		}
	}
	fr.PC = obj.InvalidPC
}

// RunScalar executes a single-result scalar function and returns its result
// bits without boxing the result into an interface value.
func (p *NumericCode) RunScalar(fr *interp.Frame) (uint64, bool) {
	if len(p.Results) != 1 || p.Results[0] == nil || fr.PC != 0 || fr.Block != 0 || fr.Pred != 0 {
		return 0, false
	}
	switch p.Results[0].Kind() {
	case reflect.Complex64, reflect.Complex128:
		return 0, false
	}
	fr.RawResult = true
	fr.ScalarDone = false
	p.Run(fr)
	fr.RawResult = false
	if !fr.ScalarDone {
		return 0, false
	}
	fr.ScalarDone = false
	return fr.ScalarBits, true
}

// numericTickLimit bounds backward branches between cancellation checks so
// long-running numeric loops poll for exit and cancellation periodically.
const numericTickLimit = 1024

// codePC maps a fast instruction index back to its bytecode PC.
func (p *NumericCode) codePC(fastPC int32) obj.PC {
	if int(fastPC) < len(p.FastCode) {
		return obj.PC(p.FastCode[fastPC])
	}
	return obj.PC(len(p.Code))
}

// numberHostEnv carries the outer activation state needed by inline fast host
// calls in the hot loop.
type numberHostEnv struct {
	i      *interp.Interp
	cancel interp.Cancellation
	fr     *interp.Frame
	hosts  []NumericHostSite
}

// run starts a fresh activation. Only the outer activation has an interpreter
// frame; nested activations can only execute non-panicking numeric operations.
func (p *NumericCode) run(i *interp.Interp, cancel interp.Cancellation, fr, errFrame *interp.Frame, regs, scratch []uint64, wide, wideScratch []complex128, cache numericMemo, objs []any, iters []numericIter) *NumberInstruction {
	if i.Exited() || cancel.Canceled() {
		return nil
	}
	regsBase := unsafe.Pointer(unsafe.SliceData(regs))
	scratchBase := unsafe.Pointer(unsafe.SliceData(scratch))
	wideBase := unsafe.Pointer(unsafe.SliceData(wide))
	wideScratchBase := unsafe.Pointer(unsafe.SliceData(wideScratch))
	fastBase := unsafe.Pointer(unsafe.SliceData(p.Fast))
	codeBase := unsafe.Pointer(unsafe.SliceData(p.Code))
	memBase := unsafe.Pointer(unsafe.SliceData(p.Memory))
	codeSize := unsafe.Sizeof(NumberInstruction{})
	var pc int32
	var block, pred, ticks int32
	var objScratch numericObjectScratch
	var hostEnv *numberHostEnv
	if p.HasFastHost {
		hostEnv = &numberHostEnv{i: i, cancel: cancel, fr: fr, hosts: p.Hosts}
	}
	for {
		var slow int32
		pc, block, pred, ticks, slow = runHot(fastBase, codeBase, regsBase, scratchBase, wideBase, wideScratchBase, memBase, fr, hostEnv, pc, block, pred, ticks)
		if slow < 0 {
			ticks = 0
			if i.Exited() || cancel.Canceled() {
				if fr != nil {
					fr.PC, fr.Block, fr.Pred = p.codePC(pc), block, pred
				}
				return nil
			}
			continue
		}
		d := (*NumberInstruction)(unsafe.Add(codeBase, uintptr(slow)*codeSize))
		switch d.Op {
		case NumberScalar:
			if fr != nil {
				fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
			}
			regStore(regsBase, d.Dst, d.Scalar([2]uint64{regLoad(regsBase, d.X)}, [2]uint64{regLoad(regsBase, d.Y)})[0])
		case NumberHost:
			site := &p.Hosts[d.X]
			fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
			if fr.DeferID != 0 {
				fr.TrackHostCaller()
			}
			for _, arg := range site.Args {
				fr.Stack[arg.Slot] = reflectedNumber(arg.Type, [2]uint64{regLoad(regsBase, arg.Offset)})
			}
			site.Direct(reg.NewDirectCallContext(&fr.Stack, site.ResultReg, site.ArgRegs))
			if site.Result != nil {
				regStore(regsBase, d.Dst, numericHostBits(fr.Stack[site.ResultReg], site.Result, site.Kind))
			}
			if i.Exited() || cancel.Canceled() {
				return nil
			}
		case NumberObjectDeref, NumberObjectLen, NumberMakeMap,
			NumberStore, NumberMapUpdate, NumberRange, NumberNext,
			NumberAlloc, NumberFieldAddr, NumberSlice, NumberIndexAddr,
			NumberObjectDerefScalar, NumberObjectCompare, NumberSliceLoad, NumberFieldLoadScalar:
			if fr != nil {
				fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
			}
			p.runObjectOp(errFrame, d, regs, objs, iters, &objScratch)
		case NumberPhi:
			p.runObjectPhi(d, pred, regs, scratch, wide, wideScratch, objs)
		case NumberCallLeaf:
			runNumericLeaf(d, regs, scratch, wide, wideScratch, unsafe.Pointer(unsafe.SliceData(d.Callee.Memory)))
		case NumberCallSmall:
			if !runSmallNumericCall(i, cancel, errFrame, d, regs, nil) {
				if fr != nil {
					fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
				}
				return nil
			}
		case NumberCallSmallObject:
			if !runSmallObjectCall(i, cancel, errFrame, d, regs, objs) {
				if fr != nil {
					fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
				}
				return nil
			}
		case NumberCall:
			var shared numericMemo
			if d.Callee == p {
				shared = cache
			}
			if !runNumericCall(i, cancel, errFrame, d, regs, wide, shared, objs) {
				if fr != nil {
					fr.PC, fr.Block, fr.Pred = obj.PC(slow+1), block, pred
				}
				return nil
			}
		case NumberReturn:
			if fr != nil {
				fr.Block, fr.Pred = block, pred
			}
			return d
		default:
			panic(fmt.Sprintf("bytecodeexec: unsupported slow numeric op %d", d.Op))
		}
	}
}

// runHot executes fast numeric instructions. Fast host calls run inline and
// poll for exit or cancellation; generic scalar ops also execute inline, and
// backward branches poll every numericTickLimit iterations while the rest of
// the hot loop keeps its state in registers.
func runHot(fastBase, codeBase, regsBase, scratchBase, wideBase, wideScratchBase, memBase unsafe.Pointer, fr *interp.Frame, host *numberHostEnv, pc int32, block, pred, ticks int32) (int32, int32, int32, int32, int32) {
	fastSize := unsafe.Sizeof(NumberFast{})
	codeSize := unsafe.Sizeof(NumberInstruction{})
	for {
		f := (*NumberFast)(unsafe.Add(fastBase, uintptr(pc)*fastSize))
		pc++
		switch f.Op {
		case NumberAdd:
			regStore32(regsBase, f.Dst, uint64(int(regLoad32(regsBase, f.X))+int(regLoad32(regsBase, f.Y))))
		case NumberSub:
			regStore32(regsBase, f.Dst, uint64(int(regLoad32(regsBase, f.X))-int(regLoad32(regsBase, f.Y))))
		case NumberMul:
			regStore32(regsBase, f.Dst, uint64(int(regLoad32(regsBase, f.X))*int(regLoad32(regsBase, f.Y))))
		case NumberLess:
			regStore32(regsBase, f.Dst, bit(int(regLoad32(regsBase, f.X)) < int(regLoad32(regsBase, f.Y))))
		case NumberEqual:
			regStore32(regsBase, f.Dst, bit(regLoad32(regsBase, f.X) == regLoad32(regsBase, f.Y)))
		case NumberLeq:
			regStore32(regsBase, f.Dst, bit(int(regLoad32(regsBase, f.X)) <= int(regLoad32(regsBase, f.Y))))
		case NumberGtr:
			regStore32(regsBase, f.Dst, bit(int(regLoad32(regsBase, f.X)) > int(regLoad32(regsBase, f.Y))))
		case NumberGeq:
			regStore32(regsBase, f.Dst, bit(int(regLoad32(regsBase, f.X)) >= int(regLoad32(regsBase, f.Y))))
		case NumberNotEqual:
			regStore32(regsBase, f.Dst, bit(regLoad32(regsBase, f.X) != regLoad32(regsBase, f.Y)))
		case NumberFloat64Add:
			regStore32(regsBase, f.Dst, math.Float64bits(math.Float64frombits(regLoad32(regsBase, f.X))+math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Sub:
			regStore32(regsBase, f.Dst, math.Float64bits(math.Float64frombits(regLoad32(regsBase, f.X))-math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Mul:
			regStore32(regsBase, f.Dst, math.Float64bits(math.Float64frombits(regLoad32(regsBase, f.X))*math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Div:
			regStore32(regsBase, f.Dst, math.Float64bits(math.Float64frombits(regLoad32(regsBase, f.X))/math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Less:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) < math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Leq:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) <= math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Gtr:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) > math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Geq:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) >= math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Equal:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) == math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64NotEqual:
			regStore32(regsBase, f.Dst, bit(math.Float64frombits(regLoad32(regsBase, f.X)) != math.Float64frombits(regLoad32(regsBase, f.Y))))
		case NumberFloat64Neg:
			regStore32(regsBase, f.Dst, math.Float64bits(-math.Float64frombits(regLoad32(regsBase, f.X))))
		case NumberFloat64Pos:
			regStore32(regsBase, f.Dst, regLoad32(regsBase, f.X))
		case NumberIntToFloat64:
			regStore32(regsBase, f.Dst, math.Float64bits(float64(int(regLoad32(regsBase, f.X)))))
		case NumberFloat64ToInt:
			regStore32(regsBase, f.Dst, uint64(int(math.Float64frombits(regLoad32(regsBase, f.X)))))
		case NumberLoadScalar:
			regStore32(regsBase, f.Dst, *(*(**uint64)(unsafe.Add(memBase, uintptr(f.X)<<3))))
		case NumberStoreScalar:
			*(*(**uint64)(unsafe.Add(memBase, uintptr(f.X)<<3))) = regLoad32(regsBase, f.Y)
		case NumberBranchLess:
			target, blockTarget := f.Target1, f.Block1
			if int(regLoad32(regsBase, f.X)) < int(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchEqual:
			target, blockTarget := f.Target1, f.Block1
			if regLoad32(regsBase, f.X) == regLoad32(regsBase, f.Y) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchLeq:
			target, blockTarget := f.Target1, f.Block1
			if int(regLoad32(regsBase, f.X)) <= int(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchGtr:
			target, blockTarget := f.Target1, f.Block1
			if int(regLoad32(regsBase, f.X)) > int(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchGeq:
			target, blockTarget := f.Target1, f.Block1
			if int(regLoad32(regsBase, f.X)) >= int(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchNotEqual:
			target, blockTarget := f.Target1, f.Block1
			if regLoad32(regsBase, f.X) != regLoad32(regsBase, f.Y) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64Less:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) < math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64Leq:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) <= math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64Gtr:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) > math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64Geq:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) >= math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64Equal:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) == math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64NotEqual:
			target, blockTarget := f.Target1, f.Block1
			if math.Float64frombits(regLoad32(regsBase, f.X)) != math.Float64frombits(regLoad32(regsBase, f.Y)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchLessAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum < int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchEqualAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum == int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchLeqAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum <= int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchGtrAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum > int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchGeqAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum >= int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchNotEqualAdd:
			sum := int(regLoad32(regsBase, f.X)) + int(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, uint64(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum != int(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64LessAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum < math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64LeqAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum <= math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64GtrAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum > math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64GeqAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum >= math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64EqualAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum == math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberBranchFloat64NotEqualAdd:
			sum := math.Float64frombits(regLoad32(regsBase, f.X)) + math.Float64frombits(regLoad32(regsBase, f.Y))
			regStore32(regsBase, f.Dst, math.Float64bits(sum))
			target, blockTarget := f.Target1, f.Block1
			if sum != math.Float64frombits(regLoad32(regsBase, f.Z)) {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberComplexAdd:
			wideStore32(wideBase, f.Dst, wideLoad32(wideBase, f.X)+wideLoad32(wideBase, f.Y))
		case NumberComplexSub:
			wideStore32(wideBase, f.Dst, wideLoad32(wideBase, f.X)-wideLoad32(wideBase, f.Y))
		case NumberComplexMul:
			wideStore32(wideBase, f.Dst, wideLoad32(wideBase, f.X)*wideLoad32(wideBase, f.Y))
		case NumberComplexDiv:
			wideStore32(wideBase, f.Dst, wideLoad32(wideBase, f.X)/wideLoad32(wideBase, f.Y))
		case NumberComplexNeg:
			wideStore32(wideBase, f.Dst, -wideLoad32(wideBase, f.X))
		case NumberComplexPos:
			wideStore32(wideBase, f.Dst, wideLoad32(wideBase, f.X))
		case NumberComplexEqual:
			regStore32(regsBase, f.Dst, bit(wideLoad32(wideBase, f.X) == wideLoad32(wideBase, f.Y)))
		case NumberComplexNotEqual:
			regStore32(regsBase, f.Dst, bit(wideLoad32(wideBase, f.X) != wideLoad32(wideBase, f.Y)))
		case NumberJump:
			target, blockTarget := f.Target0, f.Block0
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberIf:
			target, blockTarget := f.Target1, f.Block1
			if regLoad32(regsBase, f.X) != 0 {
				target, blockTarget = f.Target0, f.Block0
			}
			back := target < pc
			pc, block, pred = target, blockTarget, block
			if back {
				ticks++
				if ticks >= numericTickLimit {
					return pc, block, pred, ticks, -2
				}
			}
		case NumberPhi:
			d := (*NumberInstruction)(unsafe.Add(codeBase, uintptr(f.X)*codeSize))
			for j := range d.Edges {
				edge := &d.Edges[j]
				if edge.Pred != pred {
					continue
				}
				if edge.Parallel {
					for k := range edge.Narrow {
						m := &edge.Narrow[k]
						*(*uint64)(unsafe.Add(scratchBase, uintptr(k)<<3)) = regLoad(regsBase, m.Src)
					}
					for k := range edge.Narrow {
						m := &edge.Narrow[k]
						regStore(regsBase, m.Dst, *(*uint64)(unsafe.Add(scratchBase, uintptr(k)<<3)))
					}
				} else {
					for k := range edge.Narrow {
						m := &edge.Narrow[k]
						regStore(regsBase, m.Dst, regLoad(regsBase, m.Src))
					}
				}
				if len(edge.Complex) != 0 {
					if edge.Parallel {
						for k := range edge.Complex {
							m := &edge.Complex[k]
							*(*complex128)(unsafe.Add(wideScratchBase, uintptr(k)<<4)) = wideLoad(wideBase, m.Src)
						}
						for k := range edge.Complex {
							m := &edge.Complex[k]
							wideStore(wideBase, m.Dst, *(*complex128)(unsafe.Add(wideScratchBase, uintptr(k)<<4)))
						}
					} else {
						for k := range edge.Complex {
							m := &edge.Complex[k]
							wideStore(wideBase, m.Dst, wideLoad(wideBase, m.Src))
						}
					}
				}
				break
			}
		case NumberFastHost:
			site := &host.hosts[f.X]
			fr := host.fr
			fr.PC, fr.Block, fr.Pred = site.PC, block, pred
			if fr.DeferID != 0 {
				fr.TrackHostCaller()
			}
			a0, a1 := site.ConstArgs[0], site.ConstArgs[1]
			if off := site.FastOff[0]; off >= 0 {
				a0 = regLoad32(regsBase, off)
			}
			if off := site.FastOff[1]; off >= 0 {
				a1 = regLoad32(regsBase, off)
			}
			var res uint64
			if site.FastDirect != nil {
				res = site.FastDirect(fr, a0, a1)
			} else {
				res = site.Fast(a0, a1)
			}
			if site.Result != nil {
				regStore32(regsBase, f.Dst, res)
			}
			if host.i.Exited() || host.cancel.Canceled() {
				return pc, block, pred, ticks, -2
			}
		case NumberHostAddFloat64:
			site := &host.hosts[f.X]
			fr := host.fr
			fr.PC, fr.Block, fr.Pred = site.PC, block, pred
			if fr.DeferID != 0 {
				fr.TrackHostCaller()
			}
			a0, a1 := site.ConstArgs[0], site.ConstArgs[1]
			if off := site.FastOff[0]; off >= 0 {
				a0 = regLoad32(regsBase, off)
			}
			if off := site.FastOff[1]; off >= 0 {
				a1 = regLoad32(regsBase, off)
			}
			var res uint64
			if site.FastDirect != nil {
				res = site.FastDirect(fr, a0, a1)
			} else {
				res = site.Fast(a0, a1)
			}
			regStore32(regsBase, f.Dst, math.Float64bits(math.Float64frombits(regLoad32(regsBase, f.Y))+math.Float64frombits(res)))
			if host.i.Exited() || host.cancel.Canceled() {
				return pc - 1, block, pred, ticks, -2
			}
		case NumberHostAddInt:
			site := &host.hosts[f.X]
			fr := host.fr
			fr.PC, fr.Block, fr.Pred = site.PC, block, pred
			if fr.DeferID != 0 {
				fr.TrackHostCaller()
			}
			a0, a1 := site.ConstArgs[0], site.ConstArgs[1]
			if off := site.FastOff[0]; off >= 0 {
				a0 = regLoad32(regsBase, off)
			}
			if off := site.FastOff[1]; off >= 0 {
				a1 = regLoad32(regsBase, off)
			}
			var res uint64
			if site.FastDirect != nil {
				res = site.FastDirect(fr, a0, a1)
			} else {
				res = site.Fast(a0, a1)
			}
			regStore32(regsBase, f.Dst, uint64(int(regLoad32(regsBase, f.Y))+int(res)))
			if host.i.Exited() || host.cancel.Canceled() {
				return pc - 1, block, pred, ticks, -2
			}
		case NumberFastScalar:
			d := (*NumberInstruction)(unsafe.Add(codeBase, uintptr(f.X)*codeSize))
			if fr != nil {
				fr.PC, fr.Block, fr.Pred = obj.PC(f.X+1), block, pred
			}
			regStore(regsBase, d.Dst, d.Scalar([2]uint64{regLoad(regsBase, d.X)}, [2]uint64{regLoad(regsBase, d.Y)})[0])
		case NumberFastSlow:
			return pc, block, pred, ticks, f.X
		}
	}
}
func (p *NumericCode) runObjectPhi(d *NumberInstruction, pred int32, regs, scratch []uint64, wide, wideScratch []complex128, objs []any) {
	for j := range d.Edges {
		edge := &d.Edges[j]
		if edge.Pred != pred {
			continue
		}
		if edge.Parallel {
			for k := range edge.Narrow {
				m := &edge.Narrow[k]
				scratch[k] = regs[m.Src]
			}
			for k := range edge.Narrow {
				m := &edge.Narrow[k]
				regs[m.Dst] = scratch[k]
			}
			for k := range edge.Complex {
				m := &edge.Complex[k]
				wideScratch[k] = wide[m.Src]
			}
			for k := range edge.Complex {
				m := &edge.Complex[k]
				wide[m.Dst] = wideScratch[k]
			}
			base := int(d.Z)
			for k := range edge.Objects {
				m := &edge.Objects[k]
				objs[base+k] = objs[m.Src]
			}
			for k := range edge.Objects {
				m := &edge.Objects[k]
				objs[m.Dst] = objs[base+k]
			}
		} else {
			for k := range edge.Narrow {
				m := &edge.Narrow[k]
				regs[m.Dst] = regs[m.Src]
			}
			for k := range edge.Complex {
				m := &edge.Complex[k]
				wide[m.Dst] = wide[m.Src]
			}
			for k := range edge.Objects {
				m := &edge.Objects[k]
				objs[m.Dst] = objs[m.Src]
			}
		}
		return
	}
}

const (
	smallCallSlots   = 16
	smallObjectSlots = 8
)

// BindCallFrames specializes slow call instructions after all callee layouts
// and memo plans are final. Their fast dispatch entries still index Code.
func (p *NumericCode) BindCallFrames() {
	for j := range p.Code {
		d := &p.Code[j]
		if d.Op != NumberCall {
			continue
		}
		c := d.Callee
		if c == nil {
			continue
		}
		if c.scalarMemo == nil && len(c.Initial)+c.Scratch <= smallCallSlots &&
			len(c.InitialComplex)|c.ComplexScratch|c.Iterators == 0 {
			switch n := c.ObjectCount + c.ObjectScratch; {
			case n == 0:
				d.Op = NumberCallSmall
			case n <= smallObjectSlots:
				d.Op = NumberCallSmallObject
			}
		}
	}
}

// Keep object slots in a separate activation so scalar recursion does not
// reserve or clear any pointer-bearing storage.
func runSmallObjectCall(i *interp.Interp, cancel interp.Cancellation, errFrame *interp.Frame, call *NumberInstruction, caller []uint64, callerObjs []any) bool {
	p := call.Callee
	var local [smallObjectSlots]any
	objs := local[:p.ObjectCount+p.ObjectScratch]
	copy(objs, p.InitialObjects)
	for _, m := range call.CallArgs.Objects {
		objs[m.Dst] = callerObjs[m.Src]
	}
	return runSmallNumericCall(i, cancel, errFrame, call, caller, objs)
}

// Small scalar callees need only a narrow register bank. Keep their stack
// frame separate from the general call path's complex and object storage.
func runSmallNumericCall(i *interp.Interp, cancel interp.Cancellation, errFrame *interp.Frame, call *NumberInstruction, caller []uint64, objs []any) bool {
	p := call.Callee
	var local [smallCallSlots]uint64
	regs := local[:len(p.Initial)]
	copy(regs, p.Initial)
	for _, m := range call.CallArgs.Narrow {
		regs[m.Dst] = caller[m.Src]
	}
	ret := p.run(i, cancel, nil, errFrame, regs, local[len(regs):len(regs)+p.Scratch], nil, nil, nil, objs, nil)
	if ret == nil {
		return false
	}
	for _, m := range call.ReturnDests {
		caller[m.Dst] = regs[ret.ReturnRegs[m.Src]]
	}
	return true
}

func runNumericCall(i *interp.Interp, cancel interp.Cancellation, errFrame *interp.Frame, call *NumberInstruction, caller []uint64, callerWide []complex128, cache numericMemo, callerObjs []any) bool {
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
	var objs []any
	var iters []numericIter
	if p.ObjectCount|p.ObjectScratch|p.Iterators != 0 {
		if objTotal := p.ObjectCount + p.ObjectScratch; objTotal > 0 {
			var localObjs [16]any
			if objTotal <= len(localObjs) {
				objs = localObjs[:objTotal]
			} else {
				objs = make([]any, objTotal)
			}
			copy(objs, p.InitialObjects)
			for _, m := range call.CallArgs.Objects {
				objs[m.Dst] = callerObjs[m.Src]
			}
		}
		if p.Iterators > 0 {
			var localIters [4]numericIter
			if p.Iterators <= len(localIters) {
				iters = localIters[:p.Iterators]
			} else {
				iters = make([]numericIter, p.Iterators)
			}
		}
	}
	ret := p.run(i, cancel, nil, errFrame, regs, storage[len(regs):], wide, complexStorage[len(wide):], cache, objs, iters)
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
func runNumericLeaf(call *NumberInstruction, caller, regs []uint64, callerWide, wide []complex128, memBase unsafe.Pointer) {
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
		case NumberLeq:
			regs[d.Dst] = bit(int(regs[d.X]) <= int(regs[d.Y]))
		case NumberGtr:
			regs[d.Dst] = bit(int(regs[d.X]) > int(regs[d.Y]))
		case NumberGeq:
			regs[d.Dst] = bit(int(regs[d.X]) >= int(regs[d.Y]))
		case NumberNotEqual:
			regs[d.Dst] = bit(regs[d.X] != regs[d.Y])
		case NumberScalar:
			regs[d.Dst] = d.Scalar([2]uint64{regs[d.X]}, [2]uint64{regs[d.Y]})[0]
		case NumberFloat64Add:
			regs[d.Dst] = math.Float64bits(math.Float64frombits(regs[d.X]) + math.Float64frombits(regs[d.Y]))
		case NumberFloat64Sub:
			regs[d.Dst] = math.Float64bits(math.Float64frombits(regs[d.X]) - math.Float64frombits(regs[d.Y]))
		case NumberFloat64Mul:
			regs[d.Dst] = math.Float64bits(math.Float64frombits(regs[d.X]) * math.Float64frombits(regs[d.Y]))
		case NumberFloat64Div:
			regs[d.Dst] = math.Float64bits(math.Float64frombits(regs[d.X]) / math.Float64frombits(regs[d.Y]))
		case NumberFloat64Less:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) < math.Float64frombits(regs[d.Y]))
		case NumberFloat64Leq:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) <= math.Float64frombits(regs[d.Y]))
		case NumberFloat64Gtr:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) > math.Float64frombits(regs[d.Y]))
		case NumberFloat64Geq:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) >= math.Float64frombits(regs[d.Y]))
		case NumberFloat64Equal:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) == math.Float64frombits(regs[d.Y]))
		case NumberFloat64NotEqual:
			regs[d.Dst] = bit(math.Float64frombits(regs[d.X]) != math.Float64frombits(regs[d.Y]))
		case NumberFloat64Neg:
			regs[d.Dst] = math.Float64bits(-math.Float64frombits(regs[d.X]))
		case NumberFloat64Pos:
			regs[d.Dst] = regs[d.X]
		case NumberIntToFloat64:
			regs[d.Dst] = math.Float64bits(float64(int(regs[d.X])))
		case NumberFloat64ToInt:
			regs[d.Dst] = uint64(int(math.Float64frombits(regs[d.X])))
		case NumberLoadScalar:
			regs[d.Dst] = *(*(**uint64)(unsafe.Add(memBase, uintptr(d.X)<<3)))
		case NumberStoreScalar:
			*(*(**uint64)(unsafe.Add(memBase, uintptr(d.X)<<3))) = regs[d.Y]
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
		default:
			panic(fmt.Sprintf("bytecodeexec: unsupported leaf numeric op %d", d.Op))
		}
	}
	for _, m := range call.CallResults.Narrow {
		caller[m.Dst] = regs[m.Src]
	}
	for _, m := range call.CallResults.Complex {
		callerWide[m.Dst] = wide[m.Src]
	}
}

func bit(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

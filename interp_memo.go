/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package ixgo

import (
	"encoding/binary"
	"go/token"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/memo"
	"golang.org/x/tools/go/ssa"
)

const interpreterMemoCacheLimit = 4096

// frameExtension holds optional memo state and reusable numeric storage.
type frameExtension struct {
	numericFrameStorage
	memo        *interpreterMemo
	accumulator *interpreterAccumulatorState
	receiver    *interpreterReceiverState
}

type interpreterAccumulatorState struct {
	memo   *interpreterAccumulatorMemo
	key    interpreterAccumulatorKey
	start  uint64
	active bool
}

type interpreterReceiverState struct {
	memo   *interpreterReceiverMemo
	key    interpreterAccumulatorKey
	fields []reflect.Value
	starts []uint64
	affine []receiverTransform
}

func (state *frameExtension) reset() {
	state.memo = nil
	if state.accumulator != nil {
		state.accumulator.reset()
	}
	if state.receiver != nil {
		state.receiver.reset()
	}
}

func (state *interpreterReceiverState) reset() {
	state.memo = nil
	state.key = interpreterAccumulatorKey{}
	clear(state.fields)
	state.fields = state.fields[:0]
	state.starts = state.starts[:0]
	state.affine = state.affine[:0]
}

func (state *interpreterAccumulatorState) reset() {
	state.memo = nil
	state.key = interpreterAccumulatorKey{}
	state.start = 0
	state.active = false
}

func (state *frameExtension) resetReceiver() *interpreterReceiverState {
	if state.receiver == nil {
		state.receiver = &interpreterReceiverState{}
	} else {
		state.receiver.reset()
	}
	return state.receiver
}

func (state *frameExtension) resetAccumulator() *interpreterAccumulatorState {
	if state.accumulator == nil {
		state.accumulator = &interpreterAccumulatorState{}
	} else {
		state.accumulator.reset()
	}
	return state.accumulator
}

func (state *frameExtension) resetScalar() {
	state.memo = nil
}

// Each active self-recursion tree owns its cache. Results contain only basic
// scalar values, so replay cannot expose aliases or mutable cached objects.
type interpreterMemo struct {
	values map[uint64][]value
}

// memoDescription records installation inputs, not invocation-local cache contents.
type memoDescription struct {
	Kind     uint8
	Returns  []int
	Output   int
	State    bool
	Receiver *memoReceiverPlan
	Updates  []memoReceiverUpdate
}

type memoReceiverPlan struct {
	Receiver  *MemoReceiverState
	Functions map[*function]bool
}

type memoReceiverUpdate struct {
	PC         int
	Field      int
	Op         token.Token
	Operand    register
	HasOperand bool
}

func memoReturnPCs(p *compileFunction) []int {
	var pcs []int
	for pc, instr := range p.ssaInstrs {
		if _, ok := instr.(*ssa.Return); ok {
			pcs = append(pcs, pc)
		}
	}
	return pcs
}

// Wrap entry and Return handlers. Direct dispatch preserves these wrappers.
func installInterpreterMemo(p *compileFunction) {
	d := &memoDescription{Kind: interpreterMemoScalar, Returns: memoReturnPCs(p)}
	p.fn.memoDescription = d
	installInterpreterMemoPCs(p.fn, d.Returns)
}

func installInterpreterMemoPCs(p *function, returns []int) {
	p.memoFlags |= interpreterMemoScalar
	first := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) {
		if fr.extension == nil {
			fr.extension = &frameExtension{}
		} else {
			fr.extension.resetScalar()
		}
		if fr.caller != nil && fr.caller.pfn == p && fr.caller.extension != nil {
			fr.extension.memo = fr.caller.extension.memo
		}
		if fr.extension.memo == nil {
			fr.extension.memo = &interpreterMemo{values: make(map[uint64][]value)}
		}
		key := memo.ScalarKey(fr.stack[p.nres]) // first scalar argument; later params must be forwarded unchanged
		if result, ok := fr.extension.memo.values[key]; ok {
			copy(fr.stack[:p.nres], result)
			fr.ipc = -1
			fr.extension.memo = nil
			return
		}
		first(fr)
	}
	for _, i := range returns {
		ret := p.Instrs[i]
		p.Instrs[i] = func(fr *frame) {
			ret(fr)
			if fr.ipc == -1 && fr.extension != nil && fr.extension.memo != nil {
				key := memo.ScalarKey(fr.stack[p.nres])
				if len(fr.extension.memo.values) < interpreterMemoCacheLimit {
					fr.extension.memo.values[key] = append([]value(nil), fr.stack[:p.nres]...)
				}
				fr.extension.memo = nil
			}
		}
	}
}

type interpreterAccumulatorKey struct {
	fn     *function
	inputs string
}

type interpreterAccumulatorMemo struct {
	values   map[interpreterAccumulatorKey]uint64
	disabled bool
}

func installInterpreterAccumulator(p *compileFunction, output int, state bool) {
	d := &memoDescription{Kind: interpreterMemoAccumulator, Returns: memoReturnPCs(p), Output: output, State: state}
	p.fn.memoDescription = d
	installInterpreterAccumulatorPCs(p.fn, output, state, d.Returns)
}

func installInterpreterAccumulatorPCs(p *function, output int, state bool, returns []int) {
	p.memoFlags |= interpreterMemoAccumulator
	first := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) {
		if fr.extension == nil {
			fr.extension = &frameExtension{}
		}
		accumulator := fr.extension.resetAccumulator()
		if fr.caller != nil && fr.caller.extension != nil && fr.caller.extension.accumulator != nil {
			accumulator.memo = fr.caller.extension.accumulator.memo
		}
		if accumulator.memo == nil {
			accumulator.memo = &interpreterAccumulatorMemo{values: make(map[interpreterAccumulatorKey]uint64)}
		}
		cache := accumulator.memo
		if !cache.disabled {
			out := reflect.ValueOf(fr.stack[output])
			valid := !out.IsNil()
			var keys []byte
			for index := 0; index < p.narg; index++ {
				if index == output && !state {
					continue
				}
				input := reflect.ValueOf(fr.stack[index])
				if input.Kind() == reflect.Pointer {
					if input.IsNil() {
						valid = false
						continue
					}
					if index != output && !out.IsNil() {
						addr, other := out.Pointer(), input.Pointer()
						if (addr >= other && addr-other < input.Type().Elem().Size()) || (other >= addr && other-addr < out.Type().Elem().Size()) {
							cache.disabled = true
						}
					}
					input = input.Elem()
				}
				keys = binary.LittleEndian.AppendUint64(keys, memo.ValueBits(input))
			}
			// Nil arguments retain the original load and panic order.
			if valid && !cache.disabled {
				key := interpreterAccumulatorKey{fn: p, inputs: string(keys)}
				if delta, ok := cache.values[key]; ok {
					if state {
						memo.SetScalarBits(out.Elem(), delta)
					} else {
						memo.SetIntegerBits(out.Elem(), memo.IntegerBits(out.Elem())+delta)
					}
					fr.ipc = -1
					fr.extension.accumulator.memo = nil
					return
				}
				fr.extension.accumulator.key, fr.extension.accumulator.start, fr.extension.accumulator.active = key, memo.ValueBits(out.Elem()), true
			}
		}
		first(fr)
	}
	for _, i := range returns {
		ret := p.Instrs[i]
		p.Instrs[i] = func(fr *frame) {
			ret(fr)
			if fr.ipc == -1 && fr.extension != nil && fr.extension.accumulator.memo != nil {
				if fr.extension.accumulator.active && !fr.extension.accumulator.memo.disabled {
					end := memo.ValueBits(reflect.ValueOf(fr.stack[output]).Elem())
					if len(fr.extension.accumulator.memo.values) < interpreterMemoCacheLimit {
						if state {
							fr.extension.accumulator.memo.values[fr.extension.accumulator.key] = end
						} else {
							fr.extension.accumulator.memo.values[fr.extension.accumulator.key] = end - fr.extension.accumulator.start
						}
					}
				}
				fr.extension.accumulator.memo = nil
				fr.extension.accumulator.active = false
			}
		}
	}
}

// Receiver caches are confined to compatible closed graphs and one receiver.
// Saturated caches retain existing hits but execute new states without storage.
const interpreterReceiverCacheLimit = 4096

type interpreterReceiverResult struct {
	fields []uint64
	affine []receiverTransform
	values []value
}
type interpreterReceiverMemo struct {
	plan     *memoReceiverPlan
	receiver any
	values   map[interpreterAccumulatorKey]interpreterReceiverResult
	hits     uint64
	disabled bool
}

// Affine coefficients or bitwise keep/flip masks; replay narrows to field width.
type receiverTransform struct{ a, b uint64 }

func composeReceiverParent(fr *frame, transforms []receiverTransform) {
	parent := fr.caller
	if parent == nil || parent.extension == nil || fr.extension == nil ||
		parent.extension.receiver == nil || fr.extension.receiver == nil ||
		parent.extension.receiver.memo == nil || fr.extension.receiver.memo == nil ||
		fr.extension.receiver.memo.receiver != parent.extension.receiver.memo.receiver {
		return
	}
	for i, field := range fr.extension.receiver.fields {
		if !fr.extension.receiver.memo.plan.Receiver.Affine[i] && !fr.extension.receiver.memo.plan.Receiver.Bitwise[i] {
			continue
		}
		for j, target := range parent.extension.receiver.fields {
			if parent.extension.receiver.memo.plan.Receiver.Additive[j] || field.UnsafeAddr() != target.UnsafeAddr() ||
				fr.extension.receiver.memo.plan.Receiver.Affine[i] != parent.extension.receiver.memo.plan.Receiver.Affine[j] ||
				fr.extension.receiver.memo.plan.Receiver.Bitwise[i] != parent.extension.receiver.memo.plan.Receiver.Bitwise[j] {
				continue
			}
			t, prev := transforms[i], parent.extension.receiver.affine[j]
			if fr.extension.receiver.memo.plan.Receiver.Affine[i] && parent.extension.receiver.memo.plan.Receiver.Affine[j] {
				parent.extension.receiver.affine[j] = receiverTransform{t.a * prev.a, t.a*prev.b + t.b}
			} else if fr.extension.receiver.memo.plan.Receiver.Bitwise[i] && parent.extension.receiver.memo.plan.Receiver.Bitwise[j] {
				parent.extension.receiver.affine[j] = receiverTransform{t.a & prev.a, (prev.b & t.a) ^ t.b}
			}
		}
	}
}

func installInterpreterReceiver(p *compileFunction, plan *MemoReceiverPlan) {
	runtimePlan := &memoReceiverPlan{Receiver: cloneMemoReceiverState(plan.Receiver), Functions: make(map[*function]bool, len(plan.Functions))}
	for fn := range plan.Functions {
		bound := p.functions.functionBinding(fn)
		if bound == nil {
			return
		}
		runtimePlan.Functions[bound] = true
	}
	d := &memoDescription{Kind: interpreterMemoReceiver, Returns: memoReturnPCs(p), Receiver: runtimePlan}
	updates := make(map[ssa.Instruction]MemoReceiverUpdate, len(plan.Updates))
	for store, update := range plan.Updates {
		updates[store.Val.(ssa.Instruction)] = update
	}
	for pc, instruction := range p.ssaInstrs {
		update, ok := updates[instruction]
		if !ok || plan.Receiver.Additive[update.Field] {
			continue
		}
		u := memoReceiverUpdate{PC: pc, Field: update.Field, Op: update.Op, HasOperand: update.Operand != nil}
		if u.HasOperand {
			u.Operand = p.regIndex(update.Operand)
		}
		d.Updates = append(d.Updates, u)
	}
	p.fn.memoDescription = d
	installInterpreterReceiverPCs(p.fn, runtimePlan, d.Updates, d.Returns)
}

func cloneMemoReceiverState(src *MemoReceiverState) *MemoReceiverState {
	dst := &MemoReceiverState{
		Additive: append([]bool(nil), src.Additive...),
		Affine:   append([]bool(nil), src.Affine...),
		Bitwise:  append([]bool(nil), src.Bitwise...),
	}
	for _, path := range src.Fields {
		dst.Fields = append(dst.Fields, append([]int(nil), path...))
	}
	return dst
}

// installInterpreterReceiverPCs binds only runtime functions, PCs and registers.
func installInterpreterReceiverPCs(p *function, plan *memoReceiverPlan, updates []memoReceiverUpdate, returns []int) {
	p.memoFlags |= interpreterMemoReceiver
	for _, update := range updates {
		i, operand := update.PC, update.Operand
		execute := p.Instrs[i]
		p.Instrs[i] = func(fr *frame) {
			// Execute first so invalid shift counts retain the original panic.
			execute(fr)
			if fr.extension != nil && fr.extension.receiver.memo != nil && !fr.extension.receiver.memo.disabled {
				var bits uint64
				if update.HasOperand {
					bits = memo.IntegerBits(reflect.ValueOf(fr.reg(operand)))
				}
				t := &fr.extension.receiver.affine[update.Field]
				switch update.Op {
				case token.ADD:
					t.b += bits
				case token.SUB:
					if !update.HasOperand {
						t.a, t.b = -t.a, -t.b
					} else {
						t.b -= bits
					}
				case token.SHL:
					// Counts are not narrowed to the destination integer width.
					factor := uint64(1) << bits
					t.a *= factor
					t.b *= factor
				case token.AND:
					t.a &= bits
					t.b &= bits
				case token.AND_NOT:
					t.a &^= bits
					t.b &^= bits
				case token.OR:
					t.a &^= bits
					t.b |= bits
				case token.XOR:
					if !update.HasOperand {
						bits = ^uint64(0)
					}
					t.b ^= bits
				case token.MUL:
					t.a *= bits
					t.b *= bits
				}
			}
		}
	}
	first := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) {
		if fr.extension == nil {
			fr.extension = &frameExtension{}
		}
		receiverState := fr.extension.resetReceiver()
		receiver := fr.stack[p.nres]
		if fr.caller != nil && fr.caller.extension != nil && fr.caller.extension.receiver != nil {
			parent := fr.caller.extension.receiver.memo
			if parent != nil && compatibleReceiverPlan(plan, parent.plan) && receiver == parent.receiver {
				receiverState.memo = parent
			}
		}
		if receiverState.memo == nil {
			receiverState.memo = &interpreterReceiverMemo{plan: plan, receiver: receiver, values: make(map[interpreterAccumulatorKey]interpreterReceiverResult)}
		}
		cache := receiverState.memo
		var keys []byte
		valid := !cache.disabled
		recv := reflect.ValueOf(receiver)
		if recv.Kind() == reflect.Pointer {
			if recv.IsNil() {
				valid = false
			} else {
				recv = recv.Elem()
			}
		}
		if valid {
			for index, path := range plan.Receiver.Fields {
				field := recv.FieldByIndex(path)
				// Interpreted private fields have the same addressability as exported ones.
				if !field.CanSet() {
					field = reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
				}
				fr.extension.receiver.fields = append(fr.extension.receiver.fields, field)
				bits := memo.ValueBits(field)
				fr.extension.receiver.starts = append(fr.extension.receiver.starts, bits)
				identity := uint64(1)
				if plan.Receiver.Bitwise[index] {
					identity = ^uint64(0)
				}
				fr.extension.receiver.affine = append(fr.extension.receiver.affine, receiverTransform{a: identity})
				if !plan.Receiver.Affine[index] && !plan.Receiver.Bitwise[index] {
					keys = binary.LittleEndian.AppendUint64(keys, bits)
				}
			}
		}
		for index := 1; index < p.narg; index++ {
			arg := reflect.ValueOf(fr.stack[p.nres+index])
			if arg.Kind() == reflect.Pointer {
				if arg.IsNil() {
					valid = false
					continue
				}
				// Read-only inputs may alias each other, but never receiver storage.
				r := reflect.ValueOf(receiver)
				if r.Kind() == reflect.Pointer && !r.IsNil() {
					a, b := arg.Pointer(), r.Pointer()
					if (a >= b && a-b < r.Type().Elem().Size()) || (b >= a && b-a < arg.Type().Elem().Size()) {
						cache.disabled = true
						valid = false
					}
				}
				arg = arg.Elem()
			}
			keys = binary.LittleEndian.AppendUint64(keys, memo.ValueBits(arg))
		}
		if valid {
			fr.extension.receiver.key = interpreterAccumulatorKey{fn: p, inputs: string(keys)}
			if result, ok := cache.values[fr.extension.receiver.key]; ok {
				for i, field := range fr.extension.receiver.fields {
					if plan.Receiver.Affine[i] {
						t := result.affine[i]
						memo.SetIntegerBits(field, t.a*memo.IntegerBits(field)+t.b)
					} else if plan.Receiver.Bitwise[i] {
						t := result.affine[i]
						memo.SetIntegerBits(field, (memo.IntegerBits(field)&t.a)^t.b)
					} else {
						memo.SetScalarBits(field, result.fields[i])
					}
				}
				composeReceiverParent(fr, result.affine)
				copy(fr.stack[:p.nres], result.values)
				cache.hits++
				fr.ipc = -1
				return
			}
		} else {
			fr.extension.receiver.fields = nil
			fr.extension.receiver.starts = nil
			fr.extension.receiver.memo = nil
		}
		first(fr)
	}
	for _, i := range returns {
		ret := p.Instrs[i]
		p.Instrs[i] = func(fr *frame) {
			ret(fr)
			if fr.ipc == -1 && fr.extension != nil && fr.extension.receiver.memo != nil && !fr.extension.receiver.memo.disabled {
				result := interpreterReceiverResult{values: append([]value(nil), fr.stack[:p.nres]...), affine: append([]receiverTransform(nil), fr.extension.receiver.affine...)}
				for index, field := range fr.extension.receiver.fields {
					bits := memo.ValueBits(field)
					if plan.Receiver.Additive[index] {
						bits -= fr.extension.receiver.starts[index]
						result.affine[index] = receiverTransform{a: 1, b: bits}
					}
					result.fields = append(result.fields, bits)
				}
				composeReceiverParent(fr, result.affine)
				if len(fr.extension.receiver.memo.values) < interpreterReceiverCacheLimit {
					fr.extension.receiver.memo.values[fr.extension.receiver.key] = result
				}
			}
		}
	}
}

// MemoInstaller exposes the memoization installers available to an optional optimizer.
type MemoInstaller interface {
	InstallScalarMemo()
	InstallReceiverMemo(*MemoReceiverPlan)
	InstallAccumulatorMemo(output int, state bool)
}

// MemoPlugin is called for each eligible function when an optional memo package is registered.
type MemoPlugin func(MemoInstaller, *ssa.Function)

var memoPlugin MemoPlugin

// RegisterMemoPlugin enables an optional optimizer package.
// The stack and bytecode dispatch backends use memo plugins.
// EnableInstructionExecution alone bypasses memo plugins.
// The plugin API is experimental and may change without notice.
func RegisterMemoPlugin(plugin MemoPlugin) { memoPlugin = plugin }

// MemoReceiverPlan describes the receiver state needed by the interpreter.
type MemoReceiverPlan struct {
	Receiver  *MemoReceiverState
	Functions map[*ssa.Function]bool
	Updates   map[*ssa.Store]MemoReceiverUpdate
}

// MemoReceiverState describes the cached numerical leaves of a receiver.
type MemoReceiverState struct {
	Fields   [][]int
	Additive []bool
	Affine   []bool
	Bitwise  []bool
}

// MemoReceiverUpdate records an isolated store that updates one cached leaf.
type MemoReceiverUpdate struct {
	Field   int
	Op      token.Token
	Operand ssa.Value
}

func compatibleReceiverPlan(p, q *memoReceiverPlan) bool {
	if p == nil || q == nil || len(p.Functions) != len(q.Functions) || len(p.Receiver.Fields) != len(q.Receiver.Fields) {
		return false
	}
	for fn := range p.Functions {
		if !q.Functions[fn] {
			return false
		}
	}
	for i, path := range p.Receiver.Fields {
		if p.Receiver.Additive[i] != q.Receiver.Additive[i] || p.Receiver.Affine[i] != q.Receiver.Affine[i] || p.Receiver.Bitwise[i] != q.Receiver.Bitwise[i] {
			return false
		}
		other := q.Receiver.Fields[i]
		if len(path) != len(other) {
			return false
		}
		for j, n := range path {
			if n != other[j] {
				return false
			}
		}
	}
	return true
}

// InstallScalarMemo installs scalar result memoization.
func (p *compileFunction) InstallScalarMemo() {
	if instructionSupported && p.fn.Interp.config.Mode&EnableBytecodeDispatch != 0 {
		// Dispatch conservatively skips functions with fewer than two static self-call sites;
		// loop-shaped recursive calls may still contain repeated subproblems.
		calls := 0
		for _, block := range p.Fn.Blocks {
			for _, instr := range block.Instrs {
				if call, ok := instr.(*ssa.Call); ok && call.Call.StaticCallee() == p.Fn {
					calls++
				}
			}
		}
		if calls < 2 {
			return
		}
	}
	installInterpreterMemo(p)
}

// InstallReceiverMemo installs receiver-state memoization for an analyzed plan.
// Plans with unresolved functions are skipped, leaving ordinary execution active.
func (p *compileFunction) InstallReceiverMemo(plan *MemoReceiverPlan) {
	installInterpreterReceiver(p, plan)
}

// InstallAccumulatorMemo installs accumulator or full-state memoization.
func (p *compileFunction) InstallAccumulatorMemo(output int, state bool) {
	installInterpreterAccumulator(p, output, state)
}

func applyMemoPlugin(p *compileFunction) {
	if memoPlugin != nil {
		memoPlugin(p, p.Fn)
	}
}

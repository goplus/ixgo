/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 * Licensed under the Apache License, Version 2.0.
 */

package stackbind

import (
	"encoding/binary"
	"go/token"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/memo"
	"github.com/goplus/ixgo/internal/obj"
	"golang.org/x/tools/go/ssa"
)

const memoCacheLimit = 4096

// MemoInstaller binds a plugin's analyzed plan to the compiled stack body.
type MemoInstaller interface {
	InstallScalarMemo()
	InstallAccumulatorMemo(output int, state bool)
	InstallReceiverMemo(*MemoReceiverPlan)
}

type MemoReceiverPlan struct {
	Receiver  *MemoReceiverState
	Functions map[*ssa.Function]bool
	Updates   map[*ssa.Store]MemoReceiverUpdate
}

type MemoReceiverUpdate struct {
	Field   int
	Op      token.Token
	Operand ssa.Value
}

type memoInstaller struct {
	compiler *compiler
	target   *interp.Function
	fn       *ssa.Function
	returns  []int
	pcs      map[ssa.Instruction]int
}

// The final register holds invocation-local state and participates in ordinary frame cleanup.
func (m *memoInstaller) reserve() (register, bool) {
	c := m.compiler
	if c.memoBound || len(c.Instructions) == 0 {
		return 0, false
	}
	c.memoBound = true
	reg := register(len(c.Stack))
	c.Stack = append(c.Stack, nil)
	return reg, true
}

func parentMemo[T any](fr *frame) T {
	if fr.Caller != nil && len(fr.Caller.Stack) != 0 {
		if state, ok := fr.Caller.Stack[len(fr.Caller.Stack)-1].(T); ok {
			return state
		}
	}
	var zero T
	return zero
}

type scalarMemo struct{ values map[uint64][]value }

func (m *memoInstaller) InstallScalarMemo() {
	c := m.compiler
	if c.Args == 0 || c.Results == 0 {
		return
	}
	reg, ok := m.reserve()
	if !ok {
		return
	}
	results, target := c.Results, m.target
	first := c.Instructions[0]
	c.Instructions[0] = func(fr *frame) {
		var cache *scalarMemo
		if fr.Caller != nil && fr.Caller.Function == target {
			cache = parentMemo[*scalarMemo](fr)
		}
		if cache == nil {
			cache = &scalarMemo{make(map[uint64][]value)}
		}
		if result, ok := cache.values[memo.ScalarKey(fr.Stack[results])]; ok {
			copy(fr.Stack[:results], result)
			interp.RunReturn0(fr)
			return
		}
		fr.Stack[reg] = cache
		first(fr)
	}
	for _, pc := range m.returns {
		ret := c.Instructions[pc]
		c.Instructions[pc] = func(fr *frame) {
			ret(fr)
			if cache, ok := fr.Stack[reg].(*scalarMemo); fr.PC == obj.InvalidPC && ok {
				if len(cache.values) < memoCacheLimit {
					cache.values[memo.ScalarKey(fr.Stack[results])] = append([]value(nil), fr.Stack[:results]...)
				}
				fr.Stack[reg] = nil
			}
		}
	}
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

type interpreterAccumulatorKey struct {
	fn     *interp.Function
	inputs string
}

type interpreterAccumulatorMemo struct {
	values   map[interpreterAccumulatorKey]uint64
	disabled bool
}

func (m *memoInstaller) InstallAccumulatorMemo(output int, state bool) {
	c := m.compiler
	if c.Results != 0 || output < 0 || output >= c.Args {
		return
	}
	reg, ok := m.reserve()
	if !ok {
		return
	}
	p, args := m.target, c.Args
	first := c.Instructions[0]
	c.Instructions[0] = func(fr *frame) {
		accumulator := new(interpreterAccumulatorState)
		fr.Stack[reg] = accumulator
		if parent := parentMemo[*interpreterAccumulatorState](fr); parent != nil {
			accumulator.memo = parent.memo
		}
		if accumulator.memo == nil {
			accumulator.memo = &interpreterAccumulatorMemo{values: make(map[interpreterAccumulatorKey]uint64)}
		}
		cache := accumulator.memo
		if !cache.disabled {
			out := reflect.ValueOf(fr.Stack[output])
			valid := !out.IsNil()
			var keys []byte
			for index := 0; index < args; index++ {
				if index == output && !state {
					continue
				}
				input := reflect.ValueOf(fr.Stack[index])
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
					interp.RunReturn0(fr)
					fr.Stack[reg] = nil
					return
				}
				accumulator.key, accumulator.start, accumulator.active = key, memo.ValueBits(out.Elem()), true
			}
		}
		first(fr)
	}
	for _, i := range m.returns {
		ret := c.Instructions[i]
		c.Instructions[i] = func(fr *frame) {
			ret(fr)
			if accumulator, ok := fr.Stack[reg].(*interpreterAccumulatorState); fr.PC == obj.InvalidPC && ok && accumulator.memo != nil {
				if accumulator.active && !accumulator.memo.disabled {
					end := memo.ValueBits(reflect.ValueOf(fr.Stack[output]).Elem())
					if len(accumulator.memo.values) < memoCacheLimit {
						if state {
							accumulator.memo.values[accumulator.key] = end
						} else {
							accumulator.memo.values[accumulator.key] = end - accumulator.start
						}
					}
				}
				fr.Stack[reg] = nil
			}
		}
	}
}

// Receiver caches are confined to compatible closed graphs and one receiver.
// Saturated caches retain existing hits but execute new states without storage.
type interpreterReceiverResult struct {
	fields []uint64
	affine []receiverTransform
	values []value
}
type interpreterReceiverMemo struct {
	plan     *memoReceiverPlan
	receiver any
	values   map[interpreterAccumulatorKey]interpreterReceiverResult
	disabled bool
}

// Affine coefficients or bitwise keep/flip masks; replay narrows to field width.
type receiverTransform struct{ a, b uint64 }

func composeReceiverParent(fr *frame, current *interpreterReceiverState, transforms []receiverTransform) {
	parent := parentMemo[*interpreterReceiverState](fr)
	if parent == nil || parent.memo == nil || current.memo == nil || current.memo.receiver != parent.memo.receiver {
		return
	}

	for i, field := range current.fields {
		if !current.memo.plan.Receiver.Affine[i] && !current.memo.plan.Receiver.Bitwise[i] {
			continue
		}
		for j, target := range parent.fields {
			if parent.memo.plan.Receiver.Additive[j] || field.UnsafeAddr() != target.UnsafeAddr() ||
				current.memo.plan.Receiver.Affine[i] != parent.memo.plan.Receiver.Affine[j] ||
				current.memo.plan.Receiver.Bitwise[i] != parent.memo.plan.Receiver.Bitwise[j] {
				continue
			}
			t, prev := transforms[i], parent.affine[j]
			if current.memo.plan.Receiver.Affine[i] && parent.memo.plan.Receiver.Affine[j] {
				parent.affine[j] = receiverTransform{t.a * prev.a, t.a*prev.b + t.b}
			} else if current.memo.plan.Receiver.Bitwise[i] && parent.memo.plan.Receiver.Bitwise[j] {
				parent.affine[j] = receiverTransform{t.a & prev.a, (prev.b & t.a) ^ t.b}
			}
		}
	}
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

type memoReceiverPlan struct {
	Receiver  *MemoReceiverState
	Functions map[*interp.Function]bool
}

type memoReceiverUpdate struct {
	PC         int
	Field      int
	Op         token.Token
	Operand    register
	HasOperand bool
}

func (m *memoInstaller) InstallReceiverMemo(source *MemoReceiverPlan) {
	c := m.compiler
	if c.Args == 0 || source == nil || source.Receiver == nil || c.options.Resolve == nil || c.memoBound {
		return
	}
	fields := len(source.Receiver.Fields)
	if len(source.Receiver.Additive) != fields || len(source.Receiver.Affine) != fields || len(source.Receiver.Bitwise) != fields {
		return
	}
	plan := &memoReceiverPlan{Receiver: cloneMemoReceiverState(source.Receiver), Functions: make(map[*interp.Function]bool, len(source.Functions))}
	for fn := range source.Functions {
		if fn == nil || fn.Signature == nil {
			return
		}
		resolved, ok := c.options.Resolve(fn)
		target, interpreted := resolved.(*interp.Function)
		if !ok || !interpreted || target == nil {
			return
		}
		plan.Functions[target] = true
	}
	var updates []memoReceiverUpdate
	for store, update := range source.Updates {
		if store == nil || store.Parent() != m.fn {
			continue
		}
		if update.Field < 0 || update.Field >= len(plan.Receiver.Fields) {
			return
		}
		if plan.Receiver.Additive[update.Field] {
			continue
		}
		instr, ok := store.Val.(ssa.Instruction)
		if !ok {
			return
		}
		pc, ok := m.pcs[instr]
		if !ok {
			return
		}
		lowered := memoReceiverUpdate{PC: pc, Field: update.Field, Op: update.Op, HasOperand: update.Operand != nil}
		if lowered.HasOperand {
			lowered.Operand, ok = c.registers[update.Operand]
			if !ok {
				return
			}
		}
		updates = append(updates, lowered)
	}
	reg, ok := m.reserve()
	if !ok {
		return
	}
	m.bindReceiver(reg, plan, updates)
}

func (m *memoInstaller) bindReceiver(reg register, plan *memoReceiverPlan, updates []memoReceiverUpdate) {
	c, p := m.compiler, m.target
	args, results := c.Args, c.Results
	for _, update := range updates {
		i, operand := update.PC, update.Operand
		execute := c.Instructions[i]
		c.Instructions[i] = func(fr *frame) {
			// Execute first so invalid shift counts retain the original panic.
			execute(fr)
			if current, ok := fr.Stack[reg].(*interpreterReceiverState); ok && current.memo != nil && !current.memo.disabled {
				var bits uint64
				if update.HasOperand {
					bits = memo.IntegerBits(reflect.ValueOf(fr.Get(operand)))
				}
				t := &current.affine[update.Field]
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
	first := c.Instructions[0]
	c.Instructions[0] = func(fr *frame) {
		current := new(interpreterReceiverState)
		fr.Stack[reg] = current
		receiver := fr.Stack[results]
		if state := parentMemo[*interpreterReceiverState](fr); state != nil {
			parent := state.memo
			if parent != nil && compatibleReceiverPlan(plan, parent.plan) && receiver == parent.receiver {
				current.memo = parent
			}
		}
		if current.memo == nil {
			current.memo = &interpreterReceiverMemo{plan: plan, receiver: receiver, values: make(map[interpreterAccumulatorKey]interpreterReceiverResult)}
		}
		cache := current.memo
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
				current.fields = append(current.fields, field)
				bits := memo.ValueBits(field)
				current.starts = append(current.starts, bits)
				identity := uint64(1)
				if plan.Receiver.Bitwise[index] {
					identity = ^uint64(0)
				}
				current.affine = append(current.affine, receiverTransform{a: identity})
				if !plan.Receiver.Affine[index] && !plan.Receiver.Bitwise[index] {
					keys = binary.LittleEndian.AppendUint64(keys, bits)
				}
			}
		}
		for index := 1; index < args; index++ {
			arg := reflect.ValueOf(fr.Stack[results+index])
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
			current.key = interpreterAccumulatorKey{fn: p, inputs: string(keys)}
			if result, ok := cache.values[current.key]; ok {
				for i, field := range current.fields {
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
				composeReceiverParent(fr, current, result.affine)
				copy(fr.Stack[:results], result.values)
				interp.RunReturn0(fr)
				fr.Stack[reg] = nil
				return
			}
		} else {
			current.fields = nil
			current.starts = nil
			current.memo = nil
		}
		first(fr)
	}
	for _, i := range m.returns {
		ret := c.Instructions[i]
		c.Instructions[i] = func(fr *frame) {
			ret(fr)
			if current, ok := fr.Stack[reg].(*interpreterReceiverState); fr.PC == obj.InvalidPC && ok && current.memo != nil && !current.memo.disabled {
				result := interpreterReceiverResult{values: append([]value(nil), fr.Stack[:results]...), affine: append([]receiverTransform(nil), current.affine...)}
				for index, field := range current.fields {
					bits := memo.ValueBits(field)
					if plan.Receiver.Additive[index] {
						bits -= current.starts[index]
						result.affine[index] = receiverTransform{a: 1, b: bits}
					}
					result.fields = append(result.fields, bits)
				}
				composeReceiverParent(fr, current, result.affine)
				if len(current.memo.values) < memoCacheLimit {
					current.memo.values[current.key] = result
				}
			}
			fr.Stack[reg] = nil
		}
	}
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

// MemoReceiverState describes the cached numerical leaves of a receiver.
type MemoReceiverState struct {
	Fields   [][]int
	Additive []bool
	Affine   []bool
	Bitwise  []bool
}

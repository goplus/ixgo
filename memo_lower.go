/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

package ixgo

import (
	"go/token"
	"golang.org/x/tools/go/ssa"
)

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

// MemoReceiverUpdate records an isolated store that updates one cached leaf.
type MemoReceiverUpdate struct {
	Field   int
	Op      token.Token
	Operand ssa.Value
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

func installInterpreterAccumulator(p *compileFunction, output int, state bool) {
	d := &memoDescription{Kind: interpreterMemoAccumulator, Returns: memoReturnPCs(p), Output: output, State: state}
	p.fn.memoDescription = d
	installInterpreterAccumulatorPCs(p.fn, output, state, d.Returns)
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

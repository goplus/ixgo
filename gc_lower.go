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
	"reflect"
	"slices"

	"golang.org/x/tools/go/ssa"
)

func isRuntimeGCFunction(fn *ssa.Function) bool {
	return fn != nil && fn.Name() == "GC" && fn.Pkg != nil && fn.Pkg.Pkg.Path() == "runtime"
}

func (pfn *compileFunction) compileGCLiveness() *gcLivenessPlan {
	plan := &gcLivenessPlan{points: make([]gcLivenessPoint, len(pfn.ssaInstrs))}
	for _, encoded := range pfn.index {
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if !vk.isStatic() && isGCRegisterKind(rk) {
			plan.registers = append(plan.registers, register(encoded&0xffffff))
		}
	}
	slices.Sort(plan.registers)
	plan.registers = slices.Compact(plan.registers)
	liveIn := make(map[*ssa.BasicBlock]map[register]bool)
	regFor := func(v ssa.Value) register {
		encoded, ok := pfn.index[v]
		if !ok {
			return -1
		}
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if vk.isStatic() || !isGCRegisterKind(rk) {
			return -1
		}
		return register(encoded & 0xffffff)
	}
	add := func(dst, src map[register]bool) {
		for reg := range src {
			dst[reg] = true
		}
	}
	liveOut := func(b *ssa.BasicBlock) map[register]bool {
		live := make(map[register]bool)
		for _, succ := range b.Succs {
			add(live, liveIn[succ])
			for i, pred := range succ.Preds {
				if pred != b {
					continue
				}
				for _, instr := range succ.Instrs {
					phi, ok := instr.(*ssa.Phi)
					if !ok {
						break
					}
					if reg := regFor(phi.Edges[i]); reg >= 0 {
						live[reg] = true
					}
				}
			}
		}
		return live
	}
	var ops []*ssa.Value
	transfer := func(live map[register]bool, instr ssa.Instruction) {
		if v, ok := instr.(ssa.Value); ok {
			if reg := regFor(v); reg >= 0 {
				delete(live, reg)
			}
		}
		if _, ok := instr.(*ssa.Phi); !ok {
			ops = closureLivenessOperands(instr, ops[:0])
			for _, op := range ops {
				if *op != nil {
					if reg := regFor(*op); reg >= 0 {
						live[reg] = true
					}
				}
			}
		}
		// A recovered panic resumes in an otherwise disconnected block.
		if pfn.Fn.Recover != nil && instr.Block() != pfn.Fn.Recover {
			add(live, liveIn[pfn.Fn.Recover])
		}
	}
	for _, b := range pfn.Fn.Blocks {
		liveIn[b] = make(map[register]bool)
	}
	for changed := true; changed; {
		changed = false
		for i := len(pfn.Fn.Blocks) - 1; i >= 0; i-- {
			b := pfn.Fn.Blocks[i]
			live := liveOut(b)
			for j := len(b.Instrs) - 1; j >= 0; j-- {
				transfer(live, b.Instrs[j])
			}
			for reg := range live {
				if !liveIn[b][reg] {
					liveIn[b][reg] = true
					changed = true
				}
			}
		}
	}
	regsFor := func(live map[register]bool) []register {
		var regs []register
		for reg := range live {
			regs = append(regs, reg)
		}
		slices.Sort(regs)
		return regs
	}
	plan.recover = regsFor(liveIn[pfn.Fn.Recover])
	plan.blocks = make([]gcLivenessBlock, 0, len(pfn.Fn.Blocks))
	plan.uses = make([]register, 0, len(pfn.ssaInstrs))
	for _, b := range pfn.Fn.Blocks {
		block := gcLivenessBlock{
			liveOut:   regsFor(liveOut(b)),
			isRecover: b == pfn.Fn.Recover,
			transfers: make([]gcLivenessTransfer, len(b.Instrs)),
		}
		for i, instr := range b.Instrs {
			tr := gcLivenessTransfer{def: -1, useStart: len(plan.uses)}
			if v, ok := instr.(ssa.Value); ok {
				tr.def = regFor(v)
			}
			if _, ok := instr.(*ssa.Phi); !ok {
				ops = closureLivenessOperands(instr, ops[:0])
				for _, op := range ops {
					if *op != nil {
						if reg := regFor(*op); reg >= 0 {
							plan.uses = append(plan.uses, reg)
						}
					}
				}
			}
			tr.useEnd = len(plan.uses)
			block.transfers[i] = tr
		}
		plan.blocks = append(plan.blocks, block)
	}
	// Instructions retain block order after elision. Walk each original block
	// once to map execution PCs without a per-instruction hash table.
	cursors := make([]int, len(plan.blocks))
	for pc, instr := range pfn.ssaInstrs {
		point := gcLivenessPoint{block: -1}
		if instr != nil && instr.Block() != nil {
			block := instr.Block()
			for cursors[block.Index] < len(block.Instrs) {
				index := cursors[block.Index]
				cursors[block.Index]++
				if block.Instrs[index] == instr {
					point = gcLivenessPoint{block: block.Index, instr: index}
					break
				}
			}
		}
		plan.points[pc] = point
	}
	plan.captures, plan.byResult = pfn.describeClosureCaptures()
	return plan
}

func (pfn *compileFunction) describeClosureCaptures() ([]closureCapture, map[int]int) {
	var caps []closureCapture
	byResult := make(map[int]int)
	for _, block := range pfn.Fn.Blocks {
		for _, instr := range block.Instrs {
			mc, ok := instr.(*ssa.MakeClosure)
			if !ok {
				continue
			}
			encoded, allocated := pfn.index[mc]
			if !allocated {
				continue
			}
			c := closureCapture{result: int(encoded & 0xffffff)}
			for _, b := range mc.Bindings {
				if b == nil {
					continue
				}
				c.binds = append(c.binds, int(pfn.index[b]&0xffffff))
			}
			byResult[c.result] = len(caps)
			caps = append(caps, c)
		}
	}
	return caps, byResult
}

func (pfn *compileFunction) initGCLiveness(eager bool) {
	if pfn.fn.hasGCRegs {
		pfn.fn.installGCLiveness(pfn.compileGCLiveness(), eager)
	}
}

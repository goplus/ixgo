package gcliveness

import (
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"sync"
)

// Cache computes dead registers on demand. The plan must be immutable.
func Cache(plan *bc.GCPlan) func(int) []obj.Register {
	var mu sync.Mutex
	ready := make([]bool, len(plan.Points))
	regs := make([][]obj.Register, len(plan.Points))
	return func(pc int) []obj.Register {
		if pc < 0 || pc >= len(regs) {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		if !ready[pc] {
			regs[pc] = deadAt(plan, plan.Points[pc])
			ready[pc] = true
		}
		return regs[pc]
	}
}

func deadAt(plan *bc.GCPlan, pt bc.GCPoint) []obj.Register {
	if pt.Block < 0 {
		return nil
	}
	block := plan.Blocks[pt.Block]
	dead := make(map[obj.Register]bool, len(plan.Registers))
	for _, r := range plan.Registers {
		dead[r] = true
	}
	for _, r := range block.LiveOut {
		dead[r] = false
	}
	for j := len(block.Transfers) - 1; j > pt.Instr; j-- {
		tr := block.Transfers[j]
		if tr.Def >= 0 {
			dead[tr.Def] = true
		}
		for _, r := range plan.Uses[tr.UseStart:tr.UseEnd] {
			dead[r] = false
		}
	}
	if !block.IsRecover {
		for _, r := range plan.Recover {
			dead[r] = false
		}
	}
	captures := make(map[obj.Register][]int, len(plan.Captures))
	var live []obj.Register
	for _, c := range plan.Captures {
		r := obj.Register(c.Result)
		captures[r] = append(captures[r], c.Binds...)
		if !dead[r] {
			live = append(live, r)
		}
	}
	for len(live) > 0 {
		r := live[len(live)-1]
		live = live[:len(live)-1]
		for _, n := range captures[r] {
			b := obj.Register(n)
			if dead[b] {
				dead[b] = false
				live = append(live, b)
			}
		}
	}
	var regs []obj.Register
	for _, r := range plan.Registers {
		if dead[r] {
			regs = append(regs, r)
		}
	}
	return regs
}

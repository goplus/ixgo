package bytecodebind

import (
	"reflect"
	"runtime"
	"slices"
	"sync"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func bindGC(f bc.Function, target *interp.Function) {
	target.CacheRegs = slices.Clone(f.CacheRegs)
	if !f.HasGC {
		return
	}
	if f.GCPlan == nil {
		regs := make([][]obj.Register, len(f.GCRegs))
		for pc, rs := range f.GCRegs {
			regs[pc] = slices.Clone(rs)
		}
		target.GCRegsForPC = func(pc int) []obj.Register {
			if pc >= len(regs) {
				return nil
			}
			return regs[pc]
		}
		return
	}
	plan := *f.GCPlan
	plan.Registers, plan.Uses, plan.Recover = slices.Clone(plan.Registers), slices.Clone(plan.Uses), slices.Clone(plan.Recover)
	plan.Points, plan.Blocks, plan.Captures = slices.Clone(plan.Points), slices.Clone(plan.Blocks), slices.Clone(plan.Captures)
	for j := range plan.Blocks {
		b := &plan.Blocks[j]
		b.LiveOut, b.Transfers = slices.Clone(b.LiveOut), slices.Clone(b.Transfers)
	}
	for j := range plan.Captures {
		plan.Captures[j].Binds = slices.Clone(plan.Captures[j].Binds)
	}
	var mu sync.Mutex
	ready := make([]bool, len(plan.Points))
	regs := make([][]obj.Register, len(plan.Points))
	target.GCRegsForPC = func(pc int) []obj.Register {
		if pc >= len(regs) {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		if !ready[pc] {
			regs[pc] = deadAt(&plan, plan.Points[pc])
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

func gcHost(opts Options) Options {
	resolve := opts.ResolveHost
	opts.ResolveHost = func(name string) (reflect.Value, bool) {
		if name == "runtime.GC" {
			return reflect.ValueOf(collectRuntime), true
		}
		if resolve != nil {
			return resolve(name)
		}
		return reflect.Value{}, false
	}
	return opts
}

func collectRuntime(fr *interp.Frame) {
	fr.Release()
	runtime.GC()
}

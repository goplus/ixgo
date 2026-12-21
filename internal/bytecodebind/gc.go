package bytecodebind

import (
	"reflect"
	"runtime"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/gcliveness"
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
	target.GCRegsForPC = gcliveness.Cache(&plan)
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

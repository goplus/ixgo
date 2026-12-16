package bytecodebind

import (
	"reflect"
	"sync"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestCachedGCReleasesFrameChain(t *testing.T) {
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(0, 0, 0, 6)
	plan := &bc.GCPlan{
		Registers: []obj.Register{0, 1, 2, 3, 4}, Uses: []obj.Register{0}, Recover: []obj.Register{3},
		Blocks:   []bc.GCBlock{{Transfers: []bc.GCTransfer{{Def: -1}, {Def: -1, UseEnd: 1}}}},
		Points:   []bc.GCPoint{{Block: -1}, {Block: 0, Instr: 0}},
		Captures: []bc.GCCapture{{Result: 1, Binds: []int{2}}, {Result: 0, Binds: []int{1}}},
	}
	bindGC(bc.Function{HasGC: true, CacheRegs: []obj.Register{5}, GCPlan: plan}, fn)
	plan.Captures[0].Binds[0] = 4 // The linked plan owns its data, even before first use.
	eager := i.ReserveFunction(0, 0, 0, 6)
	rows := [][]obj.Register{nil, {4}}
	bindGC(bc.Function{HasGC: true, CacheRegs: []obj.Register{5}, GCRegs: rows}, eager)
	rows[1][0] = 1

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			caller := &interp.Frame{Function: fn, PC: 2, Stack: []any{1, 2, 3, 4, 5, 6}, Phi: []any{1}}
			child := &interp.Frame{Function: eager, PC: 2, Stack: []any{1, 2, 3, 4, 5, 6}, Caller: caller}
			child.Release()
			want := []any{1, 2, 3, 4, nil, nil}
			if !reflect.DeepEqual(caller.Stack, want) || !reflect.DeepEqual(child.Stack, want) || caller.Phi[0] != nil {
				t.Errorf("caller = %v, child = %v, phi = %v", caller.Stack, child.Stack, caller.Phi)
			}
		})
	}
	wg.Wait()
}

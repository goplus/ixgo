// Package memo enables optional interpreter memoization.
package memo

import (
	"go/types"
	"sync"

	"github.com/goplus/ixgo"
	"golang.org/x/tools/go/ssa"
)

func init() { ixgo.RegisterMemoPlugin(install) }

func install(p ixgo.MemoInstaller, fn *ssa.Function) {
	if scalarEligible(fn) {
		p.InstallScalarMemo()
		return
	}
	if plan := analyzeReceiver(fn); plan != nil {
		// Invocation-local caches need recursion; its helpers also track field transforms.
		if !recursiveReceiverRootCycle(fn, plan.Functions) && !recursiveReceiverHelper(fn) {
			return
		}
		p.InstallReceiverMemo(&ixgo.MemoReceiverPlan{
			Receiver: &ixgo.MemoReceiverState{
				Fields:   plan.receiver.Fields,
				Additive: plan.receiver.Additive,
				Affine:   plan.receiver.Affine,
				Bitwise:  plan.receiver.Bitwise,
			},
			Functions: plan.Functions,
			Updates:   convertUpdates(plan.Updates),
		})
		return
	}
	if plan := analyzeAccumulator(fn); plan != nil {
		p.InstallAccumulatorMemo(plan.Output, false)
	} else if plan := analyzeState(fn); plan != nil {
		p.InstallAccumulatorMemo(plan.Output, true)
	}
}

func convertUpdates(src map[*ssa.Store]receiverUpdate) map[*ssa.Store]ixgo.MemoReceiverUpdate {
	dst := make(map[*ssa.Store]ixgo.MemoReceiverUpdate, len(src))
	for store, update := range src {
		dst[store] = ixgo.MemoReceiverUpdate{Field: update.Field, Op: update.Op, Operand: update.Operand}
	}
	return dst
}

// Helpers must track field transforms when called by a recursive receiver graph.
// The cache is keyed by SSA program and receiver type to avoid repeated scans.
var receiverEligibility = struct {
	sync.Mutex
	byProgram map[*ssa.Program]map[types.Type]map[*ssa.Function]bool
}{byProgram: make(map[*ssa.Program]map[types.Type]map[*ssa.Function]bool)}

// recursiveReceiverHelper is cached per SSA program because method-set scans
// otherwise repeat the receiver analysis for every method on the type.
func recursiveReceiverHelper(fn *ssa.Function) bool {
	if fn == nil || fn.Signature.Recv() == nil {
		return false
	}
	receiverEligibility.Lock()
	defer receiverEligibility.Unlock()
	byType := receiverEligibility.byProgram[fn.Prog]
	if byType == nil {
		byType = make(map[types.Type]map[*ssa.Function]bool)
		receiverEligibility.byProgram[fn.Prog] = byType
	}
	key := fn.Signature.Recv().Type()
	cached := byType[key]
	if cached == nil {
		cached = make(map[*ssa.Function]bool)
		byType[key] = cached
		methods := types.NewMethodSet(key)
		for i := 0; i < methods.Len(); i++ {
			root := fn.Prog.MethodValue(methods.At(i))
			plan := analyzeReceiver(root)
			if plan == nil || !recursiveReceiverRootCycle(root, plan.Functions) {
				continue
			}
			for candidate := range plan.Functions {
				cached[candidate] = true
			}
		}
	}
	return cached[fn]
}

func recursiveReceiverRootCycle(root *ssa.Function, functions map[*ssa.Function]bool) bool {
	if root == nil || !functions[root] {
		return false
	}
	return recursiveReceiverGraph(root, functions) && receiverCanReach(root, root, functions, map[*ssa.Function]bool{})
}

func receiverCanReach(current, target *ssa.Function, functions map[*ssa.Function]bool, seen map[*ssa.Function]bool) bool {
	if seen[current] {
		return false
	}
	seen[current] = true
	for _, block := range current.Blocks {
		for _, instr := range block.Instrs {
			if call, ok := instr.(*ssa.Call); ok {
				callee := call.Call.StaticCallee()
				if functions[callee] && (callee == target || receiverCanReach(callee, target, functions, seen)) {
					return true
				}
			}
		}
	}
	return false
}

func recursiveReceiverGraph(root *ssa.Function, functions map[*ssa.Function]bool) bool {
	active := make(map[*ssa.Function]bool)
	done := make(map[*ssa.Function]bool)
	var visit func(*ssa.Function) bool
	visit = func(fn *ssa.Function) bool {
		if active[fn] {
			return true
		}
		if done[fn] {
			return false
		}
		active[fn] = true
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				if call, ok := instr.(*ssa.Call); ok {
					callee := call.Call.StaticCallee()
					if functions[callee] && visit(callee) {
						return true
					}
				}
			}
		}
		active[fn] = false
		done[fn] = true
		return false
	}
	return visit(root)
}

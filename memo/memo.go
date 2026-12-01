// Package memo enables optional interpreter memoization.
package memo

import (
	"github.com/goplus/ixgo"
	"go/types"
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
		if !recursiveReceiverGraph(fn, plan.Functions) && !recursiveReceiverHelper(fn) {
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
func recursiveReceiverHelper(fn *ssa.Function) bool {
	methods := types.NewMethodSet(fn.Signature.Recv().Type())
	for i := 0; i < methods.Len(); i++ {
		root := fn.Prog.MethodValue(methods.At(i))
		if root == fn {
			continue
		}
		if plan := analyzeReceiver(root); plan != nil && plan.Functions[fn] && recursiveReceiverGraph(root, plan.Functions) {
			return true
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

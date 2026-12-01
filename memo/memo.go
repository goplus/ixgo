// Package memo enables optional interpreter memoization.
package memo

import (
	"go/types"
	"runtime"
	"sync"
	"weak"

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

type receiverTypeKey struct {
	typ     types.Type
	pointer bool
}

type receiverProgramCache struct {
	sync.Mutex
	byType map[receiverTypeKey]map[weak.Pointer[ssa.Function]]bool
}

// Helpers track transforms inside recursive graphs. Weak keys and cleanup keep
// this global index from extending the lifetime of programs or their type graphs.
var receiverEligibility = struct {
	sync.Mutex
	byProgram map[weak.Pointer[ssa.Program]]*receiverProgramCache
}{byProgram: make(map[weak.Pointer[ssa.Program]]*receiverProgramCache)}

func removeReceiverProgram(program weak.Pointer[ssa.Program]) {
	receiverEligibility.Lock()
	delete(receiverEligibility.byProgram, program)
	receiverEligibility.Unlock()
}

func receiverCache(prog *ssa.Program) *receiverProgramCache {
	program := weak.Make(prog)
	receiverEligibility.Lock()
	defer receiverEligibility.Unlock()
	cache := receiverEligibility.byProgram[program]
	if cache == nil {
		cache = &receiverProgramCache{byType: make(map[receiverTypeKey]map[weak.Pointer[ssa.Function]]bool)}
		receiverEligibility.byProgram[program] = cache
		runtime.AddCleanup(prog, removeReceiverProgram, program)
	}
	return cache
}

func recursiveReceiverHelper(fn *ssa.Function) bool {
	if fn == nil || fn.Signature.Recv() == nil {
		return false
	}
	cache := receiverCache(fn.Prog)
	cache.Lock()
	defer cache.Unlock()
	byType := cache.byType
	recvType := fn.Signature.Recv().Type()
	key := receiverTypeKey{typ: types.Unalias(recvType)}
	if ptr, ok := recvType.(*types.Pointer); ok {
		key.typ = types.Unalias(ptr.Elem())
		key.pointer = true
	}
	cached := byType[key]
	if cached == nil {
		cached = make(map[weak.Pointer[ssa.Function]]bool)
		byType[key] = cached
		methods := types.NewMethodSet(recvType)
		for i := 0; i < methods.Len(); i++ {
			selection := methods.At(i)
			if len(selection.Index()) > 1 || !types.Identical(selection.Obj().Type().(*types.Signature).Recv().Type(), recvType) {
				continue
			}
			root := fn.Prog.MethodValue(selection)
			plan := analyzeReceiver(root)
			if plan == nil || !recursiveReceiverRootCycle(root, plan.Functions) {
				continue
			}
			for candidate := range plan.Functions {
				cached[weak.Make(candidate)] = true
			}
		}
	}
	return cached[weak.Make(fn)]
}

func recursiveReceiverRootCycle(root *ssa.Function, functions map[*ssa.Function]bool) bool {
	if root == nil || !functions[root] {
		return false
	}
	return receiverCanReach(root, root, functions, map[*ssa.Function]bool{})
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

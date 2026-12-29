package bytecodebind

import (
	"go/token"
	"reflect"
	"testing"
	"unsafe"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func TestCodeReadsAndNextFusionEdges(t *testing.T) {
	code := ex.Code{
		{
			Result: 1, Args: []obj.Register{2}, Target: 3, DeferStack: 4,
			Phi:   &ex.PhiInputs{Sources: []obj.Register{6}},
			Call:  &ex.CallPlan{Roots: []obj.Register{7}},
			Debug: &ex.DebugInstruction{Operand: 5},
		},
		{Result: -1, Target: -1, DeferStack: -1, Debug: &ex.DebugInstruction{Operand: -1}},
	}
	reads := codeReads(code)
	if len(reads) != 8 {
		t.Fatalf("codeReads len = %d, want 8", len(reads))
	}
	for _, r := range []int{2, 3, 4, 5, 6, 7} {
		if reads[r] != 1 {
			t.Fatalf("reads[%d] = %d, want 1", r, reads[r])
		}
	}
	empty := ex.Code{{Result: -1, Target: -1, DeferStack: -1, Debug: &ex.DebugInstruction{Operand: -1}}}
	if got := codeReads(empty); got != nil {
		t.Fatalf("codeReads(empty) = %v, want nil", got)
	}

	plain := func(d ex.Instruction) ex.Instruction {
		d.Target, d.DeferStack = -1, -1
		return d
	}
	regCode := ex.Code{{
		Result: 1, Args: []obj.Register{2}, Dests: []obj.Register{3},
		Target: 4, DeferStack: 5, Debug: &ex.DebugInstruction{Operand: 6},
		Next: &ex.NextPlan{OK: 7, Key: 8, Value: 9},
	}}
	regReads, regWrites := codeRegs(regCode)
	if len(regReads) != 10 {
		t.Fatalf("codeRegs len = %d, want 10", len(regReads))
	}
	for _, r := range []int{2, 4, 5, 6} {
		if regReads[r] != 1 {
			t.Fatalf("reads[%d] = %d, want 1", r, regReads[r])
		}
	}
	for _, r := range []int{1, 3, 7, 8, 9} {
		if regWrites[r] != 1 {
			t.Fatalf("writes[%d] = %d, want 1", r, regWrites[r])
		}
	}
	fuseNextExtract(ex.Code{plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{0}})})
	// Result beyond the observed register range.
	fuseNextExtract(ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 5, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpJump, Result: -1}),
	})
	// Result overwritten by another instruction.
	fuseNextExtract(ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpJump, Result: 0}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}}),
	})
	// Result present in another instruction's destinations.
	fuseNextExtract(ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpJump, Result: -1, Dests: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}}),
	})
	// Skipped extract.
	fuseNextExtract(ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}, Skip: true}),
	})
	// Duplicate extract index.
	fuseNextExtract(ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 3, Index: 1, Args: []obj.Register{0}}),
	})
	// No extracts.
	noExtract := ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpJump, Result: -1, Args: []obj.Register{2}}),
	}
	fuseNextExtract(noExtract)
	if noExtract[0].Next != nil {
		t.Fatal("fused next without extracts")
	}
	// Read count mismatch.
	mismatch := ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpJump, Result: -1, Args: []obj.Register{0}}),
	}
	fuseNextExtract(mismatch)
	if mismatch[0].Next != nil {
		t.Fatal("fused next with mismatched read count")
	}
	// Duplicate extract results.
	dup := ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 1, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 2, Args: []obj.Register{0}}),
	}
	fuseNextExtract(dup)
	if dup[0].Next != nil {
		t.Fatal("fused next with duplicate extract results")
	}
	// Successful fusion.
	okCode := ex.Code{
		plain(ex.Instruction{Op: obj.OpNext, Result: 0, Args: []obj.Register{1}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 2, Index: 0, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 3, Index: 1, Args: []obj.Register{0}}),
		plain(ex.Instruction{Op: obj.OpExtract, Result: 4, Index: 2, Args: []obj.Register{0}}),
	}
	fuseNextExtract(okCode)
	if okCode[0].Next == nil || !okCode[1].Skip || !okCode[2].Skip || !okCode[3].Skip {
		t.Fatalf("fusion failed: next=%+v skips=%v/%v/%v", okCode[0].Next, okCode[1].Skip, okCode[2].Skip, okCode[3].Skip)
	}
}

func TestOptimizeNumericBranchesEdges(t *testing.T) {
	optimizeNumericBranches(&ex.NumericCode{})
	code := []ex.NumberInstruction{
		{Op: ex.NumberJump, PCs: [2]obj.PC{-1, 0}},
		{Op: ex.NumberJump, PCs: [2]obj.PC{99, 0}},
		{Op: ex.NumberJump, PCs: [2]obj.PC{2, 0}},
	}
	optimizeNumericBranches(&ex.NumericCode{Code: code})

	code = []ex.NumberInstruction{
		{Op: ex.NumberJump, PCs: [2]obj.PC{1, 0}},
		{Op: ex.NumberNop},
	}
	optimizeNumericBranches(&ex.NumericCode{Code: code})

	code = []ex.NumberInstruction{
		{Op: ex.NumberJump, PCs: [2]obj.PC{1, 0}},
		{Op: ex.NumberBranchLess, PCs: [2]obj.PC{2, 2}},
		{Op: ex.NumberPhi},
	}
	optimizeNumericBranches(&ex.NumericCode{Code: code})

	code = []ex.NumberInstruction{
		{Op: ex.NumberJump, Dst: 9, PCs: [2]obj.PC{1, 0}},
		{Op: ex.NumberBranchLess, Dst: 7, X: 0, Y: 0, PCs: [2]obj.PC{2, 2}},
		{Op: ex.NumberNop},
	}
	optimizeNumericBranches(&ex.NumericCode{Code: code})
	if code[0].Op != ex.NumberBranchLess || code[0].Dst != 7 {
		t.Fatalf("tail duplication did not copy Dst: %+v", code[0])
	}

	code = []ex.NumberInstruction{
		{Op: ex.NumberFloat64Add, Dst: 1, X: 2, Y: 3},
		{Op: ex.NumberIf, X: 1, Y: 4},
	}
	optimizeNumericBranches(&ex.NumericCode{Code: code})
	if code[1].Op != ex.NumberIf {
		t.Fatalf("unexpected fused op %v", code[1].Op)
	}

	if !blockHasPhi([]ex.NumberInstruction{{Op: ex.NumberPhi}}, 0) {
		t.Fatal("blockHasPhi missed phi")
	}
	if blockHasPhi(nil, 0) {
		t.Fatal("blockHasPhi on empty code")
	}
}

func TestFuseNumericHostEdges(t *testing.T) {
	fast := ex.NumericHostCall(func(a0, a1 uint64) uint64 { return 0 })
	intT := reflect.TypeFor[int]()
	newPlan := func(code ...ex.NumberInstruction) *ex.NumericCode {
		return &ex.NumericCode{
			Hosts:    []ex.NumericHostSite{{Fast: fast, Result: intT, Kind: reflect.Int}},
			Initial:  make([]uint64, 4),
			Code:     code,
			Fallback: make(ex.Code, len(code)),
		}
	}
	// HostAddInt case in the use scan.
	plan := newPlan(
		ex.NumberInstruction{Op: ex.NumberHostAddInt},
		ex.NumberInstruction{Op: ex.NumberNop},
	)
	fuseNumericHost(plan)

	// Multiple uses of the host result block fusion.
	plan = newPlan(
		ex.NumberInstruction{Op: ex.NumberHost, Dst: 1, X: 0},
		ex.NumberInstruction{Op: ex.NumberAdd, Dst: 2, X: 1, Y: 1},
	)
	fuseNumericHost(plan)
	if plan.Code[0].Op != ex.NumberHost {
		t.Fatalf("fused host with multiple uses: %v", plan.Code[0].Op)
	}

	// Host result used once but not in the following add.
	plan = newPlan(
		ex.NumberInstruction{Op: ex.NumberHost, Dst: 1, X: 0},
		ex.NumberInstruction{Op: ex.NumberAdd, Dst: 2, X: 2, Y: 3},
		ex.NumberInstruction{Op: ex.NumberScalar, X: 1},
	)
	fuseNumericHost(plan)
	if plan.Code[0].Op != ex.NumberHost {
		t.Fatalf("fused host with unrelated add: %v", plan.Code[0].Op)
	}

	// Success path with the host result as the first add operand.
	plan = newPlan(
		ex.NumberInstruction{Op: ex.NumberHost, Dst: 1, X: 0},
		ex.NumberInstruction{Op: ex.NumberAdd, Dst: 2, X: 1, Y: 3},
	)
	fuseNumericHost(plan)
	if plan.Code[0].Op != ex.NumberHostAddInt || plan.Code[0].Y != 3 || plan.Code[1].Op != ex.NumberNop {
		t.Fatalf("fusion result = %+v, next=%v", plan.Code[0], plan.Code[1].Op)
	}

	// A slice-load index use keeps the host result alive.
	plan = newPlan(
		ex.NumberInstruction{Op: ex.NumberHost, Dst: 1, X: 0},
		ex.NumberInstruction{Op: ex.NumberAdd, Dst: 2, X: 1, Y: 3},
		ex.NumberInstruction{Op: ex.NumberSliceLoad, Obj: 0},
	)
	plan.ObjectOps = []ex.NumberObjectOp{{Dst: 3, Src: 0, Src2: 1}}
	fuseNumericHost(plan)
	if plan.Code[0].Op != ex.NumberHost {
		t.Fatalf("fused host with slice-load index use: %v", plan.Code[0].Op)
	}
}

func TestFuseNumericBranchesUsesOffsets(t *testing.T) {
	// Two consumers of a comparison result prevent branch fusion.
	plan := &ex.NumericCode{
		Initial:  make([]uint64, 3),
		Fallback: make(ex.Code, 3),
		Code: []ex.NumberInstruction{
			{Op: ex.NumberLess, Dst: 1, X: 0, Y: 2},
			{Op: ex.NumberIf, X: 1, PCs: [2]obj.PC{0, 0}},
			{Op: ex.NumberIf, X: 1, PCs: [2]obj.PC{0, 0}},
		},
	}
	fuseNumericBranches(plan)
	if plan.Code[0].Op != ex.NumberLess || plan.Code[1].Op != ex.NumberIf {
		t.Fatalf("fused comparison with two uses: %+v %+v", plan.Code[0], plan.Code[1])
	}

	// A single consumer folds the comparison into the branch.
	plan = &ex.NumericCode{
		Initial:  make([]uint64, 3),
		Fallback: make(ex.Code, 2),
		Code: []ex.NumberInstruction{
			{Op: ex.NumberLess, Dst: 1, X: 0, Y: 2},
			{Op: ex.NumberIf, X: 1, PCs: [2]obj.PC{0, 0}},
		},
	}
	fuseNumericBranches(plan)
	if plan.Code[0].Op != ex.NumberBranchLess || plan.Code[1].Op != ex.NumberNop {
		t.Fatalf("single-use comparison did not fuse: %+v %+v", plan.Code[0], plan.Code[1])
	}
}

func TestFuseCompareDerefEdges(t *testing.T) {
	cmp := ex.Comparer(func(a, b unsafe.Pointer) bool { return a == b })
	fuseCompareDeref(ex.Code{
		{Result: -1, Target: -1, DeferStack: -1},
		{Result: -1, Target: -1, DeferStack: -1},
		{Result: -1, Target: -1, DeferStack: -1},
	}, nil)

	// Debug operand and mismatched comparison operands.
	code := ex.Code{
		{Op: obj.OpUnOp, Token: token.ILLEGAL, Result: 1, Args: []obj.Register{0}, Target: -1, DeferStack: -1, Debug: &ex.DebugInstruction{Operand: 0}},
		{Op: obj.OpUnOp, Token: token.ILLEGAL, Result: 2, Args: []obj.Register{0}, Target: -1, DeferStack: -1},
		{Op: obj.OpBinOp, Token: token.EQL, Compare: cmp, Result: -1, Args: []obj.Register{1, 1}, Target: -1, DeferStack: -1},
	}
	fuseCompareDeref(code, nil)
	if code[0].Skip || code[2].CompareDeref {
		t.Fatal("fused comparison with mismatched operands")
	}

	// Missing operand register.
	code = ex.Code{
		{Op: obj.OpUnOp, Token: token.ILLEGAL, Result: 1, Args: []obj.Register{-1}, Target: -1, DeferStack: -1},
		{Op: obj.OpUnOp, Token: token.ILLEGAL, Result: 2, Args: []obj.Register{-1}, Target: -1, DeferStack: -1},
		{Op: obj.OpBinOp, Token: token.EQL, Compare: cmp, Result: -1, Args: []obj.Register{1, 2}, Target: -1, DeferStack: -1},
	}
	fuseCompareDeref(code, nil)
	if code[0].Skip || code[2].CompareDeref {
		t.Fatal("fused comparison with missing operand register")
	}
}

func TestBuildNumberFastPCMapping(t *testing.T) {
	plan := &ex.NumericCode{Code: []ex.NumberInstruction{
		{Op: ex.NumberJump, PCs: [2]obj.PC{1}},
		{Op: ex.NumberNop},
		{Op: ex.NumberHostAddInt},
		{Op: ex.NumberNop},
		{Op: ex.NumberIf, PCs: [2]obj.PC{3, 5}},
		{Op: ex.NumberNop},
	}}
	buildNumberFast(plan)
	if want := []int32{0, 3, 4}; !reflect.DeepEqual(plan.FastCode, want) {
		t.Fatalf("FastCode = %v, want %v", plan.FastCode, want)
	}
	if got := plan.Fast[0].Target0; got != 1 {
		t.Fatalf("jump to Nop = %d, want 1", got)
	}
	if f := plan.Fast[2]; f.Target0 != 2 || f.Target1 != 3 {
		t.Fatalf("branch to Nops = (%d, %d), want (2, 3)", f.Target0, f.Target1)
	}
}

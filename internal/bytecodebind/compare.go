package bytecodebind

import (
	"go/token"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// fuseCompareDeref folds two pointer dereferences consumed only by a concrete
// struct/array equality comparison into one pointer comparison. The original
// dereferences become skipped instructions so PCs and block layout remain
// unchanged.
func fuseCompareDeref(code bytecodeexec.Code, blocks []int) {
	if len(code) < 3 {
		return
	}
	maxReg := -1
	note := func(r obj.Register) {
		if int(r) > maxReg {
			maxReg = int(r)
		}
	}
	for i := range code {
		d := &code[i]
		note(d.Result)
		for _, r := range d.Args {
			note(r)
		}
		for _, r := range d.Dests {
			note(r)
		}
		if d.Phi != nil {
			for _, r := range d.Phi.Sources {
				note(r)
			}
		}
		if d.Target >= 0 {
			note(d.Target)
		}
		if d.DeferStack >= 0 {
			note(d.DeferStack)
		}
		if d.Call != nil {
			for _, r := range d.Call.Roots {
				note(r)
			}
		}
	}
	if maxReg < 0 {
		return
	}
	uses := make([]int, maxReg+1)
	writes := make([]int, maxReg+1)
	addRead := func(r obj.Register) {
		if r >= 0 && int(r) < len(uses) {
			uses[r]++
		}
	}
	addWrite := func(r obj.Register) {
		if r >= 0 && int(r) < len(writes) {
			writes[r]++
		}
	}
	targeted := make([]bool, len(code))
	for _, pc := range blocks {
		if pc >= 0 && pc < len(targeted) {
			targeted[pc] = true
		}
	}
	targeted[0] = true
	for i := range code {
		d := &code[i]
		for _, r := range d.Args {
			addRead(r)
		}
		addWrite(d.Result)
		for _, r := range d.Dests {
			addWrite(r)
		}
		if d.Phi != nil {
			for _, r := range d.Phi.Sources {
				addRead(r)
			}
		}
		if d.Target >= 0 {
			addRead(d.Target)
		}
		if d.DeferStack >= 0 {
			addRead(d.DeferStack)
		}
		if d.Call != nil {
			for _, r := range d.Call.Roots {
				addRead(r)
			}
		}
		if d.Debug != nil && d.Debug.Operand >= 0 {
			addRead(d.Debug.Operand)
		}
	}
	for i := 0; i+2 < len(code); i++ {
		a, b, cmp := &code[i], &code[i+1], &code[i+2]
		if a.Skip || b.Skip || cmp.Skip || targeted[i+1] || targeted[i+2] {
			continue
		}
		if a.Op != obj.OpUnOp || b.Op != obj.OpUnOp || cmp.Op != obj.OpBinOp {
			continue
		}
		if a.Token != token.ILLEGAL || b.Token != token.ILLEGAL || a.Scalar != nil || b.Scalar != nil {
			continue
		}
		if a.Type != nil || b.Type != nil || a.Result < 0 || b.Result < 0 || len(a.Args) != 1 || len(b.Args) != 1 {
			continue
		}
		if cmp.Compare == nil || cmp.CompareDeref || (cmp.Token != token.EQL && cmp.Token != token.NEQ) || len(cmp.Args) != 2 {
			continue
		}
		ra, rb := a.Result, b.Result
		if ra == rb || !((cmp.Args[0] == ra && cmp.Args[1] == rb) || (cmp.Args[0] == rb && cmp.Args[1] == ra)) {
			continue
		}
		if uses[ra] != 1 || uses[rb] != 1 || writes[ra] != 1 || writes[rb] != 1 {
			continue
		}
		pa, pb := a.Args[0], b.Args[0]
		if pa < 0 || pb < 0 || pa == ra || pa == rb || pb == ra || pb == rb {
			continue
		}
		a.Skip = true
		b.Skip = true
		cmp.Args = []obj.Register{pa, pb}
		cmp.CompareDeref = true
	}
}

package bytecodebind

import (
	"testing"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func TestLookupExtractFusion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		blocks  []int
		results int
		change  func(*ex.Code)
		want    bool
	}{
		{name: "pair", want: true},
		{name: "reversed", change: func(c *ex.Code) { (*c)[1], (*c)[2] = (*c)[2], (*c)[1] }, want: true},
		{name: "block entry", blocks: []int{0, 2}},
		{name: "return slot", results: 3},
		{name: "skipped extract", change: func(c *ex.Code) { (*c)[2].Skip = true }},
		{name: "duplicate component", change: func(c *ex.Code) { (*c)[2].Index = 0 }},
		{name: "duplicate destination", change: func(c *ex.Code) { (*c)[2].Result = 3 }},
		{name: "extra reads", change: func(c *ex.Code) {
			for range 256 {
				*c = append(*c, ex.Instruction{Op: obj.OpReturn, Result: -1, Args: []obj.Register{2}})
			}
		}},
		{name: "extra writes", change: func(c *ex.Code) {
			for range 256 {
				*c = append(*c, ex.Instruction{Op: obj.OpBinOp, Result: 2})
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, regs := range []int{5, 129} {
				code := ex.Code{
					{Op: obj.OpLookup, Flags: ex.CollectionCommaOK, Args: []obj.Register{0, 1}, Result: 2},
					{Op: obj.OpExtract, Index: 0, Args: []obj.Register{2}, Result: 3},
					{Op: obj.OpExtract, Index: 1, Args: []obj.Register{2}, Result: 4},
				}
				if tc.change != nil {
					tc.change(&code)
				}
				for i := range code {
					code[i].Target, code[i].DeferStack = -1, -1
				}
				fuseLookupExtract(code, tc.blocks, regs, tc.results)
				if got := code[0].Flags&ex.CollectionFusedLookup != 0; got != tc.want {
					t.Fatalf("fused = %v, want %v", got, tc.want)
				}
				if tc.want {
					_, writes := codeRegs(code[:1])
					if !code[1].Skip || !code[2].Skip || code[0].Result != 3 || code[0].Index != 4 || writes[3] != 1 || writes[4] != 1 {
						t.Fatalf("incorrect fused lookup destinations: %v", writes)
					}
				}
			}
		})
	}
}

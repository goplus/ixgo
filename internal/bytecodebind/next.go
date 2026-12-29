package bytecodebind

import (
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// fuseNextExtract folds the extracts of a range tuple into the iteration
// instruction so map and string ranges write their results directly.
func fuseNextExtract(code bytecodeexec.Code) {
	fuseNextWithCounts(code, nil, nil)
}

func fuseNextWithCounts(code bytecodeexec.Code, reads, writes []int) {
	if len(code) < 2 {
		return
	}
	extractsByReg := make(map[obj.Register][]int)
	var candidates []int
	for i := range code {
		d := &code[i]
		switch d.Op {
		case obj.OpNext:
			if !d.Skip && d.Next == nil && d.Result >= 0 && len(d.Args) == 1 {
				candidates = append(candidates, i)
			}
		case obj.OpExtract:
			if len(d.Args) == 1 && d.Args[0] >= 0 {
				extractsByReg[d.Args[0]] = append(extractsByReg[d.Args[0]], i)
			}
		}
	}
	if len(candidates) == 0 || len(extractsByReg) == 0 {
		return
	}
	if reads == nil {
		reads, writes = codeRegs(code)
	}
	for _, i := range candidates {
		next := &code[i]
		if writes[next.Result] != 1 {
			continue
		}
		extractPCs := extractsByReg[next.Result]
		if len(extractPCs) == 0 {
			continue
		}
		plan := bytecodeexec.NextPlan{OK: -1, Key: -1, Value: -1}
		extracts := make([]*bytecodeexec.Instruction, 0, len(extractPCs))
		ok := true
		for _, j := range extractPCs {
			d := &code[j]
			if d.Skip || d.Result < 0 || d.Index < 0 || d.Index > 2 {
				ok = false
				break
			}
			var dst *obj.Register
			switch d.Index {
			case 0:
				dst = &plan.OK
			case 1:
				dst = &plan.Key
			case 2:
				dst = &plan.Value
			}
			if *dst >= 0 {
				ok = false
				break
			}
			*dst = d.Result
			extracts = append(extracts, d)
		}
		if !ok || reads[next.Result] != len(extracts) {
			continue
		}
		dup := false
		for a := range extracts {
			if extracts[a].Result == next.Result {
				dup = true
				break
			}
			for b := a + 1; b < len(extracts); b++ {
				if extracts[a].Result == extracts[b].Result {
					dup = true
					break
				}
			}
		}
		if dup {
			continue
		}
		next.Next = &plan
		for _, d := range extracts {
			d.Skip = true
		}
	}
}

package bytecodebind

import (
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func codeReads(code bytecodeexec.Code) []int {
	maxReg := -1
	note := func(r obj.Register) {
		if int(r) > maxReg {
			maxReg = int(r)
		}
	}
	for i := range code {
		d := &code[i]
		for _, r := range d.Args {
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
		if d.Debug != nil && d.Debug.Operand >= 0 {
			note(d.Debug.Operand)
		}
	}
	if maxReg < 0 {
		return nil
	}
	reads := make([]int, maxReg+1)
	add := func(r obj.Register) {
		if r >= 0 && int(r) < len(reads) {
			reads[r]++
		}
	}
	for i := range code {
		d := &code[i]
		for _, r := range d.Args {
			add(r)
		}
		if d.Phi != nil {
			for _, r := range d.Phi.Sources {
				add(r)
			}
		}
		if d.Target >= 0 {
			add(d.Target)
		}
		if d.DeferStack >= 0 {
			add(d.DeferStack)
		}
		if d.Call != nil {
			for _, r := range d.Call.Roots {
				add(r)
			}
		}
		if d.Debug != nil && d.Debug.Operand >= 0 {
			add(d.Debug.Operand)
		}
	}
	return reads
}

// fuseNextExtract folds the extracts of a range tuple into the iteration
// instruction so map and string ranges write their results directly.
func fuseNextExtract(code bytecodeexec.Code) {
	if len(code) < 2 {
		return
	}
	reads := codeReads(code)
	for i := range code {
		next := &code[i]
		if next.Skip || next.Op != obj.OpNext || next.Next != nil || next.Result < 0 || len(next.Args) != 1 {
			continue
		}
		if int(next.Result) >= len(reads) {
			continue
		}
		plan := bytecodeexec.NextPlan{OK: -1, Key: -1, Value: -1}
		var extracts []*bytecodeexec.Instruction
		ok := true
		for j := range code {
			d := &code[j]
			if j != i && (d.Result == next.Result || containsRegister(d.Dests, next.Result)) {
				ok = false
				break
			}
			if d.Op != obj.OpExtract || len(d.Args) != 1 || d.Args[0] != next.Result {
				continue
			}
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
		if !ok || len(extracts) == 0 || reads[next.Result] != len(extracts) {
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

func containsRegister(regs []obj.Register, r obj.Register) bool {
	for _, x := range regs {
		if x == r {
			return true
		}
	}
	return false
}

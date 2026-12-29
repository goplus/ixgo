package bytecodebind

import (
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

// walkInstructionRegisters reports every register operand of d as a read or a
// write. Keep all bind-time register scans on this helper so they cannot drift
// when Instruction fields change.
func walkInstructionRegisters(d *ex.Instruction, use, def func(obj.Register)) {
	if d.Result >= 0 {
		def(d.Result)
	}
	if d.Op == obj.OpLookup && d.Flags&ex.CollectionFusedLookup != 0 {
		def(obj.Register(d.Index))
	}
	for _, r := range d.Args {
		if r >= 0 {
			use(r)
		}
	}
	for _, r := range d.Dests {
		if r >= 0 {
			def(r)
		}
	}
	if d.Phi != nil {
		for _, r := range d.Phi.Sources {
			if r >= 0 {
				use(r)
			}
		}
	}
	if d.Target >= 0 {
		use(d.Target)
	}
	if d.DeferStack >= 0 {
		use(d.DeferStack)
	}
	if d.Call != nil {
		for _, r := range d.Call.Roots {
			if r >= 0 {
				use(r)
			}
		}
	}
	if d.Debug != nil && d.Debug.Operand >= 0 {
		use(d.Debug.Operand)
	}
	if d.Next != nil {
		if d.Next.OK >= 0 {
			def(d.Next.OK)
		}
		if d.Next.Key >= 0 {
			def(d.Next.Key)
		}
		if d.Next.Value >= 0 {
			def(d.Next.Value)
		}
	}
}

// codeRegs counts reads and writes per register across code. The slices cover
// every valid register operand in code and stop after the highest one.
func codeRegs(code ex.Code) (reads, writes []int) {
	maxReg := -1
	note := func(r obj.Register) {
		if int(r) > maxReg {
			maxReg = int(r)
		}
	}
	for i := range code {
		walkInstructionRegisters(&code[i], note, note)
	}
	if maxReg < 0 {
		return nil, nil
	}
	reads = make([]int, maxReg+1)
	writes = make([]int, maxReg+1)
	for i := range code {
		walkInstructionRegisters(&code[i], func(r obj.Register) {
			reads[r]++
		}, func(r obj.Register) {
			writes[r]++
		})
	}
	return reads, writes
}

func codeReads(code ex.Code) []int {
	reads, _ := codeRegs(code)
	return reads
}

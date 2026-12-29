package bytecodebind

import (
	"slices"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/obj"
)

func lookupPair(code bytecodeexec.Code, blocks []int, pc, results int) bool {
	d, a, b := &code[pc], &code[pc+1], &code[pc+2]
	// Both extracts must be reachable only through this lookup. The tuple
	// must also be outside the interpreter's implicit return slots.
	return d.Op == obj.OpLookup && !d.Skip && d.Flags&bytecodeexec.CollectionCommaOK != 0 && int(d.Result) >= results &&
		a.Op == obj.OpExtract && b.Op == obj.OpExtract && !a.Skip && !b.Skip && len(a.Args) == 1 && len(b.Args) == 1 &&
		a.Args[0] == d.Result && b.Args[0] == d.Result && a.Result >= 0 && b.Result >= 0 &&
		a.Result != b.Result && a.Result != d.Result && b.Result != d.Result &&
		((a.Index == 0 && b.Index == 1) || (a.Index == 1 && b.Index == 0)) &&
		!slices.Contains(blocks, pc+1) && !slices.Contains(blocks, pc+2)
}

func bindLookupPair(d, a, b *bytecodeexec.Instruction) {
	if a.Index == 1 {
		a, b = b, a
	}
	// A fused lookup uses Result for the value and Index for the ok register.
	d.Result, d.Index = a.Result, int(b.Result)
	d.Flags |= bytecodeexec.CollectionFusedLookup
	a.Skip, b.Skip = true, true
}

func fuseLookupExtract(code bytecodeexec.Code, blocks []int, registers, results int) {
	type regCount struct{ reads, writes uint8 }
	var small [128]regCount
	var counts []regCount
	for pc := 0; pc+2 < len(code); pc++ {
		if !lookupPair(code, blocks, pc, results) {
			continue
		}
		if counts == nil {
			if registers <= len(small) {
				counts = small[:registers]
			} else {
				counts = make([]regCount, registers)
			}
			// Only counts up to two reads and one write can qualify.
			for i := range code {
				walkInstructionRegisters(&code[i], func(r obj.Register) {
					if int(r) < len(counts) && counts[r].reads < 3 {
						counts[r].reads++
					}
				}, func(r obj.Register) {
					if int(r) < len(counts) && counts[r].writes < 2 {
						counts[r].writes++
					}
				})
			}
		}
		d := &code[pc]
		if counts[d.Result] == (regCount{reads: 2, writes: 1}) {
			bindLookupPair(d, &code[pc+1], &code[pc+2])
		}
	}
}

// Both extract fusions can use the original counts: each transfers the
// extract's writes to its producer, and skipped extracts keep their operands.
func fuseMixedExtracts(code bytecodeexec.Code, blocks []int, registers, results int) {
	first := -1
	hasNext := false
	for pc := range code {
		d := &code[pc]
		switch d.Op {
		case obj.OpNext:
			hasNext = hasNext || (!d.Skip && d.Next == nil && d.Result >= 0 && len(d.Args) == 1)
		case obj.OpLookup:
			if first < 0 && pc+2 < len(code) && lookupPair(code, blocks, pc, results) {
				first = pc
			}
		}
		if first >= 0 && hasNext {
			break
		}
	}
	if !hasNext {
		fuseLookupExtract(code, blocks, registers, results)
		return
	}
	if first < 0 {
		fuseNextExtract(code)
		return
	}
	var small [256]int
	var counts []int
	if registers <= len(small)/2 {
		counts = small[:2*registers]
	} else {
		counts = make([]int, 2*registers)
	}
	reads, writes := counts[:registers], counts[registers:]
	for i := range code {
		walkInstructionRegisters(&code[i], func(r obj.Register) {
			if int(r) < registers {
				reads[r]++
			}
		}, func(r obj.Register) {
			if int(r) < registers {
				writes[r]++
			}
		})
	}
	fuseNextWithCounts(code, reads, writes)
	for pc := first; pc+2 < len(code); pc++ {
		if !lookupPair(code, blocks, pc, results) {
			continue
		}
		d := &code[pc]
		if reads[d.Result] == 2 && writes[d.Result] == 1 {
			bindLookupPair(d, &code[pc+1], &code[pc+2])
		}
	}
}

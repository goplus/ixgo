package ixgo

import (
	"go/token"
	"log"
	"reflect"
)

func bindEvalCall(run func(*frame), eval func(interface{}, ...interface{}), source funcInstr, result register, count int) func(*frame) {
	switch count {
	case 0:
		return func(fr *frame) { run(fr); eval(source) }
	case 1:
		return func(fr *frame) { run(fr); eval(source, fr.reg(result)) }
	default:
		return func(fr *frame) {
			run(fr)
			// A call with elided extracts leaves the tuple register unset.
			if results, ok := fr.reg(result).(tuple); ok {
				eval(source, results...)
			}
		}
	}
}

func bindTraceInstruction(run func(*frame), text string, blockStart bool, block int, comment string, returns bool) func(*frame) {
	return func(fr *frame) {
		if blockStart {
			if block == 0 {
				p := fr.pfn
				log.Printf("Entering %v%v.", p.metadata.name, loc(p.metadata.fileSet, p.metadata.entryPos))
			}
			log.Printf(".%v %v\n", block, comment)
		}
		log.Print(text)
		run(fr)
		if returns {
			if caller := fr.caller; caller != nil && caller.pfn != nil {
				p, pc := caller.pfn, int(caller.ipc)-1
				if pc >= 0 && pc < len(p.metadata.traceInstructions) {
					log.Printf("Leaving %v, resuming %v call %v%v.\n", fr.pfn.metadata.name, p.metadata.name, p.metadata.traceInstructions[pc], loc(p.metadata.fileSet, p.PosForPC(pc)))
					return
				}
			}
			log.Printf("Leaving %v.\n", fr.pfn.metadata.name)
		}
	}
}

func (p *function) installEntryHook(hook func(*Frame)) {
	first := p.Instrs[0]
	p.replaceInstruction(0, func(fr *frame) {
		hook(fr)
		first(fr)
	})
}

func (p *function) installLeaveHook(hook reflect.Value, arg func(*Frame) value) {
	first := p.Instrs[0]
	p.replaceInstruction(0, func(fr *frame) {
		// Register first so the hook runs after user defers.
		pushDeferAt(&fr._defer, &_defer{fn: hook, args: []value{arg(fr)}})
		first(fr)
	})
}

func (p *function) installDeferredReturn(pc int, regs []register) {
	orig := p.Instrs[pc]
	p.replaceInstruction(pc, func(fr *frame) {
		if fr._defer != nil {
			fr.runDefers()
		}
		orig(fr)
		for i, reg := range regs {
			if reg >= 0 {
				if ptr := fr.reg(reg); ptr != nil {
					fr.stack[i] = reflect.ValueOf(ptr).Elem().Interface()
				}
			}
		}
	})
}

func loc(fset *token.FileSet, pos token.Pos) string {
	if pos == token.NoPos {
		return ""
	}
	return " at " + fset.Position(pos).String()
}

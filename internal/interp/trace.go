/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package interp

import (
	"go/token"
	"log"
)

// TracePoint describes the trace output for one instruction PC.
type TracePoint struct {
	Text        string // formatted line printed before the instruction
	Instruction string // instruction text used when a callee returns to this PC
	Comment     string // SSA block comment
	Block       int32  // SSA block index, or -1 when not a block entry
	Returns     bool   // logs function exit after executing the instruction
}

// BindTrace wraps a stack instruction with trace logging.
func BindTrace(run Instruction, point TracePoint) Instruction {
	return func(fr *Frame) {
		TraceBefore(fr, point)
		run(fr)
		TraceReturn(fr, point)
	}
}

func traceLog(fr *Frame) *log.Logger {
	if fn := fr.Function; fn != nil && fn.Interp != nil && fn.Interp.traceLog != nil {
		return fn.Interp.traceLog
	}
	return log.Default()
}

// TraceBefore logs function entry, block entry and the instruction line.
func TraceBefore(fr *Frame, point TracePoint) {
	fn := fr.Function
	l := traceLog(fr)
	if point.Block >= 0 {
		if point.Block == 0 {
			l.Printf("Entering %v%v.", fn.Metadata.Name, traceLoc(fn.Metadata.FileSet, fn.Metadata.Entry))
		}
		l.Printf(".%v %v\n", point.Block, point.Comment)
	}
	if point.Text != "" {
		l.Print(point.Text)
	}
}

// TraceReturn logs function exit after a return instruction.
func TraceReturn(fr *Frame, point TracePoint) {
	if !point.Returns {
		return
	}
	fn := fr.Function
	l := traceLog(fr)
	if caller := fr.Caller; caller != nil && caller.Function != nil {
		callerFn := caller.Function
		pc := int(caller.PC) - 1
		if pc >= 0 && pc < len(callerFn.Metadata.Trace) {
			l.Printf("Leaving %v, resuming %v call %v%v.\n", fn.Metadata.Name, callerFn.Metadata.Name,
				callerFn.Metadata.Trace[pc], traceLocPosition(callerFn.PositionForPC(PC(pc))))
			return
		}
	}
	l.Printf("Leaving %v.\n", fn.Metadata.Name)
}

func traceLoc(fset *token.FileSet, pos token.Pos) string {
	if fset == nil || pos == token.NoPos {
		return ""
	}
	return " at " + fset.Position(pos).String()
}

func traceLocPosition(pos token.Position) string {
	if !pos.IsValid() {
		return ""
	}
	return " at " + pos.String()
}

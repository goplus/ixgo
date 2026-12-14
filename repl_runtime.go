/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

package ixgo

import (
	"fmt"
	"go/types"
	"maps"
)

// replInitLayout records the boundary after saved global initializers and the
// positions of explicit init calls, which SSA emits after variable initialization.
type replInitLayout struct {
	start, block int
	calls        []int
}

// replContinuation keeps the main frame and the PC to resume in the next revision.
type replContinuation struct {
	fr *frame
	pc int
}

// resumeRepl runs an initializer or resumes main using the previous revision's locals.
func (pfn *function) resumeRepl(previous *replContinuation, init *replInitLayout) (_ *replContinuation, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case exitPanic:
			err = ExitError(int(p))
		default:
			err = fmt.Errorf("%v", p)
		}
	}()
	fr := pfn.allocFrame(rootFrame())
	if init != nil {
		fr.ipc, fr.block = int32(init.start), int32(init.block)
	} else if previous != nil {
		// main has no call slots; skip its leading tracking state.
		dst, src := fr.stack, previous.fr.stack
		if pfn.Interp.execution != nil {
			dst = dst[int(fr.pfn.executionReg())+1:]
		}
		if previous.fr.pfn.Interp.execution != nil {
			src = src[int(previous.fr.pfn.executionReg())+1:]
		}
		copy(dst, src)
		fr.ipc = int32(previous.pc)
	}
	if tracker := pfn.Interp.execution; tracker != nil {
		tracker.enter(fr)
		defer tracker.leave(fr)
	}
	var pc, skipped int
	for fr.ipc != -1 {
		if init != nil && skipped < len(init.calls) && int(fr.ipc) == init.calls[skipped] {
			skipped++
			fr.ipc++
			continue
		}
		fn := fr.pfn.Instrs[fr.ipc]
		pc = int(fr.ipc)
		fr.ipc++
		fn(fr)
	}
	if init != nil && skipped != len(init.calls) {
		return nil, fmt.Errorf("REPL skipped %d of %d previous init calls", skipped, len(init.calls))
	}
	return &replContinuation{fr: fr, pc: pc}, nil
}

func (pfn *function) replFunctionValue(signature types.Type) Value {
	return pfn.makeFunction(pfn.Interp.toType(signature), nil).Interface()
}

func (i *Interp) saveReplGlobals(dst map[string]Value) {
	maps.Copy(dst, i.globals)
}

// restoreReplGlobals reuses storage for symbols present in the new revision.
func (i *Interp) restoreReplGlobals(saved map[string]Value) {
	for name, slot := range saved {
		if _, ok := i.globals[name]; ok {
			i.globals[name] = slot
		}
	}
}

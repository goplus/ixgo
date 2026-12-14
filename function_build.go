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
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/types/typeutil"
)

const fnBase = 100

func (i *Interp) beginFunctionBindings(capacity int) {
	i.funcs = make([]*function, 0, capacity)
	i.methods = nil
	clear(i.msets)
}

// reserveFunction gives recursive calls and reflection a stable identity before lowering its body.
func (i *Interp) reserveFunction(narg, nenv, nres int) *function {
	f := newFunction(i, narg, nenv, nres, nres)
	i.funcs = append(i.funcs, f)
	return f
}

func newFunction(i *Interp, narg, nenv, nres, slots int) *function {
	return &function{Interp: i, functionCode: functionCode{narg: narg, nenv: nenv, nres: nres, stack: make([]value, slots)}}
}

func (i *Interp) hasMethodBinding(method *types.Func) bool { return i.methods[method] != nil }

func (i *Interp) bindMethod(method *types.Func, f *function) {
	if i.methods == nil {
		i.methods = make(map[*types.Func]*function)
	}
	i.methods[method] = f
}

func (i *Interp) bindMethodSet(typ reflect.Type, methods map[string]*function) {
	i.msets[typ] = methods
}

func (i *Interp) beginEntryBindings(pkg *types.Package) {
	i.mainTypes = pkg
	i.entries = make(map[string]namedEntry)
}

func (i *Interp) bindEntry(name string, f *function, signature types.Type) {
	i.entries[name] = namedEntry{f, signature}
}

func (p *function) beginBody(name string, canRecover bool) {
	p.metadata.name = name
	if canRecover {
		// Recursive calls must see the recovery requirement before the body is installed.
		p.Recover = make([]func(*frame), 0)
	}
}

func (p *function) appendFrameSlot(v value) register {
	r := register(len(p.stack))
	p.stack = append(p.stack, v)
	return r
}

func (p *function) appendBlock(body []func(*frame)) int {
	pc := len(p.Instrs)
	p.Blocks = append(p.Blocks, pc)
	p.Instrs = append(p.Instrs, body...)
	return pc
}

func (p *function) appendDescriptions(code []typedInstruction)  { p.Code = append(p.Code, code...) }
func (p *function) replaceInstruction(pc int, run func(*frame)) { p.Instrs[pc] = run }

func (p *function) installRecover(pc int) {
	p.Recover = p.Instrs[pc:]
	p.setBytecodeRecover(int32(pc))
}

func (p *function) assignPCs(base, count int) int {
	p.base = base
	return base + count + 2
}

func (p *function) addTraceInstruction(text string) {
	p.metadata.traceInstructions = append(p.metadata.traceInstructions, text)
}

func (p *function) setSourceMetadata(name string, sig *types.Signature, entry token.Pos, fset *token.FileSet, positions []token.Pos) {
	p.metadata.shortName, p.metadata.signature, p.metadata.entryPos = name, sig, entry
	p.metadata.fileSet = fset
	if strings.HasSuffix(p.metadata.name, "$thunk") {
		p.metadata.interfaceThunk = isInterfaceThunk(sig)
	}
	p.metadata.entry = fset.Position(entry)
	p.metadata.sourcePositions = positions
}

func (p *function) addReusableLocal(reg register) { p.localRefs = append(p.localRefs, reg) }

func (p *function) setClearRanges(keep []bool) {
	for i := 0; i < len(keep); {
		if keep[i] {
			i++
			continue
		}
		start := i
		for i < len(keep) && !keep[i] {
			i++
		}
		p.clearRanges = append(p.clearRanges, stackRange{register(start), register(i)})
	}
}

func (p *function) finishFrameLayout(cacheSlots []register) {
	p.childFrameReg = -1
	if len(cacheSlots) != 0 {
		// Eligible callees share a slot; the cached frame is checked against the callee.
		p.childFrameReg = cacheSlots[0]
	}
	p.initFramePool()
}

func (p *function) initFramePool() {
	p.frameCacheSafe = len(p.clearRanges) == 0 && len(p.localRefs) == 0
	p.pool = &sync.Pool{New: func() any {
		return &frame{pfn: p, stack: append([]value{}, p.stack...)}
	}}
}

const maxEagerGCLivenessPCs = 1024

// Large functions materialize per-PC cleanup sets on first use.
func (p *function) installGCLiveness(plan *gcLivenessPlan, eager bool) {
	p.gcPlan = plan
	n := len(plan.points)
	p.gcRegs = make([][]register, n)
	p.gcReady = make([]atomic.Bool, n)
	if !eager || n > maxEagerGCLivenessPCs {
		return
	}
	for pc := range plan.points {
		p.gcRegs[pc] = plan.regsAt(pc)
		p.gcReady[pc].Store(true)
	}
	p.gcPlan = nil
}

func (i *Interp) beginSourceBuild(observable bool) Mode {
	i.bytecodeBindings = bytecodeBindings{}
	mode := i.config.Mode
	i.observable = observable || mode&EnableTracing != 0
	return mode
}

func (i *Interp) bindSourceTypes(fset *token.FileSet, methods *typeutil.MethodSetCache, lookup TypeLookup, finder FindMethod, nested map[*types.Named]int, checkXGo bool) *TypesRecord {
	if fset != nil && i.config.FileSet != fset {
		config := *i.config
		config.FileSet = fset
		i.config = &config
	}
	var rctx *reflectx.Context
	if i.record != nil && i.record.Context != nil {
		// Keep existing method slots alive across CompileInto.
		rctx = i.record.Context
	} else {
		rctx = newRuntimeReflectContext(i.config.Mode)
	}
	i.record = NewTypesRecord(rctx, methods, lookup, finder, nested, checkXGo)
	return i.record
}

func (i *Interp) bindSourceMethodChecker(check func(reflect.Type, reflectx.Method) bool) {
	i.record.Context.SetHasImethod(func(typ reflect.Type, method reflectx.Method) bool {
		return method.Type != tyUnusedFunc && method.FuncId != -1 && check(typ, method)
	})
}

func (i *Interp) finishSourceTypeBindings() { i.record.Finder = i }

func (i *Interp) bindSourceGlobal(name string, typ reflect.Type, host reflect.Value) {
	if host.Kind() == reflect.Ptr && host.Elem().Type() == typ {
		i.globals[name] = host.Interface()
		i.markGlobalInitialized(name)
	} else {
		i.globals[name] = reflect.New(typ).Interface()
	}
}

func (i *Interp) hasGlobal(name string) bool {
	_, ok := i.globals[name]
	return ok
}

func (i *Interp) bindSourceGlobalLink(local, target string, host reflect.Value) bool {
	if host.Kind() == reflect.Ptr {
		i.globals[local] = host.Interface()
		i.markGlobalInitialized(target)
		return true
	}
	if v, ok := i.globals[target]; ok {
		i.globals[local] = v
		return true
	}
	return false
}

func (i *Interp) markGlobalInitialized(name string) { i.chkinit[name] = true }

func (i *Interp) hasGlobalInitConflict(local, target string) bool {
	return i.chkinit[local] && i.chkinit[target]
}

func (i *Interp) enableGCLiveness() { i.gcEnabled = true }

func (p *function) reserveTrackingSlot() {
	if p.Interp.execution != nil {
		p.appendFrameSlot(nil)
	}
}

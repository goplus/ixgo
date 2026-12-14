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
	"reflect"

	"golang.org/x/tools/go/ssa"
)

// planCleanup selects slots to clear and reusable locals to zero.
// Templates are kept; callers copy results out before their slots are cleared.
// Slots that cannot hold pointers are left dirty: the next call overwrites
// them, and leftover basic values do not keep heap objects alive.
//
// Result slots [0, nres) are written by Return and are not in p.index.
// Params and free vars are registered in p.index before planning cleanup, so the
// index loop classifies them.
func (p *compileFunction) planCleanup() {
	f := p.fn
	var keepBuffer [64]bool
	var keep []bool
	if n := len(f.stack); n <= len(keepBuffer) {
		keep = keepBuffer[:n]
	} else {
		keep = make([]bool, n)
	}
	if f.Interp.execution != nil {
		// The tracker clears references on leave; retain its state for reuse.
		keep[f.executionReg()] = true
	}
	if res := p.Fn.Signature.Results(); res != nil {
		for i := 0; i < res.Len(); i++ {
			if !typesMayRef(res.At(i).Type()) {
				keep[i] = true
			}
		}
	}
	for v, encoded := range p.index {
		reg := register(encoded & 0xffffff)
		if kind(encoded >> 30).isStatic() {
			keep[reg] = true
			continue
		}
		if alloc, ok := v.(*ssa.Alloc); ok && !alloc.Heap {
			keep[reg] = true
			if hasRefs(f.Interp.preToType(alloc.Type()).Elem()) {
				f.addReusableLocal(reg)
			}
			continue
		}
		if !typesMayRef(v.Type()) {
			keep[reg] = true
		}
	}
	for _, reg := range p.elidedTuples {
		// Direct Extract writes bypass these tuple slots. The first slot may
		// additionally hold a cleaned child frame; later slots remain empty.
		keep[reg] = true
	}
	f.setClearRanges(keep)
}

// typesMayRef reports whether a SSA type can hold a heap reference.
// Nil and unhandled types are treated as references. Interpreter tuples
// are slices, so a Tuple always counts as a reference.
func typesMayRef(t types.Type) bool {
	if t == nil {
		return true
	}
	switch t := t.Underlying().(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.String, types.UnsafePointer:
			return true
		}
		return false
	case *types.Pointer, *types.Map, *types.Chan, *types.Slice, *types.Signature, *types.Interface:
		return true
	case *types.Array:
		return t.Len() != 0 && typesMayRef(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if typesMayRef(t.Field(i).Type()) {
				return true
			}
		}
		return false
	case *types.Tuple:
		return true
	default:
		return true
	}
}

// hasRefs reports whether typ transitively contains references.
func hasRefs(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Array:
		return typ.Len() != 0 && hasRefs(typ.Elem())
	case reflect.Struct:
		for i := 0; i < typ.NumField(); i++ {
			if hasRefs(typ.Field(i).Type) {
				return true
			}
		}
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr,
		reflect.Slice, reflect.String, reflect.UnsafePointer:
		return true
	}
	return false
}

// regIndex3 requires a non-nil SSA operand; use regIndex for optional operands.
func (p *compileFunction) regIndex3(v ssa.Value) (register, kind, value) {
	instr := p.regInstr(v)
	index := int(instr & 0xffffff)
	return register(index), kind(instr >> 30), p.fn.stack[index]
}

func (p *compileFunction) regIndex(v ssa.Value) register {
	if v == nil {
		// Omitted slice bounds are never read and need no register. Keeping nil
		// out of interface-keyed maps also avoids Go 1.26 wasm's hashing bug.
		return -1
	}
	instr := p.regInstr(v)
	return register(instr & 0xffffff)
}

func (p *compileFunction) regInstr(v ssa.Value) uint32 {
	f := p.fn
	if i, ok := p.index[v]; ok {
		return i
	}
	var vs interface{}
	var vk kind
	switch v := v.(type) {
	case *ssa.Const:
		vs = constToValue(f.Interp, v)
		vk = kindConst
	case *ssa.Global:
		vs, _ = globalToValue(f.Interp, p.functions.source.Loader, v)
		vk = kindGlobal
	case *ssa.Function:
		vk = kindFunction
		if v.Blocks != nil {
			typ := f.Interp.preToType(v.Type())
			pfn := p.functions.functionRecord(f.Interp, v).fn
			vs = pfn.makeFunction(typ, nil).Interface()
		} else {
			ext, ok := findExternFunc(f.Interp, &p.functions.source.override, p.functions.source.Loader, v)
			if !ok {
				if v.Name() != "init" {
					panic(fmt.Errorf("no code for function: %v", v))
				}
			} else {
				vs = ext.Interface()
			}
		}
	}
	kind := toKind(v.Type())
	if f.Interp.config.Mode&ExperimentalSupportGC != 0 &&
		!f.hasGCRegs && !vk.isStatic() && isGCRegisterKind(kind) {
		f.hasGCRegs = true
	}
	i := uint32(int(f.appendFrameSlot(vs)) | int(vk<<30) | int(kind<<24))
	p.index[v] = i
	return i
}

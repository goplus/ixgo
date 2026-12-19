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

package stackbind

import (
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/visualfc/xtype"
)

func bindAlloc(ir register, typ reflect.Type, heap bool) func(*frame) {
	if heap {
		t := xtype.TypeOfType(typ.Elem())
		pt := xtype.TypeOfType(typ)
		return func(fr *frame) {
			fr.Set(ir, xtype.New(t, pt))
		}
	}
	t := xtype.TypeOfType(typ.Elem())
	pt := xtype.TypeOfType(typ)
	elem := reflect.New(typ.Elem()).Elem()
	return func(fr *frame) {
		if v := fr.Get(ir); v != nil {
			reflect.ValueOf(v).Elem().Set(elem)
		} else {
			fr.Set(ir, xtype.New(t, pt))
		}
	}
}

func bindPhi(ir []register, ie [][]register, preds []int32) func(*frame) {
	// A two-way merge is common at loop headers. Bind both input sets
	// here so the frame only selects its predecessor during execution.
	if len(preds) == 2 && len(ir) <= 2 {
		p0, p1 := preds[0], preds[1]
		r, a, b := ir[0], ie[0][0], ie[0][1]
		if len(ir) == 1 {
			return func(fr *frame) {
				switch fr.Pred {
				case p0:
					fr.Stack[r] = fr.Stack[a]
				case p1:
					fr.Stack[r] = fr.Stack[b]
				}
			}
		}
		s, c, d := ir[1], ie[1][0], ie[1][1]
		return func(fr *frame) {
			switch fr.Pred {
			case p0:
				fr.Stack[r], fr.Stack[s] = fr.Stack[a], fr.Stack[c]
			case p1:
				fr.Stack[r], fr.Stack[s] = fr.Stack[b], fr.Stack[d]
			}
		}
	}
	if len(ir) == 1 {
		result, edges := ir[0], ie[0]
		return func(fr *frame) {
			for i, pred := range preds {
				if fr.Pred == pred {
					fr.Set(result, fr.Get(edges[i]))
					return
				}
			}
		}
	}
	if phiDirectAssignment(ir, ie) {
		return func(fr *frame) {
			for j, pred := range preds {
				if fr.Pred == pred {
					for i, result := range ir {
						fr.Set(result, fr.Get(ie[i][j]))
					}
					return
				}
			}
		}
	}
	return func(fr *frame) {
		predIndex := -1
		for i, pred := range preds {
			if fr.Pred == pred {
				predIndex = i
				break
			}
		}
		if predIndex < 0 {
			return
		}
		// Phi nodes are parallel assignments: read every input before
		// overwriting any register that another phi may use.
		if cap(fr.Phi) < len(ir) {
			fr.Phi = make([]value, len(ir))
		}
		values := fr.Phi[:len(ir)]
		for i := range ir {
			values[i] = fr.Get(ie[i][predIndex])
		}
		for i := range ir {
			fr.Set(ir[i], values[i])
		}
	}
}

// Keep the factory out of line so the compiler can inline frame helpers in its closures.
//
//go:noinline
func bindIf(ic register, kc kind, vc value, yes, no int32, basic bool) func(*frame) {
	if kc == kindConst {
		target := no
		if xtype.Bool(vc) {
			target = yes
		}
		return func(fr *frame) { fr.Jump(target) }
	}
	if basic {
		return func(fr *frame) {
			target := no
			if fr.Get(ic).(bool) {
				target = yes
			}
			fr.Jump(target)
		}
	}
	return func(fr *frame) {
		target := no
		if xtype.Bool(fr.Get(ic)) {
			target = yes
		}
		fr.Jump(target)
	}
}

//go:noinline
func bindReturn1(ir register, ik kind, iv value) func(*frame) {
	if ik.IsStatic() {
		return func(fr *frame) {
			fr.Stack[0] = iv
			fr.PC = obj.InvalidPC
		}
	}
	return func(fr *frame) {
		fr.Stack[0] = fr.Get(ir)
		fr.PC = obj.InvalidPC
	}
}

func bindReturn2(r1, r2 register, k1, k2 kind, v1, v2 value) func(*frame) {
	if k1.IsStatic() && k2.IsStatic() {
		return func(fr *frame) {
			fr.Stack[0] = v1
			fr.Stack[1] = v2
			fr.PC = obj.InvalidPC
		}
	} else if k1.IsStatic() {
		return func(fr *frame) {
			fr.Stack[0] = v1
			fr.Stack[1] = fr.Get(r2)
			fr.PC = obj.InvalidPC
		}
	} else if k2.IsStatic() {
		return func(fr *frame) {
			fr.Stack[0] = fr.Get(r1)
			fr.Stack[1] = v2
			fr.PC = obj.InvalidPC
		}
	}
	return func(fr *frame) {
		fr.Stack[0] = fr.Get(r1)
		fr.Stack[1] = fr.Get(r2)
		fr.PC = obj.InvalidPC
	}
}

func runReturn0(fr *frame) { fr.PC = obj.InvalidPC }

//go:noinline
func bindReturnN(ir []register) func(*frame) {
	return func(fr *frame) {
		for i, src := range ir {
			fr.Stack[i] = fr.Get(src)
		}
		fr.PC = obj.InvalidPC
	}
}

// phiDirectAssignment reports whether the existing Phi order is safe to run
// as sequential register copies for every predecessor.
func phiDirectAssignment(results []register, edges [][]register) bool {
	if len(results) == 0 || len(edges) == 0 {
		return false
	}
	for pred := range edges[0] {
		written := make(map[register]bool, len(results))
		for i, result := range results {
			source := edges[i][pred]
			if written[source] {
				return false
			}
			if source != result {
				written[result] = true
			}
		}
	}
	return true
}

func bindJump(target int32) func(*frame) {
	return func(fr *frame) {
		fr.Pred, fr.Block = fr.Block, target
		fr.PC = fr.Function.Blocks[target]
	}
}

func bindCopy(dst, src register) interp.Instruction {
	return func(fr *frame) { fr.Set(dst, fr.Get(src)) }
}

func bindStore(addr, src register, source interp.Source) interp.Instruction {
	return func(fr *frame) {
		p := reflect.ValueOf(fr.Get(addr))
		if !p.IsValid() || p.IsNil() {
			fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
		}
		dst := p.Elem()
		if v := fr.Get(src); v != nil {
			dst.Set(reflect.ValueOf(v))
		} else {
			dst.SetZero()
		}
	}
}

func bindLoadInt(dst, addr register, source interp.Source) interp.Instruction {
	fallback := bindLoad(dst, addr, source)
	return func(fr *frame) {
		if p, ok := fr.Get(addr).(*int); ok && p != nil {
			fr.Set(dst, *p)
			return
		}
		fallback(fr)
	}
}

func bindLoad(dst, addr register, source interp.Source) interp.Instruction {
	return func(fr *frame) {
		p := reflect.ValueOf(fr.Get(addr))
		if !p.IsValid() || p.IsNil() {
			fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
		}
		fr.Set(dst, p.Elem().Interface())
	}
}

func bindReceive(dst, ch register, elem reflect.Type, commaOK bool) interp.Instruction {
	return func(fr *frame) {
		channel := reflect.ValueOf(fr.Get(ch))
		if fr.Function.ReleaseOnChannel {
			fr.Release()
		}
		v, ok := fr.ChanRecv(channel)
		if !v.IsValid() {
			return
		}
		if !ok {
			v = reflect.Zero(elem)
		}
		if commaOK {
			fr.Set(dst, interp.Tuple{v.Interface(), ok})
		} else {
			fr.Set(dst, v.Interface())
		}
	}
}

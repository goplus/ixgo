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

package bytecodebind

import (
	"go/token"
	"go/types"
	"reflect"
	"unsafe"

	bc "github.com/goplus/ixgo/internal/bytecode"
	ex "github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

type numberPointer struct {
	index int32
	elem  reflect.Type
}

type numberLayout struct {
	plan          *ex.NumericCode
	kinds         []reflect.Type
	offsets       []obj.Register
	objOffsets    []int32
	ptrs          map[obj.Register]numberPointer
	leaf, canCall bool
}

// numericPointer exposes a stable pointer to a scalar global as a raw
// machine-word address. Only float64 and 64-bit integers (*int64, *uint64,
// and *int/*uint on 64-bit platforms) share the numeric register bit
// representation.
func numericPointer(v any) (unsafe.Pointer, reflect.Type, bool) {
	switch p := v.(type) {
	case *float64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[float64](), true
		}
	case *int64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[int64](), true
		}
	case *uint64:
		if p != nil {
			return unsafe.Pointer(p), reflect.TypeFor[uint64](), true
		}
	case *int:
		if p != nil && unsafe.Sizeof(int(0)) == 8 {
			return unsafe.Pointer(p), reflect.TypeFor[int](), true
		}
	case *uint:
		if p != nil && unsafe.Sizeof(uint(0)) == 8 {
			return unsafe.Pointer(p), reflect.TypeFor[uint](), true
		}
	}
	return nil, nil, false
}

func bindNumeric(p *bc.Program, funcs []*interp.Function, dec *bc.TypeIndex, rt runtimeType) {
	// Resolve register layouts before instructions so recursive edges can use
	// their targets' layouts regardless of compilation order.
	layouts := make(map[*interp.Function]*numberLayout)
	for j, f := range funcs {
		if layout := numericLayout(&p.Functions[j], f, dec, rt); layout != nil {
			layouts[f] = layout
		}
	}
	callers := make(map[*ex.NumericCode][]*ex.NumericCode)
	rejected := make(map[*ex.NumericCode]bool)
	var queue []*ex.NumericCode
	for _, f := range funcs {
		layout := layouts[f]
		if layout == nil {
			continue
		}
		plan := layout.plan
		if !bindNumberInstructions(f, layout, layouts) {
			rejected[plan] = true
			queue = append(queue, plan)
			continue
		}
		fuseNumericBranches(plan)
		coalesceNumeric(plan, f.Blocks)
		optimizeNumericBranches(plan)
		fuseNumericHost(plan)
		buildNumberFast(plan)
		for _, d := range plan.Code {
			if d.Callee != nil {
				callers[d.Callee] = append(callers[d.Callee], plan)
			}
		}
	}
	// Reject every caller of an unsupported body, including cycles containing it.
	for j := 0; j < len(queue); j++ {
		for _, caller := range callers[queue[j]] {
			if !rejected[caller] {
				rejected[caller] = true
				queue = append(queue, caller)
			}
		}
	}
	for f, layout := range layouts {
		if !rejected[layout.plan] {
			f.Dispatch = layout.plan
			// Numeric plans keep their constants in the immutable plan, so a
			// recycled frame only needs its execution state cleared. Plans with
			// object slots keep the default cleanup so pooled frames release
			// their references.
			if layout.plan.ObjectCount == 0 {
				f.CleanupMode = interp.CleanupSkipLocals
			}
		}
	}
}

func numericType(t types.Type) reflect.Type {
	switch types.Unalias(t) {
	case types.Typ[types.Bool]:
		return reflect.TypeFor[bool]()
	case types.Typ[types.Int]:
		return reflect.TypeFor[int]()
	case types.Typ[types.Int8]:
		return reflect.TypeFor[int8]()
	case types.Typ[types.Int16]:
		return reflect.TypeFor[int16]()
	case types.Typ[types.Int32]:
		return reflect.TypeFor[int32]()
	case types.Typ[types.Int64]:
		return reflect.TypeFor[int64]()
	case types.Typ[types.Uint]:
		return reflect.TypeFor[uint]()
	case types.Typ[types.Uint8]:
		return reflect.TypeFor[uint8]()
	case types.Typ[types.Uint16]:
		return reflect.TypeFor[uint16]()
	case types.Typ[types.Uint32]:
		return reflect.TypeFor[uint32]()
	case types.Typ[types.Uint64]:
		return reflect.TypeFor[uint64]()
	case types.Typ[types.Uintptr]:
		return reflect.TypeFor[uintptr]()
	case types.Typ[types.Float32]:
		return reflect.TypeFor[float32]()
	case types.Typ[types.Float64]:
		return reflect.TypeFor[float64]()
	case types.Typ[types.Complex64]:
		return reflect.TypeFor[complex64]()
	case types.Typ[types.Complex128]:
		return reflect.TypeFor[complex128]()
	}
	return nil
}

// numericArgTypes resolves the declared argument types, including the
// receiver for method functions, so object arguments can be validated before
// the numeric plan trusts bind-time offsets and types.
func numericArgTypes(f *bc.Function, fn *interp.Function, dec *bc.TypeIndex, rt runtimeType) ([]reflect.Type, bool) {
	sig := fn.Metadata.Signature
	if sig == nil || f.Signature == 0 {
		return nil, false
	}
	ft, err := rt(f.Signature)
	if err != nil || ft.Kind() != reflect.Func {
		return nil, false
	}
	var out []reflect.Type
	if sig.Recv() != nil {
		recvID := dec.ReceiverType(f.Signature)
		if recvID == 0 {
			return nil, false
		}
		recv, err := rt(recvID)
		if err != nil {
			return nil, false
		}
		out = append(out, recv)
	}
	if ft.NumIn() != fn.Args-len(out) {
		return nil, false
	}
	for j := 0; j < ft.NumIn(); j++ {
		out = append(out, ft.In(j))
	}
	if len(out) != fn.Args {
		return nil, false
	}
	return out, true
}

func numericLayout(f *bc.Function, fn *interp.Function, dec *bc.TypeIndex, rt runtimeType) *numberLayout {
	if fn.HostBound || f.Numeric == nil || f.Recover || f.Env != 0 || len(f.Numeric.Results) != f.Results {
		return nil
	}
	code, ok := fn.Dispatch.(ex.Code)
	if !ok || len(code) != len(f.Code) {
		return nil
	}
	canCall := true
	leaf := len(fn.Blocks) == 1 && len(code) <= 8 && code[len(code)-1].Op == obj.OpReturn
	for pc := range code {
		d := &code[pc]
		// Reject these common fallback operations before allocating a plan.
		if !d.Skip && (d.Op == obj.OpLookup || d.Op == obj.OpSend) {
			return nil
		}
		// These operations may panic. Keep real interpreter frames for calls
		// into such bodies so panic reporting can see the callee.
		if d.Direct != nil || (d.Op == obj.OpCall && d.Body == nil && d.Host.IsValid()) {
			// A host call can panic or call back; retain its real caller frame.
			canCall = false
		}
		switch d.Token {
		case token.QUO, token.REM, token.SHL, token.SHR:
			canCall = false
		}
		if pc != len(code)-1 && d.Op != obj.OpBinOp && d.Op != obj.OpUnOp {
			leaf = false
		}
	}
	plan := &ex.NumericCode{Fallback: code, Code: make([]ex.NumberInstruction, len(code))}
	kinds := make([]reflect.Type, len(fn.Stack))
	for r, id := range f.Numeric.Types {
		if r < 0 || int(r) >= len(kinds) {
			return nil
		}
		t, err := dec.Type(id)
		if err != nil {
			return nil
		}
		kinds[r] = numericType(t)
	}
	offsets := make([]obj.Register, len(kinds))
	objOffsets := make([]int32, len(kinds))
	for i := range objOffsets {
		objOffsets[i] = -1
	}
	var ptrs map[obj.Register]numberPointer
	for j, v := range fn.Stack {
		if v != nil {
			t := reflect.TypeOf(v)
			if kinds[j] != nil && kinds[j] != t {
				return nil
			}
			if ex.NumericType(t) && t.PkgPath() == "" {
				kinds[j] = t
			}
		}
		switch t := kinds[j]; {
		case t == nil:
			if ptr, elem, ok := numericPointer(v); ok {
				if ptrs == nil {
					ptrs = make(map[obj.Register]numberPointer)
				}
				index := int32(len(plan.Memory))
				plan.Memory = append(plan.Memory, ptr)
				ptrs[obj.Register(j)] = numberPointer{index: index, elem: elem}
			}
		case t.Kind() == reflect.Complex128:
			offsets[j] = ^obj.Register(len(plan.InitialComplex))
			z, _ := v.(complex128)
			plan.InitialComplex = append(plan.InitialComplex, z)
		default:
			offsets[j] = obj.Register(len(plan.Initial))
			var bits uint64
			if v != nil {
				bits = ex.NumericBits(v)[0]
			}
			plan.Initial = append(plan.Initial, bits)
		}
	}
	objectCount := markObjectRegisters(code, kinds, ptrs, objOffsets)
	for r := f.Results; r < f.Results+f.Args; r++ {
		if kinds[r] == nil && objOffsets[r] < 0 {
			objOffsets[r] = int32(objectCount)
			objectCount++
		}
	}
	if objectCount > 0 {
		plan.ObjectCount = objectCount
		plan.InitialObjects = make([]any, objectCount)
		for r, slot := range objOffsets {
			if slot >= 0 && r < len(fn.Stack) {
				plan.InitialObjects[slot] = fn.Stack[r]
			}
		}
	}
	hasObjectResult := false
	for j, id := range f.Numeric.Results {
		if kinds[j] == nil {
			plan.Results = append(plan.Results, nil)
			hasObjectResult = true
			continue
		}
		t, err := dec.Type(id)
		if err != nil {
			return nil
		}
		k := numericType(t)
		if k == nil || k != kinds[j] {
			return nil
		}
		plan.Results = append(plan.Results, k)
	}
	plan.Args = kinds[f.Results : f.Results+f.Args]
	plan.ArgRegs = make([]obj.Register, len(plan.Args))
	plan.ArgObjs = make([]int32, len(plan.Args))
	hasObjectArg := false
	for j, k := range plan.Args {
		r := obj.Register(f.Results + j)
		if k == nil {
			slot := objOffsets[r]
			if slot < 0 {
				return nil
			}
			plan.ArgObjs[j] = slot
			hasObjectArg = true
			continue
		}
		plan.ArgObjs[j] = -1
		plan.ArgRegs[j] = offsets[r]
	}
	if hasObjectArg {
		argTypes, ok := numericArgTypes(f, fn, dec, rt)
		if !ok {
			return nil
		}
		plan.ArgTypes = argTypes
	}
	if objectCount > 0 {
		leaf = false
	}
	if hasObjectResult {
		leaf = false
		canCall = false
	}
	return &numberLayout{plan: plan, kinds: kinds, offsets: offsets, objOffsets: objOffsets, ptrs: ptrs, leaf: leaf && canCall, canCall: canCall}
}

func markObjectRegisters(code ex.Code, kinds []reflect.Type, ptrs map[obj.Register]numberPointer, objOffsets []int32) int {
	count := 0
	mark := func(r obj.Register) {
		if r < 0 || int(r) >= len(kinds) || kinds[r] != nil {
			return
		}
		if _, ok := ptrs[r]; ok {
			return
		}
		if objOffsets[r] < 0 {
			objOffsets[r] = int32(count)
			count++
		}
	}
	for i := range code {
		d := &code[i]
		if d.Skip {
			continue
		}
		walkInstructionRegisters(d, mark, mark)
	}
	return count
}

func bindNumberInstructions(fn *interp.Function, layout *numberLayout, layouts map[*interp.Function]*numberLayout) bool {
	plan, kinds, offsets := layout.plan, layout.kinds, layout.offsets
	written := make([]bool, len(fn.Stack))
	for r := 0; r < fn.Args+fn.Results; r++ {
		written[r] = true
	}
	for _, in := range plan.Fallback {
		if in.Result >= 0 {
			written[in.Result] = true
		}
		for _, r := range in.Dests {
			if r >= 0 {
				written[r] = true
			}
		}
	}
	objOffsets := layout.objOffsets
	objSlot := func(r obj.Register) (int32, bool) {
		if r < 0 || int(r) >= len(objOffsets) || objOffsets[r] < 0 {
			return 0, false
		}
		return objOffsets[r], true
	}
	scalarOff := func(r obj.Register) (int32, reflect.Kind, bool) {
		if r < 0 || int(r) >= len(offsets) || kinds[r] == nil || offsets[r] < 0 {
			return 0, 0, false
		}
		k := kinds[r].Kind()
		switch k {
		case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
			reflect.Float32, reflect.Float64:
			return int32(offsets[r]), k, true
		}
		return 0, 0, false
	}
	appendObj := func(op ex.NumberObjectOp) int32 {
		idx := int32(len(plan.ObjectOps))
		plan.ObjectOps = append(plan.ObjectOps, op)
		return idx
	}
	type rangeDesc struct {
		iter           int32
		typ            reflect.Type
		keyBox, valBox func(reflect.Value) interp.Value
	}
	rangeByReg := make(map[obj.Register]rangeDesc)
	iterCount := int32(0)
	for pc := range plan.Fallback {
		d := &plan.Fallback[pc]
		if d.Skip || d.Op != obj.OpRange {
			continue
		}
		if d.Type == nil {
			return false
		}
		switch d.Type.Kind() {
		case reflect.Map:
			rangeByReg[d.Result] = rangeDesc{
				iter:   iterCount,
				typ:    d.Type,
				keyBox: ex.BindReflectBox(d.Type.Key()),
				valBox: ex.BindReflectBox(d.Type.Elem()),
			}
		case reflect.String:
			rangeByReg[d.Result] = rangeDesc{
				iter:   iterCount,
				typ:    d.Type,
				keyBox: ex.BindReflectBox(reflect.TypeFor[int]()),
				valBox: ex.BindReflectBox(reflect.TypeFor[rune]()),
			}
		default:
			return false
		}
		iterCount++
	}
	plan.Iterators = int(iterCount)
	handled := make([]bool, len(plan.Fallback))
	blockStart := make([]bool, len(plan.Fallback))
	for _, pc := range fn.Blocks {
		if int(pc) >= 0 && int(pc) < len(blockStart) {
			blockStart[pc] = true
		}
	}
	entryEnd := len(plan.Fallback)
	for _, pc := range fn.Blocks {
		if p := int(pc); p > 0 && p < entryEnd {
			entryEnd = p
		}
	}
	type fieldFuseInfo struct {
		base obj.Register
		off  int32
		typ  reflect.Type
	}
	type allocUsePCs struct {
		stores []int
		fields []int
	}
	isStructAlloc := func(d *ex.Instruction) bool {
		return !d.Skip && d.Op == obj.OpAlloc && d.Result >= 0 && d.Type != nil &&
			d.Type.Kind() == reflect.Pointer && d.Type.Elem().Kind() == reflect.Struct
	}
	allocUses := make(map[obj.Register]*allocUsePCs)
	for pc := range plan.Fallback[:entryEnd] {
		d := &plan.Fallback[pc]
		if isStructAlloc(d) {
			allocUses[d.Result] = new(allocUsePCs)
		}
	}
	if len(allocUses) != 0 {
		for pc := range plan.Fallback {
			d := &plan.Fallback[pc]
			if d.Skip || len(d.Args) == 0 {
				continue
			}
			u := allocUses[d.Args[0]]
			if u == nil {
				continue
			}
			switch {
			case d.Op == obj.OpStore && len(d.Args) == 2:
				u.stores = append(u.stores, pc)
			case d.Op == obj.OpFieldAddr && len(d.Args) == 1:
				u.fields = append(u.fields, pc)
			}
		}
	}
	var fallbackReads []int
	var fusedAlloc []bool
	fieldFuse := make(map[int]fieldFuseInfo)
	for pc := 0; pc < entryEnd; pc++ {
		ad := &plan.Fallback[pc]
		if !isStructAlloc(ad) {
			continue
		}
		preg := ad.Result
		uses := allocUses[preg]
		if uses == nil || len(uses.stores) == 0 || len(uses.fields) == 0 {
			continue
		}
		storePC := -1
		var storeVal obj.Register = -1
		ok := true
		for _, j := range uses.stores {
			dj := &plan.Fallback[j]
			if storePC >= 0 || j >= entryEnd || dj.Args[1] == preg {
				ok = false
				break
			}
			storePC = j
			storeVal = dj.Args[1]
		}
		fieldPCs := uses.fields
		if !ok || storePC < 0 || storeVal < 0 || len(fieldPCs) == 0 {
			continue
		}
		if _, ok := objSlot(storeVal); !ok {
			continue
		}
		if fallbackReads == nil {
			fallbackReads = codeReads(plan.Fallback)
		}
		if int(preg) >= len(fallbackReads) || fallbackReads[preg] != 1+len(fieldPCs) {
			continue
		}
		fuses := make([]fieldFuseInfo, len(fieldPCs))
		valid := true
		for idx, fpc := range fieldPCs {
			if fpc <= storePC || fpc+1 >= len(plan.Fallback) || blockStart[fpc+1] || plan.Fallback[fpc+1].Skip {
				valid = false
				break
			}
			fa := &plan.Fallback[fpc]
			if fa.OperandType == nil || fa.OperandType.Kind() != reflect.Pointer ||
				fa.OperandType.Elem().Kind() != reflect.Struct || fa.Result < 0 {
				valid = false
				break
			}
			un := &plan.Fallback[fpc+1]
			if un.Op != obj.OpUnOp || un.Token != token.ILLEGAL || un.Scalar != nil ||
				un.Type == nil || !ex.NumericType(un.Type) ||
				un.Type.Kind() == reflect.Complex64 || un.Type.Kind() == reflect.Complex128 ||
				len(un.Args) != 1 || un.Args[0] != fa.Result || un.Result < 0 {
				valid = false
				break
			}
			if int(fa.Result) >= len(fallbackReads) || fallbackReads[fa.Result] != 1 {
				valid = false
				break
			}
			if int(fa.Index) < 0 || int(fa.Index) >= fa.OperandType.Elem().NumField() {
				valid = false
				break
			}
			field := fa.OperandType.Elem().Field(int(fa.Index))
			if field.Type != un.Type {
				valid = false
				break
			}
			if _, _, okD := scalarOff(un.Result); !okD || kinds[un.Result] != un.Type {
				valid = false
				break
			}
			fuses[idx] = fieldFuseInfo{base: storeVal, off: int32(field.Offset), typ: field.Type}
		}
		if !valid {
			continue
		}
		if fusedAlloc == nil {
			fusedAlloc = make([]bool, len(plan.Fallback))
		}
		fusedAlloc[pc] = true
		fusedAlloc[storePC] = true
		for idx, fpc := range fieldPCs {
			fieldFuse[fpc] = fuses[idx]
		}
	}
	for pc, d := range plan.Fallback {
		n := &plan.Code[pc]
		if d.Skip || handled[pc] || (fusedAlloc != nil && fusedAlloc[pc]) {
			n.Op = ex.NumberNop
			continue
		}
		switch d.Op {
		case obj.OpBinOp, obj.OpUnOp:
			if d.Scalar == nil {
				if d.Op == obj.OpBinOp && d.Compare != nil && (d.Token == token.EQL || d.Token == token.NEQ) && len(d.Args) == 2 && d.Result >= 0 {
					a, okA := objSlot(d.Args[0])
					b, okB := objSlot(d.Args[1])
					dst, _, okD := scalarOff(d.Result)
					if !okA || !okB || !okD || kinds[d.Result] != reflect.TypeFor[bool]() {
						return false
					}
					cmpIdx := int32(len(plan.Comparators))
					plan.Comparators = append(plan.Comparators, d.Compare)
					flags := uint8(0)
					if d.Token == token.NEQ {
						flags |= ex.ObjectCompareNotEqual
					}
					if d.CompareDeref {
						flags |= ex.ObjectCompareDeref
					}
					idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: a, Src2: b, Cmp: cmpIdx, Flags: flags, Type: d.ScalarTypes[0]})
					n.Op, n.Obj = ex.NumberObjectCompare, idx
					continue
				}
				if d.Op != obj.OpUnOp || d.Token != token.ILLEGAL || d.Result < 0 || len(d.Args) != 1 {
					return false
				}
				if ptr, ok := layout.ptrs[d.Args[0]]; ok {
					if written[d.Args[0]] || kinds[d.Result] != ptr.elem || offsets[d.Result] < 0 {
						return false
					}
					n.Op, n.Dst, n.X = ex.NumberLoadScalar, offsets[d.Result], obj.Register(ptr.index)
					continue
				}
				if d.Type != nil && ex.NumericType(d.Type) {
					src, okS := objSlot(d.Args[0])
					dst, _, okD := scalarOff(d.Result)
					if !okS || !okD || kinds[d.Result] != d.Type || d.Type.Kind() == reflect.Complex64 || d.Type.Kind() == reflect.Complex128 {
						return false
					}
					idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src, Type: d.Type})
					n.Op, n.Obj = ex.NumberObjectDerefScalar, idx
					continue
				}
				src, okS := objSlot(d.Args[0])
				dst, okD := objSlot(d.Result)
				if !okS || !okD {
					return false
				}
				idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src})
				n.Op, n.Obj = ex.NumberObjectDeref, idx
				continue
			}
			if kinds[d.Args[0]] != d.ScalarTypes[0] || kinds[d.Result] != d.ScalarResult {
				return false
			}
			n.Op, n.Scalar, n.Dst, n.X = ex.NumberScalar, d.Scalar, offsets[d.Result], offsets[d.Args[0]]
			if d.Op == obj.OpBinOp {
				if kinds[d.Args[1]] != d.ScalarTypes[1] {
					return false
				}
				n.Y = offsets[d.Args[1]]
				if d.ScalarTypes[0].Kind() == reflect.Int && d.ScalarTypes[1].Kind() == reflect.Int {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberAdd
					case token.SUB:
						n.Op = ex.NumberSub
					case token.MUL:
						n.Op = ex.NumberMul
					case token.LSS:
						n.Op = ex.NumberLess
					case token.EQL:
						n.Op = ex.NumberEqual
					case token.LEQ:
						n.Op = ex.NumberLeq
					case token.GTR:
						n.Op = ex.NumberGtr
					case token.GEQ:
						n.Op = ex.NumberGeq
					case token.NEQ:
						n.Op = ex.NumberNotEqual
					}
				}
			}
			if n.X < 0 {
				n.X = ^n.X
				if d.Op == obj.OpBinOp {
					n.Y = ^n.Y
				}
				switch d.Token {
				case token.ADD:
					n.Op = ex.NumberComplexAdd
					if d.Op == obj.OpUnOp {
						n.Op = ex.NumberComplexPos
					}
				case token.SUB:
					n.Op = ex.NumberComplexSub
					if d.Op == obj.OpUnOp {
						n.Op = ex.NumberComplexNeg
					}
				case token.MUL:
					n.Op = ex.NumberComplexMul
				case token.QUO:
					n.Op = ex.NumberComplexDiv
				case token.EQL:
					n.Op = ex.NumberComplexEqual
				case token.NEQ:
					n.Op = ex.NumberComplexNotEqual
				default:
					return false
				}
				if n.Dst < 0 {
					n.Dst = ^n.Dst
				}
			} else if d.ScalarTypes[0].Kind() == reflect.Float64 {
				if d.Op == obj.OpUnOp {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberFloat64Pos
					case token.SUB:
						n.Op = ex.NumberFloat64Neg
					}
				} else if d.ScalarTypes[1].Kind() == reflect.Float64 {
					switch d.Token {
					case token.ADD:
						n.Op = ex.NumberFloat64Add
					case token.SUB:
						n.Op = ex.NumberFloat64Sub
					case token.MUL:
						n.Op = ex.NumberFloat64Mul
					case token.QUO:
						n.Op = ex.NumberFloat64Div
					case token.LSS:
						n.Op = ex.NumberFloat64Less
					case token.LEQ:
						n.Op = ex.NumberFloat64Leq
					case token.GTR:
						n.Op = ex.NumberFloat64Gtr
					case token.GEQ:
						n.Op = ex.NumberFloat64Geq
					case token.EQL:
						n.Op = ex.NumberFloat64Equal
					case token.NEQ:
						n.Op = ex.NumberFloat64NotEqual
					}
				}
			}
		case obj.OpJump, obj.OpIf:
			n.Op = ex.NumberJump
			n.Blocks[0], n.PCs[0] = d.Targets[0], fn.Blocks[d.Targets[0]]
			if d.Op == obj.OpIf {
				n.Op, n.X = ex.NumberIf, offsets[d.Args[0]]
				if kinds[d.Args[0]] != reflect.TypeFor[bool]() {
					return false
				}
				n.Blocks[1], n.PCs[1] = d.Targets[1], fn.Blocks[d.Targets[1]]
			}
		case obj.OpPhi:
			seen := make(map[obj.Register]bool, len(d.Dests))
			for _, dst := range d.Dests {
				if seen[dst] {
					return false
				}
				seen[dst] = true
			}
			n.Op = ex.NumberPhi
			for j, pred := range d.Phi.Preds {
				e := ex.NumberEdge{Pred: pred}
				row := d.Phi.Row(j, len(d.Dests))
				for k, dst := range d.Dests {
					src := row[k]
					if kinds[dst] == nil {
						if kinds[src] != nil {
							return false
						}
						if dst == src {
							continue
						}
						dstSlot, okD := objSlot(dst)
						srcSlot, okS := objSlot(src)
						if !okD || !okS {
							return false
						}
						for _, m := range e.Objects {
							if m.Dst == obj.Register(srcSlot) {
								e.Parallel = true
								break
							}
						}
						e.Objects = append(e.Objects, ex.NumberMove{Dst: obj.Register(dstSlot), Src: obj.Register(srcSlot)})
						continue
					}
					if kinds[dst] != kinds[src] {
						return false
					}
					if dst == src {
						continue
					}
					moves := &e.Narrow
					dst, src := offsets[dst], offsets[src]
					if dst < 0 {
						moves = &e.Complex
						dst, src = ^dst, ^src
					}
					for _, m := range *moves {
						if m.Dst == src {
							e.Parallel = true
							break
						}
					}
					*moves = append(*moves, ex.NumberMove{Dst: dst, Src: src})
				}
				fitPhiScratch(plan, &e)
				n.Edges = append(n.Edges, e)
			}
			n.Z = obj.Register(plan.ObjectCount)
		case obj.OpReturn:
			if len(d.Args) != len(plan.Results) {
				return false
			}
			n.Op = ex.NumberReturn
			n.ReturnRegs = make([]obj.Register, len(d.Args))
			n.ReturnObjs = make([]int32, len(d.Args))
			for j, r := range d.Args {
				if plan.Results[j] == nil {
					if kinds[r] != nil {
						return false
					}
					slot, ok := objSlot(r)
					if !ok {
						return false
					}
					n.ReturnRegs[j] = 0
					n.ReturnObjs[j] = slot
					continue
				}
				if plan.Results[j] != kinds[r] {
					return false
				}
				n.ReturnRegs[j] = offsets[r]
				n.ReturnObjs[j] = -1
			}
		case obj.OpConvert:
			if len(d.Args) != 1 || d.Result < 0 || d.OperandType == nil || d.Type == nil ||
				kinds[d.Args[0]] != d.OperandType || kinds[d.Result] != d.Type ||
				offsets[d.Args[0]] < 0 || offsets[d.Result] < 0 {
				return false
			}
			switch {
			case d.OperandType.Kind() == reflect.Int && d.Type.Kind() == reflect.Float64:
				n.Op = ex.NumberIntToFloat64
			case d.OperandType.Kind() == reflect.Float64 && d.Type.Kind() == reflect.Int:
				n.Op = ex.NumberFloat64ToInt
			default:
				return false
			}
			n.Dst, n.X = offsets[d.Result], offsets[d.Args[0]]
		case obj.OpStore:
			if len(d.Args) != 2 || d.Args[1] < 0 {
				return false
			}
			if ptr, ok := layout.ptrs[d.Args[0]]; ok {
				if written[d.Args[0]] || kinds[d.Args[1]] != ptr.elem || offsets[d.Args[1]] < 0 {
					return false
				}
				n.Op, n.X, n.Y = ex.NumberStoreScalar, obj.Register(ptr.index), offsets[d.Args[1]]
				continue
			}
			addr, okA := objSlot(d.Args[0])
			if !okA {
				return false
			}
			op := ex.NumberObjectOp{PC: int32(pc), Src: addr}
			if off, kind, ok := scalarOff(d.Args[1]); ok {
				op.Src2, op.Kind1 = off, uint8(kind)
			} else if slot, ok := objSlot(d.Args[1]); ok {
				op.Src2 = slot
				op.Flags |= ex.ObjectSrc2IsObject
			} else {
				return false
			}
			idx := appendObj(op)
			n.Op, n.Obj = ex.NumberStore, idx
		case obj.OpCall:
			if d.Direct == nil && d.Body == nil && !d.Host.IsValid() && d.Call != nil && d.Call.Builtin != nil {
				if d.Call.Builtin.Name() != "len" || len(d.Args) != 1 || d.Result < 0 || d.Dests != nil {
					return false
				}
				src, okS := objSlot(d.Args[0])
				dst, _, okD := scalarOff(d.Result)
				if !okS || !okD || kinds[d.Result] == nil || kinds[d.Result].Kind() != reflect.Int {
					return false
				}
				idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src})
				n.Op, n.Obj = ex.NumberObjectLen, idx
				continue
			}
			if d.Direct != nil || (d.Body == nil && d.Host.IsValid() && d.Call == nil) {
				if d.Dests != nil || (d.Direct != nil && d.Result >= 0 && kinds[d.Result] == nil) {
					return false
				}
				site := ex.NumericHostSite{Direct: d.Direct, ArgRegs: d.Args, ResultReg: d.Result, FastOff: [2]int32{-1, -1}}
				resultOffset := obj.Register(-1)
				if d.Result >= 0 && kinds[d.Result] != nil {
					if offsets[d.Result] < 0 {
						return false
					}
					site.Result = kinds[d.Result]
					site.Kind = site.Result.Kind()
					site.ResultReg = d.Result
					resultOffset = offsets[d.Result]
				}
				if d.Direct == nil {
					ht := d.Host.Type()
					results := 0
					if site.Result != nil {
						results = 1
					}
					if ht.IsVariadic() || ht.NumIn() != len(d.Args) || ht.NumOut() != results || len(d.Args) > 2 {
						return false
					}
					for j, r := range d.Args {
						if kinds[r] == nil || offsets[r] < 0 || ht.In(j) != kinds[r] {
							return false
						}
					}
					if site.Result != nil && ht.Out(0) != site.Result {
						return false
					}
				}
				argTypes := make([]reflect.Type, len(d.Args))
				var dynamicMask uint8
				for j, r := range d.Args {
					if kinds[r] == nil || offsets[r] < 0 {
						return false
					}
					argTypes[j] = kinds[r]
					if written[r] || fn.Stack[r] == nil {
						site.Args = append(site.Args, ex.NumericHostArg{Type: kinds[r], Offset: offsets[r], Slot: r})
						if j < len(site.FastOff) {
							site.FastOff[j] = int32(offsets[r])
							dynamicMask |= 1 << j
						}
					} else if j < len(site.ConstArgs) {
						site.ConstArgs[j] = ex.NumericBits(fn.Stack[r])[0]
					}
				}
				if d.Direct == nil {
					fast, ok := bindNumericHostCall(d.Host, site.Result, argTypes)
					if !ok {
						return false
					}
					site.Fast = fast
				} else if len(d.Args) <= 2 {
					site.FastDirect = ex.BindDirectHostCall(d.Direct, d.Args, argTypes, dynamicMask, site.ResultReg, site.Result, site.Kind)
				}
				site.PC = obj.PC(pc + 1)
				n.Op, n.X, n.Dst = ex.NumberHost, obj.Register(len(plan.Hosts)), resultOffset
				plan.Hosts = append(plan.Hosts, site)
				continue
			}
			target := layouts[d.Body]
			if target == nil || !target.canCall {
				return false
			}
			callee := target.plan
			n.Op, n.Callee = ex.NumberCall, callee
			dests := d.Dests
			if dests == nil && d.Result >= 0 {
				if len(callee.Results) > 1 {
					return false
				}
				if len(callee.Results) == 1 {
					dests = []obj.Register{d.Result}
				}
			}
			for j, r := range d.Args {
				if kinds[r] != callee.Args[j] {
					return false
				}
				if kinds[r] == nil {
					srcSlot, okS := objSlot(r)
					if !okS || j >= len(callee.ArgObjs) || callee.ArgObjs[j] < 0 {
						return false
					}
					n.CallArgs.Objects = append(n.CallArgs.Objects, ex.NumberMove{Dst: obj.Register(callee.ArgObjs[j]), Src: obj.Register(srcSlot)})
					continue
				}
				appendNumberMove(&n.CallArgs, callee.ArgRegs[j], offsets[r])
			}
			for j, r := range dests {
				if r < 0 {
					continue
				}
				if kinds[r] != callee.Results[j] {
					return false
				}
				if target.leaf {
					// The leaf may be bound later, so use its boxed return operands.
					ret := callee.Fallback[len(callee.Fallback)-1]
					src := ret.Args[j]
					if target.kinds[src] != callee.Results[j] {
						return false
					}
					appendNumberMove(&n.CallResults, offsets[r], target.offsets[src])
				} else {
					n.ReturnDests = append(n.ReturnDests, ex.NumberMove{Dst: offsets[r], Src: obj.Register(j)})
				}
			}
			if target.leaf {
				n.Op = ex.NumberCallLeaf
				plan.Scratch = max(plan.Scratch, len(callee.Initial))
				plan.ComplexScratch = max(plan.ComplexScratch, len(callee.InitialComplex))
			}
		case obj.OpMakeMap:
			dst, okD := objSlot(d.Result)
			if !okD || d.Type == nil || d.Type.Kind() != reflect.Map || len(d.Args) > 1 {
				return false
			}
			op := ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: -1, Type: d.Type}
			if len(d.Args) == 1 {
				off, kind, ok := scalarOff(d.Args[0])
				if !ok || kind != reflect.Int {
					return false
				}
				op.Src = off
			}
			idx := appendObj(op)
			n.Op, n.Obj = ex.NumberMakeMap, idx
		case obj.OpMapUpdate:
			if len(d.Args) != 3 || d.Type == nil || d.Type.Kind() != reflect.Map {
				return false
			}
			m, okM := objSlot(d.Args[0])
			if !okM {
				return false
			}
			op := ex.NumberObjectOp{PC: int32(pc), Src: m, Type: d.Type}
			if off, kind, ok := scalarOff(d.Args[1]); ok {
				op.Key, op.Kind1 = off, uint8(kind)
			} else if slot, ok := objSlot(d.Args[1]); ok {
				op.Key = slot
				op.Flags |= ex.ObjectKeyIsObject
			} else {
				return false
			}
			if off, kind, ok := scalarOff(d.Args[2]); ok {
				op.Val, op.Kind2 = off, uint8(kind)
			} else if slot, ok := objSlot(d.Args[2]); ok {
				op.Val = slot
				op.Flags |= ex.ObjectValIsObject
			} else {
				return false
			}
			idx := appendObj(op)
			n.Op, n.Obj = ex.NumberMapUpdate, idx
		case obj.OpRange:
			desc, okR := rangeByReg[d.Result]
			src, okS := objSlot(d.Args[0])
			if !okR || !okS {
				return false
			}
			idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Src: src, Iter: desc.iter, Type: desc.typ})
			n.Op, n.Obj = ex.NumberRange, idx
		case obj.OpNext:
			if d.Next == nil || len(d.Args) != 1 {
				return false
			}
			desc, okR := rangeByReg[d.Args[0]]
			if !okR {
				return false
			}
			op := ex.NumberObjectOp{PC: int32(pc), Iter: desc.iter, OK: -1, Key: -1, Val: -1, KeyBox: desc.keyBox, ValBox: desc.valBox, Type: desc.typ}
			if d.Next.OK >= 0 {
				off, kind, ok := scalarOff(d.Next.OK)
				if !ok || kind != reflect.Bool {
					return false
				}
				op.OK = off
			}
			if d.Next.Key >= 0 {
				if off, kind, ok := scalarOff(d.Next.Key); ok {
					op.Key, op.Kind1 = off, uint8(kind)
				} else if slot, ok := objSlot(d.Next.Key); ok {
					op.Key = slot
					op.Flags |= ex.ObjectKeyIsObject
				} else {
					return false
				}
			}
			if d.Next.Value >= 0 {
				if off, kind, ok := scalarOff(d.Next.Value); ok {
					op.Val, op.Kind2 = off, uint8(kind)
				} else if slot, ok := objSlot(d.Next.Value); ok {
					op.Val = slot
					op.Flags |= ex.ObjectValIsObject
				} else {
					return false
				}
			}
			idx := appendObj(op)
			n.Op, n.Obj = ex.NumberNext, idx
		case obj.OpAlloc:
			dst, okD := objSlot(d.Result)
			if !okD || d.Type == nil || d.Type.Kind() != reflect.Pointer {
				return false
			}
			idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Type: d.Type})
			n.Op, n.Obj = ex.NumberAlloc, idx
		case obj.OpFieldAddr:
			if d.ZeroField || d.OperandType == nil || d.OperandType.Kind() != reflect.Pointer || len(d.Args) != 1 {
				return false
			}
			if info, ok := fieldFuse[pc]; ok {
				un := &plan.Fallback[pc+1]
				dst, _, okD := scalarOff(un.Result)
				base, okB := objSlot(info.base)
				if !okD || !okB {
					return false
				}
				idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: base, Index: info.off, Type: info.typ})
				n.Op, n.Obj = ex.NumberFieldLoadScalar, idx
				handled[pc+1] = true
				plan.Code[pc+1].Op = ex.NumberNop
				continue
			}
			if pc+1 < len(plan.Fallback) && !handled[pc+1] && !blockStart[pc+1] && !plan.Fallback[pc+1].Skip &&
				d.OperandType.Elem().Kind() == reflect.Struct && d.Result >= 0 {
				un := &plan.Fallback[pc+1]
				if un.Op == obj.OpUnOp && un.Token == token.ILLEGAL && un.Scalar == nil &&
					un.Type != nil && ex.NumericType(un.Type) &&
					un.Type.Kind() != reflect.Complex64 && un.Type.Kind() != reflect.Complex128 &&
					len(un.Args) == 1 && un.Args[0] == d.Result && un.Result >= 0 &&
					int(d.Result) < len(fallbackReads) && fallbackReads[d.Result] == 1 {
					if dst, _, okD := scalarOff(un.Result); okD && kinds[un.Result] == un.Type {
						if base, okB := objSlot(d.Args[0]); okB && int(d.Index) >= 0 && int(d.Index) < d.OperandType.Elem().NumField() {
							field := d.OperandType.Elem().Field(int(d.Index))
							if field.Type == un.Type {
								idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: base, Index: int32(field.Offset), Type: field.Type})
								n.Op, n.Obj = ex.NumberFieldLoadScalar, idx
								handled[pc+1] = true
								plan.Code[pc+1].Op = ex.NumberNop
								continue
							}
						}
					}
				}
			}
			src, okS := objSlot(d.Args[0])
			dst, okD := objSlot(d.Result)
			if !okS || !okD || int(d.Index) < 0 || int(d.Index) >= d.OperandType.Elem().NumField() {
				return false
			}
			field := d.OperandType.Elem().Field(int(d.Index))
			idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src, Index: int32(field.Offset), Type: field.Type})
			n.Op, n.Obj = ex.NumberFieldAddr, idx
		case obj.OpSlice:
			if len(d.Args) != 4 || d.Args[1] != -1 || d.Args[2] != -1 || d.Args[3] != -1 {
				return false
			}
			src, okS := objSlot(d.Args[0])
			dst, okD := objSlot(d.Result)
			if !okS || !okD || d.Type == nil || d.Type.Kind() != reflect.Slice {
				return false
			}
			idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src, Type: d.Type})
			n.Op, n.Obj = ex.NumberSlice, idx
		case obj.OpIndexAddr:
			if len(d.Args) != 2 {
				return false
			}
			src, okS := objSlot(d.Args[0])
			off, kind, okI := scalarOff(d.Args[1])
			if !okS || !okI || kind != reflect.Int {
				return false
			}
			if pc+1 < len(plan.Fallback) && !handled[pc+1] && !blockStart[pc+1] && !plan.Fallback[pc+1].Skip {
				d2 := &plan.Fallback[pc+1]
				if d2.Op == obj.OpUnOp && d2.Token == token.ILLEGAL && d2.Scalar == nil &&
					d2.Type != nil && ex.NumericType(d2.Type) &&
					d2.Type.Kind() != reflect.Complex64 && d2.Type.Kind() != reflect.Complex128 &&
					len(d2.Args) == 1 && d2.Args[0] == d.Result && d2.Result >= 0 &&
					int(d.Result) < len(fallbackReads) && fallbackReads[d.Result] == 1 {
					if dst, _, okD := scalarOff(d2.Result); okD && kinds[d2.Result] == d2.Type {
						idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src, Src2: off, Type: d2.Type, Kind1: uint8(kind)})
						n.Op, n.Obj = ex.NumberSliceLoad, idx
						handled[pc+1] = true
						plan.Code[pc+1].Op = ex.NumberNop
						continue
					}
				}
			}
			dst, okD := objSlot(d.Result)
			if !okD {
				return false
			}
			idx := appendObj(ex.NumberObjectOp{PC: int32(pc), Dst: dst, Src: src, Src2: off, Kind1: uint8(kind)})
			n.Op, n.Obj = ex.NumberIndexAddr, idx
		default:
			return false
		}
	}
	return true
}

// fuseNumericBranches folds a comparison consumed only by the following
// conditional branch into a single branch instruction. The original branch
// becomes a Nop so fallback PCs and block targets remain unchanged.
func fuseNumericBranches(plan *ex.NumericCode) {
	if len(plan.Code) < 2 {
		return
	}
	uses := numericNarrowUses(plan)
	targeted := make([]bool, len(plan.Code))
	targeted[0] = true
	for _, d := range plan.Code {
		switch d.Op {
		case ex.NumberJump:
			if int(d.PCs[0]) >= 0 && int(d.PCs[0]) < len(targeted) {
				targeted[d.PCs[0]] = true
			}
		case ex.NumberIf:
			for _, pc := range d.PCs {
				if int(pc) >= 0 && int(pc) < len(targeted) {
					targeted[pc] = true
				}
			}
		}
	}
	for i := 0; i+1 < len(plan.Code); i++ {
		cmp, next := &plan.Code[i], &plan.Code[i+1]
		if next.Op != ex.NumberIf || cmp.Dst < 0 || int(cmp.Dst) >= len(uses) || next.X != cmp.Dst || targeted[i+1] || uses[cmp.Dst] != 1 {
			continue
		}
		branch, ok := numericBranch(cmp.Op)
		if !ok {
			continue
		}
		cmp.Op = branch
		cmp.Blocks, cmp.PCs = next.Blocks, next.PCs
		next.Op = ex.NumberNop
		next.X, next.Y = 0, 0
	}
}

func buildNumberFast(plan *ex.NumericCode) {
	codeToFast := make([]int32, len(plan.Code)+1)
	fast := make([]ex.NumberFast, 0, len(plan.Code))
	for i, d := range plan.Code {
		// A target on a Nop enters at the next emitted instruction.
		codeToFast[i] = int32(len(fast))
		if d.Op == ex.NumberNop {
			continue
		}
		f := ex.NumberFast{Op: d.Op, Dst: int32(d.Dst), X: int32(d.X), Y: int32(d.Y), Z: int32(d.Z)}
		switch d.Op {
		case ex.NumberPhi:
			f.Op, f.X = ex.NumberPhi, int32(i)
			for j := range d.Edges {
				if len(d.Edges[j].Objects) != 0 {
					f.Op, f.X = ex.NumberFastSlow, int32(i)
					break
				}
			}
		case ex.NumberHost:
			if site := &plan.Hosts[d.X]; site.Fast != nil || site.FastDirect != nil {
				f.Op, f.X = ex.NumberFastHost, int32(d.X)
				plan.HasFastHost = true
			} else {
				f.Op, f.X = ex.NumberFastSlow, int32(i)
			}
		case ex.NumberHostAddFloat64, ex.NumberHostAddInt:
			plan.HasFastHost = true
		case ex.NumberScalar:
			f.Op, f.X = ex.NumberFastScalar, int32(i)
		case ex.NumberReturn, ex.NumberCall, ex.NumberCallLeaf,
			ex.NumberObjectDeref, ex.NumberObjectLen, ex.NumberMakeMap,
			ex.NumberStore, ex.NumberMapUpdate, ex.NumberRange, ex.NumberNext,
			ex.NumberAlloc, ex.NumberFieldAddr, ex.NumberSlice, ex.NumberIndexAddr,
			ex.NumberObjectDerefScalar, ex.NumberObjectCompare, ex.NumberSliceLoad, ex.NumberFieldLoadScalar:
			f.Op, f.X = ex.NumberFastSlow, int32(i)
		}
		fast = append(fast, f)
	}
	codeToFast[len(plan.Code)] = int32(len(fast))
	fastCode := make([]int32, len(fast))
	for i, d := range plan.Code {
		if d.Op == ex.NumberNop {
			continue
		}
		fi := codeToFast[i]
		fastCode[fi] = int32(i)
		if d.Op == ex.NumberHostAddFloat64 || d.Op == ex.NumberHostAddInt {
			fastCode[fi]++
		}
		f := &fast[fi]
		switch d.Op {
		case ex.NumberJump:
			f.Target0 = codeToFast[d.PCs[0]]
			f.Block0 = d.Blocks[0]
		case ex.NumberIf, ex.NumberBranchLess, ex.NumberBranchEqual,
			ex.NumberBranchLeq, ex.NumberBranchGtr, ex.NumberBranchGeq, ex.NumberBranchNotEqual,
			ex.NumberBranchFloat64Less, ex.NumberBranchFloat64Leq, ex.NumberBranchFloat64Gtr,
			ex.NumberBranchFloat64Geq, ex.NumberBranchFloat64Equal, ex.NumberBranchFloat64NotEqual,
			ex.NumberBranchLessAdd, ex.NumberBranchEqualAdd,
			ex.NumberBranchLeqAdd, ex.NumberBranchGtrAdd, ex.NumberBranchGeqAdd, ex.NumberBranchNotEqualAdd,
			ex.NumberBranchFloat64LessAdd, ex.NumberBranchFloat64LeqAdd, ex.NumberBranchFloat64GtrAdd,
			ex.NumberBranchFloat64GeqAdd, ex.NumberBranchFloat64EqualAdd, ex.NumberBranchFloat64NotEqualAdd:
			f.Target0 = codeToFast[d.PCs[0]]
			f.Target1 = codeToFast[d.PCs[1]]
			f.Block0, f.Block1 = d.Blocks[0], d.Blocks[1]
		}
	}
	plan.Fast = fast
	plan.FastCode = fastCode
}

func numericBranch(op ex.NumberOp) (ex.NumberOp, bool) {
	switch op {
	case ex.NumberLess:
		return ex.NumberBranchLess, true
	case ex.NumberEqual:
		return ex.NumberBranchEqual, true
	case ex.NumberLeq:
		return ex.NumberBranchLeq, true
	case ex.NumberGtr:
		return ex.NumberBranchGtr, true
	case ex.NumberGeq:
		return ex.NumberBranchGeq, true
	case ex.NumberNotEqual:
		return ex.NumberBranchNotEqual, true
	case ex.NumberFloat64Less:
		return ex.NumberBranchFloat64Less, true
	case ex.NumberFloat64Leq:
		return ex.NumberBranchFloat64Leq, true
	case ex.NumberFloat64Gtr:
		return ex.NumberBranchFloat64Gtr, true
	case ex.NumberFloat64Geq:
		return ex.NumberBranchFloat64Geq, true
	case ex.NumberFloat64Equal:
		return ex.NumberBranchFloat64Equal, true
	case ex.NumberFloat64NotEqual:
		return ex.NumberBranchFloat64NotEqual, true
	}
	return 0, false
}

// Negative indices encode complex registers as the complement of their index.
// Calls resolve the class at bind time, so their move loops use direct indexing.
func appendNumberMove(m *ex.NumberMoves, dst, src obj.Register) {
	if dst < 0 {
		m.Complex = append(m.Complex, ex.NumberMove{Dst: ^dst, Src: ^src})
	} else {
		m.Narrow = append(m.Narrow, ex.NumberMove{Dst: dst, Src: src})
	}
}

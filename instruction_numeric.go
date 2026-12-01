//go:build instruction

package ixgo

import (
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"math"
	"reflect"
	"sync/atomic"
)

type bytecodeExecution struct {
	dispatch        []dispatchInstruction
	numeric         *numericPlan
	dispatchRecover int32
}

func (p *function) hasBytecodeDispatch() bool    { return len(p.dispatch) != 0 }
func (p *function) clearBytecodeExecution()      { p.dispatch = nil; p.numeric = nil }
func (p *function) setBytecodeRecover(pc int32)  { p.dispatchRecover = pc }
func (p *function) bytecodeRecoverOffset() int32 { return p.dispatchRecover }

// Numeric buffers exist only in instruction-enabled builds.
type numericFrameStorage struct {
	returnPC     int32
	child        *frame
	slots, phi   []uint64
	numericDirty []bool
}

type numericInstruction struct {
	op            obj.Opcode
	result, x, y  obj.Register
	left, right   [2]uint64
	run           func([]uint64, *numericInstruction)
	aux           interface{}
	host          *dispatchInstruction
	logicalResult obj.Register
	invoke        *dispatchRuntimeInvoke
	index         *numericIndexPlan
	length        *numericLengthPlan
	memory        *numericMemoryPlan
	call          *numericCallPlan
	reads, writes []obj.Register
}

type numericPlan struct {
	leaf          bool
	leafBranches  bool
	registerTypes []reflect.Type
	resultTypes   []reflect.Type
	code          []numericInstruction
	initial       []uint64
	types         map[obj.Register]reflect.Type
	registers     []obj.Register
	offsets       []obj.Register
	widths        []uint8
}

func numericType(t reflect.Type) bool {
	if t == nil {
		return false
	}
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true
	}
	return false
}

func numericBits(v value) (out [2]uint64) {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Bool:
		if r.Bool() {
			out[0] = 1
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		out[0] = uint64(r.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		out[0] = r.Uint()
	case reflect.Float32:
		out[0] = uint64(math.Float32bits(float32(r.Float())))
	case reflect.Float64:
		out[0] = math.Float64bits(r.Float())
	case reflect.Complex64:
		c := r.Complex()
		out[0] = uint64(math.Float32bits(float32(real(c)))) | uint64(math.Float32bits(float32(imag(c))))<<32
	case reflect.Complex128:
		c := r.Complex()
		out[0], out[1] = math.Float64bits(real(c)), math.Float64bits(imag(c))
	default:
		panic("invalid numeric boundary value")
	}
	return
}

func numericValue(t reflect.Type, bits []uint64) value {
	if t.PkgPath() == "" {
		switch t.Kind() {
		case reflect.Bool:
			return bits[0] != 0
		case reflect.Int:
			return int(bits[0])
		case reflect.Int8:
			return int8(bits[0])
		case reflect.Int16:
			return int16(bits[0])
		case reflect.Int32:
			return int32(bits[0])
		case reflect.Int64:
			return int64(bits[0])
		case reflect.Uint:
			return uint(bits[0])
		case reflect.Uint8:
			return uint8(bits[0])
		case reflect.Uint16:
			return uint16(bits[0])
		case reflect.Uint32:
			return uint32(bits[0])
		case reflect.Uint64:
			return bits[0]
		case reflect.Uintptr:
			return uintptr(bits[0])
		case reflect.Float32:
			return math.Float32frombits(uint32(bits[0]))
		case reflect.Float64:
			return math.Float64frombits(bits[0])
		case reflect.Complex64:
			return complex(math.Float32frombits(uint32(bits[0])), math.Float32frombits(uint32(bits[0]>>32)))
		case reflect.Complex128:
			return complex(math.Float64frombits(bits[0]), math.Float64frombits(bits[1]))
		}
	}
	r := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		r.SetBool(bits[0] != 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		r.SetInt(int64(bits[0]))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		r.SetUint(bits[0])
	case reflect.Float32:
		r.SetFloat(float64(math.Float32frombits(uint32(bits[0]))))
	case reflect.Float64:
		r.SetFloat(math.Float64frombits(bits[0]))
	case reflect.Complex64:
		r.SetComplex(complex(float64(math.Float32frombits(uint32(bits[0]))), float64(math.Float32frombits(uint32(bits[0]>>32)))))
	case reflect.Complex128:
		r.SetComplex(complex(math.Float64frombits(bits[0]), math.Float64frombits(bits[1])))
	}
	return r.Interface()
}

// bindNumericPlan rebuilds optimized executors from resolved, SSA-free inputs.
// Bind before publishing the function or creating numeric call layouts.
func bindNumericPlan(p *function, input numericBindingInput) {
	p.numeric = nil
	if !numericBindingEnabled(p) || len(input.boundaries) != len(p.Code) || len(input.results) != p.nres {
		return
	}
	plan := &numericPlan{types: input.types, resultTypes: input.results, registers: make([]obj.Register, 0, len(input.types))}

	plan.offsets = make([]obj.Register, len(p.stack))
	plan.widths = make([]uint8, len(p.stack))
	plan.registerTypes = make([]reflect.Type, len(p.stack))
	size := 0
	for j := range p.stack {
		plan.offsets[j] = obj.Register(size)
		width := 0
		if t := plan.types[obj.Register(j)]; numericType(t) {
			plan.registerTypes[j] = t
			width = 1
			if t.Kind() == reflect.Complex128 {
				width = 2
			}
			plan.registers = append(plan.registers, obj.Register(j))
		}
		plan.widths[j] = uint8(width)
		size += width
	}
	plan.code = make([]numericInstruction, len(p.Code))
	var boundaryRegisters []obj.Register
	for pc := range p.Code {
		d := &p.Code[pc]
		result, args := d.Result, d.Args
		if d.RuntimeBound {
			result, args = d.RuntimeResult, d.RuntimeArgs
		}
		n := numericInstruction{op: d.Op, result: -1, logicalResult: result}
		if result >= 0 {
			n.result = plan.offsets[result]
		}
		if len(args) > 0 && args[0] >= 0 {
			n.x = plan.offsets[args[0]]
		}
		if len(args) > 1 && args[1] >= 0 {
			n.y = plan.offsets[args[1]]
		}
		switch d.Op {
		case obj.OpBinOp:
			aux := d.Aux.(binaryOpAux)
			if !numericType(aux.Type) {
				n.host = &p.dispatch[pc]
				break
			}
			if aux.Constant[0] {
				n.left = numericBits(aux.Values[0])
			}
			if aux.Constant[1] {
				n.right = numericBits(aux.Values[1])
			}
			n.run = bindNumericOperation(d)
			if n.run == nil {
				n.host = &p.dispatch[pc]
			}
		case obj.OpIndex, obj.OpIndexAddr:
			a := d.Aux.(indexAux)
			source, index := a.RuntimeSource, a.RuntimeIndex
			if !d.RuntimeBound && len(args) >= 2 {
				source, index = args[0], args[1]
			}
			if source >= 0 && index >= 0 && numericType(plan.types[index]) {
				n.index = &numericIndexPlan{source: source, index: plan.offsets[index], indexType: plan.types[index], result: result, slot: n.result, address: d.Op == obj.OpIndexAddr, sourceInfo: d.Source}
				if d.Op == obj.OpIndex && !numericType(a.Target) {
					n.index = nil
				}
			}
			if n.index == nil {
				n.host = &p.dispatch[pc]
			}
		case obj.OpStore:
			a := d.Aux.(storeAux)
			source, address := a.RuntimeValue, a.RuntimeAddress
			if !d.RuntimeBound && len(args) >= 2 {
				address, source = args[0], args[1]
			}
			if numericType(a.Value) && source >= 0 {
				n.memory = &numericMemoryPlan{address: address, slot: plan.offsets[source], typ: a.Value, store: true, source: d.Source}
			} else {
				n.host = &p.dispatch[pc]
			}
		case obj.OpUnOp:
			aux := d.Aux.(unaryOpAux)
			if aux.Op == token.MUL && aux.Type != nil && aux.Type.Kind() == reflect.Ptr && numericType(aux.Type.Elem()) {
				address := args[0]
				n.memory = &numericMemoryPlan{address: address, slot: n.result, typ: aux.Type.Elem(), global: aux.Global, value: aux.Value}
				break
			}
			if !numericType(aux.Type) {
				n.host = &p.dispatch[pc]
				break
			}
			if aux.Constant {
				n.left = numericBits(aux.Value)
			}
			n.run = bindNumericOperation(d)
			if n.run == nil {
				n.host = &p.dispatch[pc]
			}
		case obj.OpConvert, obj.OpChangeType:
			aux := d.Aux.(conversionAux)
			source := aux.RuntimeSource
			if !d.RuntimeBound && len(args) > 0 {
				source = args[0]
			}
			if source >= 0 && numericType(aux.Source) && numericType(aux.Target) {
				n.x = plan.offsets[source]
				if aux.Source.Kind() == reflect.Bool && aux.Target.Kind() == reflect.Bool {
					n.run = numericCopyBool
				} else {
					n.run = bindNumericConversion(aux)
				}
			}
			if n.run == nil {
				n.host = &p.dispatch[pc]
			}
		case obj.OpPhi:
			aux := d.Aux.(phiAux)
			if d.RuntimeBound {
				aux.Results, aux.Edges = aux.RuntimeResults, aux.RuntimeEdges
			}
			for _, r := range aux.Results {
				if !numericType(plan.types[r]) {
					n.host = &p.dispatch[pc]
					break
				}
			}

			if n.host != nil {
				break
			}
			phi := numericPhiPlan{preds: aux.Preds, results: aux.Results, direct: phiDirectAssignment(aux.Results, aux.Edges)}
			phi.moves = make([][]numericMove, len(aux.Preds))
			moves := make([]numericMove, len(aux.Preds)*len(aux.Results))
			for j := range aux.Preds {
				phi.moves[j] = moves[j*len(aux.Results) : (j+1)*len(aux.Results) : (j+1)*len(aux.Results)]
				for k, r := range aux.Results {
					phi.moves[j][k] = numericMove{plan.offsets[r], plan.offsets[aux.Edges[k][j]], int(plan.widths[r])}
				}
			}
			n.aux = &phi
		case obj.OpCall:
			if a, ok := d.Aux.(builtinCallAux); ok && (a.Name == "len" || a.Name == "cap") {
				arguments := a.Arguments
				if d.RuntimeBound {
					arguments = a.Runtime.Arguments
				}
				if len(arguments) == 1 {
					n.length = &numericLengthPlan{source: arguments[0], slot: n.result, capacity: a.Name == "cap"}
				}
			}

			if invoke, ok := p.dispatch[pc].aux.(*dispatchRuntimeInvoke); ok {
				n.invoke = invoke
			}
			if aux, ok := d.Aux.(bodyCallAux); ok && aux.Body != nil && aux.Body.nenv == 0 && aux.Body.Recover == nil {
				call := &numericCallPlan{body: aux.Body, result: result, args: aux.Arguments, dests: aux.ExtractResults}
				if d.RuntimeBound {
					call.args, call.dests = aux.runtime.Arguments, aux.runtime.ExtractResults
				}
				n.call = call
			}
			n.host = &p.dispatch[pc]
		case obj.OpIf:
			n.aux = d.Aux.(ifAux)
		case obj.OpJump:
			n.aux = d.Aux.(jumpAux)
		case obj.OpReturn:
			aux := d.Aux.(returnAux)
			if d.RuntimeBound && aux.RuntimeResults != nil {
				args = aux.RuntimeResults
			}
			if len(args) > aux.Results {
				args = args[:aux.Results]
			}
			n.aux = append([]obj.Register(nil), args...)
		default:
			n.host = &p.dispatch[pc]
		}
		if n.host != nil {
			reads, writes := input.boundaries[pc].reads, input.boundaries[pc].writes
			if cap(boundaryRegisters)-len(boundaryRegisters) < len(reads)+len(writes) {
				boundaryRegisters = make([]obj.Register, 0, max(64, len(reads)+len(writes)))
			}
			start := len(boundaryRegisters)
			for _, r := range reads {
				if r >= 0 && int(r) < len(plan.widths) && plan.widths[r] != 0 {
					boundaryRegisters = append(boundaryRegisters, r)
				}
			}
			n.reads = boundaryRegisters[start:len(boundaryRegisters):len(boundaryRegisters)]
			start = len(boundaryRegisters)
			for _, r := range writes {
				if r >= 0 && int(r) < len(plan.widths) && plan.widths[r] != 0 {
					boundaryRegisters = append(boundaryRegisters, r)
				}
			}
			n.writes = boundaryRegisters[start:len(boundaryRegisters):len(boundaryRegisters)]
		}
		plan.code[pc] = n
	}
	plan.initial = make([]uint64, size)
	for r, t := range plan.types {
		if !numericType(t) || r < 0 || int(r) >= len(p.stack) || p.stack[r] == nil {
			continue
		}
		b := numericBits(p.stack[r])
		copy(plan.initial[plan.offsets[r]:], b[:plan.widths[r]])
	}
	// Bounded acyclic, non-panicking arithmetic can execute without a frame.
	plan.leaf = len(plan.code) > 0 && len(plan.code) <= 32 && plan.code[len(plan.code)-1].op == obj.OpReturn
	for pc := range plan.code {
		n := &plan.code[pc]
		if n.host != nil || n.memory != nil || n.index != nil || n.length != nil {
			plan.leaf = false
			break
		}
		switch n.op {
		case obj.OpBinOp:
			switch p.Code[pc].Aux.(binaryOpAux).Op {
			case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			default:
				plan.leaf = false
			}
		case obj.OpUnOp:
			switch p.Code[pc].Aux.(unaryOpAux).Op {
			case token.ADD, token.SUB, token.NOT, token.XOR:
			default:
				plan.leaf = false
			}
		case obj.OpConvert, obj.OpChangeType:
		case obj.OpIf:
			plan.leafBranches = true
			a := n.aux.(ifAux)
			for _, b := range a.Targets {
				if p.Blocks[b] <= pc {
					plan.leaf = false
				}
			}
		case obj.OpJump:
			plan.leafBranches = true
			if p.Blocks[n.aux.(jumpAux).Target] <= pc {
				plan.leaf = false
			}
		case obj.OpReturn:
		default:
			plan.leaf = false
		}
	}
	p.numeric = plan
}

func prepareNumeric(fr *frame) []uint64 {
	p, plan := fr.pfn, fr.pfn.numeric
	if fr.extension == nil {
		fr.extension = &frameExtension{}
	}
	if cap(fr.extension.slots) < len(plan.initial) {
		fr.extension.slots = make([]uint64, len(plan.initial))
	}
	slots := fr.extension.slots[:len(plan.initial)]
	copy(slots, plan.initial)
	if cap(fr.extension.numericDirty) < len(p.stack) {
		fr.extension.numericDirty = make([]bool, len(p.stack))
	}
	dirty := fr.extension.numericDirty[:len(p.stack)]
	clear(dirty)
	importNumeric(fr, plan, slots)

	return slots
}

func runNumeric(fr *frame) { prepareNumeric(fr); executeNumeric(fr, false) }

func executeNumeric(fr *frame, rawReturn bool) {
	p, plan := fr.pfn, fr.pfn.numeric
	slots := fr.extension.slots[:len(plan.initial)]
	dirty := fr.extension.numericDirty[:len(p.stack)]
	pc := fr.ipc
	defer func() { fr.ipc = pc }()
	for pc != -1 && atomic.LoadInt32(&p.Interp.exited) == 0 {
		n := &plan.code[pc]
		pc++
		if n.index != nil {
			fr.ipc = pc
			executeNumericIndex(fr, slots, n.index)
			if !n.index.address {
				dirty[n.logicalResult] = true
			}
			continue
		}
		if n.length != nil {
			fr.ipc = pc
			v := reflect.ValueOf(fr.reg(n.length.source))
			length := 0
			if n.length.capacity {
				length = v.Cap()
			} else {
				length = v.Len()
			}
			slots[n.length.slot] = uint64(length)
			dirty[n.logicalResult] = true
			continue
		}
		if n.memory != nil {
			fr.ipc = pc
			executeNumericMemory(fr, slots, n.memory)
			if !n.memory.store {
				dirty[n.logicalResult] = true
			}
			continue
		}
		if n.invoke != nil {
			fr.ipc = pc
			if plan.widths[n.invoke.target] != 0 && dirty[n.invoke.target] {
				flushNumeric(fr, plan, slots, dirty, []obj.Register{n.invoke.target})
			}
			method := resolveDispatchRuntimeInvoke(fr, n.invoke)
			if method.body != nil {
				call := method.numeric.Load()
				if call == nil {
					candidate := &numericCallPlan{body: method.body, args: method.args, dests: method.dests, result: method.result}
					method.numeric.CompareAndSwap(nil, candidate)
					call = method.numeric.Load()
				}
				if callNumeric(fr, plan, slots, dirty, call) {
					continue
				}
			}
		}
		if n.call != nil {
			fr.ipc = pc
			if callNumeric(fr, plan, slots, dirty, n.call) {
				continue
			}
		}
		if n.host != nil {
			flushNumeric(fr, plan, slots, dirty, n.reads)
			fr.ipc = pc
			executeNumericBoundary(fr, n.host)
			pc = fr.ipc
			for _, r := range n.writes {
				if fr.stack[r] == nil {
					continue
				}
				b := numericBits(fr.stack[r])
				copy(slots[plan.offsets[r]:], b[:plan.widths[r]])
				dirty[r] = false
			}
			continue
		}
		switch n.op {

		case obj.OpBinOp, obj.OpUnOp, obj.OpConvert, obj.OpChangeType:
			n.run(slots, n)
			dirty[n.logicalResult] = true
		case obj.OpJump:
			fr.pred, fr.block = fr.block, n.aux.(jumpAux).Target
			pc = int32(p.Blocks[fr.block])
		case obj.OpIf:
			a := n.aux.(ifAux)
			condition := a.Condition
			if !a.Constant {
				condition = slots[n.x] != 0
			}
			target := a.Targets[1]
			if condition {
				target = a.Targets[0]
			}
			fr.pred, fr.block = fr.block, target
			pc = int32(p.Blocks[target])
		case obj.OpPhi:
			phi := n.aux.(*numericPhiPlan)
			for _, r := range phi.results {
				dirty[r] = true
			}
			for j, pred := range phi.preds {
				if pred != fr.pred {
					continue
				}
				moves := phi.moves[j]
				if phi.direct {
					for _, m := range moves {
						copy(slots[m.dst:m.dst+obj.Register(m.width)], slots[m.src:m.src+obj.Register(m.width)])
					}
				} else {
					count := 0
					for _, m := range moves {
						count += m.width
					}
					if cap(fr.extension.phi) < count {
						fr.extension.phi = make([]uint64, count)
					}
					temp := fr.extension.phi[:count]
					offset := 0
					for _, m := range moves {
						copy(temp[offset:], slots[m.src:m.src+obj.Register(m.width)])
						offset += m.width
					}
					offset = 0
					for _, m := range moves {
						copy(slots[m.dst:m.dst+obj.Register(m.width)], temp[offset:offset+m.width])
						offset += m.width
					}
				}
				break
			}
		case obj.OpReturn:
			if rawReturn {
				// The caller copies directly from the selected return operands.
				fr.extension.returnPC = pc - 1
				pc = -1
				continue
			}
			for j, r := range n.aux.([]obj.Register) {
				if plan.widths[r] != 0 {
					fr.stack[j] = numericValue(plan.resultTypes[j], slots[plan.offsets[r]:plan.offsets[r]+obj.Register(plan.widths[r])])
				} else {
					fr.stack[j] = fr.stack[r]
				}
			}
			pc = -1
		}
	}
}

type numericMove struct {
	dst, src obj.Register
	width    int
}
type numericPhiPlan struct {
	preds   []int32
	results []obj.Register
	moves   [][]numericMove
	direct  bool
}

// Host executors observe ordinary Go values; raw arithmetic remains unboxed between boundaries.
func flushNumeric(fr *frame, plan *numericPlan, slots []uint64, dirty []bool, registers []obj.Register) {
	for _, r := range registers {
		if !dirty[r] {
			continue
		}
		offset := plan.offsets[r]
		fr.stack[r] = numericValue(plan.registerTypes[r], slots[offset:offset+obj.Register(plan.widths[r])])
		dirty[r] = false
	}
}
func importNumeric(fr *frame, plan *numericPlan, slots []uint64) {
	for r := obj.Register(fr.pfn.nres); r < obj.Register(fr.pfn.nres+fr.pfn.narg); r++ {
		if plan.widths[r] == 0 {
			continue
		}
		if fr.stack[r] == nil {
			continue
		}
		b := numericBits(fr.stack[r])
		copy(slots[plan.offsets[r]:], b[:plan.widths[r]])
	}
}

// A shared immutable sentinel caches a rejected layout after target planning.
var rejectedNumericCallLayout = &numericCallLayout{}

type numericCallLayout struct {
	args, results           []numericMove
	objects                 []numericObjectArgument
	dirtyArgs, dirtyResults []obj.Register
}
type numericObjectArgument struct{ dst, src obj.Register }

type numericCallPlan struct {
	layout      atomic.Pointer[numericCallLayout]
	body        *function
	args, dests []obj.Register
	result      obj.Register
}

// Numeric bodies keep their arguments and results unboxed across the call.
func callNumeric(caller *frame, plan *numericPlan, slots []uint64, dirty []bool, call *numericCallPlan) bool {
	body := call.body
	target := body.numeric
	if target == nil || body.nenv != 0 || body.Recover != nil || len(call.args) != body.narg {
		return false
	}
	layout := call.layout.Load()
	if layout == nil {
		layout = bindNumericCallLayout(plan, target, call)
		if layout == nil {
			layout = rejectedNumericCallLayout
		}
		call.layout.CompareAndSwap(nil, layout)
	}
	if layout == rejectedNumericCallLayout {
		return false
	}
	if target.leaf {
		if cap(caller.extension.phi) < len(target.initial) {
			caller.extension.phi = make([]uint64, len(target.initial))
		}
		raw := caller.extension.phi[:len(target.initial)]
		copy(raw, target.initial)
		for _, m := range layout.args {
			if m.width == 1 {
				raw[m.dst] = slots[m.src]
			} else {
				copy(raw[m.dst:m.dst+obj.Register(m.width)], slots[m.src:m.src+obj.Register(m.width)])
			}
		}
		var results []obj.Register
		if !target.leafBranches {
			for j := 0; j < len(target.code)-1; j++ {
				n := &target.code[j]
				n.run(raw, n)
			}
			results = target.code[len(target.code)-1].aux.([]obj.Register)
		} else {
			results = executeNumericLeafBranches(raw, body)
		}
		for j, src := range results {
			dst := call.result
			if body.nres > 1 {
				dst = call.dests[j]
			}
			if dst < 0 {
				continue
			}
			w := obj.Register(plan.widths[dst])
			copy(slots[plan.offsets[dst]:plan.offsets[dst]+w], raw[target.offsets[src]:target.offsets[src]+w])
			dirty[dst] = true
		}
		return true
	}
	child := allocNumericChild(caller, body)
	// Initialize raw storage without reading stale boxed arguments from a pooled frame.
	if child.extension == nil {
		child.extension = &frameExtension{}
	}
	if cap(child.extension.slots) < len(target.initial) {
		child.extension.slots = make([]uint64, len(target.initial))
	}
	raw := child.extension.slots[:len(target.initial)]
	copy(raw, target.initial)
	if cap(child.extension.numericDirty) < len(body.stack) {
		child.extension.numericDirty = make([]bool, len(body.stack))
	}
	clear(child.extension.numericDirty[:len(body.stack)])
	for _, m := range layout.args {
		if m.width == 1 {
			raw[m.dst] = slots[m.src]
		} else {
			copy(raw[m.dst:m.dst+obj.Register(m.width)], slots[m.src:m.src+obj.Register(m.width)])
		}
	}
	for _, r := range layout.dirtyArgs {
		child.extension.numericDirty[r] = true
	}
	for _, m := range layout.objects {
		child.stack[m.dst] = caller.reg(m.src)
	}
	executeNumeric(child, true)
	if child.ipc == -1 {
		results := target.code[child.extension.returnPC].aux.([]obj.Register)
		for _, m := range layout.results {
			src := target.offsets[results[m.src]]
			if m.width == 1 {
				slots[m.dst] = raw[src]
			} else {
				copy(slots[m.dst:m.dst+obj.Register(m.width)], raw[src:src+obj.Register(m.width)])
			}
		}
		for _, r := range layout.dirtyResults {
			dirty[r] = true
		}
	}
	releaseNumericChild(caller, child)
	return true
}

func numericCopyBool(slots []uint64, n *numericInstruction) { slots[n.result] = slots[n.x] }

// Boundaries share the direct dispatch executors and retain typed Go object storage.
func executeNumericBoundary(fr *frame, d *dispatchInstruction) {
	switch d.op {
	case dispatchObject:
		executeDispatchObject(fr, d.aux)
	case dispatchRuntime:
		executeDispatchRuntime(fr, d.aux)
	case dispatchConversion:
		executeDispatchConversion(fr, d.aux.(*dispatchConversionPlan))
	case dispatchScalarValue:
		p := d.aux.(*dispatchScalarPlan)
		p.run(fr, p)
	case dispatchBinaryValue:
		executeBinaryDispatch(fr, d.aux.(*typedInstruction))
	case dispatchUnaryValue:
		executeUnaryDispatch(fr, d.aux.(*typedInstruction))
	default:
		fr.ipc--
		dispatchLoop(fr, true)
	}
}

type numericMemoryPlan struct {
	source        obj.Source
	address, slot obj.Register
	typ           reflect.Type
	store, global bool
	value         value
}

func executeNumericMemory(fr *frame, slots []uint64, p *numericMemoryPlan) {
	address := p.value
	if !p.global {
		address = fr.reg(p.address)
	}
	v := reflect.ValueOf(address).Elem()
	if !v.IsValid() {
		d := &fr.pfn.dispatch[fr.ipc-1]
		if p.store {
			panic(fr.runtimeError(&p.source, "invalid memory address or nil pointer dereference"))
		}
		// The direct unary executor retains the precise source diagnostic.
		executeNumericBoundary(fr, d)
		return
	}
	executeNumericValue(slots, p, v)
}

func executeNumericValue(slots []uint64, p *numericMemoryPlan, v reflect.Value) {
	x := slots[p.slot]
	if p.store {
		switch p.typ.Kind() {
		case reflect.Bool:
			v.SetBool(x != 0)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v.SetInt(int64(x))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			v.SetUint(x)
		case reflect.Float32:
			v.SetFloat(float64(math.Float32frombits(uint32(x))))
		case reflect.Float64:
			v.SetFloat(math.Float64frombits(x))
		case reflect.Complex64:
			v.SetComplex(complex128(complex(math.Float32frombits(uint32(x)), math.Float32frombits(uint32(x>>32)))))
		case reflect.Complex128:
			v.SetComplex(complex(math.Float64frombits(x), math.Float64frombits(slots[p.slot+1])))
		}
	} else {
		switch p.typ.Kind() {
		case reflect.Bool:
			slots[p.slot] = 0
			if v.Bool() {
				slots[p.slot] = 1
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			slots[p.slot] = uint64(v.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			slots[p.slot] = v.Uint()
		case reflect.Float32:
			slots[p.slot] = uint64(math.Float32bits(float32(v.Float())))
		case reflect.Float64:
			slots[p.slot] = math.Float64bits(v.Float())
		case reflect.Complex64:
			c := complex64(v.Complex())
			slots[p.slot] = uint64(math.Float32bits(real(c))) | uint64(math.Float32bits(imag(c)))<<32
		case reflect.Complex128:
			c := v.Complex()
			slots[p.slot] = math.Float64bits(real(c))
			slots[p.slot+1] = math.Float64bits(imag(c))
		}
	}
}

type numericLengthPlan struct {
	source, slot obj.Register
	capacity     bool
}
type numericIndexPlan struct {
	source, index, result, slot obj.Register
	indexType                   reflect.Type
	address                     bool
	sourceInfo                  obj.Source
}

func executeNumericIndex(fr *frame, slots []uint64, p *numericIndexPlan) {
	v := reflect.ValueOf(fr.reg(p.source))
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if !v.IsValid() {
		panic(fr.runtimeError(&p.sourceInfo, "invalid memory address or nil pointer dereference"))
	}
	x := slots[p.index]
	if x >= uint64(v.Len()) {
		boxed := numericValue(p.indexType, slots[p.index:p.index+1])
		panicIndexBound(fr, &p.sourceInfo, asBound(boxed), v.Len())
	}
	elem := v.Index(int(x))
	if p.address {
		fr.setReg(p.result, elem.Addr().Interface())
		return
	}
	memory := numericMemoryPlan{slot: p.slot, typ: elem.Type()}
	executeNumericValue(slots, &memory, elem)
}

// Calls are bound lazily because recursive and forward targets may finish planning later.
func bindNumericCallLayout(plan, target *numericPlan, call *numericCallPlan) *numericCallLayout {
	body := call.body
	for j, r := range call.args {
		if r < 0 || plan.widths[r] != target.widths[body.nres+j] {
			return nil
		}
	}
	if body.nres > 1 && len(call.dests) != body.nres {
		return nil
	}
	for j := 0; j < body.nres; j++ {
		if !numericType(target.resultTypes[j]) {
			return nil
		}
		r := call.result
		if body.nres > 1 {
			r = call.dests[j]
		}
		if r >= 0 && (int(r) >= len(plan.widths) || plan.widths[r] != target.widths[j]) {
			return nil
		}
	}

	layout := &numericCallLayout{}
	for j, r := range call.args {
		dst := obj.Register(body.nres + j)
		if plan.widths[r] == 0 {
			layout.objects = append(layout.objects, numericObjectArgument{dst, r})
			continue
		}
		layout.args = append(layout.args, numericMove{target.offsets[dst], plan.offsets[r], int(plan.widths[r])})
		layout.dirtyArgs = append(layout.dirtyArgs, dst)
	}
	for j := 0; j < body.nres; j++ {
		r := call.result
		if body.nres > 1 {
			r = call.dests[j]
		}
		if r < 0 {
			continue
		}
		layout.results = append(layout.results, numericMove{plan.offsets[r], obj.Register(j), int(plan.widths[r])})
		layout.dirtyResults = append(layout.dirtyResults, r)
	}
	return layout
}

// A caller owns one idle child; active children remain linked for panic unwinding.
func allocNumericChild(caller *frame, body *function) *frame {
	child := caller.extension.child
	if child != nil && child.pfn == body {
		caller.extension.child = nil
		child.block, child.ipc, child.pred = 0, 0, 0
		child.caller = caller
		child.deferid = caller.deferid
		caller.callee = child
		return child
	}
	return body.allocFrame(caller)
}
func releaseNumericChild(caller, child *frame) {
	// Retain at most one idle descendant, independent of recursion depth.
	if child.extension != nil {
		idle := child.extension.child
		child.extension.child = nil
		for idle != nil {
			var next *frame
			if idle.extension != nil {
				next = idle.extension.child
				idle.extension.child = nil
			}
			if atomic.LoadInt32(&idle.pfn.cached) == 1 {
				idle.pfn.pool.Put(idle)
			}
			idle = next
		}
	}
	body := child.pfn
	if caller.extension.child != nil || atomic.LoadInt32(&body.cached) != 1 {
		body.deleteFrame(caller, child)
		return
	}
	if body.memoFlags != 0 {
		child.extension.reset()
	}
	for _, regs := range body.clearRanges {
		clear(child.stack[regs.start:regs.end])
	}
	for _, reg := range body.localRefs {
		if local := child.stack[reg]; local != nil {
			reflect.ValueOf(local).Elem().SetZero()
		}
	}
	if caller.deferid != 0 {
		body.Interp.trackDeferFrame(caller)
	}
	if caller.callee == child {
		caller.callee = nil
	}
	clear(child.phiVals)
	child.caller, child.callee = nil, nil
	child._defer, child._panic = nil, nil
	child.deferid = 0
	caller.extension.child = child
}

// executeNumericLeafBranches requires a plan validated as leaf && leafBranches.
func executeNumericLeafBranches(slots []uint64, body *function) []obj.Register {
	code := body.numeric.code
	pc := 0
	for {
		n := &code[pc]
		pc++
		switch n.op {
		case obj.OpIf:
			a := n.aux.(ifAux)
			condition := a.Condition
			if !a.Constant {
				condition = slots[n.x] != 0
			}
			block := a.Targets[1]
			if condition {
				block = a.Targets[0]
			}
			pc = body.Blocks[block]
		case obj.OpJump:
			pc = body.Blocks[n.aux.(jumpAux).Target]
		case obj.OpReturn:
			return n.aux.([]obj.Register)
		default:
			n.run(slots, n)
		}
	}
}

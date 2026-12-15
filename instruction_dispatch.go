//go:build instruction

package ixgo

import (
	"go/token"
	"reflect"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/obj"
	"github.com/visualfc/xtype"
)

type dispatchOpcode uint8

const (
	dispatchHost dispatchOpcode = iota
	dispatchObject
	dispatchRuntime
	dispatchConversion
	dispatchJump
	dispatchIf
	dispatchNamedIf
	dispatchReturn
	dispatchReturnZero
	dispatchReturnOne
	dispatchExtract
	dispatchMove
	dispatchPhi
	dispatchRunDefers
	dispatchNop
	dispatchBinaryValue
	dispatchUnaryValue
	dispatchScalarValue
	// BEGIN GENERATED DISPATCH OPCODES
	dispatchAdd
	dispatchAddLeft
	dispatchAddRight
	dispatchAddBoth
	dispatchSub
	dispatchSubLeft
	dispatchSubRight
	dispatchSubBoth
	dispatchMul
	dispatchMulLeft
	dispatchMulRight
	dispatchMulBoth
	dispatchAnd
	dispatchAndLeft
	dispatchAndRight
	dispatchAndBoth
	dispatchOr
	dispatchOrLeft
	dispatchOrRight
	dispatchOrBoth
	dispatchXor
	dispatchXorLeft
	dispatchXorRight
	dispatchXorBoth
	dispatchAndNot
	dispatchAndNotLeft
	dispatchAndNotRight
	dispatchAndNotBoth
	dispatchEq
	dispatchEqLeft
	dispatchEqRight
	dispatchEqBoth
	dispatchNe
	dispatchNeLeft
	dispatchNeRight
	dispatchNeBoth
	dispatchLt
	dispatchLtLeft
	dispatchLtRight
	dispatchLtBoth
	dispatchLe
	dispatchLeLeft
	dispatchLeRight
	dispatchLeBoth
	dispatchGt
	dispatchGtLeft
	dispatchGtRight
	dispatchGtBoth
	dispatchGe
	dispatchGeLeft
	dispatchGeRight
	dispatchGeBoth
	dispatchEqBranch
	dispatchEqLeftBranch
	dispatchEqRightBranch
	dispatchEqBothBranch
	dispatchNeBranch
	dispatchNeLeftBranch
	dispatchNeRightBranch
	dispatchNeBothBranch
	dispatchLtBranch
	dispatchLtLeftBranch
	dispatchLtRightBranch
	dispatchLtBothBranch
	dispatchLeBranch
	dispatchLeLeftBranch
	dispatchLeRightBranch
	dispatchLeBothBranch
	dispatchGtBranch
	dispatchGtLeftBranch
	dispatchGtRightBranch
	dispatchGtBothBranch
	dispatchGeBranch
	dispatchGeLeftBranch
	dispatchGeRightBranch
	dispatchGeBothBranch

// END GENERATED DISPATCH OPCODES
)

// dispatchInstruction binds operands before execution; aux holds cold variable-sized data.
type dispatchInstruction struct {
	op           dispatchOpcode
	result, x, y register
	left, right  int
	aux          interface{}
	execute      func(*frame)
}

type dispatchScalarPlan struct {
	run          func(*frame, *dispatchScalarPlan)
	result, x, y register
	left, right  value
	target       xtype.Type
}

func lowerValueDispatch(d *typedInstruction, op dispatchOpcode) dispatchInstruction {
	if p := bindScalarDispatch(d); p != nil {
		return dispatchInstruction{op: dispatchScalarValue, aux: p}
	}
	return dispatchInstruction{op: op, aux: d}
}

func canDispatch(d typedInstruction) bool { return d.Op > obj.OpInvalid && d.Op <= obj.OpDebugRef }

func lowerDispatch(d *typedInstruction, context ...*Interp) (dispatchInstruction, bool) {
	var interp *Interp
	if len(context) > 0 {
		interp = context[0]
	}
	return lowerDispatchBound(d, interp, nil)
}

func lowerDispatchBound(d *typedInstruction, interp *Interp, debug func(*DebugInfo)) (dispatchInstruction, bool) {
	if d == nil || (d.Aux == nil && d.Op != obj.OpRunDefers) {
		return dispatchInstruction{}, false
	}
	result, args := d.Result, d.Args
	if d.RuntimeBound {
		result, args = d.RuntimeResult, d.RuntimeArgs
	}
	out := dispatchInstruction{result: result}
	switch d.Op {
	case obj.OpConvert, obj.OpChangeType:
		plan, ok := bindDispatchConversion(d)
		if !ok {
			return out, false
		}
		out.op, out.aux = dispatchConversion, plan
	case obj.OpAlloc, obj.OpMakeChan, obj.OpMakeMap, obj.OpMakeSlice, obj.OpRange, obj.OpNext, obj.OpMapUpdate, obj.OpField, obj.OpFieldAddr, obj.OpIndex, obj.OpIndexAddr, obj.OpLookup, obj.OpSlice, obj.OpSliceToArrayPointer, obj.OpSend, obj.OpStore:
		plan, ok := bindDispatchObject(d)
		if !ok {
			return out, false
		}
		out.op, out.aux = dispatchObject, plan
	case obj.OpCall, obj.OpGo, obj.OpDefer, obj.OpMakeClosure, obj.OpPanic, obj.OpSelect, obj.OpTypeAssert, obj.OpDebugRef:
		plan, ok := bindDispatchRuntime(interp, d, debug)
		if !ok {
			return out, false
		}
		out.op, out.aux = dispatchRuntime, plan
	case obj.OpBinOp:
		aux := d.Aux.(binaryOpAux)
		if aux.Type != reflect.TypeFor[int]() {
			return lowerValueDispatch(d, dispatchBinaryValue), true
		}
		switch aux.Op {
		case token.ADD:
			out.op = dispatchAdd
		case token.SUB:
			out.op = dispatchSub
		case token.MUL:
			out.op = dispatchMul
		case token.AND:
			out.op = dispatchAnd
		case token.OR:
			out.op = dispatchOr
		case token.XOR:
			out.op = dispatchXor
		case token.AND_NOT:
			out.op = dispatchAndNot
		case token.EQL:
			out.op = dispatchEq
		case token.NEQ:
			out.op = dispatchNe
		case token.LSS:
			out.op = dispatchLt
		case token.LEQ:
			out.op = dispatchLe
		case token.GTR:
			out.op = dispatchGt
		case token.GEQ:
			out.op = dispatchGe
		default:
			return lowerValueDispatch(d, dispatchBinaryValue), true
		}
		out.x, out.y = args[0], args[1]
		if aux.Constant[0] {
			out.op++
			out.left = aux.Values[0].(int)
		}
		if aux.Constant[1] {
			out.op += 2
			out.right = aux.Values[1].(int)
		}
	case obj.OpUnOp:
		out = lowerValueDispatch(d, dispatchUnaryValue)
	case obj.OpJump:
		out.op = dispatchJump
		out.left = int(d.Aux.(jumpAux).Target)
	case obj.OpIf:
		aux := d.Aux.(ifAux)
		out.left, out.right = int(aux.Targets[0]), int(aux.Targets[1])
		if aux.Constant {
			out.op = dispatchJump
			if !aux.Condition {
				out.left = out.right
			}
		} else {
			out.x = args[0]
			out.op = dispatchIf
			if !aux.BasicBool {
				out.op = dispatchNamedIf
			}
		}
	case obj.OpReturn:
		aux := d.Aux.(returnAux)
		if d.RuntimeBound && aux.RuntimeResults != nil {
			args = aux.RuntimeResults
		}
		if len(args) > aux.Results {
			args = args[:aux.Results]
		}
		switch len(args) {
		case 0:
			out.op = dispatchReturnZero
		case 1:
			out.op, out.x = dispatchReturnOne, args[0]
		default:
			out.op, out.aux = dispatchReturn, args
		}
	case obj.OpExtract:
		out.op = dispatchNop
		if result >= 0 {
			out.op = dispatchExtract
			out.x = args[0]
			out.left = d.Aux.(extractAux).Index
		}
	case obj.OpRunDefers:
		out.op = dispatchRunDefers
	case obj.OpChangeInterface, obj.OpMakeInterface:
		out.op = dispatchMove
		out.x = -1
		if d.RuntimeBound {
			out.x = d.Aux.(conversionAux).RuntimeSource
		}
		if !d.RuntimeBound && len(args) > 0 {
			out.x = args[0]
		}
		if out.x < 0 {
			return out, false
		}
	case obj.OpPhi:
		aux := d.Aux.(phiAux)
		if d.RuntimeBound && aux.RuntimeResults != nil {
			aux.Results, aux.Edges = aux.RuntimeResults, aux.RuntimeEdges
		}
		plan := dispatchPhiPlan{preds: aux.Preds, count: len(aux.Results), direct: phiDirectAssignment(aux.Results, aux.Edges)}
		plan.moves = make([]dispatchMovePair, len(aux.Preds)*plan.count)
		for j := range aux.Preds {
			for k, r := range aux.Results {
				plan.moves[j*plan.count+k] = dispatchMovePair{r, aux.Edges[k][j]}
			}
		}
		out.op, out.aux = dispatchPhi, &plan
	default:
		return out, false
	}
	return out, true
}

// bindDispatch builds runtime dispatch entries from resolved descriptions.
func bindDispatch(p *function, debug ...func(*DebugInfo)) {
	if p.Interp.config.Mode&EnableBytecodeDispatch == 0 {
		return
	}
	if cap(p.dispatch) < len(p.Code) {
		p.dispatch = make([]dispatchInstruction, len(p.Code))
	} else {
		p.dispatch = p.dispatch[:len(p.Code)]
	}
	marker := reflect.ValueOf(executeDispatchedInstruction).Pointer()
	for pc := range p.Code {
		entry, ok := lowerDispatchBound(&p.Code[pc], p.Interp, boundDebugFunc(debug))
		if !ok {
			panic("unsupported direct bytecode instruction: " + p.Code[pc].Op.String())
		}
		if reflect.ValueOf(p.Instrs[pc]).Pointer() != marker {
			entry.execute = p.Instrs[pc]

		}
		if inlined, ok := inlineDispatchLeaf(p, &p.Code[pc]); ok && entry.execute == nil {
			entry = inlined
		}
		p.dispatch[pc] = entry
	}
	fuseDispatchBranches(p.dispatch)
}

// Inline only total integer operations: they cannot panic or expose a child frame.
func inlineDispatchLeaf(caller *function, d *typedInstruction) (dispatchInstruction, bool) {
	if caller.Interp.observable || caller.Interp.config.ExecutionTracker != nil || d.Op != obj.OpCall {
		return dispatchInstruction{}, false
	}
	call, ok := d.Aux.(bodyCallAux)
	if !ok || call.Body == nil || call.Body.Recover != nil || call.Body.nres != 1 || call.Body.nenv != 0 {
		return dispatchInstruction{}, false
	}
	body := call.Body
	if len(body.dispatch) != 2 {
		return dispatchInstruction{}, false
	}
	operation, ret := body.dispatch[0], body.dispatch[1]
	if operation.execute != nil || ret.execute != nil || ret.op != dispatchReturnOne || ret.x != operation.result || operation.op < dispatchAdd || operation.op > dispatchAndNotBoth {
		return dispatchInstruction{}, false
	}
	args, result := call.Arguments, d.Result
	if d.RuntimeBound {
		args, result = call.runtime.Arguments, d.RuntimeResult
	}
	if len(args) != body.narg || result < 0 {
		return dispatchInstruction{}, false
	}
	// Frame slots before the arguments hold the sole result.
	mapArg := func(r register) (register, bool) {
		index := int(r) - body.nres
		if index < 0 || index >= len(args) {
			return 0, false
		}
		return args[index], true
	}
	shape := (operation.op - dispatchAdd) % 4
	if shape&1 == 0 {
		r, ok := mapArg(operation.x)
		if !ok {
			return dispatchInstruction{}, false
		}
		operation.x = r
	}
	if shape&2 == 0 {
		r, ok := mapArg(operation.y)
		if !ok {
			return dispatchInstruction{}, false
		}
		operation.y = r
	}
	operation.result = result
	return operation, true
}

// Adjacent comparison/branch pairs retain the boolean result for other readers.
func fuseDispatchBranches(code []dispatchInstruction) {
	for pc := 0; pc+1 < len(code); pc++ {
		d, next := &code[pc], &code[pc+1]
		if d.execute == nil && next.execute == nil && d.op >= dispatchEq && d.op <= dispatchGeBoth && next.op == dispatchIf && next.x == d.result {
			d.op = dispatchEqBranch + (d.op - dispatchEq)
		}
	}
}

// Wrappers, recovery and incremental evaluation enter with an advanced PC.
func executeDispatchedInstruction(fr *frame) {
	fr.ipc--
	dispatchLoop(fr, true)
}

func runBytecodeDispatch(fr *frame) {
	if fr.pfn.numeric != nil {
		runNumeric(fr)
		return
	}
	dispatchLoop(fr, false)
}

func dispatchLoop(fr *frame, single bool) {
	code := fr.pfn.dispatch
	regs := fr.stack
	pc := fr.ipc
	// Publish the faulting instruction on panic; host entries synchronize below.
	defer func() { fr.ipc = pc }()
	for pc != -1 && (single || atomic.LoadInt32(&fr.pfn.Interp.exited) == 0) {
		d := &code[pc]
		pc++
		if !single && d.execute != nil {
			fr.ipc = pc
			d.execute(fr)
			pc = fr.ipc
			regs = fr.stack
			continue
		}
		switch d.op {
		case dispatchObject:
			fr.ipc = pc
			executeDispatchObject(fr, d.aux)
			pc = fr.ipc
			regs = fr.stack
		case dispatchRuntime:
			fr.ipc = pc
			executeDispatchRuntime(fr, d.aux)
			pc = fr.ipc
			regs = fr.stack
		case dispatchConversion:
			fr.ipc = pc
			executeDispatchConversion(fr, d.aux.(*dispatchConversionPlan))
		case dispatchScalarValue:
			fr.ipc = pc
			p := d.aux.(*dispatchScalarPlan)
			p.run(fr, p)
		case dispatchBinaryValue:
			fr.ipc = pc
			executeBinaryDispatch(fr, d.aux.(*typedInstruction))
		case dispatchUnaryValue:
			fr.ipc = pc
			executeUnaryDispatch(fr, d.aux.(*typedInstruction))
		case dispatchHost:
			fr.ipc = pc
			d.execute(fr)
			pc = fr.ipc
			regs = fr.stack
		case dispatchJump:
			fr.pred, fr.block = fr.block, int32(d.left)
			pc = int32(fr.pfn.Blocks[d.left])
		case dispatchIf:
			if regs[d.x].(bool) {
				fr.pred, fr.block = fr.block, int32(d.left)
				pc = int32(fr.pfn.Blocks[d.left])
			} else {
				fr.pred, fr.block = fr.block, int32(d.right)
				pc = int32(fr.pfn.Blocks[d.right])
			}
		case dispatchNamedIf:
			if fr.bool(d.x) {
				fr.pred, fr.block = fr.block, int32(d.left)
				pc = int32(fr.pfn.Blocks[d.left])
			} else {
				fr.pred, fr.block = fr.block, int32(d.right)
				pc = int32(fr.pfn.Blocks[d.right])
			}
		case dispatchReturnZero:
			pc = -1
		case dispatchReturnOne:
			regs[0] = regs[d.x]
			pc = -1
		case dispatchReturn:
			for j, r := range d.aux.([]register) {
				regs[j] = regs[r]
			}
			pc = -1
		case dispatchExtract:
			regs[d.result] = regs[d.x].(tuple)[d.left]
		case dispatchMove:
			regs[d.result] = regs[d.x]
		case dispatchRunDefers:
			fr.ipc = pc
			fr.runDefers()
			pc = fr.ipc
			regs = fr.stack
		case dispatchNop:
		case dispatchPhi:
			executeDispatchPhi(fr, d.aux.(*dispatchPhiPlan))
			// BEGIN GENERATED DISPATCH INTEGER CASES
		case dispatchAdd:
			regs[d.result] = regs[d.x].(int) + regs[d.y].(int)
		case dispatchAddLeft:
			regs[d.result] = d.left + regs[d.y].(int)
		case dispatchAddRight:
			regs[d.result] = regs[d.x].(int) + d.right
		case dispatchAddBoth:
			regs[d.result] = d.left + d.right
		case dispatchSub:
			regs[d.result] = regs[d.x].(int) - regs[d.y].(int)
		case dispatchSubLeft:
			regs[d.result] = d.left - regs[d.y].(int)
		case dispatchSubRight:
			regs[d.result] = regs[d.x].(int) - d.right
		case dispatchSubBoth:
			regs[d.result] = d.left - d.right
		case dispatchMul:
			regs[d.result] = regs[d.x].(int) * regs[d.y].(int)
		case dispatchMulLeft:
			regs[d.result] = d.left * regs[d.y].(int)
		case dispatchMulRight:
			regs[d.result] = regs[d.x].(int) * d.right
		case dispatchMulBoth:
			regs[d.result] = d.left * d.right
		case dispatchAnd:
			regs[d.result] = regs[d.x].(int) & regs[d.y].(int)
		case dispatchAndLeft:
			regs[d.result] = d.left & regs[d.y].(int)
		case dispatchAndRight:
			regs[d.result] = regs[d.x].(int) & d.right
		case dispatchAndBoth:
			regs[d.result] = d.left & d.right
		case dispatchOr:
			regs[d.result] = regs[d.x].(int) | regs[d.y].(int)
		case dispatchOrLeft:
			regs[d.result] = d.left | regs[d.y].(int)
		case dispatchOrRight:
			regs[d.result] = regs[d.x].(int) | d.right
		case dispatchOrBoth:
			regs[d.result] = d.left | d.right
		case dispatchXor:
			regs[d.result] = regs[d.x].(int) ^ regs[d.y].(int)
		case dispatchXorLeft:
			regs[d.result] = d.left ^ regs[d.y].(int)
		case dispatchXorRight:
			regs[d.result] = regs[d.x].(int) ^ d.right
		case dispatchXorBoth:
			regs[d.result] = d.left ^ d.right
		case dispatchAndNot:
			regs[d.result] = regs[d.x].(int) &^ regs[d.y].(int)
		case dispatchAndNotLeft:
			regs[d.result] = d.left &^ regs[d.y].(int)
		case dispatchAndNotRight:
			regs[d.result] = regs[d.x].(int) &^ d.right
		case dispatchAndNotBoth:
			regs[d.result] = d.left &^ d.right
		case dispatchEq:
			regs[d.result] = regs[d.x].(int) == regs[d.y].(int)
		case dispatchEqLeft:
			regs[d.result] = d.left == regs[d.y].(int)
		case dispatchEqRight:
			regs[d.result] = regs[d.x].(int) == d.right
		case dispatchEqBoth:
			regs[d.result] = d.left == d.right
		case dispatchNe:
			regs[d.result] = regs[d.x].(int) != regs[d.y].(int)
		case dispatchNeLeft:
			regs[d.result] = d.left != regs[d.y].(int)
		case dispatchNeRight:
			regs[d.result] = regs[d.x].(int) != d.right
		case dispatchNeBoth:
			regs[d.result] = d.left != d.right
		case dispatchLt:
			regs[d.result] = regs[d.x].(int) < regs[d.y].(int)
		case dispatchLtLeft:
			regs[d.result] = d.left < regs[d.y].(int)
		case dispatchLtRight:
			regs[d.result] = regs[d.x].(int) < d.right
		case dispatchLtBoth:
			regs[d.result] = d.left < d.right
		case dispatchLe:
			regs[d.result] = regs[d.x].(int) <= regs[d.y].(int)
		case dispatchLeLeft:
			regs[d.result] = d.left <= regs[d.y].(int)
		case dispatchLeRight:
			regs[d.result] = regs[d.x].(int) <= d.right
		case dispatchLeBoth:
			regs[d.result] = d.left <= d.right
		case dispatchGt:
			regs[d.result] = regs[d.x].(int) > regs[d.y].(int)
		case dispatchGtLeft:
			regs[d.result] = d.left > regs[d.y].(int)
		case dispatchGtRight:
			regs[d.result] = regs[d.x].(int) > d.right
		case dispatchGtBoth:
			regs[d.result] = d.left > d.right
		case dispatchGe:
			regs[d.result] = regs[d.x].(int) >= regs[d.y].(int)
		case dispatchGeLeft:
			regs[d.result] = d.left >= regs[d.y].(int)
		case dispatchGeRight:
			regs[d.result] = regs[d.x].(int) >= d.right
		case dispatchGeBoth:
			regs[d.result] = d.left >= d.right
		case dispatchEqBranch:
			condition := regs[d.x].(int) == regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchEqLeftBranch:
			condition := d.left == regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchEqRightBranch:
			condition := regs[d.x].(int) == d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchEqBothBranch:
			condition := d.left == d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchNeBranch:
			condition := regs[d.x].(int) != regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchNeLeftBranch:
			condition := d.left != regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchNeRightBranch:
			condition := regs[d.x].(int) != d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchNeBothBranch:
			condition := d.left != d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLtBranch:
			condition := regs[d.x].(int) < regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLtLeftBranch:
			condition := d.left < regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLtRightBranch:
			condition := regs[d.x].(int) < d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLtBothBranch:
			condition := d.left < d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLeBranch:
			condition := regs[d.x].(int) <= regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLeLeftBranch:
			condition := d.left <= regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLeRightBranch:
			condition := regs[d.x].(int) <= d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchLeBothBranch:
			condition := d.left <= d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGtBranch:
			condition := regs[d.x].(int) > regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGtLeftBranch:
			condition := d.left > regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGtRightBranch:
			condition := regs[d.x].(int) > d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGtBothBranch:
			condition := d.left > d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGeBranch:
			condition := regs[d.x].(int) >= regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGeLeftBranch:
			condition := d.left >= regs[d.y].(int)
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGeRightBranch:
			condition := regs[d.x].(int) >= d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
		case dispatchGeBothBranch:
			condition := d.left >= d.right
			regs[d.result] = condition
			branch := &code[pc]
			pc++
			target := branch.right
			if condition {
				target = branch.left
			}
			fr.pred, fr.block = fr.block, int32(target)
			pc = int32(fr.pfn.Blocks[target])
			// END GENERATED DISPATCH INTEGER CASES
		default:
			panic("invalid dispatch opcode")
		}
		if single {
			return
		}
	}
}

type dispatchMovePair struct{ dst, src register }
type dispatchPhiPlan struct {
	preds  []int32
	moves  []dispatchMovePair
	count  int
	direct bool
}

func executeDispatchPhi(fr *frame, plan *dispatchPhiPlan) {
	if plan.count == 0 {
		return
	}
	for j, pred := range plan.preds {
		if pred != fr.pred {
			continue
		}
		moves := plan.moves[j*plan.count : (j+1)*plan.count]
		if plan.direct {
			for _, m := range moves {
				fr.stack[m.dst] = fr.stack[m.src]
			}
			return
		}
		if cap(fr.phiVals) < plan.count {
			fr.phiVals = make([]value, plan.count)
		}
		values := fr.phiVals[:plan.count]
		for k, m := range moves {
			values[k] = fr.stack[m.src]
		}
		for k, m := range moves {
			fr.stack[m.dst] = values[k]
		}
		return
	}
}

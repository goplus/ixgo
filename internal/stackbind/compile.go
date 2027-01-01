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

// Package stackbind compiles SSA bodies into concrete stack instructions.
package stackbind

//go:generate go run ./gen

import (
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"runtime"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/internal/ssarules"
	"github.com/goplus/ixgo/internal/ssatrace"
	"golang.org/x/tools/go/ssa"
)

type (
	frame    = interp.Frame
	register = interp.Register
	kind     = interp.Kind
	value    = interp.Value
)

const kindConst = interp.KindConst

// Options supplies services used only while compiling the body.
// Resolve resolves a function identity or a host function. Recursive targets
// must be reserved before their bodies are compiled.
type Options struct {
	AssertionError func(asserted types.Type, target, source, actual reflect.Type) string
	Type           func(types.Type) reflect.Type
	Resolve        func(*ssa.Function) (any, bool)
	Global         func(*ssa.Global) (any, bool) // resolves the address stored in the global reg
	Tracker        *interp.ExecutionTracker
	Sizes          types.Sizes
	Offsetof       func(token.Pos, []ssa.Value) (int64, error)
	Debug          func(DebugRef)
	Enter, Leave   interp.Instruction
	EntryAfter     func(ssa.Instruction) bool // prologue location for an incremental body
	SkipArrayDeref func(*ssa.UnOp) bool
	CacheFieldAddr bool
	GC             bool // release dead references at runtime.GC and channel operations
	// PreserveDiagnosticSource keeps original SSA identities for panic callbacks.
	PreserveDiagnosticSource bool
	Trace                    bool
	Memo                     func(MemoInstaller, *ssa.Function)
	Observe                  func(ssa.Instruction, interp.PC, register) bool // true replaces the emitted instruction with a no-op
	// Layout reports allocated registers and emitted SSA instructions in PC order.
	// It runs once on success; the layout is not retained by the executable.
	Layout        func(map[ssa.Value]register, []ssa.Instruction)
	EvalCall      func(*ssa.Call, ...any)
	Direct        func(*ssa.Function) (DirectCall, bool)
	ResolveMethod methodResolver
	// MethodVersion invalidates cached invoke bindings when host methods change.
	MethodVersion func() uint64
}

// DebugRef carries source metadata and the observed register value.
type DebugRef = interp.DebugRef

type shortCallSite struct {
	pc          int
	fn          *interp.Function
	arg, result register
}

type compiler struct {
	interp.Code
	interp       *interp.Interp
	options      Options
	registers    map[ssa.Value]register
	extracts     map[*ssa.Extract]bool
	elidedTuples []register
	recoverToken register
	childCache   bool
	memoBound    bool
	shortCalls   []shortCallSite
	fset         *token.FileSet
	err          error
}

// CompileBody builds the body for a reserved function. On success the caller
// can publish the function. On error the executable remains unchanged.
func CompileBody(target *interp.Function, fn *ssa.Function, options Options) error {
	if target == nil || target.Interp == nil {
		return fmt.Errorf("stackbind: missing reserved function")
	}
	if fn == nil || len(fn.Blocks) == 0 {
		return fmt.Errorf("stackbind: missing SSA body")
	}
	sig := fn.Signature
	if target.Results != sig.Results().Len() || target.Args != len(fn.Params) || target.Env != len(fn.FreeVars) {
		return fmt.Errorf("stackbind: incompatible frame layout for %s", fn)
	}
	if options.Type == nil {
		return fmt.Errorf("stackbind: missing type resolver for %s", fn)
	}
	c := compiler{interp: target.Interp, options: options, registers: make(map[ssa.Value]register), fset: fn.Prog.Fset}
	c.Code = interp.Code{Args: target.Args, Results: target.Results, Env: target.Env, Base: target.Base, ChildFrame: -1, Stack: make([]value, target.Results)}
	c.RunMode = target.RunMode & (interp.RunTracked | interp.RunRecovery)
	if fn.Recover != nil || options.Leave != nil {
		c.RunMode |= interp.RunRecovery
	}
	// Publish the mode before lowering instructions so recursive calls can use
	// the same direct path while the function body is still being compiled.
	target.RunMode = c.RunMode
	for _, p := range fn.Params {
		c.reg(p)
	}
	for _, v := range fn.FreeVars {
		c.reg(v)
	}
	c.recoverToken = -1
	if ssarules.YieldNeedsRecover(fn) {
		c.recoverToken = register(len(c.Stack))
		c.Env++
		c.Stack = append(c.Stack, nil)
	}
	var positions []token.Pos
	var instructions []ssa.Instruction
	var returns []int
	var traceInstructions []string
	instructionCap := 0
	for _, block := range fn.Blocks {
		instructionCap += len(block.Instrs)
	}
	c.Instructions = make([]interp.Instruction, 0, instructionCap)
	c.Blocks = make([]interp.PC, 0, len(fn.Blocks))
	positions = make([]token.Pos, 0, instructionCap)
	needInstructions := options.Layout != nil || options.GC || options.EntryAfter != nil
	if needInstructions {
		instructions = make([]ssa.Instruction, 0, instructionCap)
	}
	var memoPCs map[ssa.Instruction]int
	if options.Memo != nil && !options.Trace && options.Tracker == nil && options.Observe == nil && options.Debug == nil && options.EvalCall == nil && options.Enter == nil && options.Leave == nil {
		memoPCs = make(map[ssa.Instruction]int)
	}
	outerDefers, hasRunDefers := false, false
	for _, block := range fn.Blocks {
		if len(c.Instructions) > math.MaxInt32 {
			return fmt.Errorf("stackbind: %s: instruction count exceeds PC range", fn)
		}
		c.Blocks = append(c.Blocks, interp.PC(len(c.Instructions)))
		blockStart := true
		for _, instr := range block.Instrs {
			switch instr := instr.(type) {
			case *ssa.Call:
				if builtin, ok := instr.Call.Value.(*ssa.Builtin); ok && builtin.Name() == "ssa:deferstack" {
					outerDefers = true
				}
			case *ssa.RunDefers:
				hasRunDefers = true
			case *ssa.Return:
				if block != fn.Recover {
					returns = append(returns, len(c.Instructions))
				}
			}
			run, err := c.lower(instr)
			if err == nil {
				err = c.err
			}
			if err != nil {
				return fmt.Errorf("stackbind: %s: %w", fn, err)
			}
			if run != nil {
				if observe := options.Observe; observe != nil {
					r := register(-1)
					if v, ok := instr.(ssa.Value); ok {
						if reg, ok := c.registers[v]; ok {
							r = reg
						}
					}
					if observe(instr, interp.PC(len(c.Instructions)), r) {
						run = func(*frame) {}
					}
				}
				if call, ok := instr.(*ssa.Call); ok && options.EvalCall != nil {
					run = bindEvalCall(run, options.EvalCall, call, c.registers[call])
				}
				if options.Trace {
					_, isReturn := instr.(*ssa.Return)
					point := interp.TracePoint{Block: -1, Text: ssatrace.Text(instr), Instruction: instr.String(), Returns: isReturn}
					if blockStart {
						point.Block = int32(block.Index)
						point.Comment = block.Comment
						blockStart = false
					}
					traceInstructions = append(traceInstructions, point.Instruction)
					run = interp.BindTrace(run, point)
				}
				if memoPCs != nil {
					memoPCs[instr] = len(c.Instructions)
				}
				c.Instructions = append(c.Instructions, run)
				pos := instr.Pos()
				// RunDefers points at the function's closing brace.
				if _, ok := instr.(*ssa.RunDefers); ok && fn.Syntax() != nil {
					pos = fn.Syntax().End()
				}
				positions = append(positions, pos)
				if needInstructions {
					instructions = append(instructions, instr)
				}
			}
		}
	}
	// The loop advances PC before executing the instruction, including the last one.
	if len(c.Instructions) > math.MaxInt32 {
		return fmt.Errorf("stackbind: %s: instruction count exceeds PC range", fn)
	}
	var named []register
	if (outerDefers || options.Leave != nil) && !hasRunDefers {
		named = c.namedResults(fn)
		for _, pc := range returns {
			c.Instructions[pc] = bindDeferredReturn(c.Instructions[pc], named)
		}
	}
	if c.childCache {
		c.ChildFrame = register(len(c.Stack))
		c.CacheRegs = append(c.CacheRegs, c.ChildFrame)
		c.Stack = append(c.Stack, nil)
	}
	for _, call := range c.shortCalls {
		c.Instructions[call.pc] = bindOneArg(call.fn, call.arg, call.result, c.ChildFrame < 0)
	}
	if options.Enter != nil || options.Leave != nil {
		start := interp.BindFuncEntry(options.Enter, options.Leave)
		wrap := func(pc int) {
			first := c.Instructions[pc]
			c.Instructions[pc] = func(fr *frame) { start(fr); first(fr) }
		}
		if options.EntryAfter != nil {
			for pc, instr := range instructions {
				if options.EntryAfter(instr) && pc+1 < len(c.Instructions) {
					wrap(pc + 1)
					break
				}
			}
		} else {
			wrap(0)
		}
	}
	if memoPCs != nil {
		options.Memo(&memoInstaller{compiler: &c, target: target, fn: fn, returns: returns, pcs: memoPCs}, fn)
	}
	c.ShortLeaf = options.Enter == nil && options.Leave == nil && !c.memoBound && !options.Trace && options.Observe == nil && shortLeaf(fn)
	if options.Observe == nil {
		c.planCleanup(sig)
	}
	c.FrameCacheSafe = c.ClearRegs != nil && len(c.ClearRegs) == 0 && len(c.LocalRefs) == 0
	if c.FrameCacheSafe {
		c.CleanupMode = interp.CleanupSkipLocals
	} else if len(c.ClearRegs) != 0 || len(c.LocalRefs) != 0 {
		c.CleanupMode = interp.CleanupLocals
	}
	if options.GC {
		c.bindGC(fn, instructions, named)
	}
	target.Code = c.Code
	if fn.Recover != nil {
		target.SetRecoverBlock(fn.Recover.Index)
	} else {
		target.SetRecoverBlock(-1)
		if options.Leave != nil {
			target.RunMode |= interp.RunRecovery
		}
	}
	target.Metadata = interp.Metadata{Name: fn.String(), ShortName: fn.Name(), Signature: sig, Entry: fn.Pos(), FileSet: c.fset, SourcePositions: positions, Trace: traceInstructions}
	if options.Layout != nil {
		options.Layout(c.registers, instructions)
	}
	return nil
}

// planCleanup keeps static registers and scalars that the next call overwrites.
func (c *compiler) planCleanup(sig *types.Signature) {
	keep := make([]bool, len(c.Stack))
	for n := 0; n < sig.Results().Len(); n++ {
		keep[n] = reusableScalar(sig.Results().At(n).Type())
	}
	for v, reg := range c.registers {
		switch v := v.(type) {
		case *ssa.Const, *ssa.Global, *ssa.Function:
			keep[reg] = true
		case *ssa.Alloc:
			if !v.Heap {
				keep[reg] = true
				if localMayReference(v.Type().Underlying().(*types.Pointer).Elem()) {
					c.LocalRefs = append(c.LocalRefs, reg)
				}
			}
		default:
			keep[reg] = reusableScalar(v.Type())
		}
	}
	for _, reg := range c.elidedTuples {
		// Direct result writes leave the tuple slot empty.
		keep[reg] = true
	}
	// The cached child has already been cleaned and can retain its own spare.
	if c.ChildFrame >= 0 {
		keep[c.ChildFrame] = true
	}
	c.ClearRegs = []interp.RegRange{}
	for n := 0; n < len(keep); {
		if keep[n] {
			n++
			continue
		}
		start := n
		for n < len(keep) && !keep[n] {
			n++
		}
		c.ClearRegs = append(c.ClearRegs, interp.RegRange{Start: register(start), End: register(n)})
	}
}

func localMayReference(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Kind() == types.String || t.Kind() == types.UnsafePointer
	case *types.Array:
		return t.Len() != 0 && localMayReference(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if localMayReference(t.Field(i).Type()) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func reusableScalar(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsBoolean|types.IsNumeric) != 0
}

// Skipping callee exit polling is limited to short straight-line bodies whose
// instructions cannot block or invoke user code.
func shortLeaf(fn *ssa.Function) bool {
	if fn.Recover != nil || len(fn.Blocks) != 1 || len(fn.Blocks[0].Instrs) > 8 {
		return false
	}
	for _, instr := range fn.Blocks[0].Instrs {
		switch instr.(type) {
		case *ssa.BinOp, *ssa.Return:
		default:
			return false
		}
	}
	return true
}

func (c *compiler) reg(v ssa.Value) register {
	if v == nil {
		return -1
	}
	if r, ok := c.registers[v]; ok {
		return r
	}
	var initial value
	switch v := v.(type) {
	case *ssa.Const:
		initial = c.constant(v)
	case *ssa.Global:
		if c.options.Global != nil {
			if repr, ok := c.options.Global(v); ok {
				initial = repr
				break
			}
		}
		c.err = fmt.Errorf("unresolved global %s", v)
	case *ssa.Function:
		target, err := c.resolve(v)
		if err != nil {
			c.err = err
			break
		}
		switch target := target.(type) {
		case *interp.Function:
			initial = target.MakeFunction(c.options.Type(v.Type()), nil).Interface()
		case reflect.Value:
			if interp.HasFrameParameter(target.Type()) {
				initial = c.interp.MakeHostFunction(target, c.options.Type(v.Type())).Interface()
			} else {
				initial = target.Interface()
			}
		}
	}
	r := register(len(c.Stack))
	c.Stack = append(c.Stack, initial)
	c.registers[v] = r
	return r
}

func (c *compiler) operands(v ssa.Value) (register, kind, value) {
	r := c.reg(v)
	if _, ok := v.(*ssa.Const); ok {
		return r, kindConst, c.Stack[r]
	}
	return r, interp.KindInvalid, nil
}

func isUntypedNil(typ types.Type) bool {
	basic, ok := typ.(*types.Basic)
	return ok && basic.Kind() == types.UntypedNil
}

func (c *compiler) sourceOf(instr ssa.Instruction) interp.Source {
	if c.options.PreserveDiagnosticSource {
		return instr
	}
	return obj.Source{Position: instr.Pos(), Text: instr.String()}
}

func (c *compiler) lower(instr ssa.Instruction) (interp.Instruction, error) {
	switch instr := instr.(type) {
	case *ssa.Alloc:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		return bindAlloc(ir, typ, instr.Heap), nil
	case *ssa.Phi:
		block := instr.Block()
		if block.Instrs[0] != instr {
			return nil, nil
		}
		var phis []*ssa.Phi
		for _, blockInstr := range block.Instrs {
			phi, ok := blockInstr.(*ssa.Phi)
			if !ok {
				break
			}
			phis = append(phis, phi)
		}
		ir := make([]register, len(phis))
		ie := make([][]register, len(phis))
		for i, phi := range phis {
			ir[i] = c.reg(phi)
			ie[i] = make([]register, len(phi.Edges))
			for j, edge := range phi.Edges {
				ie[i][j] = c.reg(edge)
			}
		}
		preds := make([]int32, len(block.Preds))
		for i, pred := range block.Preds {
			preds[i] = int32(pred.Index)
		}
		return bindPhi(ir, ie, preds), nil
	case *ssa.BinOp:
		ir := c.reg(instr)
		ix, kx, vx := c.operands(instr.X)
		iy, ky, vy := c.operands(instr.Y)
		if instr.Op == token.EQL || instr.Op == token.NEQ {
			target, typ := ix, instr.X.Type()
			switch {
			case isUntypedNil(typ):
				target, typ = iy, instr.Y.Type()
			case !isUntypedNil(instr.Y.Type()):
				target = -1
			}
			if target >= 0 {
				equal := instr.Op == token.EQL
				isInterface := types.IsInterface(typ)
				return func(fr *frame) {
					v := fr.Get(target)
					nilValue := v == nil || (!isInterface && reflect.ValueOf(v).IsNil())
					fr.Set(ir, nilValue == equal)
				}, nil
			}
		}
		switch instr.Op {
		case token.ADD:
			return bindBinOpADD(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.SUB:
			return bindBinOpSUB(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.MUL:
			return bindBinOpMUL(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.QUO:
			return bindBinOpQUO(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.REM:
			return bindBinOpREM(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.AND:
			return bindBinOpAND(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.OR:
			return bindBinOpOR(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.XOR:
			return bindBinOpXOR(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.AND_NOT:
			return bindBinOpANDNOT(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.Type())), nil
		case token.LSS:
			return bindBinOpLSS(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type())), nil
		case token.LEQ:
			return bindBinOpLEQ(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type())), nil
		case token.GTR:
			return bindBinOpGTR(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type())), nil
		case token.GEQ:
			return bindBinOpGEQ(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type())), nil
		case token.EQL:
			return bindBinOpEQL(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type()), c.options.Type(instr.Y.Type())), nil
		case token.NEQ:
			return bindBinOpNEQ(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type()), c.options.Type(instr.Y.Type())), nil
		case token.SHL:
			return bindBinOpSHL(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type()), c.options.Type(instr.Y.Type())), nil
		case token.SHR:
			return bindBinOpSHR(ir, ix, iy, kx, ky, vx, vy, c.options.Type(instr.X.Type()), c.options.Type(instr.Y.Type())), nil
		default:
			return nil, fmt.Errorf("unsupported operator %s", instr.Op)
		}
	case *ssa.UnOp:
		if instr.Op == token.MUL && c.options.SkipArrayDeref != nil && c.options.SkipArrayDeref(instr) {
			return nil, nil
		}
		ir := c.reg(instr)
		ix, kx, vx := c.operands(instr.X)
		switch instr.Op {
		case token.NOT:
			return bindUnOpNOT(ir, ix, kx, vx, c.options.Type(instr.Type())), nil
		case token.SUB:
			return bindUnOpSUB(ir, ix, kx, vx, c.options.Type(instr.Type())), nil
		case token.XOR:
			return bindUnOpXOR(ir, ix, kx, vx, c.options.Type(instr.Type())), nil
		case token.ARROW:
			return bindReceive(ir, ix, c.options.Type(instr.X.Type()).Elem(), instr.CommaOk), nil
		case token.MUL:
			source := c.sourceOf(instr)
			if p, ok := types.Unalias(instr.X.Type()).(*types.Pointer); ok && types.Unalias(p.Elem()) == types.Typ[types.Int] {
				return bindLoadInt(ir, ix, source), nil
			}
			return bindLoad(ir, ix, source), nil
		default:
			return nil, fmt.Errorf("unsupported operator %s", instr.Op)
		}
	case *ssa.ChangeInterface:
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		return bindCopy(ir, ix), nil
	case *ssa.ChangeType:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		ix, kx, vx := c.operands(instr.X)
		return bindTypeChange(ir, ix, kx, vx, typ), nil
	case *ssa.Convert:
		typ := c.options.Type(instr.Type())
		xtyp := c.options.Type(instr.X.Type())
		ir := c.reg(instr)
		ix, kx, vx := c.operands(instr.X)
		return bindConvert(ir, ix, kx, vx, typ, xtyp), nil
	case *ssa.Jump:
		target := int32(instr.Block().Succs[0].Index)
		return bindJump(target), nil
	case *ssa.If:
		ic, kc, vc := c.operands(instr.Cond)
		yes, no := int32(instr.Block().Succs[0].Index), int32(instr.Block().Succs[1].Index)
		_, basic := instr.Cond.Type().(*types.Basic)
		return bindIf(ic, kc, vc, yes, no, basic), nil
	case *ssa.Return:
		switch n := c.Results; n {
		case 0:
			return interp.RunReturn0, nil
		case 1:
			ir, ik, iv := c.operands(instr.Results[0])
			return bindReturn1(ir, ik, iv), nil
		case 2:
			r1, k1, v1 := c.operands(instr.Results[0])
			r2, k2, v2 := c.operands(instr.Results[1])
			return bindReturn2(r1, r2, k1, k2, v1, v2), nil
		default:
			ir := make([]register, n)
			for i, v := range instr.Results {
				ir[i] = c.reg(v)
			}
			return bindReturnN(ir), nil
		}

	case *ssa.MakeInterface:
		return bindCopy(c.reg(instr), c.reg(instr.X)), nil
	case *ssa.MakeClosure:
		if c.options.Observe == nil && c.options.EvalCall == nil && c.options.Debug == nil && onlyStaticClosureCalls(instr) {
			return nil, nil
		}
		target, err := c.resolve(instr.Fn.(*ssa.Function))
		if err != nil {
			return nil, err
		}
		fn, ok := target.(*interp.Function)
		if !ok {
			return nil, fmt.Errorf("closure requires interpreted function")
		}
		typ := c.options.Type(instr.Type())
		result, captures := c.reg(instr), c.regs(instr.Bindings)
		yield := ssarules.YieldNeedsRecover(instr.Fn.(*ssa.Function))
		parentToken := c.recoverToken
		size := len(captures)
		if yield {
			size++
		}
		return func(fr *frame) {
			env := make([]value, size)
			if yield {
				if parentToken >= 0 {
					env[len(captures)] = fr.Get(parentToken)
				} else {
					env[len(captures)] = fr.RecoverToken()
				}
			}
			for j, r := range captures {
				env[j] = fr.Get(r)
			}
			fr.Set(result, fn.MakeFunction(typ, env).Interface())
		}, nil
	case *ssa.MakeChan:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		is := c.reg(instr.Size)
		return bindMakeChan(ir, is, typ, c.sourceOf(instr)), nil
	case *ssa.MakeMap:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		if instr.Reserve == nil {
			return bindMakeMap(ir, typ), nil
		}
		return bindMakeMapWithSize(ir, c.reg(instr.Reserve), typ), nil
	case *ssa.MakeSlice:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		il := c.reg(instr.Len)
		ic := c.reg(instr.Cap)
		return bindMakeSlice(ir, il, ic, typ, c.sourceOf(instr)), nil
	case *ssa.Slice:
		bounds := sliceOperands{low: instr.Low != nil, high: instr.High != nil, max: instr.Max != nil}
		typ := c.options.Type(instr.Type())
		isNamed := typ.Kind() == reflect.Slice && typ != reflect.SliceOf(typ.Elem())
		alloc, ok := instr.X.(*ssa.Alloc)
		makesliceCheck := ok && alloc.Comment == "makeslice" && instr.Low == nil && instr.High != nil && instr.Max == nil
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		ih := c.reg(instr.High)
		il := c.reg(instr.Low)
		im := c.reg(instr.Max)
		return bindSlice(ir, ix, ih, il, im, typ, isNamed, bounds, makesliceCheck, c.sourceOf(instr)), nil
	case *ssa.FieldAddr:
		field := c.options.Type(instr.X.Type()).Elem().Field(instr.Field)
		dst, src, source := c.reg(instr), c.reg(instr.X), c.sourceOf(instr)
		if c.options.CacheFieldAddr {
			cache := register(len(c.Stack))
			c.Stack = append(c.Stack, nil)
			c.CacheRegs = append(c.CacheRegs, cache)
			return bindCachedFieldAddr(dst, src, cache, field, source), nil
		}
		return bindFieldAddr(dst, src, field, source), nil
	case *ssa.Field:
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		return bindField(ir, ix, instr.Field, c.sourceOf(instr)), nil
	case *ssa.IndexAddr:
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		ii := c.reg(instr.Index)
		return bindIndexAddr(ir, ix, ii, c.sourceOf(instr)), nil
	case *ssa.Index:
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		ii := c.reg(instr.Index)
		return bindIndex(ir, ix, ii, c.sourceOf(instr)), nil
	case *ssa.Lookup:
		typ := c.options.Type(instr.X.Type())
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		ii := c.reg(instr.Index)
		return bindLookup(ir, ix, ii, typ, instr.CommaOk, c.sourceOf(instr)), nil
	case *ssa.Select:
		ir := c.reg(instr)
		blocking := instr.Blocking
		states := make([]selectOperands, len(instr.States))
		for i, state := range instr.States {
			desc := selectOperands{channel: c.reg(state.Chan), dir: reflect.SelectRecv}
			if state.Dir == types.SendOnly {
				desc.dir = reflect.SelectSend
			}
			desc.hasSend = state.Send != nil
			if desc.hasSend {
				desc.send = c.reg(state.Send)
			}
			desc.elem = c.options.Type(state.Chan.Type()).Elem()
			states[i] = desc
		}
		return bindSelect(ir, blocking, states), nil
	case *ssa.SliceToArrayPointer:
		typ := c.options.Type(instr.Type())
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		return bindSliceToArrayPointer(ir, ix, typ, c.sourceOf(instr)), nil
	case *ssa.Range:
		typ := c.options.Type(instr.X.Type())
		ir := c.reg(instr)
		ix := c.reg(instr.X)
		return bindRange(ir, ix, typ.Kind()), nil
	case *ssa.Next:
		ir := c.reg(instr)
		ii := c.reg(instr.Iter)
		return bindNext(ir, ii, instr.IsString), nil
	case *ssa.TypeAssert:
		return bindTypeAssert(c.reg(instr), c.reg(instr.X), c.options.Type(instr.AssertedType), c.options.Type(instr.X.Type()), instr.CommaOk, c.options.PreserveDiagnosticSource, c.sourceOf(instr), c.assertionError(instr.AssertedType)), nil
	case *ssa.MapUpdate:
		return bindMapUpdate(c.reg(instr.Map), c.reg(instr.Key), c.reg(instr.Value)), nil
	case *ssa.Send:
		return bindSend(c.reg(instr.Chan), c.reg(instr.X)), nil
	case *ssa.Extract:
		if c.extracts[instr] {
			return nil, nil
		}
		ir, it, index := c.reg(instr), c.reg(instr.Tuple), instr.Index
		return func(fr *frame) { fr.Set(ir, fr.Get(it).(interp.Tuple)[index]) }, nil
	case *ssa.Store:
		if addr, ok := instr.Addr.(*ssa.FieldAddr); ok {
			ptr := addr.X.Type().Underlying().(*types.Pointer)
			if fields, ok := ptr.Elem().Underlying().(*types.Struct); ok && fields.Field(addr.Field).Name() == "_" {
				return nil, nil
			}
		}
		return bindStore(c.reg(instr.Addr), c.reg(instr.Val), c.sourceOf(instr)), nil
	case *ssa.Panic:
		return bindPanicAt(c.reg(instr.X), c.sourceOf(instr)), nil
	case *ssa.RunDefers:
		return interp.RunDefers, nil
	case *ssa.DebugRef:
		return c.debugRef(instr), nil
	case *ssa.Call:
		return c.call(instr)
	case *ssa.Defer:
		call, err := c.captureCall(&instr.Call, c.sourceOf(instr))
		if err != nil {
			return nil, err
		}
		call.Roots = c.uintptrRootRegs(&instr.Call)
		return call.bind(c.reg(instr.DeferStack)), nil
	case *ssa.Go:
		call, err := c.captureCall(&instr.Call, c.sourceOf(instr))
		if err != nil {
			return nil, err
		}
		call.Roots = c.uintptrRootRegs(&instr.Call)
		return call.bindGo(), nil
	default:
		return nil, fmt.Errorf("unsupported SSA instruction %T", instr)
	}
}

// Static closure calls copy captures from their original SSA registers.
func onlyStaticClosureCalls(closure *ssa.MakeClosure) bool {
	refs := *closure.Referrers()
	if len(refs) == 0 {
		return false
	}
	for _, ref := range refs {
		call, ok := ref.(*ssa.Call)
		if !ok || call.Call.Value != closure {
			return false
		}
		for _, arg := range call.Call.Args {
			if arg == closure {
				return false
			}
		}
	}
	return true
}

func (c *compiler) call(instr *ssa.Call) (interp.Instruction, error) {
	roots := c.uintptrRootRegs(&instr.Call)
	run, err := c.lowerCall(instr, roots)
	if err == nil && len(roots) != 0 {
		return func(fr *frame) {
			defer runtime.KeepAlive(captureRoots(fr, roots))
			run(fr)
		}, nil
	}
	return run, err
}

func (c *compiler) lowerCall(instr *ssa.Call, roots []register) (interp.Instruction, error) {
	call := &instr.Call
	result := c.reg(instr)
	if builtin, ok := call.Value.(*ssa.Builtin); ok {
		switch builtin.Name() {
		case "recover":
			if token := c.recoverToken; token >= 0 {
				return func(fr *frame) { fr.Set(result, fr.RecoverAt(fr.Get(token))) }, nil
			}
		case "Sizeof", "Alignof", "Offsetof":
			return c.layoutBuiltin(builtin.Name(), result, instr.Pos(), call.Args)
		}
	}
	args := c.regs(call.Args)
	if call.IsInvoke() {
		return bindInvoke(c.reg(call.Value), result, call.Method.Name(), args, c.callDests(instr), c.sourceOf(instr), c.options.ResolveMethod, c.options.MethodVersion), nil
	}
	switch fn := call.Value.(type) {
	case *ssa.Builtin:
		if fn.Name() == "ssa:deferstack" {
			return bindDeferStackPointer(result, c.options.Type(instr.Type())), nil
		}
		var source interp.Source = obj.Source{Position: instr.Pos(), Text: fn.String()}
		if c.options.PreserveDiagnosticSource {
			source = fn
		}
		run := bindBuiltin(source, fn.Name(), result, args, interfaceArgs(fn.Name(), call.Args))
		if run == nil {
			return nil, fmt.Errorf("unsupported builtin %s", fn.Name())
		}
		return run, nil
	case *ssa.MakeClosure:
		if c.options.Observe != nil || c.options.EvalCall != nil || c.options.Debug != nil {
			return bindDynamicCall(c.reg(call.Value), result, args, c.callDests(instr)), nil
		}
		target, err := c.resolve(fn.Fn.(*ssa.Function))
		if err != nil {
			return nil, err
		}
		body, ok := target.(*interp.Function)
		if !ok {
			return nil, fmt.Errorf("closure requires interpreted function")
		}
		args = append(args, c.regs(fn.Bindings)...)
		dests := c.callDests(instr)
		c.childCache = c.childCache || dests != nil
		return bindStaticCall(body, result, args, dests), nil
	case *ssa.Function:
		dests := c.callDests(instr)
		if direct := c.options.Direct; direct != nil {
			if bind, ok := direct(fn); ok {
				return bind(result, args, dests), nil
			}
		}
		target, err := c.resolve(fn)
		if err != nil {
			return nil, err
		}
		switch target := target.(type) {
		case *interp.Function:
			c.childCache = c.childCache || target.Results > 1
			if target.ShortLeaf && roots == nil && target.Results == 1 && target.Args == 1 && target.Env == 0 && len(args) == 1 && result >= 0 && dests == nil && c.options.Observe == nil && c.options.EvalCall == nil {
				// A later call can still reserve the caller's spare frame register.
				c.shortCalls = append(c.shortCalls, shortCallSite{len(c.Instructions), target, args[0], result})
				return interp.RunReturn0, nil // replaced before publishing the body
			}
			return bindStaticCall(target, result, args, dests), nil
		case reflect.Value:
			return BindExternal(target, result, args, dests), nil
		}
	default:
		return bindDynamicCall(c.reg(call.Value), result, args, c.callDests(instr)), nil
	}
	return nil, fmt.Errorf("invalid call target %s", call.Value)
}

// Write into extract registers when every use is a distinct extraction in the
// same block. Debug callbacks can observe the original tuple.
func (c *compiler) callDests(call *ssa.Call) []register {
	n := call.Call.Signature().Results().Len()
	if n < 2 || c.options.Debug != nil || c.options.EvalCall != nil || len(*call.Referrers()) == 0 {
		return nil
	}
	dests := make([]register, n)
	for j := range dests {
		dests[j] = -1
	}
	for _, ref := range *call.Referrers() {
		ex, ok := ref.(*ssa.Extract)
		if !ok || ex.Block() != call.Block() || dests[ex.Index] >= 0 {
			return nil
		}
		dests[ex.Index] = c.reg(ex)
	}
	if c.extracts == nil {
		c.extracts = make(map[*ssa.Extract]bool)
	}
	for _, ref := range *call.Referrers() {
		c.extracts[ref.(*ssa.Extract)] = true
	}
	// Custom call adapters may use the tuple slot as scratch.
	if c.options.Direct == nil && c.options.ResolveMethod == nil {
		c.elidedTuples = append(c.elidedTuples, c.registers[call])
	}
	return dests
}

func (c *compiler) resolve(fn *ssa.Function) (any, error) {
	if c.options.Resolve != nil {
		if target, ok := c.options.Resolve(fn); ok {
			if f, ok := target.(*interp.Function); ok && f != nil {
				return f, nil
			}
			if v, ok := target.(reflect.Value); ok && v.Kind() == reflect.Func {
				return v, nil
			}
		}
	}
	return nil, fmt.Errorf("unresolved function %s", fn)
}

func (c *compiler) assertionError(asserted types.Type) func(target, source, actual reflect.Type) string {
	if describe := c.options.AssertionError; describe != nil {
		return func(target, source, actual reflect.Type) string { return describe(asserted, target, source, actual) }
	}
	return nil
}

func (c *compiler) regs(values []ssa.Value) []register {
	r := make([]register, len(values))
	for j, v := range values {
		r[j] = c.reg(v)
	}
	return r
}

func interfaceArgs(name string, args []ssa.Value) []bool {
	if name != "print" && name != "println" {
		return nil
	}
	flags := make([]bool, len(args))
	for j, arg := range args {
		flags[j] = types.IsInterface(arg.Type())
	}
	return flags
}

func (c *compiler) captureCall(call *ssa.CallCommon, source interp.Source) (capturedCall, error) {
	d := capturedCall{Args: c.regs(call.Args), Source: source}
	switch fn := call.Value.(type) {
	case *ssa.Builtin:
		run := bindCapturedBuiltin(source, fn.Name(), interfaceArgs(fn.Name(), call.Args))
		if run == nil {
			return d, fmt.Errorf("unsupported captured builtin %s", fn.Name())
		}
		d.Target = run
	case *ssa.Function:
		target, err := c.resolve(fn)
		if err != nil {
			return d, err
		}
		d.Target = target
	case *ssa.MakeClosure:
		target, err := c.resolve(fn.Fn.(*ssa.Function))
		if err != nil {
			return d, err
		}
		body, ok := target.(*interp.Function)
		if !ok {
			return d, fmt.Errorf("closure requires interpreted function")
		}
		d.Closure, d.Bindings = body, c.regs(fn.Bindings)
	default:
		d.Receiver = c.reg(call.Value)
		if call.IsInvoke() {
			d.Method = call.Method.Name()
			d.ResolveMethod = c.options.ResolveMethod
		}
	}
	return d, nil
}

func (c *compiler) namedResults(fn *ssa.Function) []register {
	results := fn.Signature.Results()
	regs := make([]register, results.Len())
	for j := 0; j < results.Len(); j++ {
		result := results.At(j)
		regs[j] = -1
		if result.Name() == "" {
			continue
		}
		for v, reg := range c.registers {
			if alloc, ok := v.(*ssa.Alloc); ok && alloc.Comment == result.Name() && alloc.Pos() == result.Pos() {
				regs[j] = reg
				break
			}
		}
	}
	return regs
}

func xtypeValue(c *ssa.Const, kind types.BasicKind) value {
	switch kind {
	case types.Bool, types.UntypedBool:
		return constant.BoolVal(c.Value)
	case types.Int, types.UntypedInt:
		// Assume sizeof(int) is same on host and target.
		return int(c.Int64())
	case types.Int8:
		return int8(c.Int64())
	case types.Int16:
		return int16(c.Int64())
	case types.Int32, types.UntypedRune:
		return int32(c.Int64())
	case types.Int64:
		return c.Int64()
	case types.Uint:
		// Assume sizeof(uint) is same on host and target.
		return uint(c.Uint64())
	case types.Uint8:
		return uint8(c.Uint64())
	case types.Uint16:
		return uint16(c.Uint64())
	case types.Uint32:
		return uint32(c.Uint64())
	case types.Uint64:
		return c.Uint64()
	case types.Uintptr:
		// Assume sizeof(uintptr) is same on host and target.
		return uintptr(c.Uint64())
	case types.Float32:
		return float32(c.Float64())
	case types.Float64, types.UntypedFloat:
		return c.Float64()
	case types.Complex64:
		return complex64(c.Complex128())
	case types.Complex128, types.UntypedComplex:
		return c.Complex128()
	case types.String, types.UntypedString:
		if c.Value.Kind() == constant.String {
			return constant.StringVal(c.Value)
		}
		return string(rune(c.Int64()))
	case types.UnsafePointer:
		return unsafe.Pointer(uintptr(c.Uint64()))
	}
	panic("unreachable")
}

// constValue returns the value of the constant with the
// dynamic type tag appropriate for c.Type().
func (binder *compiler) constant(c *ssa.Const) value {
	typ := c.Type()
	if c.Value == nil {
		if xtype, ok := typ.(*types.Basic); ok && xtype.Kind() == types.UntypedNil {
			return nil
		}
		return reflect.Zero(binder.options.Type(typ)).Interface()
	}
	if xtype, ok := typ.(*types.Basic); ok {
		return xtypeValue(c, xtype.Kind())
	} else if xtype, ok := typ.Underlying().(*types.Basic); ok {
		v := xtypeValue(c, xtype.Kind())
		return reflect.ValueOf(v).Convert(binder.options.Type(typ)).Interface()
	}
	panic(fmt.Sprintf("unparser constValue: %s", c))
}

func bindPosition(tracker *interp.ExecutionTracker, pos token.Position) interp.Instruction {
	if tracker == nil || !tracker.Accepts(pos) {
		return nil
	}
	return func(*frame) { tracker.SetCurrentPosition(pos) }
}

func (c *compiler) debugRef(instr *ssa.DebugRef) interp.Instruction {
	var track interp.Instruction
	if c.options.Tracker != nil && c.fset != nil {
		track = bindPosition(c.options.Tracker, c.fset.Position(instr.Pos()))
	}
	debug := c.options.Debug
	if debug == nil {
		return track
	}
	meta := DebugRef{Function: instr.Parent().String(), Pos: instr.Pos(), Object: instr.Object(), Expr: instr.Expr, IsAddr: instr.IsAddr, FileSet: c.fset}
	r := register(-1)
	if _, ok := meta.Object.(*types.Var); ok {
		r = c.reg(instr.X)
	}
	return func(fr *frame) {
		if track != nil {
			track(fr)
		}
		event := meta
		if r >= 0 {
			event.Value = fr.Get(r)
		}
		debug(event)
	}
}

func (c *compiler) layoutBuiltin(name string, dst register, pos token.Pos, args []ssa.Value) (interp.Instruction, error) {
	sizes := c.options.Sizes
	if sizes == nil {
		sizes = types.SizesFor("gc", runtime.GOARCH)
	}
	invalid := func() (interp.Instruction, error) { return nil, fmt.Errorf("invalid unsafe.%s operands", name) }
	if len(args) == 0 {
		return invalid()
	}
	typ := args[0].Type()
	if len(args) > 1 {
		ptr, ok := typ.Underlying().(*types.Pointer)
		if !ok {
			return invalid()
		}
		typ = ptr.Elem()
	}
	var n int64
	switch name {
	case "Sizeof", "Alignof":
		if len(args) > 2 {
			return invalid()
		}
		if name == "Sizeof" {
			n = sizes.Sizeof(typ)
		} else {
			n = sizes.Alignof(typ)
		}
	case "Offsetof":
		if len(args) == 1 {
			if c.options.Offsetof == nil {
				return invalid()
			}
			var err error
			n, err = c.options.Offsetof(pos, args)
			if err != nil {
				return nil, err
			}
		} else {
			for _, arg := range args[1:] {
				st, ok := typ.Underlying().(*types.Struct)
				k, constantOK := arg.(*ssa.Const)
				if !ok || !constantOK || k.Value == nil || k.Value.Kind() != constant.Int {
					return invalid()
				}
				index, ok := constant.Int64Val(k.Value)
				if !ok || index < 0 || index >= int64(st.NumFields()) {
					return invalid()
				}
				fields := make([]*types.Var, st.NumFields())
				for j := range fields {
					fields[j] = st.Field(j)
				}
				n += sizes.Offsetsof(fields)[index]
				typ = fields[index].Type()
			}
		}
	}
	if n < 0 {
		return invalid()
	}
	result := uintptr(n)
	return func(fr *frame) { fr.Set(dst, result) }, nil
}

func bindEvalCall(run interp.Instruction, eval func(*ssa.Call, ...any), call *ssa.Call, result register) interp.Instruction {
	switch call.Call.Signature().Results().Len() {
	case 0:
		return func(fr *frame) { run(fr); eval(call) }
	case 1:
		return func(fr *frame) { run(fr); eval(call, fr.Get(result)) }
	default:
		return func(fr *frame) {
			run(fr)
			if results, ok := fr.Get(result).(interp.Tuple); ok {
				eval(call, results...)
			}
		}
	}
}

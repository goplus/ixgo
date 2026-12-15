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
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/ixgo/load"
	"github.com/visualfc/xtype"
	"golang.org/x/tools/go/ssa"
)

func (c *Compiler) checkPackages(intp *Interp, prog *ssa.Program, pkgs []*ssa.Package) (err error) {
	if intp.config.Mode&DisableRecover == 0 {
		defer func() {
			if v := recover(); v != nil {
				if e, ok := v.(error); ok {
					err = e
				} else {
					err = fmt.Errorf("%v", v)
				}
			}
		}()
	}
	visit := visitor{
		compiler: c,
		intp:     intp,
		prog:     prog,
		pkgs:     make(map[*ssa.Package]bool),
		base:     fnBase,
	}
	for _, pkg := range pkgs {
		visit.pkgs[pkg] = true
	}
	visit.program()
	return
}

type visitor struct {
	compiler *Compiler
	intp     *Interp
	prog     *ssa.Program
	pkgs     map[*ssa.Package]bool
	base     int
}

func (visit *visitor) program() {
	chks := make(map[string]bool)
	chks[""] = true // anonymous struct embed named type
	for pkg := range visit.pkgs {
		chks[pkg.Pkg.Path()] = true
	}

	isExtern := func(typ reflect.Type) bool {
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		return !chks[typ.PkgPath()]
	}

	methodsOf := func(T types.Type) {
		if types.IsInterface(T) {
			return
		}
		typ := visit.intp.preToType(T)
		// skip extern type
		if isExtern(typ) {
			return
		}
		mmap := make(map[string]*function)
		mset := visit.intp.record.MethodSets.MethodSet(T)
		checkXGo := visit.intp.record.CheckXGo
		for i, n := 0, mset.Len(); i < n; i++ {
			sel := mset.At(i)
			if typesrecord.IsGenericMethod(sel) {
				continue
			}
			obj := sel.Obj()
			// skip embed extern type method
			if pkg := obj.Pkg(); pkg != nil {
				if !chks[pkg.Path()] {
					continue
				}
				if checkXGo && typesrecord.IsXGoOverloadFunc(obj.Type().(*types.Signature)) {
					continue
				}
			}
			fn := visit.prog.MethodValue(sel)
			mmap[obj.Name()] = visit.compiler.functionRecord(visit.intp, fn).fn
			visit.function(fn)
		}
		visit.intp.bindMethodSet(typ, mmap)
	}

	exportedTypeHack := func(t *ssa.Type) {
		if ast.IsExported(t.Name()) && !types.IsInterface(t.Type()) {
			if named, ok := t.Type().(*types.Named); ok && !hasTypeParam(named) {
				methodsOf(named)                   //  T
				methodsOf(types.NewPointer(named)) // *T
			}
		}
	}

	for pkg := range visit.pkgs {
		for _, mem := range pkg.Members {
			switch mem := mem.(type) {
			case *ssa.Function:
				visit.function(mem)
			case *ssa.Type:
				exportedTypeHack(mem)
			}
		}
	}

	for _, T := range visit.prog.RuntimeTypes() {
		methodsOf(T)
	}
	// Type conversion reserves reflection targets, including methods not
	// reached by source calls. Every pending non-generic record must become
	// started in visit.function; otherwise this drain must fail loudly rather
	// than spin forever. Lower remaining targets before publishing.
	for {
		pending := false
		for fn, f := range visit.compiler.funcs {
			if f != nil && !f.started && !hasTypeParam(fn.Type()) {
				visit.function(fn)
				if !f.started {
					panic(fmt.Errorf("function %v was not lowered", fn))
				}
				pending = true
			}
		}
		if !pending {
			break
		}
	}
	visit.finishGCLiveness()
}

func (visit *visitor) finishGCLiveness() {
	// Finish after lowering reflected methods, which may enable GC.
	if visit.intp.gcEnabled || visit.intp.config.Mode&EnableBytecodeDispatch != 0 {
		for _, pfn := range visit.compiler.funcs {
			if pfn != nil && pfn.index != nil {
				pfn.initGCLiveness(visit.intp.gcEnabled)
			}
		}
	}
}

func (visit *visitor) findLinkSym(fn *ssa.Function) (*load.LinkSym, bool) {
	if sp, ok := visit.compiler.ctx.pkgs[fn.Pkg.Pkg.Path()]; ok {
		for _, link := range sp.Links {
			if link.Name == fn.Name() {
				return link, true
			}
		}
	}
	return nil, false
}

func (visit *visitor) findFunction(sym *load.LinkSym) *ssa.Function {
	for pkg := range visit.pkgs {
		if pkg.Pkg.Path() == sym.Linkname.PkgPath {
			if typ := sym.Linkname.Recv; typ != "" {
				var star bool
				if typ[0] == '*' {
					star = true
					typ = typ[1:]
				}
				if obj := pkg.Pkg.Scope().Lookup(typ); obj != nil {
					t := obj.Type()
					if star {
						t = types.NewPointer(t)
					}
					return visit.prog.LookupMethod(t, pkg.Pkg, sym.Linkname.Method)
				}
			}
			return pkg.Func(sym.Linkname.Name)
		}
	}
	return nil
}

func wrapMethodType(sig *types.Signature) *types.Signature {
	params := sig.Params()
	n := params.Len()
	list := make([]*types.Var, n+1)
	list[0] = sig.Recv()
	for i := 0; i < n; i++ {
		list[i+1] = params.At(i)
	}
	return types.NewSignature(nil, types.NewTuple(list...), sig.Results(), sig.Variadic())
}

func (visit *visitor) findLinkFunc(sym *load.LinkSym) (ext reflect.Value, ok bool) {
	ext, ok = findExternLinkFunc(&visit.compiler.ctx.override, visit.compiler.ctx.Loader, &sym.Linkname)
	if ok {
		return
	}
	if link := visit.findFunction(sym); link != nil {
		visit.function(link)
		sig := link.Signature
		if sig.Recv() != nil {
			sig = wrapMethodType(sig)
		}
		typ := visit.intp.preToType(sig)
		pfn := visit.compiler.functionRecord(visit.intp, link).fn
		ext = pfn.makeFunction(typ, nil)
		ok = true
	}
	return
}

func (visit *visitor) markExternal(fn *ssa.Function) {
	if f := visit.compiler.funcs[fn]; f != nil {
		f.started = true
	} else {
		visit.compiler.funcs[fn] = nil
	}
}

func (visit *visitor) function(fn *ssa.Function) {
	if f, seen := visit.compiler.funcs[fn]; seen && (f == nil || f.started) {
		return
	}
	if hasTypeParam(fn.Type()) {
		return
	}
	fnPath := fn.String()
	if value, ok := visit.compiler.ctx.override.Load(fnPath); ok &&
		visit.intp.preToType(fn.Type()) == value.(reflect.Value).Type() {
		visit.markExternal(fn)
		fn.Blocks = nil
		return
	}
	if fn.Blocks == nil {
		visit.markExternal(fn)
		if visit.intp.config.Mode&ExperimentalSupportGC != 0 && !visit.intp.gcEnabled && isRuntimeGCFunction(fn) {
			visit.intp.enableGCLiveness()
		}
		if _, ok := visit.pkgs[fn.Pkg]; ok {
			if _, ok := findExternFunc(visit.intp, &visit.compiler.ctx.override, visit.compiler.ctx.Loader, fn); !ok {
				if sym, ok := visit.findLinkSym(fn); ok {
					if ext, ok := visit.findLinkFunc(sym); ok {
						typ := visit.intp.preToType(fn.Type())
						ftyp := ext.Type()
						if typ != ftyp {
							ext = xtype.ConvertFuncValue(xtype.TypeOfType(typ), ext)
						}
						visit.compiler.ctx.overrides.Store(true)
						visit.compiler.ctx.override.Store(fnPath, ext)
						return
					}
				}
				if visit.compiler.ctx.Mode&EnableNoStrict != 0 {
					typ := visit.intp.preToType(fn.Type())
					numOut := typ.NumOut()
					if numOut == 0 {
						visit.compiler.ctx.overrides.Store(true)
						visit.compiler.ctx.override.Store(fnPath, reflect.MakeFunc(typ, func(args []reflect.Value) (results []reflect.Value) {
							return
						}))
					} else {
						visit.compiler.ctx.overrides.Store(true)
						visit.compiler.ctx.override.Store(fnPath, reflect.MakeFunc(typ, func(args []reflect.Value) (results []reflect.Value) {
							results = make([]reflect.Value, numOut)
							for i := 0; i < numOut; i++ {
								results[i] = reflect.New(typ.Out(i)).Elem()
							}
							return
						}))
					}
					println(fmt.Sprintf("ixgo warning: %v: %v missing function body", visit.compiler.ctx.FileSet.Position(fn.Pos()), fnPath))
					return
				}
				panic(fmt.Errorf("%v: %v missing function body", visit.compiler.ctx.FileSet.Position(fn.Pos()), fnPath))
			}
		}
		return
	}
	pfn := visit.compiler.functionRecord(visit.intp, fn)
	pfn.started = true
	pfn.index = make(map[ssa.Value]uint32)
	if len(fn.TypeArgs()) != 0 {
		visit.intp.record.EnterInstance(fn.TypeParams(), fn.TypeArgs())
		defer visit.intp.record.LeaveInstance()
	}
	visit.intp.loadType(fn.Type())
	for _, alloc := range fn.Locals {
		visit.intp.loadType(alloc.Type())
		visit.intp.loadType(deref(alloc.Type()))
	}
	f := pfn.fn
	entry, leave := visit.compiler.ctx.entryFunc, visit.compiler.ctx.leaveFunc
	f.beginBody(fnPath, leave != nil || visit.intp.config.ExecutionTracker != nil)
	for _, p := range fn.Params {
		pfn.regIndex(p)
	}
	for _, p := range fn.FreeVars {
		pfn.regIndex(p)
	}
	f.reserveTrackingSlot()

	instructionExecution := instructionSupported && visit.intp.config.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0
	if instructionExecution {
		planInstructionLayout(pfn, visit)
	}
	var buf [32]*ssa.Value // avoid alloc in common case
	var instructionBuffer [32]func(*frame)
	for _, b := range fn.Blocks {
		Instrs := instructionBuffer[:]
		if len(b.Instrs) > len(Instrs) {
			Instrs = make([]func(*frame), len(b.Instrs))
		}
		// Reserve a block-sized window, then keep only the instructions emitted.
		sourceStart := len(pfn.ssaInstrs)
		pfn.ssaInstrs = slices.Grow(pfn.ssaInstrs, len(b.Instrs))
		ssaInstrs := pfn.ssaInstrs[sourceStart : sourceStart+len(b.Instrs)]
		var descriptions []typedInstruction
		if instructionSupported && visit.intp.config.Mode&(EnableInstructionDescriptions|EnableInstructionExecution|EnableBytecodeDispatch) != 0 {
			descriptions = make([]typedInstruction, len(b.Instrs))
		}
		var index int
		n := len(b.Instrs)
		for i := 0; i < n; i++ {
			instr := b.Instrs[i]
			ops := instr.Operands(buf[:0])
			switch instr := instr.(type) {
			case *ssa.Alloc:
				visit.intp.loadType(instr.Type())
				visit.intp.loadType(deref(instr.Type()))
			case *ssa.Next:
				// skip *ssa.opaqueType: iter
				ops = nil
			case *ssa.Extract:
				// skip
				ops = nil
			case *ssa.TypeAssert:
				visit.intp.loadType(instr.AssertedType)
			case *ssa.MakeChan:
				visit.intp.loadType(instr.Type())
			case *ssa.MakeMap:
				visit.intp.loadType(instr.Type())
			case *ssa.MakeSlice:
				visit.intp.loadType(instr.Type())
			case *ssa.SliceToArrayPointer:
				visit.intp.loadType(instr.Type())
			case *ssa.Convert:
				visit.intp.loadType(instr.Type())
			case *ssa.ChangeType:
				visit.intp.loadType(instr.Type())
			case *ssa.MakeInterface:
				visit.intp.loadType(instr.Type())
			}
			for _, op := range ops {
				switch v := (*op).(type) {
				case *ssa.Function:
					visit.function(v)
				case nil:
					// skip
				default:
					visit.intp.loadType(v.Type())
				}
			}
			var ifn func(*frame)
			if instructionExecution {
				descriptions[index], ifn = compileInstruction(pfn, instr)
			} else {
				ifn = lowerStackInstr(visit.intp, pfn, instr)
			}
			if ifn == nil {
				continue
			}
			if !instructionExecution && instructionSupported && visit.intp.config.Mode&EnableInstructionDescriptions != 0 {
				var dests []register
				if call, ok := instr.(ssa.Value); ok {
					dests = describeCallResults(pfn, call)
				}
				descriptions[index] = describeInstruction(pfn, instr, instr.Operands(buf[:0]), dests)
				bindRuntimeRegisters(&descriptions[index])
			}
			if evalCall := visit.compiler.ctx.evalCallFn; evalCall != nil {
				if call, ok := instr.(*ssa.Call); ok {
					ir := pfn.regIndex(call)
					ifn = bindEvalCall(ifn, evalCall, call, ir, call.Call.Signature().Results().Len())
				}
			}
			if visit.intp.config.Mode&EnableTracing != 0 {
				var text string
				if v, ok := instr.(ssa.Value); ok {
					text = fmt.Sprintf("\t%-20T %v = %-40v\t%v\n", instr, v.Name(), instr, v.Type())
				} else {
					text = fmt.Sprintf("\t%-20T %v\n", instr, instr)
				}
				_, returns := instr.(*ssa.Return)
				f.addTraceInstruction(instr.String())
				ifn = bindTraceInstruction(ifn, text, index == 0, b.Index, b.Comment, returns)
			}
			Instrs[index] = ifn
			ssaInstrs[index] = instr
			index++
		}
		pfn.ssaInstrs = pfn.ssaInstrs[:sourceStart+index]
		offset := f.appendBlock(Instrs[:index])
		if instructionSupported && descriptions != nil {
			f.appendDescriptions(descriptions[:index])
		}
		if b == fn.Recover && visit.intp.config.Mode&DisableRecover == 0 {
			f.installRecover(offset)
		}
	}
	if leave != nil {
		pfn.needInject = true
	}
	namedResults, injectReturns := injectMissingRunDefers(pfn)
	// Wrap after return injection: the first instruction can itself be Return.
	fset := visit.compiler.ctx.FileSet
	if entry != nil {
		f.installEntryHook(func(fr *Frame) {
			entry(&FuncInfo{Function: fn, Frame: fr, fset: fset})
		})
	}
	if leave != nil {
		f.installLeaveHook(reflect.ValueOf(leave), func(fr *Frame) value {
			return &FuncInfo{Function: fn, Frame: fr, fset: fset}
		})
	}
	if (!instructionExecution || visit.intp.config.Mode&EnableBytecodeDispatch != 0) && visit.intp.config.Mode&DisableMemo == 0 && entry == nil && leave == nil && visit.intp.config.ExecutionTracker == nil &&
		visit.intp.config.Mode&EnableTracing == 0 && visit.compiler.ctx.BuilderMode&ssa.GlobalDebug == 0 &&
		visit.compiler.ctx.evalCallFn == nil && visit.compiler.ctx.debugFunc == nil {
		applyMemoPlugin(pfn)
	}
	captureBytecodeExport(pfn, namedResults, injectReturns)
	finishDispatch(pfn)
	visit.base = f.assignPCs(visit.base, len(pfn.ssaInstrs))
	pfn.planCleanup()
	f.finishFrameLayout(pfn.elidedTuples)
	pfn.finishMetadata()
}

// injectMissingRunDefers runs after all blocks are compiled. Yield
// closures are visited recursively as *ssa.Function operands during the
// block loop, so they have already marked needInject by this point.
// x/tools often omits RunDefers on the enclosing function when the only
// defers live in range-over-func yield bodies. Functions with an injected
// leave hook also need RunDefers even if they have no source-level defers.
func injectMissingRunDefers(pfn *compileFunction) (regs []register, pcs []int) {
	if !pfn.needInject || pfn.hasRunDefers {
		return nil, nil
	}
	regs = namedResultRegs(pfn)
	fn := pfn.Fn
	for i, instr := range pfn.ssaInstrs {
		ret, ok := instr.(*ssa.Return)
		if !ok || ret.Parent() == nil || ret.Block() == fn.Recover {
			continue
		}
		pcs = append(pcs, i)
		pfn.fn.installDeferredReturn(i, regs)
	}
	return regs, pcs
}

func namedResultRegs(pfn *compileFunction) []register {
	results := pfn.Fn.Signature.Results()
	if results.Len() == 0 {
		return nil
	}
	regs := make([]register, results.Len())
	found := false
	for i := 0; i < results.Len(); i++ {
		regs[i] = -1
		res := results.At(i)
		if res.Name() == "" {
			continue
		}
		if alloc := namedResultAlloc(pfn.Fn, res); alloc != nil {
			regs[i] = pfn.regIndex(alloc)
			found = true
		}
	}
	if !found {
		return nil
	}
	return regs
}

func namedResultAlloc(fn *ssa.Function, res *types.Var) *ssa.Alloc {
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			alloc, ok := instr.(*ssa.Alloc)
			if ok && alloc.Comment == res.Name() && alloc.Pos() == res.Pos() {
				return alloc
			}
		}
	}
	return nil
}

// finishMetadata snapshots locations after instruction elision and return wrapping.
func (c *compileFunction) finishMetadata() {
	p, fn := c.fn, c.Fn
	positions := make([]token.Pos, len(c.ssaInstrs))
	for pc, instr := range c.ssaInstrs {
		if instr == nil {
			continue
		}
		pos := instr.Pos()
		// RunDefers locations conventionally point at the function's closing brace.
		if _, ok := instr.(*ssa.RunDefers); ok && fn.Syntax() != nil {
			pos = fn.Syntax().End()
		}
		positions[pc] = pos
	}
	p.setSourceMetadata(fn.Name(), fn.Signature, fn.Pos(), fn.Prog.Fset, positions)
}

func isRuntimeGCFunction(fn *ssa.Function) bool {
	return fn != nil && fn.Name() == "GC" && fn.Pkg != nil && fn.Pkg.Pkg.Path() == "runtime"
}

func (pfn *compileFunction) compileGCLiveness() *gcLivenessPlan {
	plan := &gcLivenessPlan{points: make([]gcLivenessPoint, len(pfn.ssaInstrs))}
	for _, encoded := range pfn.index {
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if !vk.isStatic() && isGCRegisterKind(rk) {
			plan.registers = append(plan.registers, register(encoded&0xffffff))
		}
	}
	slices.Sort(plan.registers)
	plan.registers = slices.Compact(plan.registers)
	liveIn := make(map[*ssa.BasicBlock]map[register]bool)
	regFor := func(v ssa.Value) register {
		encoded, ok := pfn.index[v]
		if !ok {
			return -1
		}
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if vk.isStatic() || !isGCRegisterKind(rk) {
			return -1
		}
		return register(encoded & 0xffffff)
	}
	add := func(dst, src map[register]bool) {
		for reg := range src {
			dst[reg] = true
		}
	}
	liveOut := func(b *ssa.BasicBlock) map[register]bool {
		live := make(map[register]bool)
		for _, succ := range b.Succs {
			add(live, liveIn[succ])
			for i, pred := range succ.Preds {
				if pred != b {
					continue
				}
				for _, instr := range succ.Instrs {
					phi, ok := instr.(*ssa.Phi)
					if !ok {
						break
					}
					if reg := regFor(phi.Edges[i]); reg >= 0 {
						live[reg] = true
					}
				}
			}
		}
		return live
	}
	var ops []*ssa.Value
	transfer := func(live map[register]bool, instr ssa.Instruction) {
		if v, ok := instr.(ssa.Value); ok {
			if reg := regFor(v); reg >= 0 {
				delete(live, reg)
			}
		}
		if _, ok := instr.(*ssa.Phi); !ok {
			ops = closureLivenessOperands(instr, ops[:0])
			for _, op := range ops {
				if *op != nil {
					if reg := regFor(*op); reg >= 0 {
						live[reg] = true
					}
				}
			}
		}
		// A recovered panic resumes in an otherwise disconnected block.
		if pfn.Fn.Recover != nil && instr.Block() != pfn.Fn.Recover {
			add(live, liveIn[pfn.Fn.Recover])
		}
	}
	for _, b := range pfn.Fn.Blocks {
		liveIn[b] = make(map[register]bool)
	}
	for changed := true; changed; {
		changed = false
		for i := len(pfn.Fn.Blocks) - 1; i >= 0; i-- {
			b := pfn.Fn.Blocks[i]
			live := liveOut(b)
			for j := len(b.Instrs) - 1; j >= 0; j-- {
				transfer(live, b.Instrs[j])
			}
			for reg := range live {
				if !liveIn[b][reg] {
					liveIn[b][reg] = true
					changed = true
				}
			}
		}
	}
	regsFor := func(live map[register]bool) []register {
		var regs []register
		for reg := range live {
			regs = append(regs, reg)
		}
		slices.Sort(regs)
		return regs
	}
	plan.recover = regsFor(liveIn[pfn.Fn.Recover])
	plan.blocks = make([]gcLivenessBlock, 0, len(pfn.Fn.Blocks))
	plan.uses = make([]register, 0, len(pfn.ssaInstrs))
	for _, b := range pfn.Fn.Blocks {
		block := gcLivenessBlock{
			liveOut:   regsFor(liveOut(b)),
			isRecover: b == pfn.Fn.Recover,
			transfers: make([]gcLivenessTransfer, len(b.Instrs)),
		}
		for i, instr := range b.Instrs {
			tr := gcLivenessTransfer{def: -1, useStart: len(plan.uses)}
			if v, ok := instr.(ssa.Value); ok {
				tr.def = regFor(v)
			}
			if _, ok := instr.(*ssa.Phi); !ok {
				ops = closureLivenessOperands(instr, ops[:0])
				for _, op := range ops {
					if *op != nil {
						if reg := regFor(*op); reg >= 0 {
							plan.uses = append(plan.uses, reg)
						}
					}
				}
			}
			tr.useEnd = len(plan.uses)
			block.transfers[i] = tr
		}
		plan.blocks = append(plan.blocks, block)
	}
	// Instructions retain block order after elision. Walk each original block
	// once to map execution PCs without a per-instruction hash table.
	cursors := make([]int, len(plan.blocks))
	for pc, instr := range pfn.ssaInstrs {
		point := gcLivenessPoint{block: -1}
		if instr != nil && instr.Block() != nil {
			block := instr.Block()
			for cursors[block.Index] < len(block.Instrs) {
				index := cursors[block.Index]
				cursors[block.Index]++
				if block.Instrs[index] == instr {
					point = gcLivenessPoint{block: block.Index, instr: index}
					break
				}
			}
		}
		plan.points[pc] = point
	}
	plan.captures, plan.byResult = pfn.describeClosureCaptures()
	return plan
}

func (pfn *compileFunction) describeClosureCaptures() ([]closureCapture, map[int]int) {
	var caps []closureCapture
	byResult := make(map[int]int)
	for _, block := range pfn.Fn.Blocks {
		for _, instr := range block.Instrs {
			mc, ok := instr.(*ssa.MakeClosure)
			if !ok {
				continue
			}
			encoded, allocated := pfn.index[mc]
			if !allocated {
				continue
			}
			c := closureCapture{result: int(encoded & 0xffffff)}
			for _, b := range mc.Bindings {
				if b == nil {
					continue
				}
				c.binds = append(c.binds, int(pfn.index[b]&0xffffff))
			}
			byResult[c.result] = len(caps)
			caps = append(caps, c)
		}
	}
	return caps, byResult
}

func (pfn *compileFunction) initGCLiveness(eager bool) {
	if pfn.fn.hasGCRegs {
		pfn.fn.installGCLiveness(pfn.compileGCLiveness(), eager)
	}
}

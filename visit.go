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
	"log"
	"reflect"
	"slices"
	"strings"

	"github.com/goplus/ixgo/load"
	"github.com/visualfc/xtype"
	"golang.org/x/tools/go/ssa"
)

const (
	fnBase = 100
)

func (c *Compiler) checkPackages(intp *Interp, prog *ssa.Program, pkgs []*ssa.Package) (err error) {
	if intp.ctx.Mode&DisableRecover == 0 {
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
		mset := visit.intp.record.methodSets.MethodSet(T)
		checkXGo := visit.intp.record.checkXGo
		for i, n := 0, mset.Len(); i < n; i++ {
			sel := mset.At(i)
			if isGenericMethod(sel) {
				continue
			}
			obj := sel.Obj()
			// skip embed extern type method
			if pkg := obj.Pkg(); pkg != nil {
				if !chks[pkg.Path()] {
					continue
				}
				if checkXGo && isXGoOverloadFunc(obj.Type().(*types.Signature)) {
					continue
				}
			}
			fn := visit.prog.MethodValue(sel)
			mmap[obj.Name()] = visit.compiler.functionRecord(visit.intp, fn).fn
			visit.function(fn)
		}
		visit.intp.msets[typ] = mmap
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
	if visit.intp.gcEnabled || visit.intp.ctx.Mode&EnableBytecodeDispatch != 0 {
		for _, pfn := range visit.compiler.funcs {
			if pfn != nil && pfn.index != nil {
				pfn.initGCLiveness(visit.intp.gcEnabled)
			}
		}
	}
}

func (visit *visitor) findLinkSym(fn *ssa.Function) (*load.LinkSym, bool) {
	if sp, ok := visit.intp.ctx.pkgs[fn.Pkg.Pkg.Path()]; ok {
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
	ext, ok = findExternLinkFunc(visit.intp, &sym.Linkname)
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
	if value, ok := visit.intp.ctx.override.Load(fnPath); ok &&
		visit.intp.preToType(fn.Type()) == value.(reflect.Value).Type() {
		visit.markExternal(fn)
		fn.Blocks = nil
		return
	}
	if fn.Blocks == nil {
		visit.markExternal(fn)
		if visit.intp.ctx.Mode&ExperimentalSupportGC != 0 && !visit.intp.gcEnabled && isRuntimeGCFunction(fn) {
			visit.intp.gcEnabled = true
		}
		if _, ok := visit.pkgs[fn.Pkg]; ok {
			if _, ok := findExternFunc(visit.intp, fn); !ok {
				if sym, ok := visit.findLinkSym(fn); ok {
					if ext, ok := visit.findLinkFunc(sym); ok {
						typ := visit.intp.preToType(fn.Type())
						ftyp := ext.Type()
						if typ != ftyp {
							ext = xtype.ConvertFuncValue(xtype.TypeOfType(typ), ext)
						}
						visit.intp.ctx.override.Store(fnPath, ext)
						return
					}
				}
				if visit.intp.ctx.Mode&EnableNoStrict != 0 {
					typ := visit.intp.preToType(fn.Type())
					numOut := typ.NumOut()
					if numOut == 0 {
						visit.intp.ctx.override.Store(fnPath, reflect.MakeFunc(typ, func(args []reflect.Value) (results []reflect.Value) {
							return
						}))
					} else {
						visit.intp.ctx.override.Store(fnPath, reflect.MakeFunc(typ, func(args []reflect.Value) (results []reflect.Value) {
							results = make([]reflect.Value, numOut)
							for i := 0; i < numOut; i++ {
								results[i] = reflect.New(typ.Out(i)).Elem()
							}
							return
						}))
					}
					println(fmt.Sprintf("ixgo warning: %v: %v missing function body", visit.intp.ctx.FileSet.Position(fn.Pos()), fnPath))
					return
				}
				panic(fmt.Errorf("%v: %v missing function body", visit.intp.ctx.FileSet.Position(fn.Pos()), fnPath))
			}
		}
		return
	}
	pfn := visit.compiler.functionRecord(visit.intp, fn)
	pfn.started = true
	pfn.index = make(map[ssa.Value]uint32)
	if len(fn.TypeArgs()) != 0 {
		visit.intp.record.enterInstance(fn.TypeParams(), fn.TypeArgs())
		defer visit.intp.record.leaveInstance()
	}
	visit.intp.loadType(fn.Type())
	for _, alloc := range fn.Locals {
		visit.intp.loadType(alloc.Type())
		visit.intp.loadType(deref(alloc.Type()))
	}
	f := pfn.fn
	f.metadata.name = fnPath
	entry, leave := visit.intp.ctx.entryFunc, visit.intp.ctx.leaveFunc
	if leave != nil || visit.intp.execution != nil {
		// Mark this before visiting callees, including recursive calls, so
		// call compilation does not select a NoRecover execution path.
		f.Recover = make([]func(*frame), 0)
	}
	for _, p := range fn.Params {
		pfn.regIndex(p)
	}
	for _, p := range fn.FreeVars {
		pfn.regIndex(p)
	}
	if visit.intp.execution != nil {
		// Reserve tracking state after the fixed call slots.
		f.stack = append(f.stack, nil)
	}

	instructionExecution := instructionSupported && visit.intp.ctx.Mode&(EnableInstructionExecution|EnableBytecodeDispatch) != 0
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
		if instructionSupported && visit.intp.ctx.Mode&(EnableInstructionDescriptions|EnableInstructionExecution|EnableBytecodeDispatch) != 0 {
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
				ifn = makeInstr(visit.compiler, visit.intp, pfn, instr)
			}
			if ifn == nil {
				continue
			}
			if !instructionExecution && instructionSupported && visit.intp.ctx.Mode&EnableInstructionDescriptions != 0 {
				var dests []register
				if call, ok := instr.(ssa.Value); ok {
					dests = describeCallResults(pfn, call)
				}
				descriptions[index] = describeInstruction(pfn, instr, instr.Operands(buf[:0]), dests)
				bindRuntimeRegisters(&descriptions[index])
			}
			if visit.intp.ctx.evalMode && fn.String() == "main.init" {
				if visit.intp.ctx.evalInit == nil {
					visit.intp.ctx.evalInit = make(map[string]bool)
				}
				if call, ok := instr.(*ssa.Call); ok {
					key := call.String()
					if strings.HasPrefix(key, "init#") {
						completed := visit.intp.ctx.evalInit
						if completed[key] {
							ifn = func(fr *frame) {}
						} else {
							run := ifn
							ifn = func(fr *frame) {
								run(fr)
								completed[key] = true
							}
						}
					}
				}
			}
			if intp, hook := visit.intp, visit.intp.ctx.evalCallFn; hook != nil {
				if call, ok := instr.(*ssa.Call); ok {
					record := false
					if refs := call.Referrers(); refs != nil {
						record = true
						for _, ref := range *refs {
							if _, debug := ref.(*ssa.DebugRef); !debug {
								record = false
								break
							}
						}
					}
					if record {
						v := call.Call.Value
						if un, ok := v.(*ssa.UnOp); ok {
							v = un.X
						}
						ir := pfn.regIndex(call)
						info := &EvalCallInfo{Name: v.Name(), Results: call.Call.Signature().Results()}
						ofn := ifn
						switch info.Results.Len() {
						case 0:
							ifn = func(fr *frame) {
								ofn(fr)
								hook(intp, info)
							}
						case 1:
							ifn = func(fr *frame) {
								ofn(fr)
								hook(intp, info, fr.reg(ir))
							}
						default:
							ifn = func(fr *frame) {
								ofn(fr)
								// Only report materialized tuple results.
								if r, ok := fr.reg(ir).(tuple); ok {
									hook(intp, info, r...)
								}
							}
						}
					}
				}
			}
			if visit.intp.ctx.Mode&EnableTracing != 0 {
				ofn := ifn
				var text string
				if v, ok := instr.(ssa.Value); ok {
					text = fmt.Sprintf("\t%-20T %v = %-40v\t%v\n", instr, v.Name(), instr, v.Type())
				} else {
					text = fmt.Sprintf("\t%-20T %v\n", instr, instr)
				}
				f.metadata.traceInstructions = append(f.metadata.traceInstructions, instr.String())
				ifn = func(fr *frame) {
					log.Print(text)
					ofn(fr)
				}
				if index == 0 {
					ofn := ifn
					bi := b.Index
					common := b.Comment
					ifn = func(fr *frame) {
						log.Printf(".%v %v\n", bi, common)
						ofn(fr)
					}
				}
				if index == 0 && b.Index == 0 {
					ofn := ifn
					ifn = func(fr *frame) {
						log.Printf("Entering %v%v.", fr.pfn.metadata.name, loc(fr.pfn.metadata.fileSet, fr.pfn.metadata.entryPos))
						ofn(fr)
					}
				}
				if _, ok := instr.(*ssa.Return); ok {
					ofn := ifn
					ifn = func(fr *frame) {
						ofn(fr)
						if caller := fr.caller; caller != nil && caller.pfn != nil {
							p, pc := caller.pfn, int(caller.ipc)-1
							if pc >= 0 && pc < len(p.metadata.traceInstructions) {
								log.Printf("Leaving %v, resuming %v call %v%v.\n",
									fr.pfn.metadata.name, p.metadata.name, p.metadata.traceInstructions[pc], loc(p.metadata.fileSet, p.PosForPC(pc)))
								return
							}
						}
						log.Printf("Leaving %v.\n", fr.pfn.metadata.name)
					}
				}
			}
			Instrs[index] = ifn
			ssaInstrs[index] = instr
			index++
		}
		offset := len(f.Instrs)
		f.Blocks = append(f.Blocks, offset)
		f.Instrs = append(f.Instrs, Instrs[:index]...)
		pfn.ssaInstrs = pfn.ssaInstrs[:sourceStart+index]
		if instructionSupported && visit.intp.ctx.Mode&(EnableInstructionDescriptions|EnableInstructionExecution|EnableBytecodeDispatch) != 0 {
			f.Code = append(f.Code, descriptions[:index]...)
		}
		if b == fn.Recover && visit.intp.ctx.Mode&DisableRecover == 0 {
			f.Recover = f.Instrs[offset:]
			f.setBytecodeRecover(int32(offset))
		}
	}
	if leave != nil {
		pfn.needInject = true
	}
	namedResults, injectReturns := injectMissingRunDefers(pfn)
	// Wrap after return injection: the first instruction can itself be Return.
	fset := visit.intp.ctx.FileSet
	if entry != nil {
		first := f.Instrs[0]
		f.Instrs[0] = func(fr *frame) {
			entry(&FuncInfo{Function: fn, Frame: fr, fset: fset})
			first(fr)
		}
	}
	if leave != nil {
		first := f.Instrs[0]
		f.Instrs[0] = func(fr *frame) {
			// Registered first, so the hook runs after user defers.
			pushDeferAt(&fr._defer, &_defer{
				fn:   reflect.ValueOf(leave),
				args: []value{&FuncInfo{Function: fn, Frame: fr, fset: fset}},
			})
			first(fr)
		}
	}
	if (!instructionExecution || visit.intp.ctx.Mode&EnableBytecodeDispatch != 0) && visit.intp.ctx.Mode&DisableMemo == 0 && entry == nil && leave == nil && visit.intp.execution == nil &&
		visit.intp.ctx.Mode&EnableTracing == 0 && visit.intp.ctx.BuilderMode&ssa.GlobalDebug == 0 &&
		visit.intp.ctx.evalCallFn == nil && visit.intp.ctx.debugFunc == nil {
		applyMemoPlugin(pfn)
	}
	captureBytecodeExport(pfn, namedResults, injectReturns)
	finishDispatch(pfn)
	f.base = visit.base
	visit.base += len(pfn.ssaInstrs) + 2
	pfn.initPool()
	pfn.finishMetadata()
}

func loc(fset *token.FileSet, pos token.Pos) string {
	if pos == token.NoPos {
		return ""
	}
	return " at " + fset.Position(pos).String()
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
	wrap := wrapReturnReloadNamedResults(regs)
	fn := pfn.Fn
	for i, instr := range pfn.ssaInstrs {
		ret, ok := instr.(*ssa.Return)
		if !ok || ret.Parent() == nil || ret.Block() == fn.Recover {
			continue
		}
		pcs = append(pcs, i)
		orig := pfn.fn.Instrs[i]
		pfn.fn.Instrs[i] = wrap(func(fr *frame) {
			if fr._defer != nil {
				fr.runDefers()
			}
			orig(fr)
		})
	}
	return regs, pcs
}

func wrapReturnReloadNamedResults(regs []register) func(func(*frame)) func(*frame) {
	if regs == nil {
		return func(ret func(*frame)) func(*frame) { return ret }
	}
	return func(ret func(*frame)) func(*frame) {
		return func(fr *frame) {
			ret(fr)
			for i, reg := range regs {
				if reg < 0 {
					continue
				}
				if ptr := fr.reg(reg); ptr != nil {
					fr.stack[i] = reflect.ValueOf(ptr).Elem().Interface()
				}
			}
		}
	}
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
	p.metadata.shortName, p.metadata.signature, p.metadata.entryPos = fn.Name(), fn.Signature, fn.Pos()
	p.metadata.fileSet = fn.Prog.Fset
	if strings.HasSuffix(p.metadata.name, "$thunk") {
		p.metadata.interfaceThunk = isInterfaceThunk(fn.Signature)
	}
	p.metadata.entry = fn.Prog.Fset.Position(fn.Pos())
	p.metadata.sourcePositions = make([]token.Pos, len(c.ssaInstrs))
	for pc, instr := range c.ssaInstrs {
		if instr == nil {
			continue
		}
		pos := instr.Pos()
		// RunDefers locations conventionally point at the function's closing brace.
		if _, ok := instr.(*ssa.RunDefers); ok && fn.Syntax() != nil {
			pos = fn.Syntax().End()
		}
		p.metadata.sourcePositions[pc] = pos
	}
}

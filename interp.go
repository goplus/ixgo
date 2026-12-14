// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// package ixgo defines an interpreter for the SSA
// representation of Go programs.
//
// This interpreter is provided as an adjunct for testing the SSA
// construction algorithm.  Its purpose is to provide a minimal
// metacircular implementation of the dynamic semantics of each SSA
// instruction.  It is not, and will never be, a production-quality Go
// interpreter.
//
// The following is a partial list of Go features that are currently
// unsupported or incomplete in the interpreter.
//
// * Unsafe operations, including all uses of unsafe.Pointer, are
// impossible to support given the "boxed" value representation we
// have chosen.
//
// * The reflect package is only partially implemented.
//
// * The "testing" package is no longer supported because it
// depends on low-level details that change too often.
//
// * "sync/atomic" operations are not atomic due to the "boxed" value
// representation: it is not possible to read, modify and write an
// interface value atomically. As a consequence, Mutexes are currently
// broken.
//
// * recover is only partially implemented.  Also, the interpreter
// makes no attempt to distinguish target panics from interpreter
// crashes.
//
// * the sizes of the int, uint and uintptr types in the target
// program are assumed to be the same as those of the interpreter
// itself.
//
// * all values occupy space, even those of types defined by the spec
// to have zero size, e.g. struct{}.  This can cause asymptotic
// performance degradation.
//
// * os.Exit is implemented using panic, causing deferred functions to
// run.

package ixgo

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/reflectx"
	"github.com/visualfc/gid"
	"github.com/visualfc/xtype"
	"golang.org/x/tools/go/ssa"
)

var (
	maxMemLen int
)

const intSize = 32 << (^uint(0) >> 63)

func init() {
	if intSize == 32 {
		maxMemLen = 1<<31 - 1
	} else {
		v := int64(1) << 59
		maxMemLen = int(v)
	}
}

type namedEntry struct {
	fn        *function
	signature types.Type
}

type namedBindings struct {
	entries   map[string]namedEntry
	mainTypes *types.Package
}

// InterpConfig contains interpreter execution settings. NewInterpWithConfig
// and LoadWithConfig copy the supplied configuration. Its zero-valued settings
// apply as supplied, including a zero Mode, except for FileSet and Externals,
// which fall back to the Context when nil. The compiler Context still supplies
// compilation settings and hooks such as SetDebug and SetFuncHook.
type InterpConfig struct {
	Mode             Mode
	CallForPool      int
	Output           io.Writer
	PanicFunc        func(*PanicInfo)
	ExecutionTracker *ExecutionTracker
	// FileSet resolves source positions. Source compilation and bytecode
	// loading supply their own position table when one is available.
	FileSet *token.FileSet
	// Externals maps qualified symbol names to reflect.Value overrides.
	// These overrides apply only to bytecode linking. Nil uses the loading
	// Context's registry. Source compilation uses the compiler Context's registry.
	Externals *sync.Map
}

func (cfg *InterpConfig) writeOutput(data []byte) (int, error) {
	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}
	return out.Write(data)
}

func (i *Interp) handlePanic(fr *frame, source funcInstr, err error) error {
	var parent *function
	if fr != nil {
		parent = fr.pfn
	}
	return i.reportPanic(fr, parent, source, err)
}

func (i *Interp) reportPanic(fr *frame, parent *function, source funcInstr, err error) error {
	fset := i.sourceFileSet()
	if parent != nil && parent.metadata.fileSet != nil {
		fset = parent.metadata.fileSet
	}
	info := &PanicInfo{funcInstr: source, Frame: fr, parent: parent, fset: fset, Error: err}
	i.config.PanicFunc(info)
	if info.Error != nil {
		return info.Error
	}
	return err
}

type Interp struct {
	config       *InterpConfig
	observable   bool
	rctx         *reflectx.Context
	record       *TypesRecord                            // lookup type and ToType
	globals      map[string]value                        // addresses of global variables (immutable)
	chkinit      map[string]bool                         // init vars
	preloadTypes map[types.Type]reflect.Type             // preload types.Type -> reflect.Type
	methods      map[*types.Func]*function               // reflection declarations; read-only after compilation
	msets        map[reflect.Type](map[string]*function) // user defined type method sets
	chexit       chan int                                // call os.Exit code by chan for runtime.Goexit
	run          atomic.Pointer[interpRun]               // call by go func error for context
	deferMap     sync.Map                                // defer goroutine id -> call frame
	rfuncMap     sync.Map                                // reflect.Value(fn).Pointer -> *function
	typesMutex   sync.RWMutex                            // findType/toType mutex
	mainid       uint64                                  // main goroutine id
	exitCode     int                                     // call os.Exit code
	goroutines   int32                                   // atomically updated
	deferCount   int32                                   // fast has defer check
	goexited     int32                                   // is call runtime.Goexit
	exited       int32                                   // is call os.Exit
	gcEnabled    bool                                    // program can invoke runtime.GC
	execution    *ExecutionTracker                       // optional execution tracking session
	interpExt
	bytecodeOrigin
	namedBindings
	funcs []*function // reserved function identities, including PC lookup targets
}

func isRuntimeGCFunction(fn *ssa.Function) bool {
	return fn != nil && fn.Name() == "GC" && fn.Pkg != nil && fn.Pkg.Pkg.Path() == "runtime"
}

func (i *Interp) findType(rt reflect.Type, local bool) (types.Type, bool) {
	i.typesMutex.Lock()
	defer i.typesMutex.Unlock()
	if local {
		return i.record.LookupLocalTypes(rt)
	} else {
		return i.record.LookupTypes(rt)
	}
}

func (i *Interp) tryDeferFrame() *frame {
	if i != nil && atomic.LoadInt32(&i.deferCount) != 0 {
		if f, ok := i.deferMap.Load(GoroutineID()); ok {
			return f.(*frame)
		}
	}
	return rootFrame()
}

func (pfn *function) callFunctionByReflect(mtyp reflect.Type, args []reflect.Value, env []interface{}) []reflect.Value {
	return pfn.Interp.callFunctionByReflect(pfn.Interp.tryDeferFrame(), pfn, mtyp, args, env)
}

func (i *Interp) FindMethod(mtyp reflect.Type, fn *types.Func) func([]reflect.Value) []reflect.Value {
	pfn := i.methods[fn]
	if pfn == nil {
		if instructionSupported && i.hasLoadedBytecode() {
			pfn = i.lookupBytecodeMethod(fn)
		} else if len(i.methods) != 0 || len(i.msets) != 0 {
			pfn = i.findSourceMethod(fn)
		}
	}
	if pfn != nil {
		return func(args []reflect.Value) []reflect.Value {
			return pfn.callFunctionByReflect(mtyp, args, nil)
		}
	}
	name := fn.FullName()
	if value, ok := externValues.Load(name); ok && value.(reflect.Value).Kind() == reflect.Func {
		v := value.(reflect.Value)
		if v.Type().IsVariadic() {
			return func(args []reflect.Value) []reflect.Value {
				return v.CallSlice(args)
			}
		}
		return func(args []reflect.Value) []reflect.Value {
			return v.Call(args)
		}
	}
	panic(fmt.Sprintf("Not found method %v", fn))
}

// findSourceMethod resolves a host-supplied descriptor to an existing binding.
func (i *Interp) findSourceMethod(fn *types.Func) *function {
	recv := fn.Signature().Recv()
	if recv == nil {
		return nil
	}
	t := recv.Type()
	sel := typesrecord.MethodSets(i.record).MethodSet(t).Lookup(fn.Pkg(), fn.Name())
	if sel == nil {
		return nil
	}
	decl := sel.Obj().(*types.Func)
	if len(sel.Index()) == 1 && types.Identical(t, decl.Signature().Recv().Type()) {
		return i.methods[decl]
	}
	// Promotions and pointer adaptations require the selected receiver's wrapper.
	rt := i.preloadTypes[t]
	if rt == nil {
		i.typesMutex.RLock()
		rt, _, _ = typesrecord.LookupCache(i.record, t)
		i.typesMutex.RUnlock()
	}
	pfn, _ := i.findMethod(rt, fn.Name())
	return pfn
}

type _defer struct {
	fn            value
	tail          *_defer
	args          []value
	interfaceArgs []bool
}

type frame struct {
	pfn       *function
	stack     []value // result args env datas
	ipc       int32
	block     int32 // zero-based block ID; -1 denotes a root frame
	pred      int32 // zero-based predecessor block ID used by Phi
	caller    *frame
	callee    *frame
	_defer    *_defer
	_panic    *_panic
	phiVals   []value // temporary values for parallel phi assignments
	deferid   uint64
	extension *frameExtension
}

func dumpBlock(block *ssa.BasicBlock, level int, pc ssa.Instruction) {
	if level == 0 {
		fmt.Printf("--- %v ---\n", block.Parent())
	}
	fmt.Printf("%v.%v %v    Jump:%v Idom:%v\n", strings.Repeat("  ", level), block.Index, block.Comment, block.Succs, block.Idom())
	for _, instr := range block.Instrs {
		var head string
		if instr == pc {
			head = " " + strings.Repeat("    ", level) + "=>"
		} else {
			head = "   " + strings.Repeat("    ", level)
		}
		if value, ok := instr.(ssa.Value); ok {
			fmt.Printf("%v %-20T %-4v = %v %v\n", head, instr, value.Name(), instr, value.Type())
		} else {
			fmt.Printf("%v %-20T   %v\n", head, instr, instr)
		}
	}
	for _, v := range block.Dominees() {
		dumpBlock(v, level+1, pc)
	}
}

func (fr *frame) gc() {
	if !fr.valid() {
		return
	}
	// Hidden caches are not part of SSA liveness.
	for _, reg := range fr.pfn.cacheRegs {
		fr.stack[reg] = nil
	}
	for i := range fr.phiVals {
		fr.phiVals[i] = nil
	}
	pc := fr.ipc - 1
	if pc < 0 || int(pc) >= len(fr.pfn.gcRegs) {
		return
	}
	for _, reg := range fr.pfn.gcRegsForPC(int(pc)) {
		fr.stack[reg] = nil
	}
}

// gcLivenessPlan contains no SSA objects. Block live-out sets and backwards
// register transfers defer per-PC dead-set materialization without retaining SSA.
type gcLivenessPlan struct {
	registers []register
	blocks    []gcLivenessBlock
	points    []gcLivenessPoint
	uses      []register
	recover   []register
	captures  []closureCapture
	byResult  map[int]int
}

type gcLivenessBlock struct {
	liveOut   []register
	transfers []gcLivenessTransfer
	isRecover bool
}

type gcLivenessTransfer struct {
	def      register
	useStart int
	useEnd   int
}

type gcLivenessPoint struct {
	block int
	instr int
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

func (plan *gcLivenessPlan) regsAt(pc int) []register {
	if plan == nil || pc < 0 || pc >= len(plan.points) {
		return nil
	}
	point := plan.points[pc]
	if point.block < 0 {
		return nil
	}
	block := &plan.blocks[point.block]
	dead := make(map[int]bool, len(plan.registers))
	for _, reg := range plan.registers {
		dead[int(reg)] = true
	}
	for _, reg := range block.liveOut {
		dead[int(reg)] = false
	}
	for i := len(block.transfers) - 1; i > point.instr; i-- {
		tr := &block.transfers[i]
		if tr.def >= 0 {
			dead[int(tr.def)] = true
		}
		for _, reg := range plan.uses[tr.useStart:tr.useEnd] {
			dead[int(reg)] = false
		}
	}
	if !block.isRecover {
		for _, reg := range plan.recover {
			dead[int(reg)] = false
		}
	}
	keepLiveClosureBindings(dead, plan.captures, plan.byResult)
	regs := make([]register, 0, len(plan.registers))
	for _, reg := range plan.registers {
		if dead[int(reg)] {
			regs = append(regs, reg)
		}
	}
	return regs
}

const maxEagerGCLivenessPCs = 1024

// initGCLiveness lowers SSA liveness before releasing compilation state.
// Large functions materialize per-PC cleanup sets on first use.
func (pfn *compileFunction) initGCLiveness(eager bool) {
	f := pfn.fn
	if !f.hasGCRegs {
		return
	}
	f.gcPlan = pfn.compileGCLiveness()
	f.gcRegs = make([][]register, len(pfn.ssaInstrs))
	f.gcReady = make([]atomic.Bool, len(pfn.ssaInstrs))
	if !eager || len(pfn.ssaInstrs) > maxEagerGCLivenessPCs {
		return
	}
	for pc := range pfn.ssaInstrs {
		f.gcRegs[pc] = f.gcPlan.regsAt(pc)
		f.gcReady[pc].Store(true)
	}
	f.gcPlan = nil
}

func (pfn *function) gcRegsForPC(pc int) []register {
	if pfn.gcReady == nil || pfn.gcReady[pc].Load() {
		return pfn.gcRegs[pc]
	}
	pfn.gcMu.Lock()
	defer pfn.gcMu.Unlock()
	if !pfn.gcReady[pc].Load() {
		pfn.gcRegs[pc] = pfn.gcPlan.regsAt(pc)
		pfn.gcReady[pc].Store(true)
	}
	return pfn.gcRegs[pc]
}

func isGCRegisterKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Func, reflect.Ptr, reflect.Array, reflect.Slice, reflect.Map, reflect.Struct, reflect.Interface:
		return true
	default:
		return false
	}
}

// keepLiveClosureBindings keeps registers captured by a still-live MakeClosure.
// Bindings can be Allocs, another MakeClosure, or any other SSA value; they
// are not operands of later uses of the closure, so the operand scan would
// treat them as dead while the closure still holds them.
//
// Nested closures are propagated with a worklist: a live outer closure may
// revive an inner MakeClosure register, which is then enqueued so its own
// bindings are kept. dead only flips true→false, so the worklist finishes.
func keepLiveClosureBindings(dead map[int]bool, caps []closureCapture, byResult map[int]int) {
	if len(caps) == 0 {
		return
	}
	q := make([]int, 0, len(caps))
	queued := make([]bool, len(caps))
	for i, c := range caps {
		if !dead[c.result] {
			q = append(q, i)
			queued[i] = true
		}
	}
	for len(q) > 0 {
		i := q[len(q)-1]
		q = q[:len(q)-1]
		for _, idx := range caps[i].binds {
			if !dead[idx] {
				continue
			}
			dead[idx] = false
			if j, ok := byResult[idx]; ok && !queued[j] {
				q = append(q, j)
				queued[j] = true
			}
		}
	}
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

// rootFrame creates a caller/root frame that must not be treated as an executable block.
func rootFrame() *frame { return &frame{block: -1} }

func (fr *frame) valid() bool {
	return fr != nil && fr.pfn != nil && fr.block >= 0
}

func (fr *frame) pc() uintptr {
	return uintptr(fr.pfn.base + int(fr.ipc))
}

func (fr *frame) aborted() bool {
	return fr != nil && fr.ipc != -1
}

func (fr *frame) setReg(ir register, v value) {
	fr.stack[ir] = v
}

func (fr *frame) reg(ir register) value {
	return fr.stack[ir]
}

func (fr *frame) bytes(ir register) []byte {
	return xtype.Bytes(fr.stack[ir])
}

func (fr *frame) runes(ir register) []rune {
	return xtype.Runes(fr.stack[ir])
}

func (fr *frame) bool(ir register) bool {
	return xtype.Bool(fr.stack[ir])
}

func (fr *frame) int(ir register) int {
	return xtype.Int(fr.stack[ir])
}

func (fr *frame) int8(ir register) int8 {
	return xtype.Int8(fr.stack[ir])
}

func (fr *frame) int16(ir register) int16 {
	return xtype.Int16(fr.stack[ir])
}

func (fr *frame) int32(ir register) int32 {
	return xtype.Int32(fr.stack[ir])
}

func (fr *frame) int64(ir register) int64 {
	return xtype.Int64(fr.stack[ir])
}

func (fr *frame) uint(ir register) uint {
	return xtype.Uint(fr.stack[ir])
}

func (fr *frame) uint8(ir register) uint8 {
	return xtype.Uint8(fr.stack[ir])
}

func (fr *frame) uint16(ir register) uint16 {
	return xtype.Uint16(fr.stack[ir])
}

func (fr *frame) uint32(ir register) uint32 {
	return xtype.Uint32(fr.stack[ir])
}

func (fr *frame) uint64(ir register) uint64 {
	return xtype.Uint64(fr.stack[ir])
}

func (fr *frame) uintptr(ir register) uintptr {
	return xtype.Uintptr(fr.stack[ir])
}

func (fr *frame) float32(ir register) float32 {
	return xtype.Float32(fr.stack[ir])
}

func (fr *frame) float64(ir register) float64 {
	return xtype.Float64(fr.stack[ir])
}

func (fr *frame) complex64(ir register) complex64 {
	return xtype.Complex64(fr.stack[ir])
}

func (fr *frame) complex128(ir register) complex128 {
	return xtype.Complex128(fr.stack[ir])
}

func (fr *frame) string(ir register) string {
	return xtype.String(fr.stack[ir])
}

func (fr *frame) pointer(ir register) unsafe.Pointer {
	return xtype.Pointer(fr.stack[ir])
}

func (fr *frame) copyReg(dst register, src register) {
	fr.stack[dst] = fr.stack[src]
}

// Copy results so they do not alias the pooled frame stack.
func (fr *frame) resultTuple() tuple {
	return append(tuple(nil), fr.stack[:fr.pfn.nres]...)
}

func copyCallResults(caller, callee *frame, ir register, dests []register) {
	if dests != nil {
		cs := callee.stack
		for i, d := range dests {
			if d >= 0 && i < len(cs) {
				caller.stack[d] = cs[i]
			}
		}
		return
	}
	switch callee.pfn.nres {
	case 0:
	case 1:
		caller.setReg(ir, callee.stack[0])
	default:
		caller.setReg(ir, callee.resultTuple())
	}
}

func copyExternalResults(caller *frame, ir register, dests []register, results []reflect.Value) {
	n := len(results)
	if dests != nil {
		for i, d := range dests {
			if d >= 0 && i < n {
				caller.stack[d] = results[i].Interface()
			}
		}
		return
	}
	switch n {
	case 0:
	case 1:
		caller.setReg(ir, results[0].Interface())
	default:
		res := make(tuple, n)
		for i, r := range results {
			res[i] = r.Interface()
		}
		caller.setReg(ir, res)
	}
}

func (fr *frame) runtimeError(instr funcInstr, text string) error {
	if fr.pfn.Interp.config != nil && fr.pfn.Interp.config.PanicFunc != nil {
		return fr.pfn.Interp.handlePanic(fr, instr, RuntimeError(text))
	}
	return RuntimeError(text)
}

func (fr *frame) plainError(instr funcInstr, text string) error {
	if fr.pfn.Interp.config != nil && fr.pfn.Interp.config.PanicFunc != nil {
		return fr.pfn.Interp.handlePanic(fr, instr, PlainError(text))
	}
	return PlainError(text)
}

type _panic struct {
	arg       interface{}
	link      *_panic
	pcs       []uintptr
	aborted   bool
	recovered bool
}

func (p *_panic) isNil() bool {
	return p == nil || p.recovered
}

// runDefer runs a deferred call d.
// It always returns normally, but may set or clear fr.panic.
func (fr *frame) runDefer(d *_defer) (ok bool) {
	defer func() {
		if !ok {
			// Deferred call created a new state of panic.
			if fr._panic != nil {
				fr._panic.aborted = true
			}
			fr._panic = &_panic{arg: recover(), link: fr._panic}
			// no tail add callee.pc
			if d.tail != nil {
				callee := fr.callee
				for callee.aborted() {
					fr._panic.pcs = append([]uintptr{callee.pc()}, fr._panic.pcs...)
					callee = callee.callee
				}
			}
		}
	}()
	fr.pfn.Interp.callDiscardsResult(fr, d.fn, d.args, d.interfaceArgs)
	ok = true
	return
}

// runDefers executes fr's deferred function calls in LIFO order.
//
// On entry, fr.panicking indicates a state of panic; if
// true, fr.panic contains the panic value.
//
// On completion, if a deferred call started a panic, or if no
// deferred call recovered from a previous state of panic, then
// runDefers itself panics after the last deferred call has run.
//
// If there was no initial state of panic, or it was recovered from,
// runDefers returns normally.
func deferHead(p **_defer) *atomic.Pointer[_defer] {
	// atomic.Pointer[T] is a single unsafe.Pointer; the runtime aliases
	// it the same way. noCopy is bypassed, but the pointer is never copied.
	return (*atomic.Pointer[_defer])(unsafe.Pointer(p))
}

func pushDeferAt(head **_defer, d *_defer) {
	p := deferHead(head)
	for {
		old := p.Load()
		d.tail = old
		if p.CompareAndSwap(old, d) {
			return
		}
	}
}

// deferStackHead recovers the owner's defer list from an ssa:deferstack token.
// x/tools v0.49 typed the token as a pointer, so it stayed **_defer. v0.52
// made tDeferStack a named unsafe.Pointer; Store/Load then boxes it as
// unsafe.Pointer or a named type with that kind.
func deferStackHead(v value) (**_defer, bool) {
	switch h := v.(type) {
	case **_defer:
		return h, h != nil
	case unsafe.Pointer:
		if h == nil {
			return nil, false
		}
		return (**_defer)(h), true
	}
	if v == nil {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.UnsafePointer {
		p := rv.UnsafePointer()
		if p == nil {
			return nil, false
		}
		return (**_defer)(p), true
	}
	return nil, false
}

func (fr *frame) runDefers() {
	interp := fr.pfn.Interp
	atomic.AddInt32(&interp.deferCount, 1)
	fr.deferid = GoroutineID()
	interp.deferMap.Store(fr.deferid, fr)
	d := deferHead(&fr._defer).Swap(nil)
	for ; d != nil; d = d.tail {
		fr.runDefer(d)
	}
	interp.deferMap.Delete(fr.deferid)
	atomic.AddInt32(&interp.deferCount, -1)
	fr.deferid = 0
	// runtime.Goexit() fr.panic == nil
	if !fr._panic.isNil() {
		panic(fr._panic.arg) // new panic, or still panicking
	}
}

func SetValue(v reflect.Value, x reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(x.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(x.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(x.Uint())
	case reflect.Uintptr:
		v.SetUint(x.Uint())
	case reflect.Float32, reflect.Float64:
		v.SetFloat(x.Float())
	case reflect.Complex64, reflect.Complex128:
		v.SetComplex(x.Complex())
	case reflect.String:
		v.SetString(x.String())
	case reflect.UnsafePointer:
		v.SetPointer(unsafe.Pointer(x.Pointer()))
	case reflect.Struct:
		v.Set(x)
	default:
		v.Set(x)
	}
}

// DebugInfo describes a source expression observed during execution.
// Both backends supply source metadata without retaining an SSA instruction.
// Variable values are read from the current frame when AsVar is called.
type DebugInfo struct {
	function string
	pos      token.Pos
	object   types.Object
	Expr     ast.Expr // Source expression associated with this debug event.
	IsAddr   bool     // The underlying runtime operand holds the expression's address.
	fset     *token.FileSet
	toValue  func() (*types.Var, interface{}, bool)
}

// FunctionName identifies the function producing this debug event.
func (i *DebugInfo) FunctionName() string {
	if i == nil {
		return ""
	}
	return i.function
}

func (i *DebugInfo) Pos() token.Pos {
	if i == nil {
		return token.NoPos
	}
	return i.pos
}

func (i *DebugInfo) Object() types.Object {
	if i == nil {
		return nil
	}
	return i.object
}

func (i *DebugInfo) Position() token.Position {
	if i == nil || i.fset == nil {
		return token.Position{}
	}
	return i.fset.Position(i.Pos())
}

func (i *DebugInfo) AsVar() (*types.Var, interface{}, bool) {
	if i != nil && i.toValue != nil {
		return i.toValue()
	}
	return nil, nil, false
}

func (i *DebugInfo) AsFunc() (*types.Func, bool) {
	v, ok := i.Object().(*types.Func)
	return v, ok
}

func (i *DebugInfo) Name() string {
	if obj := i.Object(); obj != nil {
		return obj.Name()
	}
	return ""
}

func (i *DebugInfo) String() string {
	if obj := i.Object(); obj != nil {
		return obj.String()
	}
	if i != nil && i.Expr != nil {
		var buf bytes.Buffer
		fset := i.fset
		if fset == nil {
			fset = token.NewFileSet()
		}
		if err := format.Node(&buf, fset, i.Expr); err == nil {
			return buf.String()
		}
	}
	return ""
}

// prepareGoCall transfers interpreted arguments and closure bindings to the
// goroutine frame before starting it. Keeping a separate function/argument
// slice on the host goroutine stack would retain dead bindings while it blocks.
func (i *Interp) prepareGoCall(root *frame, fn value, args []value, interfaceArgs []bool) func() {
	var pfn *function
	var env []value
	switch f := fn.(type) {
	case *function:
		pfn = f
	case *closure:
		pfn, env = f.pfn, f.env
	}
	if pfn == nil {
		return func() { i.callDiscardsResult(root, fn, args, interfaceArgs) }
	}
	root.pfn = pfn
	fr := pfn.allocFrame(root)
	copy(fr.stack[pfn.nres:pfn.nres+pfn.narg], args)
	copy(fr.stack[pfn.nres+pfn.narg:], env)
	return func() {
		fr.run()
		pfn.deleteFrame(root, fr)
	}
}

// call interprets a call to a function (function, builtin or closure)
// fn with arguments args, returning its result.
// callpos is the position of the callsite.
func (i *Interp) call(caller *frame, fn value, args []value, interfaceArgs []bool) value {
	switch fn := fn.(type) {
	case *function:
		return i.callFunction(caller, fn, args, nil)
	case *closure:
		return i.callFunction(caller, fn.pfn, args, fn.env)
	case *builtinDescription:
		return i.callBuiltin(caller, fn, args, interfaceArgs)
	case reflect.Value:
		return i.callExternal(caller, fn, args, nil)
	default:
		return i.callExternal(caller, reflect.ValueOf(fn), args, nil)
	}
}

// call interprets a call to a function (function, builtin or closure)
// fn with arguments args, returning its result.
// callpos is the position of the callsite.
func (i *Interp) callDiscardsResult(caller *frame, fn value, args []value, interfaceArgs []bool) {
	switch fn := fn.(type) {
	case *function:
		i.callFunctionDiscardsResult(caller, fn, args, nil)
	case *closure:
		i.callFunctionDiscardsResult(caller, fn.pfn, args, fn.env)
	case *builtinDescription:
		i.callBuiltinDiscardsResult(caller, fn, args, interfaceArgs)
	case reflect.Value:
		i.callExternalDiscardsResult(caller, fn, args, nil)
	default:
		i.callExternalDiscardsResult(caller, reflect.ValueOf(fn), args, nil)
	}
}

// Callback entries restore context even when panic skips deleteFrame.
func (i *Interp) callFunction(caller *frame, pfn *function, args []value, env []value) (result value) {
	if caller.deferid != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := pfn.allocFrame(caller)
	for i := 0; i < pfn.narg; i++ {
		fr.stack[i+pfn.nres] = args[i]
	}
	for i := 0; i < pfn.nenv; i++ {
		fr.stack[pfn.narg+i+pfn.nres] = env[i]
	}
	fr.run()
	if fr.ipc != -1 {
		// Abort can stop before Return.
		if pfn.nres > 1 {
			result = make(tuple, pfn.nres)
		}
	} else if pfn.nres == 1 {
		result = fr.stack[0]
	} else if pfn.nres > 1 {
		result = fr.resultTuple()
	}
	pfn.deleteFrame(caller, fr)
	return
}

func (i *Interp) callFunctionByReflect(caller *frame, pfn *function, typ reflect.Type, args []reflect.Value, env []value) (results []reflect.Value) {
	if caller.deferid != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := pfn.allocFrame(caller)
	for i := 0; i < pfn.narg; i++ {
		fr.stack[i+pfn.nres] = args[i].Interface()
	}
	for i := 0; i < pfn.nenv; i++ {
		fr.stack[pfn.narg+i+pfn.nres] = env[i]
	}
	fr.run()
	if pfn.nres > 0 {
		results = make([]reflect.Value, pfn.nres)
		for i := 0; i < pfn.nres; i++ {
			v := fr.stack[i]
			if fr.ipc != -1 || v == nil {
				results[i] = reflect.New(typ.Out(i)).Elem()
			} else {
				results[i] = reflect.ValueOf(v)
			}
		}
	}
	pfn.deleteFrame(caller, fr)
	return
}

func (i *Interp) callFunctionDiscardsResult(caller *frame, pfn *function, args []value, env []value) {
	if caller.deferid != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := pfn.allocFrame(caller)
	for i := 0; i < pfn.narg; i++ {
		fr.stack[i+pfn.nres] = args[i]
	}
	for i := 0; i < pfn.nenv; i++ {
		fr.stack[pfn.narg+i+pfn.nres] = env[i]
	}
	fr.run()
	pfn.deleteFrame(caller, fr)
}

// Stack calls unwind through a callback entry or runDefers.
func (i *Interp) callFunctionByStack0(caller *frame, pfn *function, ir register, ia []register) {
	// Call-site dispatch guarantees nres == 0, so arguments start at stack[0].
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i] = caller.reg(ia[i])
	}
	fr.run()
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStack1(caller *frame, pfn *function, ir register, ia []register) {
	// Call-site dispatch guarantees nres == 1; arguments start at stack[nres].
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	fr.run()
	caller.setReg(ir, fr.stack[0])
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackN(caller *frame, pfn *function, ir register, ia []register, dests []register) {
	fr := pfn.allocFrameFromCaller(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	fr.run()
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrameToCaller(caller, fr)
}

func (i *Interp) callFunctionByStack(caller *frame, pfn *function, ir register, ia []register, dests []register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	fr.run()
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecover0(caller *frame, pfn *function, ir register, ia []register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		instrs := fr.pfn.Instrs
		for fr.ipc != -1 {
			fn := instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecover1(caller *frame, pfn *function, ir register, ia []register) {
	// Call-site dispatch guarantees nres == 1; arguments start at stack[nres].
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		instrs := fr.pfn.Instrs
		for fr.ipc != -1 {
			fn := instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	caller.setReg(ir, fr.stack[0])
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecoverN(caller *frame, pfn *function, ir register, ia []register, dests []register) {
	fr := pfn.allocFrameFromCaller(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		instrs := fr.pfn.Instrs
		for fr.ipc != -1 {
			fn := instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrameToCaller(caller, fr)
}

func (i *Interp) callFunctionByStackWithEnv(caller *frame, pfn *function, ir register, ia []register, env []value, dests []register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < pfn.narg; i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	for i := 0; i < pfn.nenv; i++ {
		fr.stack[pfn.narg+i+pfn.nres] = env[i]
	}
	fr.run()
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecoverWithEnv(caller *frame, pfn *function, ir register, ia []register, env []value, dests []register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < pfn.narg; i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	for i := 0; i < pfn.nenv; i++ {
		fr.stack[pfn.narg+i+pfn.nres] = env[i]
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		instrs := fr.pfn.Instrs
		for fr.ipc != -1 {
			fn := instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callExternal(caller *frame, fn reflect.Value, args []value, env []value) value {
	i.trackDeferFrame(caller)
	var ins []reflect.Value
	typ := fn.Type()
	isVariadic := fn.Type().IsVariadic()
	if isVariadic {
		for i := 0; i < len(args)-1; i++ {
			if args[i] == nil {
				ins = append(ins, reflect.New(typ.In(i)).Elem())
			} else {
				ins = append(ins, reflect.ValueOf(args[i]))
			}
		}
		ins = append(ins, reflect.ValueOf(args[len(args)-1]))
	} else {
		ins = make([]reflect.Value, len(args))
		for i := 0; i < len(args); i++ {
			if args[i] == nil {
				ins[i] = reflect.New(typ.In(i)).Elem()
			} else {
				ins[i] = reflect.ValueOf(args[i])
			}
		}
	}
	var results []reflect.Value
	if isVariadic {
		results = fn.CallSlice(ins)
	} else {
		results = fn.Call(ins)
	}
	switch len(results) {
	case 0:
		return nil
	case 1:
		return results[0].Interface()
	default:
		var res []value
		for _, r := range results {
			res = append(res, r.Interface())
		}
		return tuple(res)
	}
}
func (i *Interp) callExternalDiscardsResult(caller *frame, fn reflect.Value, args []value, env []value) {
	i.trackDeferFrame(caller)
	var ins []reflect.Value
	typ := fn.Type()
	isVariadic := fn.Type().IsVariadic()
	if isVariadic {
		for i := 0; i < len(args)-1; i++ {
			if args[i] == nil {
				ins = append(ins, reflect.New(typ.In(i)).Elem())
			} else {
				ins = append(ins, reflect.ValueOf(args[i]))
			}
		}
		ins = append(ins, reflect.ValueOf(args[len(args)-1]))
		fn.CallSlice(ins)
	} else {
		ins = make([]reflect.Value, len(args))
		for i := 0; i < len(args); i++ {
			if args[i] == nil {
				ins[i] = reflect.New(typ.In(i)).Elem()
			} else {
				ins[i] = reflect.ValueOf(args[i])
			}
		}
		fn.Call(ins)
	}
}

func (i *Interp) callExternalByStack(caller *frame, fn reflect.Value, ir register, ia []register, dests []register) {
	i.trackDeferFrame(caller)
	var ins []reflect.Value
	typ := fn.Type()
	isVariadic := fn.Type().IsVariadic()
	if isVariadic {
		var i int
		for n := len(ia) - 1; i < n; i++ {
			arg := caller.reg(ia[i])
			if arg == nil {
				ins = append(ins, reflect.New(typ.In(i)).Elem())
			} else {
				ins = append(ins, reflect.ValueOf(arg))
			}
		}
		ins = append(ins, reflect.ValueOf(caller.reg(ia[i])))
	} else {
		n := len(ia)
		ins = make([]reflect.Value, n)
		for i := 0; i < n; i++ {
			arg := caller.reg(ia[i])
			if arg == nil {
				ins[i] = reflect.New(typ.In(i)).Elem()
			} else {
				ins[i] = reflect.ValueOf(arg)
			}
		}
	}
	var results []reflect.Value
	if isVariadic {
		results = fn.CallSlice(ins)
	} else {
		results = fn.Call(ins)
	}
	copyExternalResults(caller, ir, dests, results)
}

func (i *Interp) callExternalWithFrameByStack(caller *frame, fn reflect.Value, ir register, ia []register, dests []register) {
	i.trackDeferFrame(caller)
	var ins []reflect.Value
	typ := fn.Type()
	isVariadic := fn.Type().IsVariadic()
	if isVariadic {
		ins = append(ins, reflect.ValueOf(caller))
		var i int
		for n := len(ia) - 1; i < n; i++ {
			arg := caller.reg(ia[i])
			if arg == nil {
				ins = append(ins, reflect.New(typ.In(i)).Elem())
			} else {
				ins = append(ins, reflect.ValueOf(arg))
			}
		}
		ins = append(ins, reflect.ValueOf(caller.reg(ia[i])))
	} else {
		n := len(ia)
		ins = make([]reflect.Value, n+1)
		ins[0] = reflect.ValueOf(caller)
		for i := 0; i < n; i++ {
			arg := caller.reg(ia[i])
			if arg == nil {
				ins[i+1] = reflect.New(typ.In(i)).Elem()
			} else {
				ins[i+1] = reflect.ValueOf(arg)
			}
		}
	}
	var results []reflect.Value
	if isVariadic {
		results = fn.CallSlice(ins)
	} else {
		results = fn.Call(ins)
	}
	copyExternalResults(caller, ir, dests, results)
}

// run executes closure instructions and handles defers and recovery.
func (fr *frame) run() {
	interp := fr.pfn.Interp
	if tracker := interp.execution; tracker != nil {
		tracker.enter(fr)
		// Run after user defers and recovery.
		defer tracker.leave(fr)
	}
	if fr.pfn.Recover != nil {
		defer func() {
			if fr.ipc == -1 || fr._defer == nil {
				return // normal return
			}
			fr._panic = &_panic{arg: recover()}
			callee := fr.callee
			for callee.aborted() {
				if !callee._panic.isNil() {
					if !callee._panic.link.isNil() {
						fr._panic.link = callee._panic.link
						// check panic link
						link := callee._panic.link
						for link.link != nil {
							link = link.link
						}
						link.pcs = append(link.pcs, callee.pc())
					} else {
						fr._panic.pcs = append([]uintptr{callee.pc()}, fr._panic.pcs...)
					}
					fr._panic.pcs = append(append([]uintptr{}, callee._panic.pcs...), fr._panic.pcs...)
				} else {
					fr._panic.pcs = append([]uintptr{callee.pc()}, fr._panic.pcs...)
				}
				callee = callee.callee
			}
			fr.runDefers()
			if instructionSupported && fr.pfn.hasBytecodeDispatch() {
				if len(fr.pfn.Recover) != 0 {
					fr.ipc = fr.pfn.bytecodeRecoverOffset()
					runBytecodeDispatch(fr)
				}
			} else {
				for _, fn := range fr.pfn.Recover {
					fn(fr)
				}
			}
		}()
	}

	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		instrs := fr.pfn.Instrs
		for fr.ipc != -1 && atomic.LoadInt32(&interp.exited) == 0 {
			fn := instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
}

// doRecover implements the recover() built-in.
func doRecover(caller *frame) value {
	// recover() must be exactly one level beneath the deferred
	// function (two levels beneath the panicking function) to
	// have any effect.  Thus we ignore both "defer recover()" and
	// "defer f() -> g() -> recover()".
	if caller.pfn.Interp.config.Mode&DisableRecover == 0 &&
		caller._panic.isNil() &&
		caller.caller != nil && !caller.caller._panic.isNil() {
		p := caller.caller._panic.arg
		caller.caller._panic.recovered = true
		switch p := p.(type) {
		case PanicError:
			// The target program explicitly called panic().
			return p.Value
		default:
			return p
		}
	}
	return nil //iface{}
}

// Interpret interprets the Go program whose main package is mainpkg.
// mode specifies various interpreter options.  filename and args are
// the initial values of os.Args for the target program.  sizes is the
// effective type-sizing function for this program.
//
// Interpret returns the exit code of the program: 2 for panic (like
// gc does), or the argument to os.Exit for normal termination.
//
// The SSA program must include the "runtime" package.
//

func NewInterp(ctx *Context, mainpkg *ssa.Package) (*Interp, error) {
	return NewCompiler(ctx, mainpkg, nil).NewInterp()
}

func (c *Compiler) newInterp(globals map[string]interface{}) (*Interp, error) {
	return c.newInterpConfigured(globals, nil)
}

func (c *Compiler) newInterpConfigured(globals map[string]interface{}, settings *InterpConfig) (*Interp, error) {
	if err := c.beginCompile(); err != nil {
		return nil, err
	}
	config := c.ctx.runtimeConfig(settings)
	if c.mainpkg != nil && c.mainpkg.Prog.Fset != nil {
		config.FileSet = c.mainpkg.Prog.Fset
	}
	i := newRuntimeInterp(c.rctx, config)
	if err := c.compileInto(i, globals); err != nil {
		return i, err
	}
	return i, nil
}

func (ctx *Context) runtimeConfig(settings *InterpConfig) InterpConfig {
	config := InterpConfig{Mode: ctx.Mode, CallForPool: ctx.callForPool, Output: ctx.output, PanicFunc: ctx.panicFunc, ExecutionTracker: ctx.execution}
	if settings != nil {
		config = *settings
	}
	if config.FileSet == nil {
		config.FileSet = ctx.FileSet
	}
	if config.Externals == nil {
		config.Externals = &ctx.override
	}
	return config
}

func newRuntimeInterp(rctx *reflectx.Context, config InterpConfig) *Interp {
	if rctx == nil {
		if config.Mode&SupportMultipleInterp != 0 {
			rctx = reflectx.NewContext()
		} else {
			reflectx.ResetAll()
			rctx = reflectx.Default
			rctx.Reset()
		}
	}
	// Allocate the interpreter and its private configuration together.
	instance := new(struct {
		interp Interp
		config InterpConfig
	})
	instance.config = config
	instance.interp = Interp{
		config:       &instance.config,
		execution:    config.ExecutionTracker,
		rctx:         rctx,
		globals:      make(map[string]value),
		chkinit:      make(map[string]bool),
		goroutines:   1,
		preloadTypes: make(map[types.Type]reflect.Type),
		msets:        make(map[reflect.Type]map[string]*function),
		chexit:       make(chan int),
		mainid:       GoroutineID(),
	}
	return &instance.interp
}

func (i *Interp) loadType(typ types.Type) {
	if _, ok := i.preloadTypes[typ]; !ok {
		switch t := typ.(type) {
		case *types.Signature:
			if t.Params() == nil && t.Results().Len() == 1 {
				if ptr, ok := t.Results().At(0).Type().(*types.Pointer); ok {
					if elem := ptr.Elem(); elem.String() == "deferStack" && typ.String() == "func() *deferStack" {
						pt := reflect.TypeOf((*_defer)(nil))
						i.preloadTypes[elem] = pt
						i.preloadTypes[ptr] = reflect.PointerTo(pt)
						rt := reflect.FuncOf(nil, []reflect.Type{reflect.PointerTo(pt)}, false)
						i.preloadTypes[typ] = rt
						return
					}
				}
			}
		case *types.Pointer:
			if ptr, ok := t.Elem().(*types.Pointer); ok {
				if elem := ptr.Elem(); elem.String() == "deferStack" && typ.String() == "**deferStack" {
					pt := reflect.TypeOf((*_defer)(nil))
					i.preloadTypes[elem] = pt
					i.preloadTypes[ptr] = reflect.PointerTo(pt)
					i.preloadTypes[typ] = reflect.PointerTo(reflect.PointerTo(pt))
					return
				}
			}
		}
		rt, nested := i.record.ToType(typ)
		if nested {
			return
		}
		i.preloadTypes[typ] = rt
	}
}

func (i *Interp) preToType(typ types.Type) reflect.Type {
	if t, ok := i.preloadTypes[typ]; ok {
		return t
	}
	rt, nested := i.record.ToType(typ)
	if !nested {
		i.preloadTypes[typ] = rt
	}
	return rt
}

func (i *Interp) toType(typ types.Type) reflect.Type {
	if t, ok := i.preloadTypes[typ]; ok {
		return t
	}
	// log.Panicf("toType %v %p\n", typ, typ)
	i.typesMutex.Lock()
	defer i.typesMutex.Unlock()
	rt, _ := i.record.ToType(typ)
	return rt
}

// GetSymbol looks up a runtime symbol by its unqualified name in the main
// package. It returns a callable Go function, a variable address, a
// constant.Value, or a reflect.Type. Uninstantiated generics have no binding.
func (i *Interp) GetSymbol(name string) (Value, bool) {
	if entry, ok := i.entries[name]; ok {
		return entry.fn.makeFunction(i.toType(entry.signature), nil).Interface(), true
	}
	if i.mainTypes == nil {
		return nil, false
	}
	switch obj := i.mainTypes.Scope().Lookup(name).(type) {
	case *types.Var:
		v, ok := i.globals[i.mainTypes.Path()+"."+name]
		return v, ok
	case *types.Const:
		return obj.Val(), true
	case *types.TypeName:
		if !uninstantiatedType(obj.Type()) {
			if rt := i.toType(obj.Type()); rt != nil {
				return rt, true
			}
		}
	}
	return nil, false
}

func uninstantiatedType(t types.Type) bool {
	generic, ok := t.(interface {
		TypeParams() *types.TypeParamList
		TypeArgs() *types.TypeList
	})
	return ok && generic.TypeParams().Len() > generic.TypeArgs().Len()
}

func (i *Interp) RunFunc(name string, args ...Value) (r Value, err error) {
	entry, ok := i.entries[name]
	fr := rootFrame()
	defer func() {
		if i.config.Mode&DisableRecover != 0 {
			return
		}
		switch p := recover().(type) {
		case nil:
			// nothing
		case exitPanic:
			i.exitCode = int(p)
			atomic.StoreInt32(&i.exited, 1)
		case goexitPanic:
			// check goroutines
			if atomic.LoadInt32(&i.goroutines) == 1 {
				err = ErrGoexitDeadlock
			} else {
				i.exitCode = <-i.chexit
				atomic.StoreInt32(&i.exited, 1)
			}
		case PanicError:
			err = p
		default:
			// runtimeError / plainError ...
			pfr := fr
			for pfr.callee != nil {
				pfr = pfr.callee
			}
			err = FatalError{stack: debugStack(pfr), Value: p}
			if i.config.PanicFunc != nil {
				var source funcInstr
				if entry.fn != nil {
					source = functionInfo{entry.fn}
				}
				err = i.reportPanic(fr, entry.fn, source, err)
			}
		}
	}()
	if ok {
		r = i.callFunction(fr, entry.fn, args, nil)
	} else {
		err = fmt.Errorf("no function %v", name)
	}
	return
}

func (i *Interp) sourceFileSet() *token.FileSet {
	if i.config == nil {
		return nil
	}
	return i.config.FileSet
}

func (i *Interp) ExitCode() int {
	return i.exitCode
}

func (i *Interp) RunInit() (err error) {
	i.goexited = 0
	i.exitCode = 0
	atomic.StoreInt32(&i.exited, 0)
	_, err = i.RunFunc("init")
	return
}

// ResetAllIcall is reset all reflectx icall, all interp methods invalid.
// With -tags goplus.ifacefuncval it still invalidates methods (no stub pool).
func ResetAllIcall() {
	reflectx.ResetAll()
}

// IcallStat return reflectx icall allocate stat.
// With -tags goplus.ifacefuncval there is no stub pool; all three values are 0.
func IcallStat() (capacity int, allocate int, aviable int) {
	return reflectx.IcallStat()
}

// IcallCached return reflectx icall cached.
// With -tags goplus.ifacefuncval there is no stub pool; the result is 0.
func IcallCached() int {
	return reflectx.IcallCached()
}

// IcallAlloc return reflectx icall allocate for this interp.
// With -tags goplus.ifacefuncval there is no stub pool; the result is 0.
func (i *Interp) IcallAlloc() int {
	return i.rctx.IcallAlloc()
}

// ResetIcall is reset reflectx icall, all methods invalid.
// With -tags goplus.ifacefuncval it still invalidates methods (no stub pool).
func (i *Interp) ResetIcall() {
	i.rctx.Reset()
}

// UnsafeRelease is unsafe release relectx icall.
func (i *Interp) UnsafeRelease() {
	if i.config.Mode&SupportMultipleInterp != 0 {
		typesrecord.Reset(i.rctx)
	}
	/*
		i.record.Release()
		for _, v := range i.funcs {
			v.UnsafeRelease()
		}
		i.funcs = nil
		i.msets = nil
		i.globals = nil
		i.preloadTypes = nil
		i.record = nil
	*/
}

type interpRun struct {
	panics chan PanicError
	done   chan struct{}
}

func (i *Interp) startGo(root *frame, run func()) {
	state := i.run.Load()
	atomic.AddInt32(&i.goroutines, 1)
	go i.runGo(state, root, run)
}

func (i *Interp) runGo(state *interpRun, root *frame, run func()) {
	defer atomic.AddInt32(&i.goroutines, -1)
	if state != nil {
		defer func() {
			if e := recover(); e != nil {
				select {
				case state.panics <- PanicError{stack: debugStack(root), Value: e}:
				case <-state.done:
				}
			}
		}()
	}
	run()
}

func (i *Interp) Abort() {
	atomic.StoreInt32(&i.exited, 1)
}

func (i *Interp) RunMain() (exitCode int, err error) {
	if atomic.LoadInt32(&i.exited) == 1 {
		return i.exitCode, nil
	}
	_, err = i.RunFunc("main")
	if err != nil {
		exitCode = 2
	}
	if atomic.LoadInt32(&i.exited) == 1 {
		exitCode = i.exitCode
	}
	return
}

func (i *Interp) Exit(code int) {
	if i != nil && atomic.LoadInt32(&i.goexited) == 1 {
		i.chexit <- code
	} else {
		panic(exitPanic(code))
	}
}

// deref returns a pointer's element type; otherwise it returns typ.
// TODO(adonovan): Import from ssa?
func deref(typ types.Type) types.Type {
	if p, ok := typ.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}
	return typ
}

// GoroutineID returns the ID of the current goroutine.
func GoroutineID() uint64 {
	return gid.Get()
}

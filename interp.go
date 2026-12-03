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

import "github.com/goplus/ixgo/internal/obj"
import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/goplus/ixgo/load"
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

type Interp struct {
	ctx          *Context
	rctx         *reflectx.Context
	mainpkg      *ssa.Package                            // the SSA main package
	record       *TypesRecord                            // lookup type and ToType
	globals      map[string]value                        // addresses of global variables (immutable)
	chkinit      map[string]bool                         // init vars
	preloadTypes map[types.Type]reflect.Type             // preload types.Type -> reflect.Type
	funcs        map[*ssa.Function]*function             // ssa.Function -> *function
	msets        map[reflect.Type](map[string]*function) // user defined type method sets
	chexit       chan int                                // call os.Exit code by chan for runtime.Goexit
	cherror      chan PanicError                         // call by go func error for context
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
}

func isRuntimeGCFunction(fn *ssa.Function) bool {
	return fn != nil && fn.Name() == "GC" && fn.Pkg != nil && fn.Pkg.Pkg.Path() == "runtime"
}

func (i *Interp) MainPkg() *ssa.Package {
	return i.mainpkg
}

func (i *Interp) installed(path string) (pkg *Package, ok bool) {
	pkg, ok = i.ctx.Loader.Installed(path)
	return
}

func (i *Interp) loadFunction(fn *ssa.Function) *function {
	if pfn, ok := i.funcs[fn]; ok {
		return pfn
	}
	pfn := &function{
		Interp:              i,
		functionCompilation: functionCompilation{Fn: fn, index: make(map[ssa.Value]uint32)},
		functionExecution:   functionExecution{narg: len(fn.Params), nenv: len(fn.FreeVars)},
	}
	if res := fn.Signature.Results(); res != nil {
		pfn.nres = res.Len()
		pfn.stack = make([]value, pfn.nres)
	}
	i.funcs[fn] = pfn
	return pfn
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
	typ := fn.Type().(*types.Signature).Recv().Type()
	if f := i.mainpkg.Prog.LookupMethod(typ, fn.Pkg(), fn.Name()); f != nil {
		pfn := i.loadFunction(f)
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

type _defer struct {
	fn            value
	tail          *_defer
	args          []value
	interfaceArgs []bool
}

type frame struct {
	pfn       *function
	caller    *frame
	callee    *frame
	_defer    *_defer
	_panic    *_panic
	block     int32   // zero-based block ID; -1 denotes a root frame
	stack     []value // result args env datas
	phiVals   []value // temporary values for parallel phi assignments
	ipc       int32
	pred      int32 // zero-based predecessor block ID used by Phi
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

type tasks struct {
	jumps map[*ssa.BasicBlock]bool
}

func checkJumps(block *ssa.BasicBlock, jumps map[*ssa.BasicBlock]bool, succs map[*ssa.BasicBlock]*ssa.BasicBlock) {
	if s, ok := succs[block]; ok {
		if jumps[s] {
			return
		}
		jumps[s] = true
		checkJumps(s, jumps, succs)
		return
	}
	for _, s := range block.Succs {
		if jumps[s] {
			continue
		}
		jumps[s] = true
		checkJumps(s, jumps, succs)
	}
}

func checkRuns(block *ssa.BasicBlock, jumps map[*ssa.BasicBlock]bool, succs map[*ssa.BasicBlock]*ssa.BasicBlock) {
	if jumps[block] {
		return
	}
	jumps[block] = true
	if s, ok := succs[block]; ok {
		checkRuns(s, jumps, succs)
		return
	}
	for _, s := range block.Dominees() {
		checkRuns(s, jumps, succs)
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
	registers []obj.Register
	blocks    []gcLivenessBlock
	points    []gcLivenessPoint
	uses      []obj.Register
	recover   []obj.Register
	captures  []closureCapture
	byResult  map[int]int
}

type gcLivenessBlock struct {
	liveOut   []obj.Register
	transfers []gcLivenessTransfer
	isRecover bool
}

type gcLivenessTransfer struct {
	def      obj.Register
	useStart int
	useEnd   int
}

type gcLivenessPoint struct {
	block int
	instr int
}

func (pfn *function) compileGCLiveness() *gcLivenessPlan {
	plan := &gcLivenessPlan{points: make([]gcLivenessPoint, len(pfn.ssaInstrs))}
	for _, encoded := range pfn.index {
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if !vk.isStatic() && isGCRegisterKind(rk) {
			plan.registers = append(plan.registers, obj.Register(encoded&0xffffff))
		}
	}
	slices.Sort(plan.registers)
	plan.registers = slices.Compact(plan.registers)
	liveIn := make(map[*ssa.BasicBlock]map[obj.Register]bool)
	regFor := func(v ssa.Value) obj.Register {
		encoded, ok := pfn.index[v]
		if !ok {
			return -1
		}
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if vk.isStatic() || !isGCRegisterKind(rk) {
			return -1
		}
		return obj.Register(encoded & 0xffffff)
	}
	add := func(dst, src map[obj.Register]bool) {
		for reg := range src {
			dst[reg] = true
		}
	}
	liveOut := func(b *ssa.BasicBlock) map[obj.Register]bool {
		live := make(map[obj.Register]bool)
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
	transfer := func(live map[obj.Register]bool, instr ssa.Instruction) {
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
		liveIn[b] = make(map[obj.Register]bool)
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
	regsFor := func(live map[obj.Register]bool) []obj.Register {
		var regs []obj.Register
		for reg := range live {
			regs = append(regs, reg)
		}
		slices.Sort(regs)
		return regs
	}
	plan.recover = regsFor(liveIn[pfn.Fn.Recover])
	plan.blocks = make([]gcLivenessBlock, 0, len(pfn.Fn.Blocks))
	plan.uses = make([]obj.Register, 0, len(pfn.ssaInstrs))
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
	pfn.initClosureCaptures()
	plan.captures = pfn.closureCaptures
	plan.byResult = pfn.closureByResult
	return plan
}

func (plan *gcLivenessPlan) regsAt(pc int) []obj.Register {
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
	regs := make([]obj.Register, 0, len(plan.registers))
	for _, reg := range plan.registers {
		if dead[int(reg)] {
			regs = append(regs, reg)
		}
	}
	return regs
}

const maxEagerGCLivenessPCs = 1024

// initGCLiveness precomputes small-function cleanup sets at load time.
// In the default mode, large functions build the execution plan lazily on
// their first GC query. Small functions keep their completed plan so later
// direct queries remain valid. EnableGCExecutionPlan builds SSA-free plans at
// load time; large functions still materialize per-PC cleanup sets on first use.
func (pfn *function) initGCLiveness() {
	if !pfn.hasGCRegs {
		return
	}
	if pfn.Interp.ctx.Mode&EnableGCExecutionPlan != 0 {
		pfn.gcPlan = pfn.compileGCLiveness()
	}
	pfn.gcRegs = make([][]obj.Register, len(pfn.ssaInstrs))
	pfn.gcReady = make([]atomic.Bool, len(pfn.ssaInstrs))
	if len(pfn.ssaInstrs) > maxEagerGCLivenessPCs {
		return
	}
	for pc := range pfn.ssaInstrs {
		pfn.gcRegs[pc] = pfn.gcRegsAt(pc)
		pfn.gcReady[pc].Store(true)
	}
	if pfn.Interp.ctx.Mode&EnableGCExecutionPlan != 0 {
		pfn.gcPlan = nil
	}
}

func (pfn *function) gcRegsForPC(pc int) []obj.Register {
	if pfn.gcReady == nil || pfn.gcReady[pc].Load() {
		return pfn.gcRegs[pc]
	}
	pfn.gcMu.Lock()
	defer pfn.gcMu.Unlock()
	if !pfn.gcReady[pc].Load() {
		pfn.gcRegs[pc] = pfn.gcRegsAt(pc)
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

func (pfn *function) gcRegsAt(pc int) []obj.Register {
	if pfn.gcPlan == nil {
		return pfn.gcRegsLazy(pc)
	}
	return pfn.gcPlan.regsAt(pc)
}

// gcRegsLazy builds the same SSA-free plan used by EnableGCExecutionPlan on
// the first query. The mode only changes when the plan is constructed.
func (pfn *function) gcRegsLazy(pc int) []obj.Register {
	pfn.gcLiveOnce.Do(func() { pfn.gcPlan = pfn.compileGCLiveness() })
	return pfn.gcPlan.regsAt(pc)
}

// keepLiveClosureBindings keeps registers captured by a still-live MakeClosure.
// Bindings can be Allocs, another MakeClosure, or any other SSA value; they
// are not operands of later uses of the closure, so the operand scan would
// treat them as dead while the closure still holds them.
//
// Nested closures are propagated with a worklist: a live outer closure may
// revive an inner MakeClosure register, which is then enqueued so its own
// bindings are kept. dead only flips true→false, so the worklist finishes.
// The MakeClosure list is built once in initClosureCaptures.
func (pfn *function) keepLiveClosureBindings(dead map[int]bool) {
	pfn.initClosureCaptures()
	keepLiveClosureBindings(dead, pfn.closureCaptures, pfn.closureByResult)
}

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

// initClosureCaptures walks the function once and records each MakeClosure
// and the registers it captures. keepLiveClosureBindings calls this; a non-nil
// empty slice means "already scanned, no closures".
func (pfn *function) initClosureCaptures() {
	if pfn.closureCaptures != nil {
		return
	}
	caps := make([]closureCapture, 0)
	if pfn.Fn == nil {
		pfn.closureCaptures = caps
		return
	}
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
				c.binds = append(c.binds, int(pfn.regIndex(b)))
			}
			byResult[c.result] = len(caps)
			caps = append(caps, c)
		}
	}
	pfn.closureCaptures = caps
	pfn.closureByResult = byResult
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

func (fr *frame) setReg(ir obj.Register, v value) {
	fr.stack[ir] = v
}

func (fr *frame) reg(ir obj.Register) value {
	return fr.stack[ir]
}

func (fr *frame) bytes(ir obj.Register) []byte {
	return xtype.Bytes(fr.stack[ir])
}

func (fr *frame) runes(ir obj.Register) []rune {
	return xtype.Runes(fr.stack[ir])
}

func (fr *frame) bool(ir obj.Register) bool {
	return xtype.Bool(fr.stack[ir])
}

func (fr *frame) int(ir obj.Register) int {
	return xtype.Int(fr.stack[ir])
}

func (fr *frame) int8(ir obj.Register) int8 {
	return xtype.Int8(fr.stack[ir])
}

func (fr *frame) int16(ir obj.Register) int16 {
	return xtype.Int16(fr.stack[ir])
}

func (fr *frame) int32(ir obj.Register) int32 {
	return xtype.Int32(fr.stack[ir])
}

func (fr *frame) int64(ir obj.Register) int64 {
	return xtype.Int64(fr.stack[ir])
}

func (fr *frame) uint(ir obj.Register) uint {
	return xtype.Uint(fr.stack[ir])
}

func (fr *frame) uint8(ir obj.Register) uint8 {
	return xtype.Uint8(fr.stack[ir])
}

func (fr *frame) uint16(ir obj.Register) uint16 {
	return xtype.Uint16(fr.stack[ir])
}

func (fr *frame) uint32(ir obj.Register) uint32 {
	return xtype.Uint32(fr.stack[ir])
}

func (fr *frame) uint64(ir obj.Register) uint64 {
	return xtype.Uint64(fr.stack[ir])
}

func (fr *frame) uintptr(ir obj.Register) uintptr {
	return xtype.Uintptr(fr.stack[ir])
}

func (fr *frame) float32(ir obj.Register) float32 {
	return xtype.Float32(fr.stack[ir])
}

func (fr *frame) float64(ir obj.Register) float64 {
	return xtype.Float64(fr.stack[ir])
}

func (fr *frame) complex64(ir obj.Register) complex64 {
	return xtype.Complex64(fr.stack[ir])
}

func (fr *frame) complex128(ir obj.Register) complex128 {
	return xtype.Complex128(fr.stack[ir])
}

func (fr *frame) string(ir obj.Register) string {
	return xtype.String(fr.stack[ir])
}

func (fr *frame) pointer(ir obj.Register) unsafe.Pointer {
	return xtype.Pointer(fr.stack[ir])
}

func (fr *frame) copyReg(dst obj.Register, src obj.Register) {
	fr.stack[dst] = fr.stack[src]
}

// Copy results so they do not alias the pooled frame stack.
func (fr *frame) resultTuple() tuple {
	return append(tuple(nil), fr.stack[:fr.pfn.nres]...)
}

func copyCallResults(caller, callee *frame, ir obj.Register, dests []obj.Register) {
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

func copyExternalResults(caller *frame, ir obj.Register, dests []obj.Register, results []reflect.Value) {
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
	if fr.pfn.Interp.ctx.panicFunc != nil {
		return fr.pfn.Interp.ctx.handlePanic(fr, instr, RuntimeError(text))
	}
	return RuntimeError(text)
}

func (fr *frame) plainError(instr funcInstr, text string) error {
	if fr.pfn.Interp.ctx.panicFunc != nil {
		return fr.pfn.Interp.ctx.handlePanic(fr, instr, PlainError(text))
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

// lookupMethod returns the method set for type typ, which may be one
// of the interpreter's fake types.
func lookupMethod(i *Interp, typ types.Type, meth *types.Func) *ssa.Function {
	return i.mainpkg.Prog.LookupMethod(typ, meth.Pkg(), meth.Name())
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
func (i *Interp) callFunctionByStack0(caller *frame, pfn *function, ir obj.Register, ia []obj.Register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i] = caller.reg(ia[i])
	}
	fr.run()
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStack1(caller *frame, pfn *function, ir obj.Register, ia []obj.Register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+1] = caller.reg(ia[i])
	}
	fr.run()
	caller.setReg(ir, fr.stack[0])
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackN(caller *frame, pfn *function, ir obj.Register, ia []obj.Register, dests []obj.Register) {
	fr := pfn.allocFrameFromCaller(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	fr.run()
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrameToCaller(caller, fr)
}

func (i *Interp) callFunctionByStack(caller *frame, pfn *function, ir obj.Register, ia []obj.Register, dests []obj.Register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	fr.run()
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecover0(caller *frame, pfn *function, ir obj.Register, ia []obj.Register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		for fr.ipc != -1 {
			fn := fr.pfn.Instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecover1(caller *frame, pfn *function, ir obj.Register, ia []obj.Register) {
	fr := pfn.allocFrame(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+1] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		for fr.ipc != -1 {
			fn := fr.pfn.Instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	caller.setReg(ir, fr.stack[0])
	pfn.deleteFrame(caller, fr)
}

func (i *Interp) callFunctionByStackNoRecoverN(caller *frame, pfn *function, ir obj.Register, ia []obj.Register, dests []obj.Register) {
	fr := pfn.allocFrameFromCaller(caller)
	for i := 0; i < len(ia); i++ {
		fr.stack[i+pfn.nres] = caller.reg(ia[i])
	}
	if instructionSupported && fr.pfn.hasBytecodeDispatch() {
		runBytecodeDispatch(fr)
	} else {
		for fr.ipc != -1 {
			fn := fr.pfn.Instrs[int(fr.ipc)]
			fr.ipc++
			fn(fr)
		}
	}
	copyCallResults(caller, fr, ir, dests)
	pfn.deleteFrameToCaller(caller, fr)
}

func (i *Interp) callFunctionByStackWithEnv(caller *frame, pfn *function, ir obj.Register, ia []obj.Register, env []value, dests []obj.Register) {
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

func (i *Interp) callFunctionByStackNoRecoverWithEnv(caller *frame, pfn *function, ir obj.Register, ia []obj.Register, env []value, dests []obj.Register) {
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
		for fr.ipc != -1 {
			fn := fr.pfn.Instrs[int(fr.ipc)]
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

func (i *Interp) callExternalByStack(caller *frame, fn reflect.Value, ir obj.Register, ia []obj.Register, dests []obj.Register) {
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

func (i *Interp) callExternalWithFrameByStack(caller *frame, fn reflect.Value, ir obj.Register, ia []obj.Register, dests []obj.Register) {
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
		for fr.ipc != -1 && atomic.LoadInt32(&interp.exited) == 0 {
			fn := fr.pfn.Instrs[int(fr.ipc)]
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
	if caller.pfn.Interp.ctx.Mode&DisableRecover == 0 &&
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
	return newInterp(ctx, mainpkg, nil)
}

func newInterp(ctx *Context, mainpkg *ssa.Package, globals map[string]interface{}) (*Interp, error) {
	var rctx *reflectx.Context
	if ctx.Mode&SupportMultipleInterp == 0 {
		reflectx.ResetAll()
		rctx = reflectx.Default
		rctx.Reset()
	} else {
		rctx = reflectx.NewContext()
	}
	i := &Interp{
		ctx:          ctx,
		rctx:         rctx,
		mainpkg:      mainpkg,
		globals:      make(map[string]value),
		chkinit:      make(map[string]bool),
		goroutines:   1,
		preloadTypes: make(map[types.Type]reflect.Type),
		funcs:        make(map[*ssa.Function]*function),
		msets:        make(map[reflect.Type](map[string]*function)),
		chexit:       make(chan int),
		mainid:       GoroutineID(),
		execution:    ctx.execution,
	}

	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()

	prog := mainpkg.Prog
	if ctx.MethodChecker != nil {
		check := ctx.MethodChecker(ctx, prog)
		rctx.SetHasImethod(func(typ reflect.Type, method reflectx.Method) bool {
			if method.Type == tyUnusedFunc || method.FuncId == -1 {
				return false
			}
			return check(typ, method)
		})
	}

	i.record = NewTypesRecord(ctx, rctx, mainpkg.Prog, ctx.Loader, i, ctx.nestedMap)
	i.record.Load(mainpkg)

	var pkgs []*ssa.Package

	for _, pkg := range prog.AllPackages() {
		// skip external pkg
		if pkg.Func("init").Blocks == nil {
			continue
		}
		pkgs = append(pkgs, pkg)
		// Initialize global storage.
		for _, m := range pkg.Members {
			switch v := m.(type) {
			case *ssa.Global:
				typ := i.preToType(deref(v.Type()))
				key := v.String()
				if ext, ok := findExternValue(i, key); ok && ext.Kind() == reflect.Ptr && ext.Elem().Type() == typ {
					i.globals[key] = ext.Interface()
					i.chkinit[key] = true
				} else {
					i.globals[key] = reflect.New(typ).Interface()
				}
			}
		}
	}
	// check linkname var
	var links []*load.LinkSym
	for _, sp := range i.ctx.pkgs {
		for _, link := range sp.Links {
			if link.Kind == ast.Var {
				localName, targetName := link.PkgPath+"."+link.Name, link.Linkname.PkgPath+"."+link.Linkname.Name
				if _, ok := i.globals[localName]; ok {
					if ext, ok := findExternVar(i, link.Linkname.PkgPath, link.Linkname.Name); ok && ext.Kind() == reflect.Ptr {
						i.globals[localName] = ext.Interface()
						i.chkinit[targetName] = true
						links = append(links, link)
					} else if v, ok := i.globals[targetName]; ok {
						i.globals[localName] = v
						links = append(links, link)
					}
				}
			}
		}
	}
	// check globals for repl
	if globals != nil {
		for k := range i.globals {
			if fv, ok := globals[k]; ok {
				i.globals[k] = fv
			}
		}
	}
	// static types check
	err := checkPackages(i, pkgs)
	if err != nil {
		return i, err
	}
	// check linkname duplicated definition
	for _, link := range links {
		localName, targetName := link.PkgPath+"."+link.Name, link.Linkname.PkgPath+"."+link.Linkname.Name
		if i.chkinit[localName] && i.chkinit[targetName] {
			return i, fmt.Errorf("duplicated definition of symbol %v, from %v and %v", targetName, link.PkgPath, link.Linkname.PkgPath)
		}
	}
	return i, err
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

func (i *Interp) RunFunc(name string, args ...Value) (r Value, err error) {
	fr := rootFrame()
	defer func() {
		if i.ctx.Mode&DisableRecover != 0 {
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
			if i.ctx.panicFunc != nil {
				i.ctx.handlePanic(fr, i.mainpkg.Func(name), err)
			}
		}
	}()
	if fn := i.mainpkg.Func(name); fn != nil {
		r = i.call(fr, i.loadFunction(fn), args, nil)
	} else {
		err = fmt.Errorf("no function %v", name)
	}
	return
}

func (i *Interp) sourceFileSet() *token.FileSet {
	if i.mainpkg != nil && i.mainpkg.Prog != nil {
		return i.mainpkg.Prog.Fset
	}
	return i.ctx.FileSet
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
	if i.ctx.Mode&SupportMultipleInterp != 0 {
		rctxMethodMu.Lock()
		i.rctx.Reset()
		rctxMethodMu.Unlock()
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

func (i *Interp) GetFunc(key string) (interface{}, bool) {
	m, ok := i.mainpkg.Members[key]
	if !ok {
		return nil, false
	}
	fn, ok := m.(*ssa.Function)
	if !ok {
		return nil, false
	}
	return i.funcs[fn].makeFunction(i.toType(fn.Type()), nil).Interface(), true
}

func (i *Interp) GetVarAddr(key string) (interface{}, bool) {
	m, ok := i.mainpkg.Members[key]
	if !ok {
		return nil, false
	}
	v, ok := m.(*ssa.Global)
	if !ok {
		return nil, false
	}
	p, ok := i.globals[v.String()]
	return p, ok
}

func (i *Interp) GetConst(key string) (constant.Value, bool) {
	m, ok := i.mainpkg.Members[key]
	if !ok {
		return nil, false
	}
	v, ok := m.(*ssa.NamedConst)
	if !ok {
		return nil, false
	}
	return v.Value.Value, true
}

func (i *Interp) GetType(key string) (reflect.Type, bool) {
	m, ok := i.mainpkg.Members[key]
	if !ok {
		return nil, false
	}
	t, ok := m.(*ssa.Type)
	if !ok {
		return nil, false
	}
	return i.toType(t.Type()), true
}

func (i *Interp) GetSymbol(key string) (m ssa.Member, v interface{}, ok bool) {
	defer func() {
		if v := recover(); v != nil {
			ok = false
		}
	}()
	ar := strings.Split(key, ".")
	var pkg *ssa.Package
	switch len(ar) {
	case 1:
		pkg = i.mainpkg
	case 2:
		pkgs := i.mainpkg.Prog.AllPackages()
		for _, p := range pkgs {
			if p.Pkg.Path() == ar[0] || p.Pkg.Name() == ar[0] {
				pkg = p
				break
			}
		}
		if pkg == nil {
			return
		}
		key = ar[1]
	default:
		return
	}
	m, ok = pkg.Members[key]
	if !ok {
		return
	}
	switch p := m.(type) {
	case *ssa.NamedConst:
		v = p.Value.Value
	case *ssa.Global:
		v, ok = globalToValue(i, p)
	case *ssa.Function:
		typ := i.toType(p.Type())
		v = i.funcs[p].makeFunction(typ, nil)
	case *ssa.Type:
		v = i.toType(p.Type())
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

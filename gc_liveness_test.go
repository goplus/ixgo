package ixgo

import (
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/tools/go/ssa"
)

const gcLivenessSource = `package main

import "runtime"

func work(n int) *int {
	runtime.GC()
	temporary := new(int)
	*temporary = n
	seed := *temporary
	x := new(int)
	for i := 0; i < n; i++ {
		*x += seed + i
	}
	return x
}
`

func loadGCLivenessFunction(b testing.TB, mode Mode) *function {
	b.Helper()
	interp, err := NewContext(mode).LoadInterp("main.go", gcLivenessSource)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(interp.UnsafeRelease)
	fn := interp.mainpkg.Func("work")
	pfn := interp.funcs[fn]
	if pfn == nil {
		b.Fatal("work function was not loaded")
	}
	return pfn
}

func testGCLivenessModes(t *testing.T, run func(*testing.T, Mode)) {
	t.Helper()
	for _, tc := range []struct {
		name string
		mode Mode
	}{{"closure", 0}, {"execution_plan", EnableGCExecutionPlan}} {
		t.Run(tc.name, func(t *testing.T) { run(t, tc.mode) })
	}
}

func TestGCLivenessPrecomputed(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessPrecomputed)
}

func testGCLivenessPrecomputed(t *testing.T, planMode Mode) {
	pfn := loadGCLivenessFunction(t, ExperimentalSupportGC|planMode)
	if planMode != 0 && pfn.gcPlan != nil {
		t.Fatal("eagerly materialized function retained GC plan")
	}
	if len(pfn.gcRegs) != len(pfn.ssaInstrs) {
		t.Fatalf("GC points = %d, want %d", len(pfn.gcRegs), len(pfn.ssaInstrs))
	}
	for pc, regs := range pfn.gcRegs {
		for _, reg := range regs {
			if reg < 0 || int(reg) >= len(pfn.stack) {
				t.Fatalf("GC point %d contains invalid register %d", pc, reg)
			}
		}
	}

	pfn = loadGCLivenessFunction(t, 0)
	if pfn.gcRegs != nil {
		t.Fatalf("GC liveness generated without ExperimentalSupportGC")
	}
}

func TestGCLivenessDetectsRuntimeGCValue(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessDetectsRuntimeGCValue)
}

func testGCLivenessDetectsRuntimeGCValue(t *testing.T, planMode Mode) {
	const source = `package main

import "runtime"

var collect = runtime.GC

func work() { collect() }
`
	interp, err := NewContext(ExperimentalSupportGC|planMode).LoadInterp("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	if !interp.gcEnabled {
		t.Fatal("runtime.GC function value was not detected")
	}

	interp, err = NewContext(ExperimentalSupportGC|planMode).LoadInterp("main.go", "package main\nfunc work() {}\n")
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	if interp.gcEnabled {
		t.Fatal("GC liveness enabled without a runtime.GC reference")
	}
}

func TestGCLivenessLargeFunctionIsLazy(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessLargeFunctionIsLazy)
}

func testGCLivenessLargeFunctionIsLazy(t *testing.T, planMode Mode) {
	const additions = maxEagerGCLivenessPCs + 100
	var source strings.Builder
	source.WriteString(`package main

import "runtime"

func newWork(captured *int) func(*int, int) int {
	return func(parameter *int, n int) int {
		runtime.GC()
`)
	for i := 0; i < additions; i++ {
		fmt.Fprintf(&source, "n += %d\n", i)
	}
	source.WriteString(`
		n += *parameter + *captured
		runtime.GC()
		return n
	}
}

func Work(n int) int {
	parameter, captured := new(int), new(int)
	*parameter, *captured = n, n + 1
	return newWork(captured)(parameter, n)
}
`)
	interp, err := NewContext(ExperimentalSupportGC|planMode).LoadInterp("main.go", source.String())
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	fn := interp.mainpkg.Func("newWork").AnonFuncs[0]
	pfn := interp.funcs[fn]
	if len(pfn.ssaInstrs) <= maxEagerGCLivenessPCs {
		t.Fatalf("instructions = %d, want more than %d", len(pfn.ssaInstrs), maxEagerGCLivenessPCs)
	}
	if pfn.gcReady == nil || pfn.gcReady[0].Load() || (pfn.gcPlan != nil) != (planMode != 0) || pfn.gcRegs[0] != nil {
		t.Fatal("large function GC registers were eagerly materialized")
	}
	for _, pc := range []int{0, len(pfn.ssaInstrs) / 2, len(pfn.ssaInstrs) - 1} {
		want := referenceGCRegsAt(pfn, pc)
		var got []obj.Register
		if planMode != 0 {
			got = slices.Clone(pfn.gcPlan.regsAt(pc))
		} else {
			pfn.gcRegsLazy(pc)
			got = slices.Clone(pfn.gcPlan.regsAt(pc))
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("large function PC %d: reference %v, execution plan %v", pc, want, got)
		}
	}
	parameterRegs := []obj.Register{pfn.regIndex(fn.Params[0]), pfn.regIndex(fn.FreeVars[0])}
	if planMode != 0 {
		pfn.functionCompilation = functionCompilation{}
	} else {
		// The reference comparisons above intentionally built the lazy plan.
		// Reset only the test state so this block exercises concurrent first use.
		pfn.gcLiveOnce = sync.Once{}
		pfn.gcPlan = nil
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_ = pfn.gcRegsForPC(0)
		}()
	}
	close(start)
	wg.Wait()
	if !pfn.gcReady[0].Load() {
		t.Fatal("liveness was not cached after first GC")
	}

	// Both parameter and captured references must survive the first GC. The
	// second GC must release them, including on repeated calls using cached
	// liveness information for this large function.
	for _, n := range []int{3, 11, 42} {
		got, err := interp.RunFunc("Work", n)
		if err != nil {
			t.Fatal(err)
		}
		if want := 3*n + 1 + additions*(additions-1)/2; got != want {
			t.Fatalf("Work(%d) = %v, want %d", n, got, want)
		}
	}
	lastGC := len(pfn.gcReady) - 1
	for lastGC > 0 && !pfn.gcReady[lastGC].Load() {
		lastGC--
	}
	if lastGC == 0 {
		t.Fatal("large function liveness was not computed during GC")
	}
	for i, value := range []ssa.Value{fn.Params[0], fn.FreeVars[0]} {
		reg := parameterRegs[i]
		if !slices.Contains(pfn.gcRegsForPC(lastGC), reg) {
			t.Errorf("dead %s register was retained after the second GC", value.Name())
		}
	}
}

func TestGCLivenessPlanPCMapping(t *testing.T) {
	pfn := loadGCLivenessFunction(t, ExperimentalSupportGC)
	pfn.gcPlan = pfn.compileGCLiveness()
	for pc, instr := range pfn.ssaInstrs {
		point := pfn.gcPlan.points[pc]
		if point.block < 0 {
			t.Fatalf("missing GC plan point at PC %d", pc)
		}
		if got := pfn.Fn.Blocks[point.block].Instrs[point.instr]; got != instr {
			t.Fatalf("GC plan PC %d maps to %v, want %v", pc, got, instr)
		}
	}
}

func BenchmarkFrameGC(b *testing.B) {
	for _, tc := range []struct {
		name string
		mode Mode
	}{{"closure", 0}, {"execution_plan", EnableGCExecutionPlan}} {
		b.Run(tc.name, func(b *testing.B) { benchmarkFrameGCMode(b, tc.mode) })
	}
}

func benchmarkFrameGCMode(b *testing.B, mode Mode) {
	pfn := loadGCLivenessFunction(b, ExperimentalSupportGC|mode)
	pc := 0
	for i := range pfn.gcRegs {
		if len(pfn.gcRegs[i]) > len(pfn.gcRegs[pc]) {
			pc = i
		}
	}
	if len(pfn.gcRegs[pc]) == 0 {
		b.Fatal("benchmark function has no dead registers")
	}
	fr := &frame{
		pfn:   pfn,
		stack: append([]value(nil), pfn.stack...),
		ipc:   int32(pc + 1),
	}
	b.Run("precomputed", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			fr.gc()
		}
	})
	if mode == 0 {
		b.Run("lazy-plan-query", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = pfn.gcRegsLazy(pc)
			}
		})
	} else {
		plan := pfn.compileGCLiveness()
		b.Run("plan-materialization", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = plan.regsAt(pc)
			}
		})
	}
}

func TestKeepLiveClosureBindingsWorklist(t *testing.T) {
	// wrap captures inner's MakeClosure result; inner captures f.
	// Only wrap starts live, so inner must be enqueued when its result is revived.
	pfn := &function{functionCompilation: functionCompilation{
		closureCaptures: []closureCapture{
			{result: 10, binds: []int{5}},
			{result: 5, binds: []int{1}},
		},
		closureByResult: map[int]int{10: 0, 5: 1},
	}}
	dead := map[int]bool{1: true, 5: true, 10: false}
	pfn.keepLiveClosureBindings(dead)
	if dead[5] || dead[1] {
		t.Fatalf("nested bindings still dead: %v", dead)
	}
}

func TestInitClosureCapturesNilFn(t *testing.T) {
	pfn := &function{}
	pfn.initClosureCaptures()
	if pfn.closureCaptures == nil {
		t.Fatal("expected empty non-nil slice")
	}
	pfn.initClosureCaptures()
}

func TestGCLivenessLoopDefinitionsAndPhiEdges(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessLoopDefinitionsAndPhiEdges)
}

func testGCLivenessLoopDefinitionsAndPhiEdges(t *testing.T, planMode Mode) {
	const source = `package main
import "runtime"
func consume(p *int) { if *p != 42 { panic("value") } }
func loop(ch chan *int) {
	for p := range ch {
		consume(p)
		p = nil
		runtime.GC()
	}
}
func phi(first, second *int, choose bool) {
	p := first
	if choose {
		runtime.GC()
	} else {
		p = second
		runtime.GC()
	}
	consume(p)
}
`
	interp, err := NewContext(ExperimentalSupportGC|planMode).LoadInterp("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	loop := interp.funcs[interp.mainpkg.Func("loop")]
	var received ssa.Value
	for _, block := range loop.Fn.Blocks {
		for _, instr := range block.Instrs {
			if extract, ok := instr.(*ssa.Extract); ok && extract.Index == 0 {
				received = extract
			}
		}
	}
	if received == nil {
		t.Fatal("missing received pointer")
	}
	checked := 0
	for pc, instr := range loop.ssaInstrs {
		if call, ok := instr.(*ssa.Call); ok && isRuntimeGCFunction(call.Common().StaticCallee()) {
			checked++
			if !slices.Contains(loop.gcRegsForPC(pc), loop.regIndex(received)) {
				t.Error("previous loop iteration's received pointer is retained")
			}
		}
	}
	phi := interp.funcs[interp.mainpkg.Func("phi")]
	for pc, instr := range phi.ssaInstrs {
		call, ok := instr.(*ssa.Call)
		if !ok || !isRuntimeGCFunction(call.Common().StaticCallee()) {
			continue
		}
		checked++
		liveParam := 0
		if strings.Contains(instr.Block().Comment, "else") {
			liveParam = 1
		}
		for i, param := range phi.Fn.Params[:2] {
			dead := slices.Contains(phi.gcRegsForPC(pc), phi.regIndex(param))
			if dead == (i == liveParam) {
				t.Errorf("%s: parameter %s dead = %v", instr.Block(), param.Name(), dead)
			}
		}
	}
	if checked != 3 {
		t.Fatalf("checked %d GC points, want 3", checked)
	}
}

func TestGCLivenessCacheConcurrent(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessCacheConcurrentMode)
}

func testGCLivenessCacheConcurrentMode(t *testing.T, mode Mode) {
	pfn := loadGCLivenessFunction(t, ExperimentalSupportGC|mode)
	if mode != 0 {
		pfn.gcPlan = pfn.compileGCLiveness()
	}
	want := make([][]obj.Register, len(pfn.gcRegs))
	for pc, regs := range pfn.gcRegs {
		want[pc] = slices.Clone(regs)
		slices.Sort(want[pc])
	}
	// Execution-plan queries must also work after compiler state is released.
	if mode != 0 {
		pfn.functionCompilation = functionCompilation{}
	}
	pfn.gcRegs = make([][]obj.Register, len(want))
	pfn.gcReady = make([]atomic.Bool, len(want))
	check := func() {
		var wg sync.WaitGroup
		for worker := 0; worker < 16; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for pc := range want {
					got := slices.Clone(pfn.gcRegsForPC(pc))
					slices.Sort(got)
					if !slices.Equal(got, want[pc]) {
						t.Errorf("GC point %d: dead registers = %v, want %v", pc, got, want[pc])
					}
				}
			}()
		}
		wg.Wait()
	}
	check()
	for pc := range want {
		if !pfn.gcReady[pc].Load() {
			t.Errorf("GC point %d was not cached", pc)
		}
	}
	check()
}

func TestGCLivenessRecoverNamedResult(t *testing.T) {
	testGCLivenessModes(t, testGCLivenessRecoverNamedResult)
}

func testGCLivenessRecoverNamedResult(t *testing.T, planMode Mode) {
	const source = `package main
import "runtime"
func work() (result *int) {
	defer func() { recover() }()
	result = new(int)
	*result = 42
	runtime.GC()
	panic("resume in recover block")
}
func Work() int { return *work() }
`
	interp, err := NewContext(ExperimentalSupportGC|planMode).LoadInterp("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	pfn := interp.funcs[interp.mainpkg.Func("work")]
	plan := pfn.compileGCLiveness()
	if pfn.Fn.Recover == nil || len(plan.recover) == 0 {
		t.Fatal("missing recover block liveness")
	}
	for pc, instr := range pfn.ssaInstrs {
		call, ok := instr.(*ssa.Call)
		if !ok || !isRuntimeGCFunction(call.Common().StaticCallee()) {
			continue
		}
		for _, reg := range plan.recover {
			if slices.Contains(pfn.gcRegsForPC(pc), reg) {
				t.Errorf("recover register %d is dead at GC point %d", reg, pc)
			}
		}
	}
	for range 3 {
		got, err := interp.RunFunc("Work")
		if err != nil {
			t.Fatal(err)
		}
		if got != 42 {
			t.Fatalf("Work() = %v, want 42", got)
		}
	}
}

func TestGCLivenessRecoverRootsAfterDefinitions(t *testing.T) {
	plan := &gcLivenessPlan{
		registers: []obj.Register{0, 1}, recover: []obj.Register{0},
		points: []gcLivenessPoint{{block: 0, instr: 0}},
		blocks: []gcLivenessBlock{{transfers: []gcLivenessTransfer{{def: -1}, {def: 0}, {def: 1}}}},
	}
	if got := plan.regsAt(0); !slices.Equal(got, []obj.Register{1}) {
		t.Fatalf("dead registers = %v; want [1] with recover root 0 retained", got)
	}
}

// referenceGCRegsAt is the pre-plan SSA liveness algorithm from main. Keep
// this independent from compileGCLiveness so the plan implementation has a
// real semantic oracle in tests.
func referenceGCRegsAt(pfn *function, pc int) []obj.Register {
	cur := pfn.ssaInstrs[pc]
	block := cur.Block()
	if block == nil {
		return nil
	}
	dead := make(map[int]bool)
	for _, encoded := range pfn.index {
		vk, rk := kind(encoded>>30), reflect.Kind(encoded>>24&0x3f)
		if !vk.isStatic() && isGCRegisterKind(rk) {
			dead[int(encoded&0xffffff)] = true
		}
	}
	var liveIn map[*ssa.BasicBlock]map[ssa.Value]bool
	add := func(dst, src map[ssa.Value]bool) {
		for v := range src {
			dst[v] = true
		}
	}
	liveOut := func(b *ssa.BasicBlock) map[ssa.Value]bool {
		live := make(map[ssa.Value]bool)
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
					live[phi.Edges[i]] = true
				}
			}
		}
		return live
	}
	var ops []*ssa.Value
	transfer := func(live map[ssa.Value]bool, instr ssa.Instruction) {
		if v, ok := instr.(ssa.Value); ok {
			delete(live, v)
		}
		if _, ok := instr.(*ssa.Phi); !ok {
			ops = instr.Operands(ops[:0])
			// Expand captures independently of the production helper. A closure
			// without a result slot is read through its bindings at each use.
			for _, op := range ops[:len(ops)] {
				if op == nil {
					continue
				}
				closure, ok := (*op).(*ssa.MakeClosure)
				if !ok {
					continue
				}
				if _, allocated := pfn.index[closure]; allocated {
					continue
				}
				for i := range closure.Bindings {
					ops = append(ops, &closure.Bindings[i])
				}
			}
			for _, op := range ops {
				if *op != nil {
					live[*op] = true
				}
			}
		}
		if pfn.Fn.Recover != nil && instr.Block() != pfn.Fn.Recover {
			add(live, liveIn[pfn.Fn.Recover])
		}
	}
	liveIn = make(map[*ssa.BasicBlock]map[ssa.Value]bool)
	for _, b := range pfn.Fn.Blocks {
		liveIn[b] = make(map[ssa.Value]bool)
	}
	for changed := true; changed; {
		changed = false
		for i := len(pfn.Fn.Blocks) - 1; i >= 0; i-- {
			b := pfn.Fn.Blocks[i]
			live := liveOut(b)
			for j := len(b.Instrs) - 1; j >= 0; j-- {
				transfer(live, b.Instrs[j])
			}
			for v := range live {
				if !liveIn[b][v] {
					liveIn[b][v] = true
					changed = true
				}
			}
		}
	}
	live := liveOut(block)
	for j := len(block.Instrs) - 1; j >= 0 && block.Instrs[j] != cur; j-- {
		transfer(live, block.Instrs[j])
	}
	if pfn.Fn.Recover != nil && block != pfn.Fn.Recover {
		add(live, liveIn[pfn.Fn.Recover])
	}
	for v := range live {
		if encoded, ok := pfn.index[v]; ok {
			dead[int(encoded&0xffffff)] = false
		}
	}
	pfn.keepLiveClosureBindings(dead)
	regs := make([]obj.Register, 0, len(dead))
	for i, isDead := range dead {
		if isDead {
			regs = append(regs, obj.Register(i))
		}
	}
	return regs
}

func TestGCLivenessModesProduceSameCleanupSets(t *testing.T) {
	const source = `package main
import "runtime"
func work(n int) (result *int) {
 defer func() { recover(); if result != nil { *result += 1 } }()
 result = new(int)
 inner := func() int { return *result }
 outer := func() int { return inner() }
 for i := 0; i < n; i++ {
  if i%2 == 0 { *result += outer()+i } else { *result += i }
  runtime.GC()
 }
 if n < 0 { panic("recover") }
 return result
}
`
	load := func(mode Mode) map[string]*function {
		ctx := NewContext(ExperimentalSupportGC | mode)
		interp, err := ctx.LoadInterp("equivalence.go", source)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(interp.UnsafeRelease)
		result := make(map[string]*function)
		for fn, p := range interp.funcs {
			result[fn.Name()] = p
		}
		return result
	}
	for _, tc := range []struct {
		name string
		mode Mode
	}{{"closure", 0}, {"execution_plan", EnableGCExecutionPlan}} {
		for name, p := range load(tc.mode) {
			if !p.hasGCRegs {
				continue
			}
			for pc := range p.ssaInstrs {
				want := referenceGCRegsAt(p, pc)
				got := slices.Clone(p.gcRegsForPC(pc))
				slices.Sort(want)
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Fatalf("%s/%s PC %d: reference %v, execution plan %v", tc.name, name, pc, want, got)
				}
			}
		}
	}
}

func TestGCExecutionPlanModeWithoutGC(t *testing.T) {
	p := loadGCLivenessFunction(t, EnableGCExecutionPlan)
	if p.gcRegs != nil || p.gcPlan != nil {
		t.Fatal("plan mode enabled GC implicitly")
	}
}

func TestClosureElisionDefaultBackend(t *testing.T) {
	const source = `package main
import "runtime"
func Run()(result int) {
 defer func(){runtime.GC();result++}()
 for j:=0;j<3;j++ {
  p:=new(int);*p=j
  f:=func()int{runtime.GC();return *p}
  result+=f()
  defer func(){runtime.GC();result+=*p}()
 }
 return
}`
	for _, mode := range []Mode{0, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("default_closure.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n := 0; n < 3; n++ {
				got, err := i.RunFunc("Run")
				if err != nil || got != 7 {
					t.Fatalf("Run=%v,%v; want 7", got, err)
				}
			}
			count := 0
			for _, p := range i.funcs {
				for _, block := range p.Fn.Blocks {
					for _, instr := range block.Instrs {
						closure, ok := instr.(*ssa.MakeClosure)
						if !ok {
							continue
						}
						count++
						if _, ok := p.index[closure]; ok {
							t.Fatalf("%s: call-only closure still owns a slot", p.Fn)
						}
					}
				}
			}
			if count < 3 {
				t.Fatalf("only %d closure fixtures", count)
			}
		})
	}
}

func TestObservableClosureDefaultBackend(t *testing.T) {
	const source = `package main
import "runtime"
func Escape(n int) func() int {
 p:=new(int);*p=n
 return func()int{runtime.GC();return *p}
}
func Returned()int {
 f:=Escape(42)
 runtime.GC()
 return f()
}
func Spawn(n int)int {
 p:=new(int);*p=n
 ch:=make(chan int)
 go func(){runtime.GC();ch<-*p}()
 return <-ch
}`
	for _, mode := range []Mode{0, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("observable_closure.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n := 0; n < 3; n++ {
				for _, tc := range []struct {
					name string
					args []value
				}{{"Returned", nil}, {"Spawn", []value{42}}} {
					got, err := i.RunFunc(tc.name, tc.args...)
					if err != nil || got != 42 {
						t.Fatalf("%s=%v,%v; want 42", tc.name, got, err)
					}
				}
			}
			retained := make(map[string]int)
			for _, p := range i.funcs {
				if p.Fn.Name() != "Escape" && p.Fn.Name() != "Spawn" {
					continue
				}
				for _, block := range p.Fn.Blocks {
					for _, instr := range block.Instrs {
						closure, ok := instr.(*ssa.MakeClosure)
						if !ok {
							continue
						}
						encoded, ok := p.index[closure]
						if !ok || int(encoded&0xffffff) >= len(p.stack) {
							t.Fatalf("%s: observable closure has no valid frame slot", p.Fn)
						}
						retained[p.Fn.Name()]++
					}
				}
			}
			if retained["Escape"] != 1 || retained["Spawn"] != 1 {
				t.Fatalf("retained closure fixtures: %v; want Escape=1, Spawn=1", retained)
			}
		})
	}
}

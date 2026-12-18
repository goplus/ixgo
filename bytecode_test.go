//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/ixgo/reg"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

func TestBytecodeRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, source, entry string
		want                any
	}{
		{"arithmetic", frameCallsSource, "pairLoop", 1000000},
		{"recursion", frameCallsSource, "fibish", Tuple{2584, 8362}},
		{"closure", executionDescriptionSource, "closure", 42},
		{"interface", executionDescriptionSource, "interfaceCall", 42},
		{"defer", executionDescriptionSource, "deferred", 42},
		{"recover", executionDescriptionSource, "recovered", 42},
		{"goroutine", executionDescriptionSource, "goroutine", 42},
		{"globals", `package main;var n=40;func init(){n++};func Run()int{return n+1}`, "Run", 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mode := DisableMemo | EnableBytecodeDispatch
			i, err := NewContext(mode).LoadInterp("roundtrip.go", tc.source)
			if err != nil {
				t.Fatal(err)
			}
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if _, err = b.WriteTo(&buf); err != nil {
				t.Fatal(err)
			}
			j, err := NewContext(mode).LoadBytecode(&buf, true)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			type functionIdentity struct {
				name, shortName string
				entry           token.Position
			}
			wantFunctions := make(map[functionIdentity]int)
			for _, f := range b.program.Functions {
				wantFunctions[functionIdentity{f.NameMetadata, f.Name, f.Entry}]++
			}
			gotFunctions := make(map[functionIdentity]int)
			for _, f := range j.funcs {
				gotFunctions[functionIdentity{f.metadata.name, f.metadata.shortName, f.metadata.entry}]++
			}
			if !reflect.DeepEqual(gotFunctions, wantFunctions) {
				t.Fatalf("loaded function metadata = %v, want %v", gotFunctions, wantFunctions)
			}
			if err = j.RunInit(); err != nil {
				t.Fatal(err)
			}
			var args []Value
			if tc.entry == "pairLoop" {
				args = []Value{1000}
			}
			if tc.entry == "fibish" {
				args = []Value{20}
			}
			got, err := j.RunFunc(tc.entry, args...)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestBytecodePublicSymbols(t *testing.T) {
	const source = `package main
 type Item struct{N int}
 const Fraction=1.0/3
 const Complex=2+3i
 var V=41
 func Add(n int)int{return n+1}`
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	c, i, err := loadTestCompiler(ctx, "symbols.go", source)
	if err != nil {
		t.Fatal(err)
	}
	if i.record.Finder != i || i.record.MethodSets != &c.MainPkg().Prog.MethodSets {
		t.Fatal("type record did not retain the program method cache")
	}
	// Export uses the linked package and member snapshot after compilation.
	pkg := c.MainPkg()
	members := pkg.Members
	pkg.Members = nil
	t.Cleanup(func() { pkg.Members = members })
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewContext(DisableMemo|EnableBytecodeDispatch).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = j.RunInit(); err != nil {
		t.Fatal(err)
	}
	if _, ok := j.GetSymbol("Item"); !ok {
		t.Fatal("missing Item type")
	}
	if _, ok := j.GetSymbol("Complex"); !ok {
		t.Fatal("missing complex constant")
	}
	v, ok := j.GetSymbol("V")
	if !ok || *v.(*int) != 41 {
		t.Fatalf("global %v,%v", v, ok)
	}
	f, ok := j.GetSymbol("Add")
	if !ok || f.(func(int) int)(41) != 42 {
		t.Fatal("invalid function symbol")
	}
}

func TestBytecodeRangeFunctionDefers(t *testing.T) {
	const source = `package main
 func seq(yield func(int)bool){for i:=0;i<3;i++{if !yield(i){return}}}
 func Run()(n int){for i:=range seq{defer func(x int){n+=x}(i)};return 39}`
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("range_defer.go", source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var injectReturns, namedResults bool
	for _, f := range b.program.Functions {
		injectReturns = injectReturns || len(f.InjectReturns) != 0
		namedResults = namedResults || len(f.NamedResults) != 0
	}
	if !injectReturns || !namedResults {
		t.Fatal("missing injected return or named result metadata")
	}
	for generation := 0; generation < 3; generation++ {
		wire, err := b.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		j, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), true)
		if err != nil {
			t.Fatal(err)
		}
		if err = j.RunInit(); err != nil {
			t.Fatal(err)
		}
		got, err := j.RunFunc("Run")
		if err != nil || got != 42 {
			t.Fatalf("generation %d: got %v,%v", generation, got, err)
		}
		b, err = ExportBytecode(j)
		j.UnsafeRelease()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBytecodeDebugAndPositions(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	ctx := NewContext(mode)
	ctx.SetDebug(func(*DebugInfo) {})
	i, err := ctx.LoadInterp("debug_bytecode.go", `package main
func Run()int { x:=40; x+=2; return x }
`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err = b.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	events := 0
	ctx = NewContext(mode)
	ctx.SetDebug(func(info *DebugInfo) {
		if info.Position().Filename == "debug_bytecode.go" {
			events++
		}
	})
	j, err := ctx.LoadBytecode(&buf, true)
	if err != nil {
		t.Fatal(err)
	}
	got, err := j.RunFunc("Run")
	if err != nil || got != 42 || events == 0 {
		t.Fatalf("got %v,%v events=%d", got, err, events)
	}
}

func TestBytecodeLineDirective(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("directive.go", `package main
//line original.go:100
func Run(){panic("line")}
`)
	if err != nil {
		t.Fatal(err)
	}
	var positions []token.Position
	for _, f := range i.funcs {
		for pc := range f.Code {
			positions = append(positions, f.PositionForPC(pc))
		}
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewContext(mode).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []token.Position
	for _, desc := range b.program.Functions {
		for _, f := range j.funcs {
			if f.metadata.name == desc.NameMetadata {
				for pc := range f.Code {
					got = append(got, f.PositionForPC(pc))
				}
			}
		}
	}
	valid := false
	for _, p := range got {
		if p.Filename == "original.go" && p.Line >= 100 {
			valid = true
		}
	}
	if !valid || len(positions) != len(got) {
		t.Fatalf("positions %v", got)
	}
}

func TestBytecodeSharedContextPositions(t *testing.T) {
	const source = `package main
func Run() {
	panic("boom")
}`
	mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
	ctx := NewContext(mode)
	fset := ctx.FileSet
	var positions []token.Position
	ctx.SetPanic(func(info *PanicInfo) {
		positions = append(positions, info.Position())
	})
	files := []string{"first.go", "second.go"}
	var loaded []*Interp
	for _, filename := range files {
		original, err := NewContext(mode).LoadInterp(filename, source)
		if err != nil {
			t.Fatal(err)
		}
		defer original.UnsafeRelease()
		b, err := ExportBytecode(original)
		if err != nil {
			t.Fatal(err)
		}
		i, err := ctx.LinkBytecode(b, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		loaded = append(loaded, i)
	}
	if ctx.FileSet != fset {
		t.Error("bytecode load replaced the context file set")
	}
	for n, i := range loaded {
		positions = nil
		if _, err := i.RunFunc("Run"); err == nil || err.Error() != "boom" {
			t.Fatalf("%s: got panic error %v, want boom", files[n], err)
		}
		if len(positions) != 1 || positions[0].Filename != files[n] || positions[0].Line != 3 {
			t.Errorf("%s: got panic positions %v, want one at line 3", files[n], positions)
		}
	}
}

func TestBytecodeGetConstFloatKind(t *testing.T) {
	const source = `package main
const Integer = 2
const Float = 2.0
const Typed float64 = -2
const Fraction = 1.0 / 3
`
	mode := DisableMemo | EnableBytecodeDispatch
	original, err := NewContext(mode).LoadInterp("constant_kinds.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer original.UnsafeRelease()
	b, err := ExportBytecode(original)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), true)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, name := range []string{"Integer", "Float", "Typed", "Fraction"} {
		wantValue, _ := original.GetSymbol(name)
		want := wantValue.(constant.Value)
		gotValue, ok := i.GetSymbol(name)
		if !ok {
			t.Errorf("GetSymbol(%q): missing constant", name)
			continue
		}
		got := gotValue.(constant.Value)
		if got.Kind() != want.Kind() || got.ExactString() != want.ExactString() {
			t.Errorf("GetSymbol(%q) = %s (%s), want %s (%s)", name, got.ExactString(), got.Kind(), want.ExactString(), want.Kind())
		}
	}
}

func TestBytecodeRepeatedLoad(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
	i, err := NewContext(mode).LoadInterp("independent.go", `package main;var n int;func Run()int{n++;return n}`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewContext(mode).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer a.UnsafeRelease()
	c, err := NewContext(mode).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.UnsafeRelease()
	if err = a.RunInit(); err != nil {
		t.Fatal(err)
	}
	if err = c.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		i    *Interp
		want int
	}{{a, 1}, {a, 2}, {c, 1}, {a, 3}, {c, 2}} {
		got, err := x.i.RunFunc("Run")
		if err != nil || got != x.want {
			t.Fatalf("got %v,%v want %v", got, err, x.want)
		}
	}
}

func TestBytecodeGenericLocalIdentity(t *testing.T) {
	const source = `package main
 import "reflect"
 func makeValue[T any](v T)any{type local struct{V T};return local{v}}
 func Run()string{a,b:=makeValue(1),makeValue("x");return reflect.TypeOf(a).String()+"/"+reflect.TypeOf(b).String()}`
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("generic_local.go", source)
	if err != nil {
		t.Fatal(err)
	}
	want, err := i.RunFunc("Run")
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewContext(mode).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := j.RunFunc("Run")
	if err != nil || got != want {
		t.Fatalf("got %v,%v want %v", got, err, want)
	}
}

func TestBytecodeGCMetadataIsolation(t *testing.T) {
	const mode = DisableMemo | EnableBytecodeDispatch | ExperimentalSupportGC | SupportMultipleInterp
	for _, tc := range []struct {
		name  string
		steps int
		lazy  bool
	}{{"eager", 1, false}, {"lazy", maxEagerGCLivenessPCs, true}} {
		t.Run(tc.name, func(t *testing.T) {
			source := `package main
import "runtime"
func box(n int) *int { return &n }
func Run(n int) int {
	p := box(n)
	read := func() int { return *p }
	s := 0
` + strings.Repeat("s += *box(n)\n", tc.steps) + `
	runtime.GC()
	return s + read()
}`
			compiler, i, err := loadTestCompiler(NewContext(mode), "gc_metadata.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			data, err := b.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			b, err = ReadBytecode(bytes.NewReader(data), true)
			if err != nil {
				t.Fatal(err)
			}
			var wire *bc.Function
			for n := range b.program.Functions {
				if b.program.Functions[n].Member == "Run" {
					wire = &b.program.Functions[n]
					break
				}
			}
			if wire == nil || !b.program.GC || !wire.HasGC {
				t.Fatal("Run has no GC metadata")
			}
			if tc.lazy {
				if wire.GCPlan == nil || wire.GCRegs != nil || len(wire.GCPlan.Registers) < tc.steps {
					t.Fatal("large function did not export a compact GC plan")
				}
			} else if wire.GCPlan != nil || len(wire.GCRegs) != len(wire.Code) {
				t.Fatal("small function did not export eager GC rows")
			}
			load := func() *Interp {
				j, err := NewContext(mode).LinkBytecode(b, nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(j.UnsafeRelease)
				return j
			}
			a, c := load(), load()
			unchecked, err := ReadBytecode(bytes.NewReader(data), false)
			if err != nil {
				t.Fatal(err)
			}
			u, err := NewContext(mode).LinkBytecode(unchecked, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer u.UnsafeRelease()
			find := func(j *Interp) *function {
				for _, f := range j.funcs {
					if f.metadata.name == wire.NameMetadata {
						return f
					}
				}
				t.Fatal("Run function not found")
				return nil
			}
			original, first, second := find(i), find(a), find(c)
			pc := -1
			for n, ins := range compiler.testCompile(original).ssaInstrs {
				if call, ok := ins.(*ssa.Call); ok {
					if callee := call.Call.StaticCallee(); callee != nil && callee.String() == "runtime.GC" {
						pc = n
						break
					}
				}
			}
			if pc < 0 || len(first.gcRegs) != len(wire.Code) || len(second.gcRegs) != len(wire.Code) {
				t.Fatal("missing runtime GC PC or rows")
			}
			if tc.lazy {
				if first.gcPlan == nil || second.gcPlan == nil || first.gcReady[pc].Load() || second.gcReady[pc].Load() {
					t.Fatal("large function did not load lazily")
				}
				before := wire.GCPlan.Registers[0]
				first.gcPlan.registers[0] = -1
				if wire.GCPlan.Registers[0] != before || second.gcPlan.registers[0] != before {
					t.Fatal("shared GC plan registers")
				}
				first.gcPlan.registers[0] = before
			}
			want := original.gcRegsForPC(pc)
			regs, other := first.gcRegsForPC(pc), second.gcRegsForPC(pc)
			if len(want) == 0 || !reflect.DeepEqual(regs, want) || !reflect.DeepEqual(other, want) {
				t.Fatal("loaded cleanup rows differ from the nonempty source row")
			}
			before := regs[0]
			regs[0] = -1
			if want[0] != before || other[0] != before || (!tc.lazy && wire.GCRegs[pc][0] != before) {
				t.Fatal("shared GC row registers")
			}
			regs[0] = before
			first.gcRegs[pc] = nil
			if len(second.gcRegs[pc]) == 0 || (!tc.lazy && len(wire.GCRegs[pc]) == 0) {
				t.Fatal("shared GC rows")
			}
			first.gcRegs[pc] = regs
			for _, j := range []*Interp{a, c, u} {
				if err := j.RunInit(); err != nil {
					t.Fatal(err)
				}
				if got, err := j.RunFunc("Run", 42); err != nil || got != 42*(tc.steps+1) {
					t.Fatalf("Run = %v, %v; want %d", got, err, 42*(tc.steps+1))
				}
			}
			if f := find(u); !f.gcReady[pc].Load() || !reflect.DeepEqual(f.gcRegs[pc], want) {
				t.Fatal("executing runtime.GC did not materialize the expected cleanup row")
			}
		})
	}
}

func TestBytecodeConcurrentValidation(t *testing.T) {
	mode := EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("validation.go", `package main;func Run()int{return 42}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 32)
	for range 32 {
		go func() { results <- b.validate() }()
	}
	for range 32 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	// Compatibility is checked for every load, independently of cached structure.
	b.program.GoVersion = "incompatible"
	if _, err := NewContext(mode).LinkBytecode(b, nil); err == nil {
		t.Fatal("cached validation bypassed compatibility")
	}
}

func TestBytecodeMigrationPreservesModeIdentity(t *testing.T) {
	typ := reflect.TypeOf(Mode(0))
	if typ.Name() != "Mode" || typ.PkgPath() != "github.com/goplus/ixgo" {
		t.Fatalf("Mode identity changed: %s.%s", typ.PkgPath(), typ.Name())
	}
}

func bytecodeAuxRoundTrip(t *testing.T, in instructionAux) instructionAux {
	t.Helper()
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("aux.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	wire := e.aux(in)
	if e.err != nil {
		t.Fatal(e.err)
	}
	b, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	var restored bc.Aux
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	td, err := bc.NewTypeDecoder(e.types.Table())
	if err != nil {
		t.Fatal(err)
	}
	d := &bytecodeDecoder{interp: i, types: td}
	out := d.aux(restored)
	if d.err != nil {
		t.Fatal(d.err)
	}
	return out
}

func TestBytecodeAuxRoundTrip(t *testing.T) {
	call := callAux{
		callSiteAux:    callSiteAux{DeferStack: -1, Kind: callInvoke, Target: 2, Arguments: []register{3, -1}, Name: "pkg.method"},
		ExtractResults: []register{4, -1},
		runtime:        callRuntimeRegisters{DeferStack: 10, Target: 11, Arguments: []register{12, 13}, ExtractResults: []register{14, -1}},
	}
	cases := []instructionAux{
		nil,
		binaryOpAux{Op: token.ADD, Type: reflect.TypeFor[int](), RightType: reflect.TypeFor[int](), Constant: [2]bool{true, false}, Values: [2]value{int(42), nil}},
		unaryOpAux{Op: token.ARROW, Type: reflect.TypeFor[int](), Constant: true, CommaOk: true, Global: true, Value: int(7)},
		phiAux{Preds: []int32{2, 7}, Results: []register{1}, Edges: [][]register{nil, {}, {3, -1}}, RuntimeResults: []register{9}, RuntimeEdges: [][]register{{10, 11}}},
		jumpAux{Target: 5},
		ifAux{Targets: [2]int32{2, 9}, Constant: true, Condition: true, BasicBool: true},
		returnAux{Results: 2, RuntimeResults: []register{15, 16}},
		extractAux{Index: 2}, nextAux{IsString: true},
		fieldAux{Checked: true, Source: reflect.TypeFor[struct{ A, B, C int64 }](), Field: reflect.TypeFor[int64](), Cached: true, ReceiverCache: 7, Index: 2, Offset: 16, RuntimeSource: -1},
		lookupAux{CommaOk: true, RuntimeSource: 8, RuntimeKey: 9},
		indexAux{RuntimeSource: 7, RuntimeIndex: 9},
		sliceAux{Low: true, High: true, Max: true, MakeSliceCheck: true, RuntimeSource: 8, RuntimeLow: 9, RuntimeHigh: 10, RuntimeMax: 11},
		rangeAux{}, typeAssertAux{AssertedType: types.Typ[types.Int], Source: reflect.TypeFor[any](), Target: reflect.TypeFor[int](), CommaOk: true, RuntimeSource: 4},
		conversionAux{RuntimeSource: -1}, creationAux{Heap: true},
		selectAux{States: []selectStateAux{{Dir: reflect.SelectSend}, {Dir: reflect.SelectRecv}}, Blocking: true},
		sendAux{RuntimeChan: 10, RuntimeValue: 11},
		storeAux{RuntimeAddress: 12, RuntimeValue: 13},
		mapUpdateAux{}, panicAux{RuntimeValue: 7},
		closureAux{Bindings: []register{-1, 3}},
		call.callSiteAux, call,
		directCallAux{callAux: call},
		externalCallAux{callAux: call},
		dynamicCallAux{callAux: call},
		closureCallAux{callAux: call, Bindings: []register{17, -1}},
		invokeCallAux{callAux: call, Method: "method"},
		builtinCallAux{callAux: call, InterfaceArgs: []bool{true, false}, Constant: 32, Error: "layout", Runtime: builtinRuntimeRegisters{Arguments: []register{20, 21}, Result: 22, Bound: true}},
		bodyCallAux{callAux: call},
		instructionDebugRefAux{Pos: 123, IsAddr: true},
	}
	for _, in := range cases {
		t.Run(auxTestName(in), func(t *testing.T) {
			out := bytecodeAuxRoundTrip(t, in)
			if !reflect.DeepEqual(out, in) {
				t.Fatalf("got %#v; want %#v", out, in)
			}
		})
	}
}

func auxTestName(in instructionAux) string {
	if in == nil {
		return "nil"
	}
	return reflect.TypeOf(in).Name()
}

func TestBytecodeAuxNilAndEmpty(t *testing.T) {
	for _, regs := range [][]register{nil, {}} {
		call := callAux{callSiteAux: callSiteAux{Arguments: regs}, ExtractResults: regs,
			runtime: callRuntimeRegisters{Arguments: regs, ExtractResults: regs}}
		cases := []instructionAux{
			returnAux{RuntimeResults: regs},
			phiAux{Results: regs, RuntimeResults: regs, Edges: [][]register{regs}, RuntimeEdges: [][]register{regs}},
			closureAux{Bindings: regs}, call,
			builtinCallAux{callAux: call, Runtime: builtinRuntimeRegisters{Arguments: regs}},
		}
		for _, in := range cases {
			if got := bytecodeAuxRoundTrip(t, in); !reflect.DeepEqual(got, in) {
				t.Fatalf("nil/empty distinction lost: got %#v; want %#v", got, in)
			}
		}
	}
	for _, states := range [][]selectStateAux{nil, {}} {
		in := selectAux{States: states}
		if got := bytecodeAuxRoundTrip(t, in); !reflect.DeepEqual(got, in) {
			t.Fatalf("select states changed: %#v", got)
		}
	}
}

func TestBytecodeAuxDebug(t *testing.T) {
	expr, err := parser.ParseExpr("items[index+1]")
	if err != nil {
		t.Fatal(err)
	}
	pkg := types.NewPackage("example/debug", "debug")
	for _, obj := range []types.Object{
		types.NewVar(32, pkg, "local", types.Typ[types.Int]),
		types.NewConst(33, pkg, "ratio", types.Typ[types.UntypedFloat], constant.BinaryOp(constant.MakeInt64(1), token.QUO, constant.MakeInt64(3))),
		types.NewConst(34, pkg, "complex", types.Typ[types.UntypedComplex], constant.BinaryOp(constant.MakeInt64(2), token.ADD, constant.MakeImag(constant.MakeInt64(3)))),
		types.NewConst(35, pkg, "text", types.Typ[types.UntypedString], constant.MakeString("a\nb")),
		types.NewConst(36, pkg, "flag", types.Typ[types.UntypedBool], constant.MakeBool(true)),
	} {
		in := instructionDebugRefAux{Pos: 30, Object: obj, Expr: expr, IsAddr: true}
		out := bytecodeAuxRoundTrip(t, in).(instructionDebugRefAux)
		if out.Pos != in.Pos || out.IsAddr != in.IsAddr || out.Object.Name() != obj.Name() || out.Object.Pos() != obj.Pos() || !types.Identical(out.Object.Type(), obj.Type()) || out.Object.Pkg().Path() != pkg.Path() {
			t.Fatalf("debug identity changed: %#v", out)
		}
		if c, ok := obj.(*types.Const); ok {
			got := out.Object.(*types.Const).Val()
			if !constant.Compare(c.Val(), token.EQL, got) {
				t.Fatalf("constant changed: %v -> %v", c.Val(), got)
			}
		}
		var before, after bytes.Buffer
		if err := format.Node(&before, token.NewFileSet(), expr); err != nil {
			t.Fatal(err)
		}
		if err := format.Node(&after, token.NewFileSet(), out.Expr); err != nil {
			t.Fatal(err)
		}
		if before.String() != after.String() {
			t.Fatalf("expression changed: %s", after.String())
		}
	}
}

func TestBytecodeAuxErrors(t *testing.T) {
	d := new(bytecodeDecoder)
	if d.aux(bc.Aux{Kind: bc.AuxKind(255)}) != nil || d.err == nil {
		t.Fatal("unknown aux kind accepted")
	}
	e := new(bytecodeEncoder)
	if e.auxBody(nil) != 0 || e.err != nil {
		t.Fatal("nil function was not preserved")
	}
	e.auxBody(new(function))
	if e.err == nil {
		t.Fatal("unindexed function accepted")
	}
	e = &bytecodeEncoder{types: bc.NewTypeEncoder()}
	e.aux(instructionDebugRefAux{Object: types.NewTypeName(0, nil, "T", types.Typ[types.Int])})
	if e.err == nil {
		t.Fatal("unsupported debug object accepted")
	}
	for _, input := range []bc.Aux{
		{Kind: bc.AuxInstructionDebugRef, Expr: "("},
		{Kind: bc.AuxInstructionDebugRef, Object: bc.DebugObject{Kind: bc.DebugObjectKind(255)}},
	} {
		td, err := bc.NewTypeDecoder(bc.TypeTable{})
		if err != nil {
			t.Fatal(err)
		}
		d := &bytecodeDecoder{types: td}
		d.aux(input)
		if d.err == nil {
			t.Fatalf("invalid debug metadata accepted: %#v", input)
		}
	}
}

func TestBytecodeAuxFunctionReferences(t *testing.T) {
	body := new(function)
	e := &bytecodeEncoder{types: bc.NewTypeEncoder(), functions: map[*function]uint32{body: 1}}
	d := &bytecodeDecoder{functions: []*function{body}}
	for _, in := range []instructionAux{
		closureAux{Body: body, Bindings: []register{1, -1}},
		closureCallAux{Body: body, Bindings: []register{2}},
		bodyCallAux{Body: body},
	} {
		wire := e.aux(in)
		if wire.Body != 1 || e.err != nil {
			t.Fatalf("invalid body index: %#v, %v", wire, e.err)
		}
		out := d.aux(wire)
		if d.err != nil || !reflect.DeepEqual(out, in) {
			t.Fatalf("function reference changed: %#v, %v", out, d.err)
		}
	}
}

func TestBytecodeRegisterConversionIsolation(t *testing.T) {
	d := new(bytecodeDecoder)
	if d.registersFromWire(nil) != nil {
		t.Fatal("nil lost")
	}
	if d.registersFromWire([]register{}) == nil {
		t.Fatal("empty lost")
	}
	first := d.registersFromWire([]register{1, -1, 3})
	for n := 0; n < 300; n++ {
		d.registersFromWire([]register{register(n)})
	}
	if !reflect.DeepEqual(first, []register{1, -1, 3}) {
		t.Fatal("old block overwritten")
	}
	source := []register{9}
	a := d.registersFromWire(source)
	a[0] = 10
	if source[0] != 9 {
		t.Fatal("wire storage shared")
	}
	b := d.registersFromWire([]register{11})
	a = append(a, 12)
	if b[0] != 11 {
		t.Fatal("append overwrote adjacent range")
	}
}

func BenchmarkBytecodePersistenceExecution(b *testing.B) {
	for _, name := range []string{"arithmetic", "pairLoop", "pair2Loop", "fibish"} {
		for _, label := range []string{"source", "file", "file-unchecked"} {
			loaded := label != "source"
			b.Run(name+"/"+label, func(b *testing.B) {
				mode := DisableMemo | EnableBytecodeDispatch
				i, err := NewContext(mode).LoadInterp("persist_bench.go", frameCallsSource)
				if err != nil {
					b.Fatal(err)
				}
				if loaded {
					b.Cleanup(i.UnsafeRelease)
					program, err := ExportBytecode(i)
					if err != nil {
						b.Fatal(err)
					}
					data, err := program.MarshalBinary()
					if err != nil {
						b.Fatal(err)
					}
					i, err = NewContext(mode).LoadBytecode(bytes.NewReader(data), label == "file")
					if err != nil {
						b.Fatal(err)
					}
				}
				b.Cleanup(i.UnsafeRelease)
				if err = i.RunInit(); err != nil {
					b.Fatal(err)
				}
				n := 1000
				var want any = 499500
				switch name {
				case "pairLoop":
					want = 1000000
				case "pair2Loop":
					want = 999000
				case "fibish":
					n = 20
					want = Tuple{2584, 8362}
				}
				got, err := i.RunFunc(name, n)
				if err != nil || !reflect.DeepEqual(got, want) {
					b.Fatalf("got %v,%v", got, err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if _, err := i.RunFunc(name, n); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// BenchmarkBytecodeLoading excludes initialization and execution. Each iteration
// creates a context; bytecode input is memory-resident to isolate decoding.
func BenchmarkBytecodeLoading(b *testing.B) {
	for _, size := range []int{10, 100, 500} {
		var src strings.Builder
		src.WriteString("package main\n")
		for n := 0; n < size; n++ {
			fmt.Fprintf(&src, "func F%d(x int)int { s:=x;for j:=0;j<10;j++ {s+=j};return s }\n", n)
		}
		source := src.String()
		mode := EnableBytecodeDispatch
		i, err := NewContext(mode).LoadInterp("load_bench.go", source)
		if err != nil {
			b.Fatal(err)
		}
		program, err := ExportBytecode(i)
		if err != nil {
			b.Fatal(err)
		}
		data, err := program.MarshalBinary()
		if err != nil {
			b.Fatal(err)
		}
		i.UnsafeRelease()
		unchecked, err := ReadBytecode(bytes.NewReader(data), false)
		if err != nil {
			b.Fatal(err)
		}
		for _, kind := range []string{"stack", "source", "bytecode", "bytecode-unchecked", "link", "link-unchecked"} {
			b.Run(fmt.Sprintf("funcs%d/%s", size, kind), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					loadMode := mode
					if kind == "stack" {
						loadMode = 0
					}
					ctx := NewContext(loadMode)
					var j *Interp
					var err error
					switch kind {
					case "stack", "source":
						j, err = ctx.LoadInterp("load_bench.go", source)
					case "bytecode", "bytecode-unchecked":
						j, err = ctx.LoadBytecode(bytes.NewReader(data), kind == "bytecode")
					case "link-unchecked":
						j, err = ctx.LinkBytecode(unchecked, nil)
					case "link":
						j, err = ctx.LinkBytecode(program, nil)
					}
					if err != nil {
						b.Fatal(err)
					}
					j.UnsafeRelease()
				}
				b.ReportMetric(float64(len(data)), "artifact-B")
			})
		}
	}
}

// BenchmarkBytecodeStartup includes context creation, initialization and a short
// execution so the cache comparison covers the complete startup path.
func BenchmarkBytecodeStartup(b *testing.B) {
	programInterp, err := NewContext(EnableBytecodeDispatch).LoadInterp("startup.go", frameCallsSource)
	if err != nil {
		b.Fatal(err)
	}
	program, err := ExportBytecode(programInterp)
	if err != nil {
		b.Fatal(err)
	}
	data, err := program.MarshalBinary()
	if err != nil {
		b.Fatal(err)
	}
	programInterp.UnsafeRelease()
	for _, kind := range []string{"stack", "bytecode", "bytecode-unchecked"} {
		b.Run(kind, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				mode := Mode(0)
				if kind != "stack" {
					mode = EnableBytecodeDispatch
				}
				ctx := NewContext(mode)
				var i *Interp
				var err error
				if kind == "stack" {
					i, err = ctx.LoadInterp("startup.go", frameCallsSource)
				} else {
					i, err = ctx.LoadBytecode(bytes.NewReader(data), kind == "bytecode")
				}
				if err != nil {
					b.Fatal(err)
				}
				if err = i.RunInit(); err != nil {
					b.Fatal(err)
				}
				got, err := i.RunFunc("arithmetic", 1000)
				if err != nil || got != 499500 {
					b.Fatalf("got %v,%v", got, err)
				}
				i.UnsafeRelease()
			}
		})
	}
}

// Keep source compilation outside the timer so binding changes are compared on
// the same steady-state execution paths.
func BenchmarkBytecodeBindingExecution(b *testing.B) {
	for _, name := range []string{"arithmetic", "pairLoop", "pair2Loop", "fibish"} {
		b.Run(name, func(b *testing.B) {
			i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_bench.go", frameCallsSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			n := 1000
			var want any = 499500
			switch name {
			case "pairLoop":
				want = 1000000
			case "pair2Loop":
				want = 999000
			case "fibish":
				n, want = 20, Tuple{2584, 8362}
			}
			got, err := i.RunFunc(name, n)
			if err != nil || !reflect.DeepEqual(got, want) {
				b.Fatalf("got %v, %v; want %v", got, err, want)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := i.RunFunc(name, n); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for _, name := range []string{"phi", "closure", "interfaceCall", "deferred", "recovered", "goroutine"} {
		b.Run(name, func(b *testing.B) {
			i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_objects_bench.go", executionDescriptionSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			b.ReportAllocs()
			for b.Loop() {
				if got, err := i.RunFunc(name); err != nil || got != 42 {
					b.Fatalf("got %v, %v; want 42", got, err)
				}
			}
		})
	}
}

func TestNumericBindingWithoutCompilerState(t *testing.T) {
	const source = `package main
 type number int
 func pair(n number)(number,number){return n+1,n+2}
 func Run(n number)number {
	a,b:=number(0),number(1)
	for j:=number(0);j<n;j++ { a,b=b,a+b }
	x,y:=pair(a)
	f:=func()number{return x+y+b}
	s:=[]number{x,y,f()}
	var v any=s[2]
	return v.(number)+number(len(s))
 }
 func Recur(n int)int {if n<2{return n};return Recur(n-1)+Recur(n-2)}
 func Entry()int {return int(Run(8))+Recur(9)}
 `
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableBytecodeDispatch), "binding.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	want, err := i.RunFunc("Entry")
	if err != nil || want != 116 {
		t.Fatalf("got %v, %v; want 116", want, err)
	}
	inputs := make(map[*function]numericBindingInput)
	expected := make(map[*function]*numericPlan)
	for _, p := range i.funcs {
		if p.numeric != nil {
			inputs[p] = describeNumericBinding(compiler.testCompile(p))
			expected[p] = p.numeric
		}
	}
	if len(inputs) == 0 {
		t.Fatal("missing numeric inputs")
	}
	for _, p := range i.funcs {
		p.numeric = nil
	}
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			if bindInstruction(i, d) == nil {
				t.Fatalf("missing executor at PC %d", pc)
			}
		}
		bindDispatch(p)
	}
	for p, input := range inputs {
		bindNumericPlan(p, input)
		old := expected[p]
		if p.numeric == nil || !reflect.DeepEqual(old.offsets, p.numeric.offsets) || !reflect.DeepEqual(old.widths, p.numeric.widths) || !reflect.DeepEqual(old.initial, p.numeric.initial) || old.leaf != p.numeric.leaf {
			t.Fatal("numeric layout changed after compiler state was released")
		}
		for pc, n := range old.code {
			got := p.numeric.code[pc]
			if !reflect.DeepEqual(n.reads, got.reads) || !reflect.DeepEqual(n.writes, got.writes) {
				t.Fatalf("boundary changed at PC %d", pc)
			}
		}
	}
	for j := 0; j < 3; j++ {
		got, err := i.RunFunc("Entry")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v; want %v", got, err, want)
		}
	}
}

func TestNumericBindingPreservesWrappedExecution(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableBytecodeDispatch), "binding_wrapped.go", `package main;func Run(n int)int{return n+1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "Run")
	input := describeNumericBinding(compiler.testCompile(p))
	if p.numeric == nil {
		t.Fatal("missing initial numeric plan")
	}
	hits := 0
	execute := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) { hits++; execute(fr) }
	bindDispatch(p)
	bindNumericPlan(p, input)
	if p.numeric != nil {
		t.Fatal("wrapped function retained numeric plan")
	}
	got, err := i.RunFunc("Run", 41)
	if err != nil || got != 42 || hits != 1 {
		t.Fatalf("got %v,%v; hits=%d", got, err, hits)
	}
}

func TestNumericBindingRequiresCompleteInput(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableBytecodeDispatch), "binding_missing.go", `package main;func Run(n int)int{return n+1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "Run")
	input := describeNumericBinding(compiler.testCompile(p))
	input.boundaries = nil
	bindNumericPlan(p, input)
	if p.numeric != nil {
		t.Fatal("incomplete input retained numeric plan")
	}
	got, err := i.RunFunc("Run", 41)
	if err != nil || got != 42 {
		t.Fatalf("got %v,%v; want 42", got, err)
	}
}

func TestBytecodeDispatchRebindReusesStorage(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("dispatch_reuse.go", frameCallsSource)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, f := range i.funcs {
		if len(f.dispatch) == 0 {
			continue
		}
		first := &f.dispatch[0]
		bindDispatch(f)
		if first != &f.dispatch[0] {
			t.Fatal("dispatch storage was replaced")
		}
	}
	got, err := i.RunFunc("pairLoop", 1000)
	if err != nil || got != 1000000 {
		t.Fatalf("got %v,%v", got, err)
	}
}

func TestNumericBoundaryOperationFallback(t *testing.T) {
	for _, bound := range []bool{false, true} {
		for _, op := range []token.Token{token.ADD, token.SHL, token.SHR} {
			d := typedInstruction{Op: obj.OpBinOp, RuntimeBound: bound, Aux: binaryOpAux{Op: op, Type: reflect.TypeFor[int](), RightType: reflect.TypeFor[int]()}}
			if got, want := numericNeedsHostBoundary(&d), bindNumericOperation(&d) == nil; got != want {
				t.Fatalf("bound=%v op=%v: got %v want %v", bound, op, got, want)
			}
		}
	}
}

func TestNumericShiftBoundaryRoundTrip(t *testing.T) {
	const source = `package main
 func Run(x,n int)int {s:=0;for j:=0;j<20;j++ {s=((s+x)<<n)>>n};return s}`
	mode := DisableMemo | EnableBytecodeDispatch
	compiler, i, err := loadTestCompiler(NewContext(mode), "shift.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	found, skipped := 0, 0
	for _, f := range i.funcs {
		input := describeNumericBinding(compiler.testCompile(f))
		for pc := range f.Code {
			d := &f.Code[pc]
			a, ok := d.Aux.(binaryOpAux)
			if !ok {
				continue
			}
			if a.Op == token.SHL || a.Op == token.SHR {
				found++
				if len(input.boundaries[pc].reads) == 0 || len(input.boundaries[pc].writes) == 0 {
					t.Fatal("missing shift boundary")
				}
				unbound := *d
				unbound.RuntimeBound = false
				if !numericNeedsHostBoundary(&unbound) {
					t.Fatal("unbound shift needs host boundary")
				}
			} else if numericType(a.Type) && bindNumericOperation(d) != nil {
				skipped++
				if len(input.boundaries[pc].reads) != 0 || len(input.boundaries[pc].writes) != 0 {
					t.Fatal("native arithmetic retained boundary")
				}
			}
		}
	}
	if found < 2 || skipped == 0 {
		t.Fatalf("shift=%d native=%d", found, skipped)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewContext(mode).LoadBytecode(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	defer j.UnsafeRelease()
	for _, interp := range []*Interp{i, j} {
		got, err := interp.RunFunc("Run", 3, 2)
		if err != nil || got != 60 {
			t.Fatalf("got %v, %v", got, err)
		}
	}
}

func TestBytecodeFeatures(t *testing.T) {
	const source = `package main
import (
 "fmt"
 "math"
 "reflect"
 "runtime"
 "strings"
)

type Node struct { Value int; Next *Node }
func (n *Node) Sum() int { if n == nil { return 0 }; return n.Value+n.Next.Sum() }
func namedRecursive(n *Node) int { if n == nil { return 0 }; return n.Value+namedRecursive(n.Next) }
type Base struct { N int }
func (b Base) Value() int { return b.N }
type Outer struct { Base }
func (o *Outer) Plus(x int) int { return o.N+x }
func generic[T any](v T) T { return v }
func methods() []int { o:=&Outer{Base{4}}; var v interface{Value() int}=o; return []int{o.Value(),o.Plus(3),v.Value()} }
func reflectCall() int { f:=func(a,b int) int{return a+b}; r:=reflect.ValueOf(f).Call([]reflect.Value{reflect.ValueOf(2),reflect.ValueOf(5)}); return int(r[0].Int()) }
func genericRun() string { return fmt.Sprint(generic(7), generic("x")) }
func localType() int { type pair struct { a,b int }; p:=pair{2,3}; return p.a+p.b }
func closure() func(int) int { n:=4; return func(x int) int { return n+x } }
func closureRun() int { return closure()(6) }
func ranges() int { m:=map[string]int{"a":2,"b":3}; n:=0; for _,v:=range m { n+=v }; for _,r:=range "go" { n+=int(r) }; return n }
func selectRun() int { c:=make(chan int,1); c<-9; select { case x:=<-c: return x; default:return 0 } }
func conversions() int { a:=[3]int{1,2,3}; s:=a[:]; return len([]int(s))+len([3]int(s)) }
func hostCalls() string { return fmt.Sprintf("%s:%.0f", strings.ToUpper("ok"), math.Sqrt(49)) }
func panicAt() { panic("bytecode feature panic") }
func big() int { s:=0; for i:=0;i<10000;i++ { s+=i; if i%997==0 { runtime.GC() } }; n:=&Node{Value:3,Next:&Node{Value:4}}; return s+n.Sum()+namedRecursive(n) }
func Run() []interface{} { return []interface{}{methods(),reflectCall(),genericRun(),localType(),closureRun(),ranges(),selectRun(),conversions(),hostCalls(),big()} }
`
	mode := DisableMemo | EnableBytecodeDispatch
	for _, extra := range []Mode{0, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprintf("gc-%v", extra != 0), func(t *testing.T) {
			build := NewContext(mode | extra)
			old, err := build.LoadInterp("bytecode_features.go", source)
			if err != nil {
				t.Fatal(err)
			}
			if err := old.RunInit(); err != nil {
				t.Fatal(err)
			}
			want, err := old.RunFunc("Run")
			if err != nil {
				t.Fatal(err)
			}
			panicWant, panicErr := old.RunFunc("panicAt")
			if panicWant != nil || panicErr == nil || !strings.Contains(panicErr.Error(), "bytecode feature panic") {
				t.Fatalf("panic result: %v, %v", panicWant, panicErr)
			}
			var wire bytes.Buffer
			b, err := ExportBytecode(old)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := b.WriteTo(&wire); err != nil {
				t.Fatal(err)
			}

			loaded, err := NewContext(mode|extra).LoadBytecode(&wire, true)
			if err != nil {
				t.Fatal(err)
			}
			defer loaded.UnsafeRelease()
			if err := loaded.RunInit(); err != nil {
				t.Fatal(err)
			}
			got, err := loaded.RunFunc("Run")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Run: got %#v want %#v", got, want)
			}
			if _, err := loaded.RunFunc("panicAt"); err == nil || err.Error() != panicErr.Error() {
				t.Fatalf("panic error: got %v want %v", err, panicErr)
			}
		})
	}
}

func bytecodeTypesPackage(t *testing.T, src string) *types.Package {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "types.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := new(types.Config).Check("test/wire", fs, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

type bytecodeTypesFinder struct{}

func (bytecodeTypesFinder) FindMethod(reflect.Type, *types.Func) func([]reflect.Value) []reflect.Value {
	return func([]reflect.Value) []reflect.Value { return nil }
}

func TestBytecodeTypesRoundTrip(t *testing.T) {
	p := bytecodeTypesPackage(t, `package wire
 type Node struct { Next *Node; hidden string `+"`json:\"hidden\"`"+`; Links map[string][]*Node; C chan<- int; A [3]byte }
 func (n *Node) Push(x int, rest ...string) (out *Node) {return n}
 type Other struct{*Node}
 type I interface { Push(int, ...string) *Node }
 type J interface { I; private() }
 type Left struct {Right *Right}
 type Right struct {Left *Left}
 type Recursive interface { Again() Recursive }
 type Alias = Node
 type Box[T any] struct {Value T; Next *Box[T]}
 func (b Box[T]) Get() T {return b.Value}
 var B Box[int]
 var S Box[string]
 var F func(x Node, rest ...string) (*Node,error)
 `)
	e := bc.NewTypeEncoder()
	ids := map[string]bc.TypeID{}
	for _, name := range []string{"Node", "Other", "I", "J", "Alias", "B", "S", "F", "Left", "Right", "Recursive"} {
		ids[name] = e.Add(p.Scope().Lookup(name).Type())
	}
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if ids["Alias"] != ids["Node"] {
		t.Fatal("alias was not unaliased")
	}
	if e.Add(nil) != 0 {
		t.Fatal("nil ID")
	}
	for _, format := range []string{"gob", "json"} {
		t.Run(format, func(t *testing.T) {
			var table bc.TypeTable
			if format == "gob" {
				var b bytes.Buffer
				if err := gob.NewEncoder(&b).Encode(e.Table()); err != nil {
					t.Fatal(err)
				}
				if err := gob.NewDecoder(&b).Decode(&table); err != nil {
					t.Fatal(err)
				}
			} else {
				b, err := json.Marshal(e.Table())
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(b, &table); err != nil {
					t.Fatal(err)
				}
			}
			d, err := bc.NewTypeDecoder(table)
			if err != nil {
				t.Fatal(err)
			}
			get := func(name string) types.Type {
				v, err := d.Type(ids[name])
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			node := get("Node").(*types.Named)
			st := node.Underlying().(*types.Struct)
			if st.Field(0).Type().(*types.Pointer).Elem() != node {
				t.Fatal("recursive identity lost")
			}
			if st.Tag(1) != `json:"hidden"` || st.Field(1).Pkg() != d.Packages()[p.Path()] {
				t.Fatal("field metadata lost")
			}
			sig := node.Method(0).Type().(*types.Signature)
			if sig.Recv().Type().(*types.Pointer).Elem() != node || !sig.Variadic() || sig.Params().At(1).Name() != "rest" || sig.Results().At(0).Name() != "out" {
				t.Fatal("signature metadata lost")
			}
			if get("J").(*types.Named).Underlying().(*types.Interface).NumMethods() != 2 {
				t.Fatal("interface incomplete")
			}
			left := get("Left").(*types.Named)
			right := get("Right").(*types.Named)
			if left.Underlying().(*types.Struct).Field(0).Type().(*types.Pointer).Elem() != right || right.Underlying().(*types.Struct).Field(0).Type().(*types.Pointer).Elem() != left {
				t.Fatal("mutual recursion identity lost")
			}
			ri := get("Recursive").(*types.Named)
			if ri.Underlying().(*types.Interface).Method(0).Type().(*types.Signature).Results().At(0).Type() != ri {
				t.Fatal("recursive interface identity lost")
			}
			if types.NewMethodSet(get("Other")).Len() != 1 {
				t.Fatal("embedded method lost")
			}
			if get("B") == get("S") || get("B").(*types.Named).Obj().Name() != "Box[int]" {
				t.Fatal("instance identity lost")
			}
			if get("B").(*types.Named).Method(0).Type().(*types.Signature).Results().At(0).Type() != types.Typ[types.Int] {
				t.Fatal("instance method not concrete")
			}
			if d.Packages()[p.Path()].Scope().Lookup("Node").Type() != node {
				t.Fatal("package scope identity lost")
			}
			ctx := NewContext(0)
			for path, pkg := range d.Packages() {
				if err := ctx.Loader.SetImport(path, pkg, nil); err != nil {
					t.Fatal(err)
				}
			}
			record := NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, bytecodeTypesFinder{}, nil, false)
			rt, _ := record.ToType(node)
			if rt.Name() != "Node" || rt.PkgPath() != p.Path() || rt.Field(0).Type.Elem() != rt || rt.Field(1).Tag != `json:"hidden"` {
				t.Fatalf("unexpected reflect type %v", rt)
			}
			b, _ := record.ToType(get("B"))
			s, _ := record.ToType(get("S"))
			if b == s || b.Field(0).Type.Kind() != reflect.Int || s.Field(0).Type.Kind() != reflect.String {
				t.Fatal("reflect instance identity lost")
			}
			if v, err := d.Type(0); v != nil || err != nil {
				t.Fatal("nil decode")
			}
			if _, err := d.Type(^bc.TypeID(0)); err == nil {
				t.Fatal("accepted invalid ID")
			}
		})
	}
}

func TestBytecodeTypesLocalIdentity(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "locals.go", `package wire
 type T bool
 func first() { type T struct { Value int }; var _ T }
 func second() { type T struct { Value string }; var _ T }
 func third() { type T struct { Value int }; var _ T }
 `, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	p, err := new(types.Config).Check("test/localidentity", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	e := bc.NewTypeEncoder()
	packageID := e.Add(p.Scope().Lookup("T").Type())
	var ids []bc.TypeID
	// Syntax order keeps the same-underlying pair at indices zero and two.
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		obj := info.Defs[spec.Name].(*types.TypeName)
		if obj.Parent() != p.Scope() {
			ids = append(ids, e.Add(obj.Type()))
		}
		return true
	})
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	if len(ids) != 3 {
		t.Fatalf("local types = %d", len(ids))
	}
	for _, format := range []string{"gob", "json"} {
		t.Run(format, func(t *testing.T) {
			var table bc.TypeTable
			if format == "gob" {
				var b bytes.Buffer
				if err := gob.NewEncoder(&b).Encode(e.Table()); err != nil {
					t.Fatal(err)
				}
				if err := gob.NewDecoder(&b).Decode(&table); err != nil {
					t.Fatal(err)
				}
			} else {
				b, err := json.Marshal(e.Table())
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(b, &table); err != nil {
					t.Fatal(err)
				}
			}
			d, err := bc.NewTypeDecoder(table)
			if err != nil {
				t.Fatal(err)
			}
			pkg := d.Packages()[p.Path()]
			packageType, err := d.Type(packageID)
			if err != nil {
				t.Fatal(err)
			}
			if packageType.(*types.Named).Obj().Parent() != pkg.Scope() || pkg.Scope().Lookup("T").Type() != packageType {
				t.Fatal("package type scope lost")
			}
			ctx := NewContext(0)
			if err := ctx.Loader.SetImport(pkg.Path(), pkg, nil); err != nil {
				t.Fatal(err)
			}
			record := NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, bytecodeTypesFinder{}, nil, false)
			var named []*types.Named
			var reflected []reflect.Type
			for _, id := range ids {
				typ, err := d.Type(id)
				if err != nil {
					t.Fatal(err)
				}
				n := typ.(*types.Named)
				named = append(named, n)
				if n.Obj().Parent() == nil || n.Obj().Parent() == pkg.Scope() || n.Obj().Parent().Lookup("T") != n.Obj() {
					t.Fatal("local parent identity lost")
				}
				rt, _ := record.ToType(n)
				reflected = append(reflected, rt)
				again, _ := record.ToType(n)
				if again != rt {
					t.Fatal("reflect cache unstable")
				}
			}
			if !types.Identical(named[0].Underlying(), named[2].Underlying()) {
				t.Fatal("expected equal underlying types")
			}
			for i := range named {
				for j := i + 1; j < len(named); j++ {
					if named[i].Obj().Parent() == named[j].Obj().Parent() || types.Identical(named[i], named[j]) {
						t.Fatal("local named identity merged")
					}
					if reflected[i] == reflected[j] || reflected[i].AssignableTo(reflected[j]) {
						t.Fatal("local reflect identity merged")
					}
				}
			}
			if reflected[0].Field(0).Type.Kind() != reflect.Int || reflected[1].Field(0).Type.Kind() != reflect.String {
				t.Fatal("local underlying types lost")
			}
			for i, rt := range reflected {
				boxed := reflect.New(rt).Elem().Interface()
				dynamic := reflect.TypeOf(boxed)
				for j, target := range reflected {
					// Concrete assertions from interface{} compare dynamic named identity.
					if (dynamic == target) != (i == j) {
						t.Fatal("interface assertion identity mismatch")
					}
				}
			}
		})
	}
}

func TestBytecodeCodecExport(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("codec.go", executionDescriptionSource)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	data := codecRoundTrip(t, b.program)
	text, err := json.Marshal(b.program)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) >= len(text) {
		t.Fatalf("binary %d bytes is not smaller than JSON %d bytes", len(data), len(text))
	}
	t.Logf("binary %d bytes; JSON %d bytes", len(data), len(text))
}

func BenchmarkBytecodeCodec(b *testing.B) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("codec.go", executionDescriptionSource)
	if err != nil {
		b.Fatal(err)
	}
	defer i.UnsafeRelease()
	program, err := ExportBytecode(i)
	if err != nil {
		b.Fatal(err)
	}
	p := &program.program
	data, err := bc.Encode(p)
	if err != nil {
		b.Fatal(err)
	}
	text, err := json.Marshal(p)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("binary/encode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := bc.Encode(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("json/encode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := json.Marshal(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("binary/decode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := bc.Decode(data); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("json/decode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			var dst bc.Program
			if err := json.Unmarshal(text, &dst); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func codecRoundTrip(t *testing.T, p bc.Program) []byte {
	t.Helper()
	data, err := bc.Encode(&p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := bc.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Fatal("codec round trip differs")
	}
	data2, err := bc.Encode(&got)
	if err != nil || !bytes.Equal(data, data2) {
		t.Fatal("noncanonical encoding")
	}
	return data
}

func TestBytecodeInvalidProgram(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("invalid.go", `package main; func Run() int { return 42 }`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.program.Functions) == 0 {
		t.Fatal("export has no functions")
	}
	bad := b.program
	bad.Functions = append([]bc.Function(nil), b.program.Functions...)
	bad.Functions[0].Code = append([]bc.Instruction(nil), b.program.Functions[0].Code...)
	bad.Functions[0].Code[0].Result = register(len(bad.Functions[0].Stack) + 1)
	if err := bc.ValidateProgram(&bad); err == nil {
		t.Fatal("invalid register accepted")
	}

	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func([]byte){
		func(x []byte) { x[0] ^= 1 },
		func(x []byte) { x[12] ^= 1 },
	} {
		x := append([]byte(nil), data...)
		mutate(x)
		if _, err := ReadBytecode(bytes.NewReader(x), true); err == nil {
			t.Fatal("corrupt bytecode accepted")
		}
	}
	if _, err := ReadBytecode(bytes.NewReader(data[:len(data)-1]), true); err == nil {
		t.Fatal("truncated bytecode accepted")
	}
	oversize := append([]byte(nil), data[:44]...)
	binary.LittleEndian.PutUint32(oversize[8:], bc.MaxSize+1)
	if _, err := ReadBytecode(bytes.NewReader(oversize), true); err == nil {
		t.Fatal("oversize bytecode accepted")
	}
}

func TestBytecodeInvalidRuntimeNames(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("names.go", `package main; type Value struct{N int};func Run()any{return Value{42}}`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	var id bc.TypeID
	for n, x := range b.program.Types.Types {
		if x.Kind == bc.TypeNamed && x.Name == "Value" {
			id = bc.TypeID(n + 1)
		}
	}
	if id == 0 {
		t.Fatal("missing named type")
	}
	for _, names := range [][]bc.RuntimeName{
		{{Type: 0, Name: "Value", Package: "main"}},
		{{Type: id, Name: "Value", Package: "other"}},
		{{Type: id, Name: "Other", Package: "main"}},
		{{Type: id, Name: "Value", Package: "main"}, {Type: id, Name: "Value", Package: "main"}},
	} {
		p := b.program
		p.RuntimeTypeNames = names
		if err := bc.ValidateProgram(&p); err == nil {
			t.Fatalf("accepted invalid names: %v", names)
		}
	}
}

func TestBytecodeMemoGobAndBinding(t *testing.T) {
	for _, kind := range []uint8{interpreterMemoScalar, interpreterMemoAccumulator, interpreterMemoReceiver} {
		t.Run(string(rune('0'+kind)), func(t *testing.T) {
			p := &function{functionCode: functionCode{
				Instrs: []func(*frame){func(fr *frame) { fr.stack[0] = 42; fr.ipc = -1 }},
				Code:   []typedInstruction{{Op: obj.OpReturn}}, stack: make([]value, 3), narg: 1, nres: 1,
			}}
			d := &memoDescription{Kind: kind, Returns: []int{0}}
			if kind == interpreterMemoAccumulator {
				p.nres = 0
			}
			if kind == interpreterMemoReceiver {
				d.Receiver = &memoReceiverPlan{Receiver: &MemoReceiverState{}, Functions: map[*function]bool{p: true}}
			}
			p.memoDescription = d
			wire, err := describeBytecodeMemo(p, map[*function]uint32{p: 0})
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := gob.NewEncoder(&buf).Encode(wire); err != nil {
				t.Fatal(err)
			}
			var decoded bc.MemoDescription
			if err := gob.NewDecoder(&buf).Decode(&decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(wire, &decoded) {
				t.Fatalf("round trip differs: %#v / %#v", wire, decoded)
			}
			p.memoDescription = nil
			if err := bindBytecodeMemo(p, &decoded, map[uint32]*function{0: p}); err != nil {
				t.Fatal(err)
			}
			if p.memoFlags != kind {
				t.Fatalf("memo flags %d, want %d", p.memoFlags, kind)
			}
			if err := bindBytecodeMemo(p, &decoded, map[uint32]*function{0: p}); err == nil {
				t.Fatal("duplicate binding accepted")
			}
		})
	}
}

func TestBytecodeMemoScalarWithoutSSA(t *testing.T) {
	calls := 0
	p := &function{functionCode: functionCode{
		Instrs: []func(*frame){func(fr *frame) { calls++; fr.stack[0] = fr.stack[1].(int) * 2; fr.ipc = -1 }},
		Code:   []typedInstruction{{Op: obj.OpReturn}}, stack: make([]value, 2), nres: 1, narg: 1,
	}}
	if err := bindBytecodeMemo(p, &bc.MemoDescription{Kind: interpreterMemoScalar, Returns: []int{0}}, nil); err != nil {
		t.Fatal(err)
	}
	parent := &frame{pfn: p, stack: []value{nil, 7}}
	p.Instrs[0](parent)
	// Keep an active invocation's cache to simulate a sibling recursive lookup.
	parent.extension.memo = &interpreterMemo{values: map[uint64][]value{7: {14}}}
	child := &frame{pfn: p, caller: parent, stack: []value{nil, 7}}
	p.Instrs[0](child)
	if calls != 1 || child.stack[0] != 14 || child.ipc != -1 {
		t.Fatalf("cache replay: calls=%d frame=%+v", calls, child)
	}
}

func TestBytecodeMemoInvalidPlan(t *testing.T) {
	for _, d := range []*bc.MemoDescription{
		{Kind: 255, Returns: []int{0}},
		{Kind: interpreterMemoScalar, Returns: []int{1}},
		{Kind: interpreterMemoScalar, Returns: []int{0, 0}},
		{Kind: interpreterMemoAccumulator, Returns: []int{0}, Output: 2},
		{Kind: interpreterMemoReceiver, Returns: []int{0}, Receiver: &bc.MemoReceiver{Functions: []uint32{99}}},
		{Kind: interpreterMemoReceiver, Returns: []int{0}, Receiver: &bc.MemoReceiver{Functions: []uint32{0}, Fields: [][]int{{0}}, Affine: []bool{true}, Additive: []bool{false}, Bitwise: []bool{false}}, Updates: []bc.MemoReceiverUpdate{{PC: 0, Field: 0, Op: token.QUO}}},
	} {
		p := &function{functionCode: functionCode{Instrs: []func(*frame){func(*frame) {}}, Code: []typedInstruction{{Op: obj.OpReturn}}, nres: 1, narg: 1, stack: make([]value, 2)}}
		if err := bindBytecodeMemo(p, d, map[uint32]*function{0: p}); err == nil {
			t.Fatalf("accepted invalid plan %+v", d)
		}
		if p.memoFlags != 0 || p.memoDescription != nil {
			t.Fatal("failed binding changed function")
		}
	}
}

func TestBytecodeMemoRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		kind         uint8
	}{
		{"scalar", `package main
func f(n int) int {if n<2{return n};return f(n-1)+f(n-2)}
func Run(n int) int {return f(n)}`, interpreterMemoScalar},
		{"accumulator", `package main
func f(n int,p *int) {if n<2{*p+=n;return};f(n-1,p);f(n-2,p)}
func Run(n int) int {p:=3;f(n,&p);return p}`, interpreterMemoAccumulator},
		{"state", `package main
func f(n int,p *float64) {if n<2{*p+=float64(n);return};f(n-1,p);f(n-2,p)}
func Run(n int) float64 {p:=3.0;f(n,&p);return p}`, interpreterMemoAccumulator},
		{"receiver-additive", `package main
type S struct {x int}
func(p *S) f(n int) {if n<2{p.x+=n;return};p.g(n-1);p.g(n-2)}
func(p *S) g(n int) {if n<2{p.x+=n;return};p.f(n-1);p.f(n-2)}
func Run(n int) int {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-state", `package main
type S struct {x float64}
func(p *S) f(n int) {if n<2{p.x+=float64(n);return};p.f(n-1);p.f(n-2)}
func Run(n int) float64 {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-affine", `package main
type S struct {x int}
func(p *S) f(n int) {if n<2{p.x*=3;p.x+=n;return};p.f(n-1);p.f(n-2)}
func Run(n int) int {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-bitwise", `package main
type S struct {x uint64}
func(p *S) f(n int) {if n<2{p.x^=uint64(n);return};p.x&^=2;p.f(n-1);p.f(n-2)}
func Run(n int) uint64 {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, err := NewContext(EnableBytecodeDispatch).LoadInterp("memo_roundtrip.go", tc.source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			var installed bool
			for _, p := range i.funcs {
				if p.memoFlags == tc.kind {
					installed = true
				}
			}
			if !installed {
				t.Fatal("expected memo not installed")
			}
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if _, err = b.WriteTo(&buf); err != nil {
				t.Fatal(err)
			}
			j, err := NewContext(EnableBytecodeDispatch).LoadBytecode(&buf, true)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			installed = false
			for _, p := range j.funcs {
				if p.memoFlags == tc.kind {
					installed = true
				}
			}
			if !installed {
				t.Fatal("loaded memo not installed")
			}
			for n := 0; n <= 14; n++ {
				want, err := i.RunFunc("Run", n)
				if err != nil {
					t.Fatal(err)
				}
				got, err := j.RunFunc("Run", n)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("n=%d got %v want %v", n, got, want)
				}
			}
		})
	}
}

func TestBytecodeCrossProcess(t *testing.T) {
	const key = "IXGO_BYTECODE_CHILD"
	if path := os.Getenv(key); path != "" {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadBytecode(f, true)
		if err != nil {
			t.Fatal(err)
		}
		if err = i.RunInit(); err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil || got != 42 {
			t.Fatalf("got %v,%v", got, err)
		}
		return
	}
	const source = `package main
 type counter struct{n int}
 func(c *counter)Add(x int)int{c.n+=x;return c.n}
 var base=40
 func Run()int {c:=&counter{base};var a interface{Add(int)int}=c;f:=func()int{return a.Add(2)};return f()}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("removed_source.go", source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "program.ixbc")
	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(source)) {
		t.Fatal("file contains source program")
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestBytecodeCrossProcess$")
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, key+"=") {
			command.Env = append(command.Env, v)
		}
	}
	command.Env = append(command.Env, key+"="+path)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, output)
	}
}

func TestBytecodeReexport(t *testing.T) {
	const source = `package main
 var count=10
 func init(){count++}
 func Run(x int)int {s:=0;for j:=0;j<x;j++{s+=(j<<1)>>1};return s}
 func Count()int{count++;return count}
 func Closure()int{f:=func(x int)int{return x+2};return f(40)}`
	for _, extra := range []Mode{0, DisableMemo, ExperimentalSupportGC | EnableGCExecutionPlan} {
		mode := EnableBytecodeDispatch | SupportMultipleInterp | extra
		i, err := NewContext(mode).LoadInterp("reexport.go", source)
		if err != nil {
			t.Fatal(err)
		}
		original, err := ExportBytecode(i)
		if err != nil {
			t.Fatal(err)
		}
		wire, err := original.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		for generation := 0; generation < 3; generation++ {
			loaded, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), true)
			if err != nil {
				t.Fatal(err)
			}
			if err := loaded.RunInit(); err != nil {
				t.Fatal(err)
			}
			if got, err := loaded.RunFunc("Count"); err != nil || got != 12 {
				t.Fatalf("fresh global: %v %v", got, err)
			}
			exported, err := ExportBytecode(loaded)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(exported.program, original.program) {
				t.Fatal("re-export lost executable metadata")
			}
			wire, err = exported.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			for _, tc := range []struct {
				name string
				args []any
				want any
			}{{"Run", []any{100}, 4950}, {"Closure", nil, 42}} {
				got, err := loaded.RunFunc(tc.name, tc.args...)
				if err != nil || got != tc.want {
					t.Fatalf("%s: %v %v", tc.name, got, err)
				}
			}
			loaded.UnsafeRelease()
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeReexportPreservesDescription(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	compile := func(result string) *Bytecode {
		t.Helper()
		i, err := NewContext(mode).LoadInterp("replace.go", "package main; func Run()int{return "+result+"}")
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		b, err := ExportBytecode(i)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	original, replacement := compile("42"), compile("99")
	loaded, err := NewContext(mode).LinkBytecode(original, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer loaded.UnsafeRelease()
	// The caller owns the wrapper and may replace its entire value.
	*original = Bytecode{program: replacement.program}
	exported, err := ExportBytecode(loaded)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewContext(mode).LinkBytecode(exported, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.UnsafeRelease()
	if err := reloaded.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := reloaded.RunFunc("Run"); err != nil || got != 42 {
		t.Fatalf("re-exported program: %v %v", got, err)
	}
}

func TestBytecodeValueRecipes(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("values.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	values := []any{nil, true, int(-7), int8(-128), int16(-300), int32(-90000), int64(-1 << 60), uint(7), uint8(255), uint16(60000), uint32(1 << 31), uint64(1 << 63), uintptr(42), float32(1.25), float64(-2.5), complex64(1 + 2i), complex128(-3 + 4i), "hello", (*int)(nil), []int(nil), map[string]int(nil), (func())(nil), (chan int)(nil), struct{ X int }{}, [2]int{}, reflect.Value{}, reflect.ValueOf(42)}
	for _, v := range values {
		e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
		wire := e.value(v)
		if e.err != nil {
			t.Fatalf("encode %T: %v", v, e.err)
		}
		td, err := bc.NewTypeDecoder(e.types.Table())
		if err != nil {
			t.Fatal(err)
		}
		d := &bytecodeDecoder{interp: i, types: td}
		got := d.value(wire)
		if d.err != nil {
			t.Fatalf("decode %T: %v", v, d.err)
		}
		if rv, ok := v.(reflect.Value); ok {
			gv := got.(reflect.Value)
			if rv.IsValid() != gv.IsValid() || rv.IsValid() && !reflect.DeepEqual(rv.Interface(), gv.Interface()) {
				t.Fatalf("reflect value mismatch")
			}
		} else if !reflect.DeepEqual(got, v) {
			t.Fatalf("%T: got %#v want %#v", v, got, v)
		}
	}
	for _, v := range []any{new(int), []int{1}, map[int]int{1: 2}, make(chan int), struct{ X int }{1}, [1]int{1}, unsafe.Pointer(new(int)), reflect.ValueOf(struct{ x int }{1}).Field(0)} {
		e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
		e.value(v)
		if e.err == nil {
			t.Fatalf("accepted live value %T", v)
		}
	}
	for _, limit := range []struct{ depth, nodes int }{{bytecodeValueMaxDepth + 1, 0}, {0, bytecodeValueMaxNodes}} {
		e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
		n := limit.nodes
		e.encodeValue(nil, limit.depth, &n)
		if e.err == nil {
			t.Fatal("encode budget bypassed")
		}
	}
}

func TestBytecodeValueMalformedRecipes(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("bad_values.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	e := bc.NewTypeEncoder()
	ids := map[string]bc.TypeID{}
	for name, typ := range map[string]types.Type{"bool": types.Typ[types.Bool], "int8": types.Typ[types.Int8], "uint8": types.Typ[types.Uint8], "float32": types.Typ[types.Float32], "float64": types.Typ[types.Float64], "complex64": types.Typ[types.Complex64], "complex128": types.Typ[types.Complex128], "string": types.Typ[types.String], "pointer": types.NewPointer(types.Typ[types.Int]), "func": types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)} {
		ids[name] = e.Add(typ)
	}
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	bad := []bc.Value{
		{Kind: bc.ValueKind(255)}, {Kind: bc.ValueZero, Bits: 1}, {Kind: bc.ValueInt, Imag: 1}, {Kind: bc.ValueZero, Text: "x"}, {Kind: bc.ValueZero, Body: 1}, {Kind: bc.ValueZero, Env: []bc.Value{{}}},
		{Kind: bc.ValueNil, Type: ids["bool"]}, {Kind: bc.ValueInvalidReflect, Type: ids["bool"]}, {Kind: bc.ValueReflect}, {Kind: bc.ValueReflect, Type: ids["bool"], Env: []bc.Value{{Kind: bc.ValueNil}}}, {Kind: bc.ValueReflect, Type: ids["bool"], Env: []bc.Value{{Kind: bc.ValueInt, Type: ids["int8"]}}},
		{Kind: bc.ValueInt}, {Kind: bc.ValueInt, Type: 9999}, {Kind: bc.ValueBool, Type: ids["bool"], Bits: 2}, {Kind: bc.ValueBool, Type: ids["int8"]},
		{Kind: bc.ValueInt, Type: ids["bool"]}, {Kind: bc.ValueInt, Type: ids["int8"], Bits: 128}, {Kind: bc.ValueUint, Type: ids["bool"]}, {Kind: bc.ValueUint, Type: ids["uint8"], Bits: 256},
		{Kind: bc.ValueFloat32, Type: ids["float32"], Bits: 1 << 32}, {Kind: bc.ValueFloat32, Type: ids["bool"]}, {Kind: bc.ValueFloat64, Type: ids["bool"]},
		{Kind: bc.ValueComplex64, Type: ids["complex64"], Imag: 1 << 32}, {Kind: bc.ValueComplex64, Type: ids["bool"]}, {Kind: bc.ValueComplex128, Type: ids["bool"]}, {Kind: bc.ValueString, Type: ids["bool"]},
		{Kind: bc.ValueGlobal, Type: ids["bool"]}, {Kind: bc.ValueGlobal, Type: ids["pointer"], Text: "missing"},
		{Kind: bc.ValueExternal, Type: ids["bool"]}, {Kind: bc.ValueExternal, Type: ids["func"], Text: "missing"},
		{Kind: bc.ValueFunction, Type: ids["bool"], Body: 1}, {Kind: bc.ValueFunction, Type: ids["func"]}, {Kind: bc.ValueFunction, Type: ids["func"], Body: 99},
	}
	for n, v := range bad {
		d := &bytecodeDecoder{interp: i, types: td}
		d.value(v)
		if d.err == nil {
			t.Fatalf("accepted bad recipe %d: %#v", n, v)
		}
	}
	i.globals["wrong"] = new(bool)
	d := &bytecodeDecoder{interp: i, types: td}
	d.value(bc.Value{Kind: bc.ValueGlobal, Type: ids["pointer"], Text: "wrong"})
	if d.err == nil {
		t.Fatal("accepted global type mismatch")
	}
	for _, limit := range []struct{ depth, nodes int }{{bytecodeValueMaxDepth + 1, 0}, {0, bytecodeValueMaxNodes}} {
		d := &bytecodeDecoder{interp: i, types: td}
		n := limit.nodes
		d.decodeValue(bc.Value{Kind: bc.ValueNil}, limit.depth, &n)
		if d.err == nil {
			t.Fatal("decode budget bypassed")
		}
	}
}

func TestBytecodeGoVersionCompatibility(t *testing.T) {
	tests := []struct {
		file, current string
		want          bool
	}{
		{"go1.17", "go1.17.13", true},
		{"go1.16.1", "go1.16.15", true},
		{"go1.26.0", "go1.26.1", true},
		{"go1.17.13", "go1.17", true},
		{"go1.16.15", "go1.17", false},
		{"go1.26rc1", "go1.26.0", false},
		{"go1.26beta1", "go1.26beta2", false},
		{"go1.26rc1", "go1.26rc1", true},
		{"devel go1.27-abc", "devel go1.27-def", false},
		{"devel go1.27-abc", "devel go1.27-abc", true},
		{"invalid", "go1.26.0", false},
		{"go1.26.1-custom", "go1.26.0", false},
		{"go1.26.0-X:nodwarf5", "go1.26.1", false},
	}
	for _, tt := range tests {
		t.Run(tt.file+"/"+tt.current, func(t *testing.T) {
			if got := bytecodeGoVersionCompatible(tt.file, tt.current); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			p := bc.Program{Version: bc.Version, GoVersion: tt.file, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler}
			if tt.current == runtime.Version() && (bytecodeCompatibility(&p) == nil) != tt.want {
				t.Fatal("runtime compatibility mismatch")
			}
		})
	}
}

func TestBytecodeFieldLayoutBinding(t *testing.T) {
	const source = `package main
 type T struct { A,B int64 }
 type W struct { T T; C int64 }
 func set(p *T){p.B=7}
 func Run()[2]int64{var w W;set(&w.T);return [2]int64{w.T.B,w.C}}
 `
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("fields.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, fallback := range []bool{false, true} {
		for _, mutation := range []string{"offset", "index", "source", "type"} {
			t.Run(fmt.Sprint(fallback, "/", mutation), func(t *testing.T) {
				b, err := ExportBytecode(i)
				if err != nil {
					t.Fatal(err)
				}
				changed := false
				for fi := range b.program.Functions {
					for pc := range b.program.Functions[fi].Code {
						ins := &b.program.Functions[fi].Code[pc]
						a := ins.Aux.Expand()
						if a.Kind != bc.AuxField {
							continue
						}
						switch mutation {
						case "offset":
							a.Offset = ^uintptr(0)
						case "index":
							a.Index = -1
						case "source":
							a.Source = a.Field
						case "type":
							a.Field = a.Source
						}
						if fallback {
							ins.Aux = bc.PackedAux{Kind: a.Kind, Data: &a}
						} else {
							ins.Aux = bc.PackAux(a)
						}
						changed = true
					}
				}
				if !changed {
					t.Fatal("no field instructions")
				}
				// Marshal/decode exercises classified decoding; direct Load exercises
				// the full fallback description without repacking.
				if !fallback {
					wire, err := b.MarshalBinary()
					if err != nil {
						t.Fatal(err)
					}
					b, err = ReadBytecode(bytes.NewReader(wire), true)
					if err != nil {
						t.Fatal(err)
					}
				}
				loaded, err := NewContext(mode).LinkBytecode(b, nil)
				if mutation != "offset" {
					if err == nil {
						loaded.UnsafeRelease()
						t.Fatal("accepted invalid field layout")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				defer loaded.UnsafeRelease()
				if err = loaded.RunInit(); err != nil {
					t.Fatal(err)
				}
				got, err := loaded.RunFunc("Run")
				if err != nil || !reflect.DeepEqual(got, [2]int64{7, 0}) {
					t.Fatalf("got %v, %v", got, err)
				}
			})
		}
	}
}

func TestBytecodeSliceBoundaryRegisters(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		for _, registers := range [][3]register{{-1, -1, -1}, {0, -1, -1}, {-1, 0, -1}, {0, 1, 2}} {
			t.Run(fmt.Sprint(fallback, registers), func(t *testing.T) {
				a := bc.Aux{Kind: bc.AuxSlice, RuntimeLow: registers[0], RuntimeHigh: registers[1], RuntimeMax: registers[2]}
				packed := bc.PackAux(a)
				if fallback {
					packed = bc.PackedAux{Kind: a.Kind, Data: &a}
				}
				d := bytecodeDecoder{}
				got := d.packedAux(packed).(sliceAux)
				if d.err != nil {
					t.Fatal(d.err)
				}
				if got.Low != (registers[0] >= 0) || got.High != (registers[1] >= 0) || got.Max != (registers[2] >= 0) {
					t.Fatalf("incorrect boundaries: %+v", got)
				}
			})
		}
	}
	const source = `package main
 func Run()[6]string{s:="abcd";z:=0;return [6]string{s[:],s[z:],s[:z],s[z:z],s[1:3],s[2:]}}
 `
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("slice.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadBytecode(bytes.NewReader(wire), true)
	if err != nil {
		t.Fatal(err)
	}
	defer loaded.UnsafeRelease()
	if err = loaded.RunInit(); err != nil {
		t.Fatal(err)
	}
	got, err := loaded.RunFunc("Run")
	if err != nil || !reflect.DeepEqual(got, [6]string{"abcd", "abcd", "", "", "bc", "cd"}) {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestBytecodeFieldReceiverMismatch(t *testing.T) {
	const source = `package main
 type T struct{A,B int64}
 type W struct{A,B,C,D int64}
 var keep *W
 func set(p *T){p.B=7}
 func Run()int64{var t T;set(&t);return t.B}
 `
	for _, cached := range []bool{false, true} {
		for _, fallback := range []bool{false, true} {
			t.Run(fmt.Sprint(cached, fallback), func(t *testing.T) {
				mode := DisableMemo | EnableBytecodeDispatch
				if cached {
					mode |= EnableCachedReg
				}
				i, err := NewContext(mode).LoadInterp("receiver.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				b, err := ExportBytecode(i)
				if err != nil {
					t.Fatal(err)
				}
				var large bc.TypeID
				for n, node := range b.program.Types.Types {
					if node.Kind == bc.TypePointer && node.Elem > 0 && b.program.Types.Types[node.Elem-1].Name == "W" {
						large = bc.TypeID(n + 1)
					}
				}
				if large == 0 {
					t.Fatal("missing *W type")
				}
				changed := 0
				for fi := range b.program.Functions {
					for pc := range b.program.Functions[fi].Code {
						ins := &b.program.Functions[fi].Code[pc]
						if ins.Op != obj.OpFieldAddr {
							continue
						}
						a := ins.Aux.Expand()
						a.Source = large
						a.Index = 3
						if fallback {
							ins.Aux = bc.PackedAux{Kind: a.Kind, Data: &a}
						} else {
							ins.Aux = bc.PackAux(a)
						}
						changed++
					}
				}
				if changed == 0 {
					t.Fatal("missing field address instruction")
				}
				if !fallback {
					wire, err := b.MarshalBinary()
					if err != nil {
						t.Fatal(err)
					}
					b, err = ReadBytecode(bytes.NewReader(wire), true)
					if err != nil {
						t.Fatal(err)
					}
				}
				loaded, err := NewContext(mode).LinkBytecode(b, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer loaded.UnsafeRelease()
				if err = loaded.RunInit(); err != nil {
					t.Fatal(err)
				}
				_, err = loaded.RunFunc("Run")
				if err == nil || !strings.Contains(err.Error(), "field address receiver type mismatch") {
					t.Fatalf("unexpected error %v", err)
				}
			})
		}
	}
}

func TestBytecodePublicFailurePaths(t *testing.T) {
	var nilProgram *Bytecode
	if _, err := nilProgram.MarshalBinary(); err == nil {
		t.Fatal("nil marshal")
	}
	if _, err := nilProgram.WriteTo(&bytes.Buffer{}); err == nil {
		t.Fatal("nil write")
	}
	if _, err := NewContext(EnableBytecodeDispatch).LinkBytecode(nilProgram, nil); err == nil {
		t.Fatal("nil load")
	}
	if _, err := NewContext(EnableBytecodeDispatch).LoadBytecode(strings.NewReader("bad"), true); err == nil {
		t.Fatal("bad reader")
	}
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("errors.go", `package main; func Run()int{return 1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	export := func() *Bytecode {
		b, err := ExportBytecode(i)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if _, err := (*Context)(nil).LinkBytecode(export(), nil); err == nil {
		t.Fatal("nil context")
	}
	if _, err := export().WriteTo(bytecodeShortWriter{}); err != io.ErrShortWrite {
		t.Fatalf("short write: %v", err)
	}
	for _, mode := range []Mode{0, EnableBytecodeDispatch | EnableTracing, EnableBytecodeDispatch | EnableCachedReg, EnableBytecodeDispatch | OptionLoadRutimeImethod} {
		if _, err := NewContext(mode).LinkBytecode(export(), nil); err == nil {
			t.Fatalf("accepted mode %v", mode)
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*bc.Program)
	}{
		{"positions absent", func(p *bc.Program) { p.FileSet = nil }},
		{"positions malformed", func(p *bc.Program) { p.FileSet = []byte{0xff} }},
		{"type graph", func(p *bc.Program) { p.Types.Types = append(p.Types.Types, bc.TypeNode{Kind: 255}) }},
		{"member kind", func(p *bc.Program) { p.Members = append(p.Members, bc.Member{Package: p.Main, Name: "Bad", Kind: 255}) }},
		{"constant", func(p *bc.Program) {
			p.Members = append(p.Members, bc.Member{Package: p.Main, Name: "Bad", Kind: bc.MemberConstant, Value: "invalid constant"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := export()
			tc.change(&b.program)
			if loaded, err := NewContext(DisableMemo|EnableBytecodeDispatch).LinkBytecode(b, nil); err == nil {
				loaded.UnsafeRelease()
				t.Fatal("accepted invalid program")
			}
		})
	}
}

type bytecodeShortWriter struct{}

func (bytecodeShortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestBytecodeRuntimeTupleType(t *testing.T) {
	ctx := NewContext(0)
	i := newRuntimeInterp(ctx.runtimeConfig(nil))
	i.record = NewTypesRecord(newRuntimeReflectContext(i.config.Mode), nil, ctx.Loader, nil, nil, false)
	tuple := typesrecord.TupleType()
	e := bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	id := e.reflectType(tuple)
	if id == 0 || e.err != nil || e.types.Err() != nil {
		t.Fatalf("encode tuple: id=%d, encoder=%v, type table=%v", id, e.err, e.types.Err())
	}
	td, err := bc.NewTypeDecoder(e.types.Table())
	if err != nil {
		t.Fatal(err)
	}
	typ, err := td.Type(id)
	if got, ok := typ.(*types.Tuple); err != nil || !ok || got.Len() != 0 {
		t.Fatalf("decoded type = %T (%v), %v; want an empty tuple", typ, typ, err)
	}
	d := bytecodeDecoder{interp: i, types: td}
	if got := d.reflectType(id); got != tuple || d.err != nil {
		t.Fatalf("runtime tuple = %v, %v; want %v", got, d.err, tuple)
	}
}

func TestBytecodeRuntimeTypeShapes(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("types.go", `package main;func Run(){}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, rt := range []reflect.Type{
		reflect.TypeFor[[]int](), reflect.TypeFor[[2]int](), reflect.TypeFor[map[string]int](),
		reflect.TypeFor[chan int](), reflect.TypeFor[chan<- int](), reflect.TypeFor[<-chan int](),
		reflect.TypeFor[func(int, ...string) (int, error)](), reflect.TypeFor[interface{ M(int) string }](),
		reflect.TypeFor[struct {
			X      int `json:"x"`
			hidden string
		}](),
	} {
		t.Run(rt.String(), func(t *testing.T) {
			e := bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
			if typ := e.runtimeType(rt); typ == nil || e.err != nil {
				t.Fatalf("%v %v", typ, e.err)
			}
		})
	}
	e := bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	if e.runtimeType(reflect.TypeFor[int]()) != nil {
		t.Fatal("basic fallback")
	}
	d := bytecodeDecoder{}
	if d.function(0) != nil {
		t.Fatal("function zero")
	}
	if d.function(1) != nil || d.err == nil {
		t.Fatal("invalid function")
	}
	td, err := bc.NewTypeDecoder(bc.TypeTable{})
	if err != nil {
		t.Fatal(err)
	}
	d = bytecodeDecoder{types: td}
	if d.reflectType(1) != nil || d.err == nil {
		t.Fatal("bad type reference")
	}
}

func TestBytecodeDirectAdapterResolution(t *testing.T) {
	const key = "ixgo.coverage.Adapter"
	adapter := bytecodeCapturedDirectAdapter(1)
	hostBindings.adapters.Store(key, adapter)
	defer hostBindings.adapters.Delete(key)
	e := bytecodeEncoder{interp: &Interp{bytecodeSnapshot: bytecodeSnapshot{exportHost: bytecodeExportHost{adapters: make(map[bytecodeFunctionKey]string)}}}}
	rememberBytecodeSymbol(e.interp.exportHost.adapters, key, reflect.ValueOf(adapter))
	if got := e.directAdapter(adapter); got != key || e.err != nil {
		t.Fatalf("%q %v", got, e.err)
	}
	if got := e.directAdapter(bytecodeCapturedDirectAdapter(2)); got != "" || e.err == nil {
		t.Fatal("unregistered adapter")
	}
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("adapter.go", `package main;func Run(){}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	d := bytecodeDecoder{interp: i}
	if d.directAdapter(key) == nil || d.err != nil {
		t.Fatal("registered adapter missing")
	}
	if d.directAdapter("ixgo.coverage.Missing") != nil || d.err == nil {
		t.Fatal("unresolved adapter accepted")
	}
}

func TestBytecodeRuntimeInstructionValidation(t *testing.T) {
	valid := func() *function {
		f := &function{}
		f.stack = make([]value, 2)
		f.Blocks = []int{0}
		f.Code = []typedInstruction{{Op: obj.OpJump, Result: -1, RuntimeResult: -1, Aux: jumpAux{Target: 0}}}
		return f
	}
	for _, tc := range []struct {
		name   string
		change func(*function)
	}{
		{"block", func(f *function) { f.Blocks = []int{2} }},
		{"no block", func(f *function) { f.Blocks = nil }},
		{"opcode", func(f *function) { f.Code[0].Op = obj.OpInvalid }},
		{"result", func(f *function) { f.Code[0].Result = 2 }},
		{"operand", func(f *function) { f.Code[0].Args = []register{2} }},
		{"runtime operand", func(f *function) { f.Code[0].RuntimeArgs = []register{-2} }},
		{"jump", func(f *function) { f.Code[0].Aux = jumpAux{Target: 2} }},
		{"branch", func(f *function) { f.Code[0].Aux = ifAux{Targets: [2]int32{0, 2}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := valid()
			if err := validateBytecodeFunction(f); err != nil {
				t.Fatal(err)
			}
			tc.change(f)
			if err := validateBytecodeFunction(f); err == nil {
				t.Fatal("accepted invalid runtime instruction")
			}
		})
	}
}

func TestFieldAddrReceiverType(t *testing.T) {
	type small struct{ A, B int64 }
	type large struct{ A, B, C, D int64 }
	expected := reflect.TypeFor[*large]()
	for _, v := range []any{nil, 1, small{}, &small{}, (*small)(nil), (*large)(nil)} {
		if _, err := checkedFieldAddrAt(v, 24, reflect.TypeFor[int64](), expected); err == nil {
			t.Fatalf("accepted %T", v)
		}
	}
	type equivalent large
	valueEquivalent := &equivalent{}
	pEquivalent, errEquivalent := checkedFieldAddrAt(valueEquivalent, 24, reflect.TypeFor[int64](), expected)
	if errEquivalent != nil {
		t.Fatal(errEquivalent)
	}
	*pEquivalent.(*int64) = 9
	if valueEquivalent.D != 9 {
		t.Fatal("layout-compatible receiver rejected")
	}

	value := &large{}
	p, err := checkedFieldAddrAt(value, 24, reflect.TypeFor[int64](), expected)
	if err != nil {
		t.Fatal(err)
	}
	*p.(*int64) = 7
	if value.D != 7 {
		t.Fatal("wrong field updated")
	}
}

func TestBytecodeBindingOrigin(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("origin.go", `package main;type T struct{A int};func Run()int{p:=new(T);p.A=3;return p.A}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	check := func(interp *Interp, want bool) {
		t.Helper()
		count := 0
		for _, f := range interp.funcs {
			for _, ins := range f.Code {
				if a, ok := ins.Aux.(fieldAux); ok {
					count++
					if a.Checked != want {
						t.Fatalf("checked=%v, want %v", a.Checked, want)
					}
				}
			}
		}
		if count == 0 {
			t.Fatal("missing field descriptor")
		}
	}
	check(i, false)
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []bool{false, true} {
		artifact := b
		if file {
			wire, err := b.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			artifact, err = ReadBytecode(bytes.NewReader(wire), true)
			if err != nil {
				t.Fatal(err)
			}
		}
		loaded, err := NewContext(DisableMemo|EnableBytecodeDispatch).LinkBytecode(artifact, nil)
		if err != nil {
			t.Fatal(err)
		}
		check(loaded, true)
		loaded.UnsafeRelease()
	}
	b, err = ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	b.program.Functions[0].Code[0].RuntimeBound = false
	if loaded, err := NewContext(DisableMemo|EnableBytecodeDispatch).LinkBytecode(b, nil); err == nil {
		loaded.UnsafeRelease()
		t.Fatal("accepted unbound artifact")
	}
}

func TestBytecodeAuxiliaryErrorBranches(t *testing.T) {
	e := bytecodeEncoder{interp: &Interp{}, types: bc.NewTypeEncoder()}
	if e.runtimeSourceType(999) != types.Typ[types.Invalid] {
		t.Fatal("invalid type fallback")
	}
	if e.auxAdapter(nil) != "" || e.err != nil {
		t.Fatal("nil adapter")
	}
	if e.auxAdapter(DirectCallAdapter(func(DirectCallContext) {})) != "" || e.err == nil {
		t.Fatal("unknown adapter")
	}
	td, err := bc.NewTypeDecoder(bc.TypeTable{})
	if err != nil {
		t.Fatal(err)
	}
	d := bytecodeDecoder{types: td}
	if d.auxType(999) != nil || d.err == nil {
		t.Fatal("invalid auxiliary type")
	}
	prior := d.err
	d.auxType(998)
	if d.err != prior {
		t.Fatal("overwrote first error")
	}
	if d.auxAdapter("") != nil {
		t.Fatal("empty adapter")
	}
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("missing_adapter.go", `package main;func Run(){}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	missing := bytecodeDecoder{interp: i}
	if missing.auxAdapter("ixgo.coverage.UnresolvedAuxAdapter") != nil || missing.err == nil {
		t.Fatal("accepted unresolved auxiliary adapter")
	}

	if bytecodeCloneEdges(nil) != nil {
		t.Fatal("nil edges")
	}
	if edges := bytecodeCloneEdges([][]register{}); edges == nil || len(edges) != 0 {
		t.Fatal("empty edges")
	}
}

type bytecodeFinderHostCoverage struct{ base int }

func (h bytecodeFinderHostCoverage) Add(n int) int { return h.base + n }

func (h *bytecodeFinderHostCoverage) Sum(values ...int) int {
	for _, n := range values {
		h.base += n
	}
	return h.base
}

func TestBytecodeMethodFinderHostCoverage(t *testing.T) {
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	hostType := reflect.TypeFor[bytecodeFinderHostCoverage]()
	named := loader.ToType(hostType).(*types.Named)
	for _, tc := range []struct {
		name     string
		receiver reflect.Type
		args     []reflect.Value
		want     int
	}{
		{"Add", hostType, []reflect.Value{reflect.ValueOf(bytecodeFinderHostCoverage{base: 40}), reflect.ValueOf(2)}, 42},
		{"Sum", reflect.PointerTo(hostType), []reflect.Value{reflect.ValueOf(&bytecodeFinderHostCoverage{base: 30}), reflect.ValueOf([]int{5, 7})}, 42},
		{"Sum", reflect.PointerTo(hostType), []reflect.Value{reflect.ValueOf(&bytecodeFinderHostCoverage{base: 42}), reflect.ValueOf([]int(nil))}, 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var method *types.Func
			for n := 0; n < named.NumMethods(); n++ {
				if named.Method(n).Name() == tc.name {
					method = named.Method(n)
					break
				}
			}
			if method == nil {
				t.Fatalf("Loader did not register method %s", tc.name)
			}
			registered, ok := loader.LookupReflect(method.Type().(*types.Signature).Recv().Type())
			if !ok || registered != tc.receiver {
				t.Fatalf("registered receiver = %v, %v; want %v", registered, ok, tc.receiver)
			}
			runtimeMethod, ok := tc.receiver.MethodByName(tc.name)
			if !ok {
				t.Fatal("missing runtime method")
			}
			d := bytecodeDecoder{interp: newRuntimeInterp(ctx.runtimeConfig(nil))}
			d.interp.record = NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)
			finder := bytecodeMethodFinder{record: d.interp.record, err: &d.err}
			call := finder.FindMethod(runtimeMethod.Type, method)
			if call == nil || d.err != nil {
				t.Fatalf("FindMethod: %v", d.err)
			}
			got := call(tc.args)
			if len(got) != 1 || got[0].Int() != int64(tc.want) {
				t.Fatalf("method result = %v; want %d", got, tc.want)
			}
			if tc.name == "Sum" && tc.args[0].Interface().(*bytecodeFinderHostCoverage).base != tc.want {
				t.Fatal("pointer receiver was not updated")
			}
		})
	}
}

func TestBytecodeMethodFinderUnresolvedCoverage(t *testing.T) {
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	registered := ctx.Loader.(*TypesLoader).ToType(reflect.TypeFor[bytecodeFinderHostCoverage]())
	pkg := types.NewPackage("ixgo.bytecode.finder.coverage", "findercoverage")
	unregistered := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Unknown", nil), types.NewStruct(nil, nil), nil)
	for _, tc := range []struct {
		name     string
		receiver types.Type
	}{
		{"no receiver", nil},
		{"unregistered receiver", unregistered},
		{"registered receiver missing method", registered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var recv *types.Var
			if tc.receiver != nil {
				recv = types.NewVar(token.NoPos, pkg, "receiver", tc.receiver)
			}
			method := types.NewFunc(token.NoPos, pkg, "Missing", types.NewSignatureType(recv, nil, nil, nil, nil, false))
			d := bytecodeDecoder{interp: newRuntimeInterp(ctx.runtimeConfig(nil))}
			d.interp.record = NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)
			finder := bytecodeMethodFinder{record: d.interp.record, err: &d.err}
			call := finder.FindMethod(reflect.TypeFor[func()](), method)
			want := "ixgo bytecode: unresolved method " + method.FullName()
			if call == nil || d.err == nil || d.err.Error() != want {
				t.Fatalf("FindMethod error = %v; want %q", d.err, want)
			}
			wantPanic := d.err
			defer func() {
				if got := recover(); got != wantPanic {
					t.Fatalf("error closure panic = %v; want %v", got, wantPanic)
				}
			}()
			call(nil)
			t.Fatal("unresolved method closure returned without panic")
		})
	}
}

func TestBytecodeDecoderReflectTypeCoverage(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("reflect_type_coverage.go", `package main; func Run(){}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	pkg := types.NewPackage("ixgo.bytecode.internal", "internal")
	frameType := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Frame", nil), types.NewStruct(nil, nil), nil)
	encoder := bc.NewTypeEncoder()
	intID := encoder.Add(types.Typ[types.Int])
	pointerID := encoder.Add(types.NewPointer(types.Typ[types.Int]))
	frameID := encoder.Add(types.NewPointer(frameType))
	decoder, err := bc.NewTypeDecoder(encoder.Table())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		id   bc.TypeID
		want reflect.Type
	}{
		{"zero", 0, nil},
		{"ordinary", intID, reflect.TypeFor[int]()},
		{"pointer", pointerID, reflect.TypeFor[*int]()},
		{"internal frame", frameID, reflect.TypeFor[*frame]()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := bytecodeDecoder{interp: i, types: decoder}
			if got := d.reflectType(tc.id); got != tc.want || d.err != nil {
				t.Fatalf("reflectType(%d) = %v, %v; want %v", tc.id, got, d.err, tc.want)
			}
		})
	}
	for _, id := range []bc.TypeID{bc.TypeID(len(encoder.Table().Types) + 1), ^bc.TypeID(0)} {
		t.Run(fmt.Sprintf("invalid ID %d", id), func(t *testing.T) {
			d := bytecodeDecoder{interp: i, types: decoder}
			if got := d.reflectType(id); got != nil || d.err == nil {
				t.Fatalf("reflectType(%d) = %v, %v; want nil and error", id, got, d.err)
			}
			if want := fmt.Sprintf("bytecode types: invalid type ID %d", id); d.err.Error() != want {
				t.Fatalf("error = %q; want %q", d.err, want)
			}
			failure := d.err
			if got := d.reflectType(0); got != nil || d.err != failure {
				t.Fatalf("zero reference changed prior error: %v, %v", got, d.err)
			}
			if got := d.reflectType(intID); got != reflect.TypeFor[int]() || d.err != failure {
				t.Fatalf("valid reference changed prior error: %v, %v", got, d.err)
			}
		})
	}
}

func BenchmarkBytecodeFieldReceiver(b *testing.B) {
	const source = `package main; type T struct{X int};func Run(n int)int{p:=new(T);for i:=0;i<n;i++{p.X+=i};return p.X}`
	for _, cached := range []bool{false, true} {
		for _, kind := range []string{"source", "checked", "unchecked"} {
			b.Run(fmt.Sprint("cached=", cached, "/", kind), func(b *testing.B) {
				mode := DisableMemo | EnableBytecodeDispatch
				if cached {
					mode |= EnableCachedReg
				}
				i, err := NewContext(mode).LoadInterp("field_bench.go", source)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				if kind != "source" {
					artifact, err := ExportBytecode(i)
					if err != nil {
						b.Fatal(err)
					}
					data, err := artifact.MarshalBinary()
					if err != nil {
						b.Fatal(err)
					}
					i, err = NewContext(mode).LoadBytecode(bytes.NewReader(data), kind == "checked")
					if err != nil {
						b.Fatal(err)
					}
					b.Cleanup(i.UnsafeRelease)
				}
				if err = i.RunInit(); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for j := 0; j < b.N; j++ {
					if _, err := i.RunFunc("Run", 1000); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func TestBytecodeReadValidation(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("options.go", `package main;type T struct{X int};func Run()int{p:=new(T);p.X=7;return p.X}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, skip := range []bool{false, true} {
		t.Run(fmt.Sprint(skip), func(t *testing.T) {
			check := !skip
			artifact, err := ReadBytecode(bytes.NewReader(wire), check)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := NewContext(mode).LinkBytecode(artifact, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer loaded.UnsafeRelease()
			count := 0
			for _, f := range loaded.funcs {
				for _, ins := range f.Code {
					if a, ok := ins.Aux.(fieldAux); ok {
						count++
						if a.Checked == skip {
							t.Fatal("incorrect runtime check option")
						}
					}
				}
			}
			if count == 0 {
				t.Fatal("no field instructions")
			}
			if err = loaded.RunInit(); err != nil {
				t.Fatal(err)
			}
			if got, err := loaded.RunFunc("Run"); err != nil || got != 7 {
				t.Fatalf("%v %v", got, err)
			}
			exported, err := ExportBytecode(loaded)
			if err != nil || exported.skipRuntimeChecks != skip {
				t.Fatalf("reexport option: %v", err)
			}
			viaContext, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), check)
			if err != nil {
				t.Fatal(err)
			}
			viaContext.UnsafeRelease()
			corrupt := append([]byte(nil), wire...)
			corrupt[len(corrupt)-1] ^= 1
			if _, err := ReadBytecode(bytes.NewReader(corrupt), check); check && err == nil {
				t.Fatal("skipped checksum")
			}
			artifact, err = ReadBytecode(bytes.NewReader(wire), check)
			if err != nil {
				t.Fatal(err)
			}
			artifact.program.Functions[0].Code[0].RuntimeBound = false
			if loaded, err := NewContext(mode).LinkBytecode(artifact, nil); err == nil {
				loaded.UnsafeRelease()
				if check {
					t.Fatal("skipped structural validation")
				}
			} else if !check {
				t.Fatal(err)
			}
		})
	}
}

func TestBytecodeCompatibilityAlwaysChecked(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("compatibility.go", `package main;func Run(){}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, validate := range []bool{false, true} {
		for _, field := range []string{"Version", "GoVersion", "GOOS", "GOARCH", "Compiler"} {
			t.Run(fmt.Sprint(validate, "/", field), func(t *testing.T) {
				artifact, err := ReadBytecode(bytes.NewReader(wire), validate)
				if err != nil {
					t.Fatal(err)
				}
				switch field {
				case "Version":
					artifact.program.Version++
				case "GoVersion":
					artifact.program.GoVersion = "go1.16"
				case "GOOS":
					artifact.program.GOOS = "incompatible"
				case "GOARCH":
					artifact.program.GOARCH = "incompatible"
				case "Compiler":
					artifact.program.Compiler = "incompatible"
				}
				if loaded, err := NewContext(mode).LinkBytecode(artifact, nil); err == nil {
					loaded.UnsafeRelease()
					t.Fatal("accepted incompatible artifact")
				}
			})
		}
	}
}

func TestBytecodeMemoBindingFailures(t *testing.T) {
	fresh := func() (*function, *bc.MemoDescription, map[uint32]*function) {
		p := &function{functionCode: functionCode{Instrs: []func(*frame){func(*frame) {}}, Code: []typedInstruction{{Op: obj.OpReturn}}, narg: 1, nres: 1, stack: make([]value, 2)}}
		plan := &bc.MemoDescription{Kind: interpreterMemoReceiver, Returns: []int{0}, Receiver: &bc.MemoReceiver{Functions: []uint32{0}, Fields: [][]int{{0}}, Additive: []bool{false}, Affine: []bool{true}, Bitwise: []bool{false}}}
		return p, plan, map[uint32]*function{0: p}
	}
	for _, tc := range []struct {
		name   string
		mutate func(*function, *bc.MemoDescription, map[uint32]*function)
	}{
		{"no instructions", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { p.Instrs = nil }},
		{"no entry", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { p.Instrs[0] = nil }},
		{"no returns", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { d.Returns = nil }},
		{"missing return", func(p *function, d *bc.MemoDescription, m map[uint32]*function) {
			p.Code = append(p.Code, typedInstruction{Op: obj.OpReturn})
			p.Instrs = append(p.Instrs, func(*frame) {})
		}},
		{"scalar receiver", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { d.Kind = interpreterMemoScalar }},
		{"receiver arity", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { p.narg = 0 }},
		{"empty path", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { d.Receiver.Fields[0] = nil }},
		{"mixed updates", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { d.Receiver.Bitwise[0] = true }},
		{"negative path", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { d.Receiver.Fields[0][0] = -1 }},
		{"different graph", func(p *function, d *bc.MemoDescription, m map[uint32]*function) { m[0] = &function{} }},
		{"bad update", func(p *function, d *bc.MemoDescription, m map[uint32]*function) {
			d.Updates = []bc.MemoReceiverUpdate{{PC: 2}}
		}},
		{"missing operand", func(p *function, d *bc.MemoDescription, m map[uint32]*function) {
			d.Updates = []bc.MemoReceiverUpdate{{PC: 0, Field: 0, Op: token.ADD}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, d, m := fresh()
			tc.mutate(p, d, m)
			if err := bindBytecodeMemo(p, d, m); err == nil {
				t.Fatal("accepted invalid memo plan")
			}
			if p.memoDescription != nil || p.memoFlags != 0 {
				t.Fatal("failed installation mutated memo state")
			}
		})
	}
}

func TestBytecodeUncheckedBindingRejectsInvalidLayout(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("binding_failures.go", `package main;func Run()int{return 1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, tc := range []struct {
		name   string
		mutate func(*bc.Program)
	}{
		{"member package", func(p *bc.Program) { p.Members = append(p.Members, bc.Member{Package: "absent", Name: "X"}) }},
		{"member type", func(p *bc.Program) {
			p.Members = append(p.Members, bc.Member{Package: p.Main, Name: "X", Type: 99999, Kind: bc.MemberType})
		}},
		{"signature reference", func(p *bc.Program) { p.Functions[0].Signature = 99999 }},
		{"signature shape", func(p *bc.Program) { p.Functions[0].Signature = 0 }},
		{"arity", func(p *bc.Program) { p.Functions[0].Args = -1 }},
		{"member function package", func(p *bc.Program) { p.Functions[0].Package = "absent"; p.Functions[0].Member = "X" }},
		{"cleanup", func(p *bc.Program) { p.Functions[0].ClearRanges = [][2]register{{1, 0}} }},
		{"recover", func(p *bc.Program) { p.Functions[0].Recover = true; p.Functions[0].RecoverPC = -1 }},
		{"method type", func(p *bc.Program) { p.Methods = []bc.Method{{Type: 99999}} }},
		{"method function", func(p *bc.Program) { p.Methods = []bc.Method{{Function: 99999}} }},
		{"runtime name type", func(p *bc.Program) { p.RuntimeTypeNames = []bc.RuntimeName{{Type: 99999}} }},
		{"runtime name shape", func(p *bc.Program) { p.RuntimeTypeNames = []bc.RuntimeName{{Type: 0, Name: "X"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			b.skipRuntimeChecks = true
			tc.mutate(&b.program)
			if loaded, err := NewContext(mode).LinkBytecode(b, nil); err == nil {
				loaded.UnsafeRelease()
				t.Fatal("accepted invalid binding layout")
			}
		})
	}
}

func TestBytecodePrivateMethodSymbolFallback(t *testing.T) {
	pkg := types.NewPackage("ixgo.test/private", "private")
	named := types.NewNamed(types.NewTypeName(0, pkg, "hidden", nil), types.NewStruct(nil, nil), nil)
	recv := types.NewVar(0, pkg, "", types.NewPointer(named))
	for _, variadic := range []bool{false, true} {
		t.Run(fmt.Sprint(variadic), func(t *testing.T) {
			param := types.Type(types.Typ[types.Int])
			if variadic {
				param = types.NewSlice(param)
			}
			sig := types.NewSignatureType(recv, nil, nil, types.NewTuple(types.NewVar(0, pkg, "n", param)), types.NewTuple(types.NewVar(0, pkg, "", types.Typ[types.Int])), variadic)
			method := types.NewFunc(0, pkg, "privateCall", sig)
			host := reflect.ValueOf(func(_ *int, n int) int { return n + 1 })
			args := []reflect.Value{reflect.ValueOf(new(int)), reflect.ValueOf(41)}
			if variadic {
				host = reflect.ValueOf(func(_ *int, ns ...int) int {
					s := 0
					for _, n := range ns {
						s += n
					}
					return s
				})
				args[1] = reflect.ValueOf([]int{20, 22})
			}
			reg.RegisterExternal(method.FullName(), host.Interface())
			defer RegisterExternal(method.FullName(), nil)
			ctx := NewContext(0)
			i := newRuntimeInterp(ctx.runtimeConfig(nil))
			i.record = NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)
			d := bytecodeDecoder{interp: i}
			finder := bytecodeMethodFinder{record: d.interp.record, err: &d.err}
			call := finder.FindMethod(host.Type(), method)
			if d.err != nil {
				t.Fatal(d.err)
			}
			if got := call(args)[0].Int(); got != 42 {
				t.Fatalf("got %d", got)
			}
		})
	}
}

func TestBytecodePrivateMethodNonFunction(t *testing.T) {
	pkg := types.NewPackage("ixgo.test/private", "private")
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	method := types.NewFunc(0, pkg, "notFunction", sig)
	RegisterExternal(method.FullName(), new(int))
	defer RegisterExternal(method.FullName(), nil)
	d := bytecodeDecoder{interp: newRuntimeInterp(NewContext(0).runtimeConfig(nil))}
	finder := bytecodeMethodFinder{record: d.interp.record, err: &d.err}
	finder.FindMethod(reflect.TypeFor[int](), method)
	if d.err == nil {
		t.Fatal("accepted non-function method symbol")
	}
}

type bytecodePrivateHost struct{ N int }

func (*bytecodePrivateHost) hidden() {}

type bytecodePublicHost struct{ Private *bytecodePrivateHost }

func TestBytecodeReachableHostTypes(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	root := reflect.TypeFor[bytecodePublicHost]()
	target := reflect.TypeFor[bytecodePrivateHost]()
	e := bc.NewTypeEncoder()
	named := loader.ToType(target)
	id := e.Add(named)
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	typ, err := td.Type(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		host *Package
	}{
		{"field", &Package{NamedTypes: map[string]reflect.Type{"Public": root}}},
		{"alias", &Package{AliasTypes: map[string]reflect.Type{"Public": root}}},
		{"function", &Package{Funcs: map[string]reflect.Value{"New": reflect.ValueOf(func() *bytecodePrivateHost { return nil })}}},
		{"variable", &Package{Vars: map[string]reflect.Value{"Private": reflect.ValueOf(new(*bytecodePrivateHost))}}},
		{"interface", &Package{Interfaces: map[string]reflect.Type{"Public": reflect.TypeFor[interface{ Get() *bytecodePrivateHost }]()}}},
		{"method", &Package{NamedTypes: map[string]reflect.Type{"Public": reflect.TypeFor[bytecodeHostMethodResult]()}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loader.installed["host.test"] = tc.host
			i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
			if err := bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: e.Table()}, td); err != nil {
				t.Fatal(err)
			}
			if got, _, _ := i.record.LookupCache(typ); got != target {
				t.Fatalf("private host type identity lost: %v", got)
			}
			if got, _ := i.record.LookupLocalTypes(target); got != typ {
				t.Fatalf("private host reverse mapping lost: %v", got)
			}
		})
	}
}

type bytecodeHostMethodResult struct{}

func (*bytecodeHostMethodResult) Get() *bytecodePrivateHost { return nil }

func TestBytecodeHostTypeBindingRejectsMismatch(t *testing.T) {
	for _, kind := range []string{"local", "layout", "method"} {
		t.Run(kind, func(t *testing.T) {
			ctx := NewContext(EnableBytecodeDispatch)
			loader := ctx.Loader.(*TypesLoader)
			rt := reflect.TypeFor[bytecodePrivateHost]()
			host := loader.ToType(rt)
			loader.installed["host.test"] = &Package{NamedTypes: map[string]reflect.Type{"Host": rt}}
			e := bc.NewTypeEncoder()
			id := e.Add(host)
			table := e.Table()
			switch kind {
			case "local":
				table.Types[id-1].Scope = id
			case "layout":
				table.Types[table.Types[id-1].Underlying-1].Fields = nil
			case "method":
				table.Types[id-1].Methods = nil
			}
			td, err := bc.NewTypeDecoder(table)
			if err != nil {
				t.Fatal(err)
			}
			i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
			err = bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: table}, td)
			if kind == "local" {
				if err != nil {
					t.Fatal(err)
				}
				typ, _ := td.Type(id)
				if _, ok, _ := i.record.LookupCache(typ); ok {
					t.Fatal("bound local type")
				}
			} else if err == nil {
				t.Fatal("accepted incompatible host type")
			}
		})
	}
}

func TestBytecodeHostTypeEqual(t *testing.T) {
	parse := func(source string) types.Type {
		t.Helper()
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "host.go", "package host;"+source, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := (&types.Config{}).Check("host.test", fs, []*ast.File{f}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return pkg.Scope().Lookup("T").Type()
	}
	for _, tc := range []struct {
		name, a, b string
		want       bool
	}{
		{"recursive", "type T struct{ Next *T }", "type T struct{ Next *T }", true},
		{"basic", "type T = int", "type T = string", false},
		{"named kind", "type T int", "type T = int", false},
		{"underlying", "type T int", "type T string", false},
		{"method signature", "type T int;func(T) M(int){}", "type T int;func(T) M(string){}", false},
		{"method name", "type T int;func(T) M(){}", "type T int;func(T) N(){}", false},
		{"method receiver", "type T int;func(T) M(){}", "type T int;func(*T) M(){}", false},
		{"slice", "type T = []int", "type T = []int", true},
		{"array", "type T = [3]int", "type T = [3]int", true},
		{"array length", "type T = [3]int", "type T = [4]int", false},
		{"map", "type T = map[string]int", "type T = map[string]int", true},
		{"map key", "type T = map[string]int", "type T = map[int]int", false},
		{"channel", "type T = chan int", "type T = chan int", true},
		{"channel direction", "type T = chan int", "type T = <-chan int", false},
		{"struct count", "type T = struct{X int}", "type T = struct{}", false},
		{"field type", "type T = struct{X int}", "type T = struct{X string}", false},
		{"field name", "type T = struct{X int}", "type T = struct{Y int}", false},
		{"field tag", "type T = struct{X int `a`}", "type T = struct{X int `b`}", false},
		{"tuple arity", "type T = func(int)", "type T = func()", false},
		{"tuple type", "type T = func(int)", "type T = func(string)", false},
		{"variadic", "type T = func(...int)", "type T = func([]int)", false},
		{"signature kind", "type T = func()", "type T = int", false},
		{"interface", "type T = interface{M(int)}", "type T = interface{M(int)}", true},
		{"interface count", "type T = interface{M()}", "type T = interface{}", false},
		{"interface name", "type T = interface{M()}", "type T = interface{N()}", false},
		{"interface signature", "type T = interface{M(int)}", "type T = interface{M(string)}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := parse(tc.a), parse(tc.b)
			if got := bytecodeHostTypeEqual(a, b, make(map[[2]types.Type]bool)); got != tc.want {
				t.Fatalf("equal(%s,%s)=%v", a, b, got)
			}
		})
	}
	t.Run("local", func(t *testing.T) {
		pkg := types.NewPackage("host.test", "host")
		a := types.NewNamed(types.NewTypeName(0, pkg, "T", nil), types.Typ[types.Int], nil)
		b := types.NewNamed(types.NewTypeName(0, pkg, "T", nil), types.Typ[types.Int], nil)
		if bytecodeHostTypeEqual(a, b, make(map[[2]types.Type]bool)) {
			t.Fatal("accepted local identity")
		}
	})
	t.Run("receiver presence", func(t *testing.T) {
		a := types.NewSignatureType(types.NewVar(0, nil, "", types.Typ[types.Int]), nil, nil, nil, nil, false)
		b := types.NewSignatureType(nil, nil, nil, nil, nil, false)
		if bytecodeHostTypeEqual(a, b, make(map[[2]types.Type]bool)) {
			t.Fatal("accepted receiver mismatch")
		}
	})
	t.Run("unsupported union", func(t *testing.T) {
		a := types.NewUnion([]*types.Term{types.NewTerm(false, types.Typ[types.Int])})
		b := types.NewUnion([]*types.Term{types.NewTerm(false, types.Typ[types.Int])})
		if bytecodeHostTypeEqual(a, b, make(map[[2]types.Type]bool)) {
			t.Fatal("accepted union")
		}
	})
	t.Run("nil package", func(t *testing.T) {
		makeType := func() types.Type {
			return types.NewNamed(types.NewTypeName(0, nil, "T", nil), types.Typ[types.Int], nil)
		}
		if !bytecodeHostTypeEqual(makeType(), makeType(), make(map[[2]types.Type]bool)) {
			t.Fatal("unequal package-less types")
		}
	})
}

func TestBytecodeHostTypeBindingAmbiguous(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	rt := reflect.TypeFor[bytecodePrivateHost]()
	e := bc.NewTypeEncoder()
	e.Add(loader.ToType(rt))
	other := reflectx.NamedTypeOf(rt.PkgPath(), rt.Name(), reflect.TypeFor[struct{ S string }]())
	loader.installed["host.test"] = &Package{NamedTypes: map[string]reflect.Type{"A": rt, "B": other}}
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
	if err := bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: e.Table()}, td); err == nil || !strings.Contains(err.Error(), "ambiguous host type") {
		t.Fatalf("got %v", err)
	}
}

func TestBytecodeHostTypeBindingInvalidType(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	td, err := bc.NewTypeDecoder(bc.TypeTable{})
	if err != nil {
		t.Fatal(err)
	}
	p := &bc.Program{Types: bc.TypeTable{Types: []bc.TypeNode{{Kind: bc.TypeNamed, Package: "host.test", Name: "Missing"}}}}
	if err := bindBytecodeHostTypes(newRuntimeInterp(ctx.runtimeConfig(nil)), bytecodeHostFromLoader(ctx.Loader), p, td); err == nil || !strings.Contains(err.Error(), "invalid type ID") {
		t.Fatalf("got %v", err)
	}
}

func TestBytecodeGenericHostRoundTrip(t *testing.T) {

	for _, source := range []string{
		`package main;import "log";func Run()int{log.SetFlags(0);log.Print(1);return 42}`,
		`package main;import "sync/atomic";func Run()int{var p atomic.Pointer[string];s:="ok";p.Store(&s);return len(*p.Load())}`,
	} {
		t.Run(source, func(t *testing.T) {
			mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
			i, err := NewContext(mode).LoadInterp("generic.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			data, err := b.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			for _, validate := range []bool{true, false} {
				j, err := NewContext(mode).LoadBytecode(bytes.NewReader(data), validate)
				if err != nil {
					t.Fatal(err)
				}
				defer j.UnsafeRelease()
				if err := j.RunInit(); err != nil {
					t.Fatal(err)
				}
				got, err := j.RunFunc("Run")
				if err != nil {
					t.Fatal(err)
				}
				want := 0
				if strings.Contains(source, "log") {
					want = 42
				} else if strings.Contains(source, "sync/atomic") {
					want = 2
				}
				if got != want {
					t.Fatalf("got %v want %v", got, want)
				}
			}
		})
	}
}

func TestBytecodePrunedPrivateMethod(t *testing.T) {
	build := func(name string, placeholder bool) types.Type {
		pkg := types.NewPackage("host.test", "host")
		obj := types.NewTypeName(0, pkg, "T", nil)
		n := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
		pkg.Scope().Insert(obj)
		arg := types.Type(types.Typ[types.Int])
		if placeholder {
			p := types.NewPackage(tyUnused.PkgPath(), "ixgo")
			arg = types.NewNamed(types.NewTypeName(0, p, "_unused", nil), types.NewStruct(nil, nil), nil)
		}
		sig := types.NewSignatureType(types.NewVar(0, pkg, "", n), nil, nil, types.NewTuple(types.NewVar(0, nil, "", arg)), nil, false)
		n.AddMethod(types.NewFunc(0, pkg, name, sig))
		return n
	}
	for _, name := range []string{"hidden", "Exported"} {
		for _, reverse := range []bool{false, true} {
			a, b := build(name, true), build(name, false)
			if reverse {
				a, b = b, a
			}
			got := bytecodeHostTypeEqual(a, b, make(map[[2]types.Type]bool))
			if got != (name == "hidden") {
				t.Fatalf("%s reverse=%v equal=%v", name, reverse, got)
			}
		}
	}
}

func TestBytecodeHostDirectMappingWins(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	rt := reflect.TypeFor[bytecodePrivateHost]()
	host := loader.ToType(rt)
	loader.installed[rt.PkgPath()] = &Package{NamedTypes: map[string]reflect.Type{rt.Name(): rt}}
	conflict := reflectx.NamedTypeOf(rt.PkgPath(), rt.Name(), reflect.TypeFor[struct{ Bad string }]())
	loader.installed["host.test"] = &Package{NamedTypes: map[string]reflect.Type{"Conflict": conflict}}
	e := bc.NewTypeEncoder()
	id := e.Add(host)
	// An unresolved type forces the fallback graph traversal.
	p := types.NewPackage("absent.test", "absent")
	obj := types.NewTypeName(0, p, "Missing", nil)
	missing := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
	p.Scope().Insert(obj)
	e.Add(missing)
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
	if err := bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: e.Table()}, td); err != nil {
		t.Fatal(err)
	}
	typ, _ := td.Type(id)
	if got, _, _ := i.record.LookupCache(typ); got != rt {
		t.Fatal("direct mapping overwritten")
	}
}

func TestBytecodeUncachedHostMetadata(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	rt := reflect.TypeFor[bytecodePrivateHost]()
	e := bc.NewTypeEncoder()
	id := e.Add(loader.ToType(rt))
	loader.rcache.Delete(rt)
	loader.installed["host.test"] = &Package{Vars: map[string]reflect.Value{"V": reflect.ValueOf(new(bytecodePrivateHost))}}
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
	if err := bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: e.Table()}, td); err != nil {
		t.Fatal(err)
	}
	typ, _ := td.Type(id)
	if got, _, _ := i.record.LookupCache(typ); got != rt {
		t.Fatal("uncached host not bound")
	}
}

func TestBytecodeLocalGenericRoundTrip(t *testing.T) {
	for index, source := range []string{
		`package main;type Box[T any] struct{v T};func Run()int{type L int;return int(Box[L]{1}.v)}`,
		`package main;type Box[T any] struct{v T};func f()int{type L int;return int(Box[L]{1}.v)};func g()string{type L string;return string(Box[L]{"ok"}.v)};func Run()int{_,_=f(),g();return 42}`,
		`package main;type Box[T any] struct{v T};func F[T any]()any{type L struct{x T};return Box[L]{}};func Run()int{_=F[int]();return 42}`,
	} {
		t.Run(source, func(t *testing.T) {
			mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
			i, err := NewContext(mode).LoadInterp("local_generic.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			b, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			data, err := b.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			j, err := NewContext(mode).LoadBytecode(bytes.NewReader(data), true)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			if err = j.RunInit(); err != nil {
				t.Fatal(err)
			}
			got, err := j.RunFunc("Run")
			if err != nil {
				t.Fatal(err)
			}
			want := 42
			if index == 0 {
				want = 1
			}
			if got != want {
				t.Fatalf("got %v want %v", got, want)
			}
		})
	}
}

func TestBytecodeNestedTypeParameterized(t *testing.T) {
	const source = `// run

// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This test case stress tests a number of subtle cases involving
// nested type-parameterized declarations. At a high-level, it
// declares a generic function that contains a generic type
// declaration:
//
//	func F[A intish]() {
//		type T[B intish] struct{}
//
//		// store reflect.Type tuple (A, B, F[A].T[B]) in tests
//	}
//
// It then instantiates this function with a variety of type arguments
// for A and B. Particularly tricky things like shadowed types.
//
// From this data it tests two things:
//
// 1. Given tuples (A, B, F[A].T[B]) and (A', B', F[A'].T[B']),
//    F[A].T[B] should be identical to F[A'].T[B'] iff (A, B) is
//    identical to (A', B').
//
// 2. A few of the instantiations are constructed to be identical, and
//    it tests that exactly these pairs are duplicated (by golden
//    output comparison to nested.out).
//
// In both cases, we're effectively using the compiler's existing
// runtime.Type handling (which is well tested) of type identity of A
// and B as a way to help bootstrap testing and validate its new
// runtime.Type handling of F[A].T[B].
//
// This isn't perfect, but it smoked out a handful of issues in
// gotypes2 and unified IR.

package main

import (
	"fmt"
	"reflect"
)

type test struct {
	TArgs    [2]reflect.Type
	Instance reflect.Type
}

var tests []test

type intish interface{ ~int }

type Int int
type GlobalInt = Int // allow access to global Int, even when shadowed

func F[A intish]() {
	add := func(B, T interface{}) {
		tests = append(tests, test{
			TArgs: [2]reflect.Type{
				reflect.TypeOf(A(0)),
				reflect.TypeOf(B),
			},
			Instance: reflect.TypeOf(T),
		})
	}

	type Int int

	type T[B intish] struct{}

	add(int(0), T[int]{})
	add(Int(0), T[Int]{})
	add(GlobalInt(0), T[GlobalInt]{})
	add(A(0), T[A]{}) // NOTE: intentionally dups with int and GlobalInt

	type U[_ any] int
	type V U[int]
	type W V

	add(U[int](0), T[U[int]]{})
	add(U[Int](0), T[U[Int]]{})
	add(U[GlobalInt](0), T[U[GlobalInt]]{})
	add(U[A](0), T[U[A]]{}) // NOTE: intentionally dups with U[int] and U[GlobalInt]
	add(V(0), T[V]{})
	add(W(0), T[W]{})
}

func main() {
	type Int int

	F[int]()
	F[Int]()
	F[GlobalInt]()

	type U[_ any] int
	type V U[int]
	type W V

	F[U[int]]()
	F[U[Int]]()
	F[U[GlobalInt]]()
	F[V]()
	F[W]()

	type X[A any] U[X[A]]

	F[X[int]]()
	F[X[Int]]()
	F[X[GlobalInt]]()

	for j, tj := range tests {
		for i, ti := range tests[:j+1] {
			if (ti.TArgs == tj.TArgs) != (ti.Instance == tj.Instance) {
				fmt.Printf("FAIL: %d,%d: %s, but %s\n", i, j, eq(ti.TArgs, tj.TArgs), eq(ti.Instance, tj.Instance))
			}

			// The test is constructed so we should see a few identical types.
			// See "NOTE" comments above.
			if i != j && ti.Instance == tj.Instance {
				fmt.Printf("%d,%d: %v\n", i, j, ti.Instance)
			}
		}
	}
}

func eq(a, b interface{}) string {
	op := "=="
	if a != b {
		op = "!="
	}
	return fmt.Sprintf("%v %s %v", a, op, b)
}
`
	const want = `0,3: main.T[int;int]
4,7: main.T[int;main.U[int;int]·3]
22,23: main.T[main.Int;main.Int]
26,27: main.T[main.Int;main.U[main.Int;main.Int]·3]
`
	mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
	var output bytes.Buffer
	newContext := func() *Context {
		ctx := NewContext(mode)
		ctx.RegisterExternal("fmt.Printf", func(format string, args ...interface{}) (int, error) { return fmt.Fprintf(&output, format, args...) })
		return ctx
	}
	i, err := newContext().LoadInterp("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, i *Interp) {
		t.Helper()
		output.Reset()
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		if _, err := i.RunMain(); err != nil {
			t.Fatal(err)
		}
		if got := output.String(); got != want {
			t.Fatalf("output mismatch:\ngot:\n%swant:\n%s", got, want)
		}
	}
	t.Run("source", func(t *testing.T) { check(t, i) })
	for _, validate := range []bool{true, false} {
		t.Run(fmt.Sprintf("validate=%v", validate), func(t *testing.T) {
			j, err := newContext().LoadBytecode(bytes.NewReader(data), validate)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			check(t, j)
		})
	}
}

type bytecodePrivateMethodResult struct{}

func (*bytecodePrivateMethodResult) hidden() *bytecodePrivateHost { return nil }

func TestBytecodeHostPrivateMethodSignature(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	loader := ctx.Loader.(*TypesLoader)
	root, target := reflect.TypeFor[bytecodePrivateMethodResult](), reflect.TypeFor[bytecodePrivateHost]()
	// A real interface call retains the private method signature at link time.
	if got := bytecodeCallPrivateMethod(new(bytecodePrivateMethodResult)); got != nil {
		t.Fatal(got)
	}

	loader.installed["host.test"] = &Package{NamedTypes: map[string]reflect.Type{"Root": root}}
	e := bc.NewTypeEncoder()
	id := e.Add(loader.ToType(target))
	td, err := bc.NewTypeDecoder(e.Table())
	if err != nil {
		t.Fatal(err)
	}
	i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
	if err := bindBytecodeHostTypes(i, bytecodeHostFromLoader(ctx.Loader), &bc.Program{Packages: []bc.Package{{Path: "host.test", Host: true}}, Types: e.Table()}, td); err != nil {
		t.Fatal(err)
	}
	typ, _ := td.Type(id)
	if got, _, _ := i.record.LookupCache(typ); got != target {
		t.Fatal("private method result not bound")
	}
}

//go:noinline
func bytecodeCallPrivateMethod(v interface{ hidden() *bytecodePrivateHost }) *bytecodePrivateHost {
	return v.hidden()
}

func TestBytecodeRuntimeConstraintCache(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch)
	i := &Interp{config: &InterpConfig{}, record: NewTypesRecord(reflectx.NewContext(), nil, ctx.Loader, nil, nil, false)}
	constraint := types.NewInterfaceType(nil, []types.Type{types.NewUnion([]*types.Term{types.NewTerm(true, types.Typ[types.Int])})}).Complete()
	rt := reflect.TypeFor[any]()
	i.record.BindType(constraint, rt)
	e := &bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	id := e.reflectType(rt)
	if e.types.Err() != nil {
		t.Fatal(e.types.Err())
	}
	td, err := bc.NewTypeDecoder(e.types.Table())
	if err != nil {
		t.Fatal(err)
	}
	typ, err := td.Type(id)
	if err != nil {
		t.Fatal(err)
	}
	if !types.Identical(typ, types.NewInterfaceType(nil, nil).Complete()) {
		t.Fatalf("got %v", typ)
	}
}

//go:noinline
func bytecodeCapturedHostFunc(n int) func() int {
	return func() int { return n }
}

//go:noinline
func bytecodeCapturedDirectAdapter(n int) DirectCallAdapter {
	return func(ctx DirectCallContext) { ctx.SetResult(n) }
}

var bytecodeHostRegistrationID atomic.Uint64

func TestBytecodeHostBindingProvenance(t *testing.T) {
	path := fmt.Sprintf("ixgo.test/bytecode.binding/%d", bytecodeHostRegistrationID.Add(1))
	source := fmt.Sprintf(`package main
import %q
func viaValue(f func() int) int { return f() }
func Run() int { return 10*binding.A() + viaValue(binding.B) + binding.B() }
func Global() int { p := &binding.G; return binding.G + viaGlobal(p) }
func viaGlobal(p *int) int { return *p }
`, path)
	a, b := bytecodeCapturedHostFunc(1), bytecodeCapturedHostFunc(2)
	if reflect.ValueOf(a).Pointer() != reflect.ValueOf(b).Pointer() {
		t.Fatal("test requires a shared closure entry point")
	}
	register := func(a, b func() int, g *int) {
		RegisterPackage(&Package{Path: path, Name: "binding", Funcs: map[string]reflect.Value{
			"A": reflect.ValueOf(a), "B": reflect.ValueOf(b),
		}, Vars: map[string]reflect.Value{"G": reflect.ValueOf(g)}})
	}
	t.Cleanup(func() {
		hostBindings.packages.Delete(path)
		hostBindings.selectors.Delete(path)
		hostBindings.indexed.Delete(path)
		hostBindings.adapters.Delete(path + ".A")
		hostBindings.adapters.Delete(path + ".B")
	})
	for _, direct := range []bool{false, true} {
		name := "reflected"
		if direct {
			name = "direct"
		}
		t.Run(name, func(t *testing.T) {
			host, override := 10, 42
			register(a, b, &host)
			if direct {
				RegisterDirectCalls(path, map[string]DirectCallAdapter{"A": bytecodeCapturedDirectAdapter(1), "B": bytecodeCapturedDirectAdapter(2)})
			}
			newContext := func() *Context {
				ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
				ctx.RegisterExternal(path+".G", &override)
				return ctx
			}
			check := func(i *Interp, wantCall, wantGlobal int) {
				t.Helper()
				if err := i.RunInit(); err != nil {
					t.Fatal(err)
				}
				for _, check := range []struct {
					name string
					want int
				}{{"Run", wantCall}, {"Global", wantGlobal}} {
					if got, err := i.RunFunc(check.name); err != nil || got != check.want {
						t.Fatalf("%s() = %v, %v; want %d", check.name, got, err, check.want)
					}
				}
			}
			i, err := newContext().LoadInterp("binding.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			check(i, 14, 20)
			artifact, err := ExportBytecode(i)
			if err != nil {
				t.Fatal(err)
			}
			wire, err := artifact.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			host = 31
			register(bytecodeCapturedHostFunc(3), bytecodeCapturedHostFunc(5), &host)
			if direct {
				RegisterDirectCalls(path, map[string]DirectCallAdapter{"A": bytecodeCapturedDirectAdapter(3), "B": bytecodeCapturedDirectAdapter(5)})
			}
			for _, validate := range []bool{true, false} {
				j, err := newContext().LoadBytecode(bytes.NewReader(wire), validate)
				if err != nil {
					t.Fatalf("validate=%v: %v", validate, err)
				}
				defer j.UnsafeRelease()
				check(j, 40, 62)
			}
		})
	}
}

func TestBytecodeZeroSizeGlobals(t *testing.T) {
	const source = `package main
 type Empty struct{}
 var A Empty
 var B [0]int
 var C Empty
 func Run() (*Empty, *[0]int, *Empty) { return &A, &B, &C }
`
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("zero_globals.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	artifact, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range artifact.program.Globals {
		if (g.Name == "main.A" || g.Name == "main.B" || g.Name == "main.C") && g.Alias != "" {
			t.Fatalf("independent global %s aliases %s", g.Name, g.Alias)
		}
	}
	wire, err := artifact.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, validate := range []bool{true, false} {
		j, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), validate)
		if err != nil {
			t.Fatalf("validate=%v: %v", validate, err)
		}
		defer j.UnsafeRelease()
		if err := j.RunInit(); err != nil {
			t.Fatal(err)
		}
		got, err := j.RunFunc("Run")
		if err != nil {
			t.Fatal(err)
		}
		for n, name := range []string{"A", "B", "C"} {
			want, ok := j.GetSymbol(name)
			if !ok || got.(Tuple)[n] != want {
				t.Fatalf("Run result %d = %T, want %s (%T)", n, got.(Tuple)[n], name, want)
			}
		}
	}
}

// Host linking can differ from the process-wide package registration.
type bytecodeHostBindingLoader struct {
	Loader
	path   string
	host   *Package
	sealed bool
}

func (l *bytecodeHostBindingLoader) Installed(path string) (*Package, bool) {
	if l.sealed {
		panic("export called Loader.Installed")
	}
	if l.host != nil && path == l.path {
		return l.host, true
	}
	return l.Loader.Installed(path)
}

func (l *bytecodeHostBindingLoader) Packages() []*types.Package {
	if l.sealed {
		panic("export called Loader.Packages")
	}
	return l.Loader.Packages()
}

func TestBytecodeHostLinkname(t *testing.T) {
	path := fmt.Sprintf("ixgo.test/linkhost/%d", bytecodeHostRegistrationID.Add(1))
	source := fmt.Sprintf(`package main
import (
 _ "unsafe"
 %[1]q
)
//go:linkname g %[1]s.G
var g int
//go:linkname a %[1]s.A
func a() int
func Run() (int, int, int, int) { return g, linkhost.G, a(), linkhost.A() }
`, path)
	host, runnerHost := 10, 30
	RegisterPackage(&Package{Path: path, Name: "linkhost", Funcs: map[string]reflect.Value{
		"A": reflect.ValueOf(bytecodeCapturedHostFunc(1)),
	}, Vars: map[string]reflect.Value{"G": reflect.ValueOf(&host)}})
	mode := DisableMemo | EnableBytecodeDispatch
	newContext := func(global *int, capture int) *Context {
		ctx := NewContext(mode)
		ctx.RegisterExternal(path+".G", global)
		ctx.RegisterExternal(path+".A", bytecodeCapturedHostFunc(capture))
		return ctx
	}
	check := func(i *Interp, want Tuple) {
		t.Helper()
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		if got, err := i.RunFunc("Run"); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Run = %v, %v; want %v", got, err, want)
		}
	}
	first, second := 20, 40
	sourceCtx := newContext(&first, 2)
	sourceLoader := &bytecodeHostBindingLoader{Loader: sourceCtx.Loader}
	sourceCtx.Loader = sourceLoader
	i, err := sourceCtx.LoadInterp("link.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	check(i, Tuple{20, 10, 2, 2})
	sourceLoader.sealed = true
	sourceCtx.RegisterExternal(path+".G", nil)
	sourceCtx.RegisterExternal(path+".A", nil)
	sourceCtx.RegisterExternal("main.a", nil)
	artifact, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := artifact.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := ReadBytecode(bytes.NewReader(wire), true)
	if err != nil {
		t.Fatal(err)
	}
	loadCtx := NewContext(0)
	runnerLoader := &bytecodeHostBindingLoader{Loader: NewTypesLoader(loadCtx, mode), path: path, host: &Package{
		Vars:  map[string]reflect.Value{"G": reflect.ValueOf(&runnerHost)},
		Funcs: map[string]reflect.Value{"A": reflect.ValueOf(bytecodeCapturedHostFunc(8))},
	}}
	loadCtx.Loader = runnerLoader
	var externals sync.Map
	externals.Store(path+".G", reflect.ValueOf(&second))

	j, err := loadCtx.LinkBytecode(decoded, &BytecodeLoadOptions{Config: &InterpConfig{Mode: mode}, Externals: &externals})
	if err != nil {
		t.Fatal(err)
	}
	defer j.UnsafeRelease()
	if j.record.Lookup != runnerLoader {
		t.Fatal("loaded type record did not retain the runner loader")
	}
	check(j, Tuple{40, 30, 8, 8})
}

func TestBytecodeExternalFunctionPackageFallback(t *testing.T) {
	const path = "ixgo.test/external_fallback"
	ctx := NewContext(0)
	ctx.Loader = &bytecodeHostBindingLoader{Loader: ctx.Loader, path: path, host: &Package{
		Funcs: map[string]reflect.Value{"F": reflect.ValueOf(bytecodeCapturedHostFunc(42))},
	}}
	i := newRuntimeInterp(ctx.runtimeConfig(nil))
	i.record = NewTypesRecord(newRuntimeReflectContext(i.config.Mode), nil, ctx.Loader, nil, nil, false)
	e := bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	id := e.reflectType(reflect.TypeFor[func() int]())
	if id == 0 || e.err != nil || e.types.Err() != nil {
		t.Fatalf("encode function type: id=%d, encoder=%v, type table=%v", id, e.err, e.types.Err())
	}
	td, err := bc.NewTypeDecoder(e.types.Table())
	if err != nil {
		t.Fatal(err)
	}
	// With no external symbol descriptor, decode resolves the qualified name.
	d := bytecodeDecoder{interp: i, host: bytecodeHostFromLoader(ctx.Loader), types: td, externalsCache: make(map[string]reflect.Value)}
	v := d.value(bc.Value{Kind: bc.ValueExternal, Type: id, Text: path + ".F"})
	f, ok := v.(func() int)
	if d.err != nil || !ok {
		t.Fatalf("decoded external = %T, %v; want func() int", v, d.err)
	}
	if got := f(); got != 42 {
		t.Fatalf("F() = %d; want 42", got)
	}
}

func TestBytecodeExternalValueFallback(t *testing.T) {
	const override, registered = "ixgo.test/override.F", "ixgo.test/registered.F"
	a, b, missing := bytecodeCapturedHostFunc(1), bytecodeCapturedHostFunc(2), bytecodeCapturedHostFunc(3)
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	ctx.RegisterExternal(override, a)
	RegisterExternal(registered, b)
	t.Cleanup(func() { RegisterExternal(registered, nil) })
	i, err := ctx.LoadInterp("external_value.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	e := bytecodeEncoder{interp: i, types: bc.NewTypeEncoder()}
	for _, tc := range []struct {
		f    func() int
		name string
	}{{a, override}, {b, registered}, {a, override}} {
		if got := e.value(tc.f); got.Kind != bc.ValueExternal || got.Text != tc.name || e.err != nil {
			t.Fatalf("got %#v (%v), want %s", got, e.err, tc.name)
		}
	}
	if e.value(missing).Text != "" || e.err == nil {
		t.Fatal("accepted an unregistered closure with a shared entry point")
	}
}

func TestBytecodePanicParent(t *testing.T) {
	const src = `package main
//line original.go:100
func Run(n int, host func()) {
	if n == 2 { host(); return }
	func() {
		if n == 0 { panic("boom") }
		a := []int{1}
		_ = a[n]
	}()
}
`
	const mode = DisableMemo | EnableBytecodeDispatch
	pkg, source, err := loadTestSource(NewContext(mode), "panic_parent.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer source.UnsafeRelease()
	run := pkg.Func("Run")
	closure := run.AnonFuncs[0]
	artifact, err := ExportBytecode(source)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := artifact.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	legacy := *artifact
	legacy.program.Functions = append([]bc.Function(nil), artifact.program.Functions...)
	for j := range legacy.program.Functions {
		legacy.program.Functions[j].EntryPos = token.NoPos
	}
	legacyWire, err := legacy.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mode   Mode
		wire   []byte
		legacy bool
	}{
		{"stack", DisableMemo, nil, false},
		{"instruction", DisableMemo | EnableInstructionExecution, nil, false},
		{"dispatch", mode, nil, false},
		{"loaded", mode, wire, false},
		{"legacy", mode, legacyWire, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(tc.mode)
			type diagnostic struct {
				fn   FunctionInfo
				name string
				pos  token.Position
			}
			var reports []diagnostic
			ctx.SetPanic(func(info *PanicInfo) {
				reports = append(reports, diagnostic{info.Parent(), info.FunctionName(), info.Position()})
			})
			var i *Interp
			var err error
			if tc.wire != nil {
				i, err = ctx.LoadBytecode(bytes.NewReader(tc.wire), true)
			} else {
				i, err = ctx.LoadInterp("panic_parent.go", src)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n, want := range []*ssa.Function{closure, closure, run} {
				reports = nil
				if _, err := i.RunFunc("Run", n, func() { panic("host failure") }); err == nil || len(reports) == 0 {
					t.Fatalf("Run(%d): err=%v, reports=%v", n, err, reports)
				}
				got := reports[0]
				if _, ok := got.fn.(functionInfo); !ok {
					t.Fatalf("Run(%d): Parent() type = %T, want executable function metadata", n, got.fn)
				}
				if got.fn.Name() != want.Name() || got.fn.String() != want.String() || got.name != want.String() || !types.Identical(got.fn.Type(), want.Type()) {
					t.Fatalf("Run(%d): parent=%v, name=%q, want %v", n, got.fn, got.name, want)
				}
				if tc.legacy {
					if got.fn.Pos() != token.NoPos {
						t.Fatalf("legacy parent position = %d, want NoPos", got.fn.Pos())
					}
				} else {
					if got.fn.Pos() != want.Pos() {
						t.Fatalf("Run(%d): parent position = %d, want %d", n, got.fn.Pos(), want.Pos())
					}
					decl := i.sourceFileSet().Position(got.fn.Pos())
					if decl.Filename != "original.go" || decl != want.Prog.Fset.Position(want.Pos()) || n < 2 && decl.Line >= got.pos.Line {
						t.Fatalf("Run(%d): declaration at %v, panic at %v", n, decl, got.pos)
					}
				}
			}
		})
	}
	if (*PanicInfo)(nil).Parent() != nil || (&PanicInfo{}).Parent() != nil {
		t.Fatal("expected no parent without a diagnostic function")
	}
}

func TestBytecodeFuncKeyIdentity(t *testing.T) {
	f := bytecodeCapturedHostFunc(1)
	if key, ok := bytecodeFuncKey(reflect.ValueOf(f)); !ok || key.pointer == nil {
		t.Fatal("expected a key for an interfaceable function")
	}
	if key, ok := bytecodeFuncKey(reflect.ValueOf(1)); ok || key != (bytecodeFunctionKey{}) {
		t.Fatalf("unexpected key for non-function: %#v, %v", key, ok)
	}
}

func TestBytecodeFuncKeyCanInterface(t *testing.T) {
	f := bytecodeCapturedHostFunc(1)
	private := reflect.ValueOf(struct{ fn func() int }{f}).Field(0)
	for _, v := range []reflect.Value{private, {}, reflect.ValueOf(1)} {
		if key, ok := bytecodeFuncKey(v); ok || key != (bytecodeFunctionKey{}) {
			t.Fatalf("unexpected function key for %v: %v", v.Kind(), key)
		}
	}
	if key, ok := bytecodeFuncKey(reflect.ValueOf(f)); !ok || key.pointer == nil {
		t.Fatal("expected a key for an interfaceable function")
	}
	var e bytecodeEncoder
	if symbol := e.externalFunction(private); symbol != "" || e.err == nil {
		t.Fatalf("externalFunction returned %q, %v; want an error", symbol, e.err)
	}
}

func TestBytecodeInvalidEntryPos(t *testing.T) {
	const mode = DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("entry_pos.go", `package main; func Run() {}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	artifact, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	var fn *bc.Function
	for n := range artifact.program.Functions {
		if artifact.program.Functions[n].Member == "Run" {
			fn = &artifact.program.Functions[n]
			break
		}
	}
	if fn == nil || !fn.EntryPos.IsValid() {
		t.Fatal("missing declaration position for Run")
	}
	outside := token.Pos(i.sourceFileSet().Base())
	for _, pos := range []token.Pos{-1, outside} {
		fn.EntryPos = pos
		wire, err := artifact.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		for _, validate := range []bool{true, false} {
			t.Run(fmt.Sprintf("pos=%d/validate=%t", pos, validate), func(t *testing.T) {
				loaded, err := NewContext(mode).LoadBytecode(bytes.NewReader(wire), validate)
				if loaded != nil {
					loaded.UnsafeRelease()
				}
				want := fmt.Sprintf("ixgo bytecode: invalid function position %q", fn.Name)
				if err == nil || err.Error() != want {
					t.Fatalf("LoadBytecode error = %v, want %q", err, want)
				}
			})
		}
	}
}

func TestBytecodeFuncKeyIdentityFailure(t *testing.T) {
	f := bytecodeCapturedHostFunc(1)
	cases := []reflect.Value{
		reflect.ValueOf(func() {}),
		reflect.ValueOf(f),
	}
	for _, v := range cases {
		if key, ok := bytecodeFuncKey(v); !ok || key.typ != v.Type() {
			t.Fatalf("bytecodeFuncKey(%v) = %#v, %v", v.Type(), key, ok)
		}
	}
}

func TestBytecodeExportRequiresDispatchAtCompileTime(t *testing.T) {
	ctx := NewContext(0)
	i, err := ctx.LoadInterp("export_mode.go", `package main; func Run() int { return 42 }`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	ctx.Mode |= EnableBytecodeDispatch
	if b, err := ExportBytecode(i); b != nil || err == nil || !strings.Contains(err.Error(), "requires EnableBytecodeDispatch") {
		t.Fatalf("ExportBytecode after changing Mode: %v, %v", b, err)
	}
}

func TestBytecodeDispatchDefersGCRows(t *testing.T) {
	ctx := NewContext(EnableBytecodeDispatch | ExperimentalSupportGC)
	i, err := ctx.LoadInterp("export_gc_lazy.go", `package main; func Run(p *int) int { return *p }`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "Run")
	if i.gcEnabled || p.gcPlan == nil || len(p.gcReady) != len(p.Code) || len(p.gcReady) == 0 {
		t.Fatal("dispatch did not retain a lazy GC plan")
	}
	assertLazy := func() {
		t.Helper()
		for pc := range p.gcReady {
			if p.gcReady[pc].Load() {
				t.Fatalf("GC row %d materialized before GC was enabled", pc)
			}
		}
	}
	assertLazy()
	n := 42
	if got, err := i.RunFunc("Run", &n); err != nil || got != n {
		t.Fatalf("Run = %v, %v", got, err)
	}
	if b, err := ExportBytecode(i); err != nil || b.program.GC {
		t.Fatalf("GC-disabled export failed or emitted GC metadata: %v", err)
	}
	assertLazy()
	// Enable GC export so it materializes the previously lazy liveness data.
	i.gcEnabled = true
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	j, err := NewContext(EnableBytecodeDispatch|ExperimentalSupportGC).LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer j.UnsafeRelease()
	q := testMainFunc(j, "Run")
	if !j.gcEnabled || len(q.gcRegs) != len(p.Code) {
		t.Fatal("export lost late-enabled GC rows")
	}
	for pc := range p.Code {
		if !reflect.DeepEqual(q.gcRegsForPC(pc), p.gcRegsForPC(pc)) {
			t.Fatalf("GC row %d differs after load", pc)
		}
	}
}

func TestBytecodeExportSourceCompileState(t *testing.T) {
	const src = `package main; func Run() int { return 42 }`
	for _, tc := range []struct{ name, path, source, want string }{
		{"failed", "main", src + `; func Missing()`, "requires successful compilation"},
		{"empty path", "", src, "missing main package path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(EnableBytecodeDispatch)
			file, err := ctx.ParseFile("main.go", tc.source)
			if err != nil {
				t.Fatal(err)
			}
			pkg, err := ctx.LoadAstFile(tc.path, file)
			if err != nil {
				t.Fatal(err)
			}
			i, err := ctx.NewInterp(pkg)
			if i == nil || (err != nil) != (tc.name == "failed") {
				t.Fatalf("NewInterp: %v, %v", i != nil, err)
			}
			defer i.UnsafeRelease()
			if b, err := ExportBytecode(i); b != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ExportBytecode: %v, %v", b, err)
			}
		})
	}
	ctx := NewContext(EnableBytecodeDispatch)
	pkg, err := ctx.LoadFile("recompile.go", src)
	if err != nil {
		t.Fatal(err)
	}
	i, err := ctx.NewInterp(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	ctx.Mode &^= EnableBytecodeDispatch
	if err := NewCompiler(ctx, pkg).CompileInto(i, nil); err != nil {
		t.Fatal(err)
	}
	if b, err := ExportBytecode(i); b == nil || err != nil {
		t.Fatalf("ExportBytecode after recompilation: %v", err)
	}

	snapCtx := NewContext(EnableBytecodeDispatch | EnableCachedReg)
	i, err = snapCtx.LoadInterp("mode_snapshot.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	if got := Mode(b.program.Mode); got != EnableCachedReg {
		t.Fatalf("exported structural mode = %#x; want %#x", got, EnableCachedReg)
	}
	loadCtx := NewContext(0)
	loaded, err := loadCtx.LinkBytecode(b, &BytecodeLoadOptions{Config: &InterpConfig{Mode: EnableBytecodeDispatch | EnableCachedReg}})
	if err != nil {
		t.Fatal(err)
	}
	defer loaded.UnsafeRelease()
	loadCtx.Mode &^= EnableBytecodeDispatch | EnableCachedReg
	if got, err := loaded.RunFunc("Run"); err != nil || got != 42 {
		t.Fatalf("loaded Run = %v, %v", got, err)
	}
	if _, err := NewContext(EnableBytecodeDispatch).LinkBytecode(b, nil); err == nil || !strings.Contains(err.Error(), "incompatible execution mode") {
		t.Fatalf("Load with incompatible mode: %v", err)
	}
	snapCtx.Mode &^= EnableCachedReg
	if exported, err := ExportBytecode(i); err != nil || exported == nil || Mode(exported.program.Mode) != EnableCachedReg {
		t.Fatalf("ExportBytecode after mode mutation: %v", err)
	}
}

func TestSingleResultSpecializationBackends(t *testing.T) {
	const src = `package main
func inc(n int) int { return n+1 }
func pair(n int) (int,int) { return n,n+1 }
func Run(n int) int { a,b := pair(n); return inc(a)+inc(b) }
`
	for _, tc := range []struct {
		name   string
		mode   Mode
		reload bool
	}{
		{"stack", 0, false}, {"instruction", EnableInstructionExecution, false},
		{"dispatch", EnableBytecodeDispatch, false}, {"loaded", EnableBytecodeDispatch, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mode := tc.mode | DisableMemo | SupportMultipleInterp
			i, err := NewContext(mode).LoadInterp("one_arg.go", src)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if tc.reload {
				b, err := ExportBytecode(i)
				if err != nil {
					t.Fatal(err)
				}
				i, err = NewContext(mode).LinkBytecode(b, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
			}
			fn := testMainFunc(i, "inc")
			atomic.StoreInt32(&fn.cached, 1)
			caller := &frame{pfn: &function{}, stack: []value{20, nil, nil}}
			caller.pfn.childFrameReg = 2
			var run func(*frame)
			switch tc.mode {
			case EnableBytecodeDispatch:
				p := &dispatchRuntimeCall{interp: i, body: fn, args: []register{0}, result: 1}
				bindDispatchRuntimeBody(p)
				if !p.oneArg {
					t.Fatal("dispatch did not bind the single-result shape")
				}
				run = func(fr *frame) { executeDispatchRuntimeCall(fr, p) }
			case EnableInstructionExecution:
				run = makeBodyCallInstruction(i, fn, 1, []register{0}, nil)
			default:
				run = makeCallSpecializerInstr(i, fn, []register{0}, nil, 1)
			}
			run(caller)
			spare, ok := caller.stack[2].(*frame)
			if !ok || spare.caller != nil || caller.callee != nil || caller.stack[1] != 21 {
				t.Fatal("call failed to cache a detached child or copy its result")
			}
			caller.stack[0] = 30
			run(caller)
			if caller.stack[2] != spare || caller.stack[1] != 31 {
				t.Fatal("call failed to reuse its child or update its result")
			}
			if got, err := i.RunFunc("Run", 20); got != 43 || err != nil {
				t.Fatalf("Run = %v, %v", got, err)
			}
		})
	}
}

func TestBytecodeFindMethodAfterRoundTrip(t *testing.T) {
	const mode = DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
	i, err := NewContext(mode).LoadInterp("find_method.go", `package main
 type T int
 func (t T) Add(n int) int { return int(t) + n }
 func (t *T) Inc(n int) int { *t += T(n); return int(*t) }
 type Wrapped struct{ T }
 `)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := ExportBytecode(i)
	if err != nil {
		t.Fatal(err)
	}
	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := NewContext(mode).LoadBytecode(bytes.NewReader(data), true)
	if err != nil {
		t.Fatal(err)
	}
	defer loaded.UnsafeRelease()

	for _, target := range []struct {
		name     string
		interp   *Interp
		packages []*types.Package
	}{
		{"source", i, []*types.Package{i.mainTypes}},
		{"bytecode", loaded, []*types.Package{loaded.mainTypes, i.mainTypes}},
	} {
		for _, tc := range []struct {
			typ, method string
			pointer     bool
		}{
			{"T", "Add", false}, {"T", "Add", true}, {"T", "Inc", true},
			{"Wrapped", "Add", false}, {"Wrapped", "Inc", true},
		} {
			t.Run(fmt.Sprintf("%s/%s/%s/pointer=%t", target.name, tc.typ, tc.method, tc.pointer), func(t *testing.T) {
				rt, ok := target.interp.GetSymbol(tc.typ)
				if !ok {
					t.Fatal("missing receiver type")
				}
				for _, pkg := range target.packages {
					v := reflect.New(rt.(reflect.Type)).Elem()
					if tc.typ == "Wrapped" {
						v.Field(0).SetInt(40)
					} else {
						v.SetInt(40)
					}
					recv := pkg.Scope().Lookup(tc.typ).Type()
					if tc.pointer {
						v = v.Addr()
						recv = types.NewPointer(recv)
					}
					sel := types.NewMethodSet(recv).Lookup(pkg, tc.method)
					if sel == nil {
						t.Fatal("missing method selection")
					}
					// The descriptor carries the selection receiver, including for promotion.
					method := types.NewFunc(token.NoPos, pkg, tc.method, sel.Type().(*types.Signature))
					mtyp := reflect.FuncOf([]reflect.Type{v.Type(), reflect.TypeFor[int]()}, []reflect.Type{reflect.TypeFor[int]()}, false)
					if got := target.interp.FindMethod(mtyp, method)([]reflect.Value{v, reflect.ValueOf(2)})[0].Int(); got != 42 {
						t.Fatalf("FindMethod(%s) = %d, want 42", method, got)
					}
				}
			})
		}
	}
}

func TestBytecodeExportUsesConfigTracing(t *testing.T) {
	const mode = EnableBytecodeDispatch | SupportMultipleInterp
	for _, tc := range []struct {
		name            string
		context, config Mode
	}{
		{"enable", 0, EnableTracing},
		{"disable", EnableTracing, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(mode | tc.context)
			pkg, err := ctx.LoadFile("trace_export.go", "package main; func Run() int { return 42 }")
			if err != nil {
				t.Fatal(err)
			}
			i, err := NewCompiler(ctx, pkg).NewInterpWithConfig(InterpConfig{Mode: mode | tc.config})
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			artifact, err := ExportBytecode(i)
			if tc.config&EnableTracing != 0 {
				if err == nil || !strings.Contains(err.Error(), "tracing, eval and execution hooks require source compilation") {
					t.Fatalf("ExportBytecode = %v; want tracing restriction", err)
				}
				return
			}
			if err != nil || artifact == nil {
				t.Fatalf("ExportBytecode failed: %v", err)
			}
		})
	}
}

func TestBytecodeCompileIntoReplacesSnapshotAndBindings(t *testing.T) {
	const mode = EnableBytecodeDispatch | SupportMultipleInterp
	ctx := NewContext(mode)
	original, err := ctx.LoadInterp("original.go", `package main
func Run() int { return 42 }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer original.UnsafeRelease()
	b, err := ExportBytecode(original)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := ctx.LinkBytecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer loaded.UnsafeRelease()
	if !loaded.hasLoadedBytecode() {
		t.Fatal("methodless program was not marked as linked")
	}
	replacement, err := ctx.LoadFile("replacement.go", `package main
func Run() int { return 7 }
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewCompiler(ctx, replacement).CompileInto(loaded, nil); err != nil {
		t.Fatal(err)
	}
	if loaded.hasLoadedBytecode() {
		t.Fatal("source compilation left the linked method index installed")
	}
	exported, err := ExportBytecode(loaded)
	if err != nil {
		t.Fatal(err)
	}
	relinked, err := ctx.LinkBytecode(exported, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer relinked.UnsafeRelease()
	if got, err := relinked.RunFunc("Run"); got != 7 || err != nil {
		t.Fatalf("relinked Run = %v, %v; want 7", got, err)
	}
}

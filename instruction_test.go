//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/tools/go/ssa"
)

// instructionCallMetadata returns the common metadata for each call aux type.
func instructionCallMetadata(aux instructionAux) callAux {
	switch aux := aux.(type) {
	case closureCallAux:
		return aux.callAux
	case invokeCallAux:
		return aux.callAux
	case builtinCallAux:
		return aux.callAux
	case dynamicCallAux:
		return aux.callAux
	case directCallAux:
		return aux.callAux
	case externalCallAux:
		return aux.callAux
	case bodyCallAux:
		return aux.callAux
	case callAux:
		return aux
	}
	panic("missing call metadata")
}

func TestDescriptionPreservesFrameLayout(t *testing.T) {
	for _, config := range []struct{ extra, descriptions Mode }{
		{0, EnableInstructionDescriptions}, {0, EnableInstructionExecution}, {0, EnableInstructionDescriptions | EnableInstructionExecution},
		{ExperimentalSupportGC, EnableInstructionDescriptions},
		{ExperimentalSupportGC, EnableInstructionExecution}, {EnableCachedReg, EnableInstructionExecution},
		{ExperimentalSupportGC | EnableGCExecutionPlan, EnableInstructionDescriptions},
		{ExperimentalSupportGC | EnableGCExecutionPlan, EnableInstructionExecution},
	} {
		extra := config.extra
		t.Run(fmt.Sprintf("mode=%v/descriptions=%v", extra, config.descriptions), func(t *testing.T) {
			load := func(mode Mode) (*Compiler, *Interp) {
				source := strings.Replace(executionDescriptionSource, "package main", "package main\nimport \"runtime\"", 1)
				source += `
func gcPhi(n int) int { a,b:=new(int),new(int); *a=7; *b=9; p:=a; if n>0 { p=b }; runtime.GC(); return *p }
`
				compiler, i, err := loadTestCompiler(NewContext(DisableMemo|extra|mode), "description_layout.go", source)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(i.UnsafeRelease)
				return compiler, i
			}
			baselineCompiler, baseline := load(0)
			compiler, described := load(config.descriptions)
			byName := make(map[string]*function)
			for _, p := range baseline.funcs {
				byName[p.metadata.name] = p
			}
			gcFunctions := 0
			for _, p := range described.funcs {
				compiled := compiler.testCompile(p)
				fn := compiled.Fn
				if config.descriptions&EnableInstructionExecution != 0 {
					checkInstructionLayout(t, p, compiled, extra&ExperimentalSupportGC != 0)
				}
				old := byName[fn.String()]
				if old == nil {
					t.Fatalf("description added function %s", fn)
				}
				oldCompiled := baselineCompiler.testCompile(old)
				if config.descriptions&EnableInstructionExecution == 0 && (len(p.stack) != len(old.stack) || len(compiled.index) != len(oldCompiled.index) || p.hasGCRegs != old.hasGCRegs) {
					t.Fatalf("%s layout changed: stack %d/%d, index %d/%d, GC %t/%t", fn, len(p.stack), len(old.stack), len(compiled.index), len(oldCompiled.index), p.hasGCRegs, old.hasGCRegs)
				}
				registers := func(f *compileFunction) map[uint32]string {
					result := make(map[uint32]string)
					for v, encoded := range f.index {
						result[encoded] = reflect.TypeOf(v).String() + ":" + v.Name() + ":" + v.String()
					}
					return result
				}
				if config.descriptions&EnableInstructionExecution == 0 && !reflect.DeepEqual(registers(compiled), registers(oldCompiled)) {
					t.Fatalf("%s register mapping changed: got %v want %v", fn, registers(compiled), registers(oldCompiled))
				}
				if len(p.Code) != len(p.Instrs) || (config.descriptions&EnableInstructionExecution == 0 && (len(p.Instrs) != len(old.Instrs) ||
					!reflect.DeepEqual(p.Blocks, old.Blocks))) {
					t.Fatalf("%s execution PC alignment changed: Code=%d, closures=%d/%d, blocks=%v/%v", fn, len(p.Code), len(p.Instrs), len(old.Instrs), p.Blocks, old.Blocks)
				}
				for pc := range p.Instrs {
					wantPos := compiled.ssaInstrs[pc].Pos()
					if _, ok := compiled.ssaInstrs[pc].(*ssa.RunDefers); ok && compiled.Fn.Syntax() != nil {
						wantPos = compiled.Fn.Syntax().End()
					}
					if p.PosForPC(pc) != wantPos {
						t.Fatalf("%s source position misaligned at PC %d", fn, pc)
					}
					// Generated builtin declarations may have a different source order.
					if pos := p.PositionForPC(pc); config.descriptions&EnableInstructionExecution == 0 && pos.Filename == "description_layout.go" && pos != old.PositionForPC(pc) {
						t.Fatalf("%s source position changed at PC %d: %v/%v", fn, pc, pos, old.PositionForPC(pc))
					}
				}
				if config.descriptions&EnableInstructionExecution == 0 && len(p.gcRegs) != len(old.gcRegs) {
					t.Fatalf("%s GC PC count changed", fn)
				}
				if len(p.gcRegs) > 0 {
					gcFunctions++
				}
				for pc := range p.gcRegs {
					if config.descriptions&EnableInstructionExecution == 0 && !reflect.DeepEqual(p.gcRegsForPC(pc), old.gcRegsForPC(pc)) {
						t.Fatalf("%s GC registers changed at PC %d", fn, pc)
					}
				}
			}
			if extra&ExperimentalSupportGC != 0 && (!described.gcEnabled || gcFunctions == 0) {
				t.Fatal("GC checks did not run")
			}
			if len(described.funcs) != len(baseline.funcs) {
				t.Fatal("function count changed")
			}
		})
	}
}

func TestDescriptionTupleAndIterator(t *testing.T) {
	ctx := NewContext(DisableMemo | EnableInstructionDescriptions)
	compiler, i, err := loadTestCompiler(ctx, "description_tuple.go", `package main
func pair(n int) (int, int) { return n, n+1 }
func work(n int) int {
 a, b := pair(n)
 for _, r := range "ab" { a += int(r) }
 for _, v := range map[int]int{1: 2} { b += v }
 return a+b
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var extracts, strings, maps int
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		for pc, desc := range p.Code {
			switch v := compiled.ssaInstrs[pc].(type) {
			case *ssa.Extract:
				extracts++
				aux, ok := desc.Aux.(extractAux)
				if !ok || aux.Index != v.Index {
					t.Fatalf("extract metadata = %#v", desc)
				}
				if len(desc.Args) != 1 || desc.Args[0] < 0 || desc.Args[0] != descriptionRegister(compiled, v.Tuple) {
					t.Fatalf("extract args = %v", desc.Args)
				}
			case *ssa.Next:
				aux, ok := desc.Aux.(nextAux)
				if !ok || aux.IsString != v.IsString {
					t.Fatalf("next metadata = %#v", desc)
				}
				if len(desc.Args) != 1 || desc.Args[0] < 0 || desc.Args[0] != descriptionRegister(compiled, v.Iter) {
					t.Fatalf("next args = %v", desc.Args)
				}
				if v.IsString {
					strings++
				} else {
					maps++
				}
			}
		}
	}
	if extracts == 0 || strings == 0 || maps == 0 {
		t.Fatalf("missing coverage: extracts=%d strings=%d maps=%d", extracts, strings, maps)
	}
	if got, err := i.RunFunc("work", 3); err != nil || got != 204 {
		t.Fatalf("work = %v, %v; want 204", got, err)
	}
}

func TestInstructionOpcodeClassification(t *testing.T) {
	tests := []struct {
		instr ssa.Instruction
		op    obj.Opcode
	}{
		{&ssa.Alloc{}, obj.OpAlloc},
		{&ssa.Phi{}, obj.OpPhi},
		{&ssa.Call{}, obj.OpCall},
		{&ssa.BinOp{}, obj.OpBinOp},
		{&ssa.UnOp{}, obj.OpUnOp},
		{&ssa.ChangeInterface{}, obj.OpChangeInterface},
		{&ssa.ChangeType{}, obj.OpChangeType},
		{&ssa.Convert{}, obj.OpConvert},
		{&ssa.MakeInterface{}, obj.OpMakeInterface},
		{&ssa.MakeClosure{}, obj.OpMakeClosure},
		{&ssa.MakeChan{}, obj.OpMakeChan},
		{&ssa.MakeMap{}, obj.OpMakeMap},
		{&ssa.MakeSlice{}, obj.OpMakeSlice},
		{&ssa.Slice{}, obj.OpSlice},
		{&ssa.FieldAddr{}, obj.OpFieldAddr},
		{&ssa.Field{}, obj.OpField},
		{&ssa.IndexAddr{}, obj.OpIndexAddr},
		{&ssa.Index{}, obj.OpIndex},
		{&ssa.Lookup{}, obj.OpLookup},
		{&ssa.Select{}, obj.OpSelect},
		{&ssa.SliceToArrayPointer{}, obj.OpSliceToArrayPointer},
		{&ssa.Range{}, obj.OpRange},
		{&ssa.Next{}, obj.OpNext},
		{&ssa.TypeAssert{}, obj.OpTypeAssert},
		{&ssa.Extract{}, obj.OpExtract},
		{&ssa.Jump{}, obj.OpJump},
		{&ssa.If{}, obj.OpIf},
		{&ssa.Return{}, obj.OpReturn},
		{&ssa.RunDefers{}, obj.OpRunDefers},
		{&ssa.Panic{}, obj.OpPanic},
		{&ssa.Go{}, obj.OpGo},
		{&ssa.Defer{}, obj.OpDefer},
		{&ssa.Send{}, obj.OpSend},
		{&ssa.Store{}, obj.OpStore},
		{&ssa.MapUpdate{}, obj.OpMapUpdate},
		{&ssa.DebugRef{}, obj.OpDebugRef},
	}
	expected := make(map[reflect.Type]obj.Opcode)
	for _, test := range tests {
		expected[reflect.TypeOf(test.instr)] = test.op
	}
	ctx := NewContext(DisableMemo | EnableInstructionDescriptions)
	ctx.SetDebug(func(*DebugInfo) {})
	source := executionDescriptionSource + `
type opcodeWide interface { A(); B() }
type opcodeNarrow interface { A() }
func opcodeNarrower(v opcodeWide) opcodeNarrow { return v }
type opcodeRecord struct { A int; B string }
func opcodeIdentity(v opcodeRecord) opcodeRecord { return v }
func opcodeField(v opcodeRecord) string { return opcodeIdentity(v).B }
func opcodeContainers(n int,s string,p *opcodeRecord) int {
 p.A=n
 m:=make(map[int]int,n);m[n]=n
 a:=make([]int,n,n+1)
 a=a[:n]
 return len(a)+len(m)+int(s[n])
}
func opcodeExtra(m map[string]int, s string, a []int, x any, c chan int) int {
 m["x"] = 1
 n,ok := m["x"]
 if ok { n++ }
 for _,v := range m { n += v }
 for _,r := range s { n += int(r) }
 if v,ok := x.(int);ok { n += v }
 p := (*[2]int)(a)
 n += p[0]
 select {case v := <-c: n += v; default:}
 return n
}
`
	compiler, i, err := loadTestCompiler(ctx, "opcode_classification.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	seen := make(map[obj.Opcode]bool)
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			instr := compiler.testCompile(p).ssaInstrs[pc]
			want, ok := expected[reflect.TypeOf(instr)]
			if !ok || d.Op != want {
				t.Fatalf("%T: opcode %v, want %v", instr, d.Op, want)
			}
			seen[d.Op] = true
		}
	}
	for _, test := range tests {
		if !seen[test.op] {
			t.Errorf("%T: opcode %v not exercised", test.instr, test.op)
		}
	}
	if describeInstruction(&compileFunction{}, nil, nil, nil).Op != obj.OpInvalid {
		t.Fatal("unknown instruction must be invalid")
	}
}

func TestInstructionAuxVariants(t *testing.T) {
	variants := []instructionAux{
		binaryOpAux{},
		unaryOpAux{},
		phiAux{},
		jumpAux{},
		ifAux{},
		returnAux{},
		extractAux{},
		nextAux{},
		callAux{},
		directCallAux{},
		externalCallAux{},
		bodyCallAux{},
		callSiteAux{},
		fieldAux{},
		lookupAux{},
		typeAssertAux{},
		conversionAux{},
		creationAux{},
		selectAux{},
		sendAux{},
		storeAux{},
		mapUpdateAux{},
		panicAux{},
		closureAux{},
		indexAux{},
		sliceAux{},
		rangeAux{},
	}
	for _, aux := range variants {
		t.Run(reflect.TypeOf(aux).Name(), func(t *testing.T) {
			aux.instructionAux()
		})
	}
}

func TestDescriptionRegisterLookup(t *testing.T) {
	p := &compileFunction{fn: &function{}}
	p.index = make(map[ssa.Value]uint32)
	fn := &ssa.Function{Signature: types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)}
	p.index[fn] = 7 | uint32(kindFunction)<<30
	if got := descriptionRegister(p, fn); got != 7 {
		t.Fatalf("register = %d", got)
	}
	if descriptionRegister(p, nil) != -1 || descriptionRegister(p, &ssa.Function{}) != -1 {
		t.Fatal("unallocated operand must use -1")
	}
	ctx := NewContext(DisableMemo)
	pkg, i, err := loadTestSource(ctx, "lookup.go", "package main; var Global int")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p.fn.Interp = i
	p.functions = &functionIndex{source: ctx}
	x := ssa.NewConst(constant.MakeInt64(3), types.Typ[types.Int])
	before := len(p.index)
	for _, instr := range []ssa.Instruction{
		&ssa.BinOp{Op: token.ADD, X: x, Y: x},
		&ssa.UnOp{Op: token.SUB, X: x},
	} {
		d := describeInstruction(p, instr, instr.Operands(nil), nil)
		if d.Result != -1 || len(p.index) != before || len(p.fn.stack) != 0 {
			t.Fatal("description allocated a register")
		}
		for j, r := range d.Args {
			if r != -1 || d.ArgKinds[j] != obj.OperandUnallocated {
				t.Fatal("unallocated operand metadata")
			}
		}
		switch aux := d.Aux.(type) {
		case binaryOpAux:
			if aux.Constant != [2]bool{} {
				t.Fatal("unallocated constant read")
			}
		case unaryOpAux:
			if aux.Constant || aux.Global {
				t.Fatal("unallocated unary value read")
			}
		}
	}

	global := pkg.Members["Global"].(*ssa.Global)
	instr := &ssa.UnOp{Op: token.MUL, X: global}
	d := describeInstruction(p, instr, instr.Operands(nil), nil)
	aux := d.Aux.(unaryOpAux)
	if aux.Global || aux.Constant || d.Args[0] != -1 || len(p.index) != before || len(p.fn.stack) != 0 {
		t.Fatal("unallocated global read or allocated")
	}
	p.index[x] = uint32(kindConst) << 30
	p.fn.stack = []value{3}
	allocated := describeInstruction(p, &ssa.BinOp{Op: token.ADD, X: x, Y: x}, nil, nil).Aux.(binaryOpAux)
	if allocated.Constant != [2]bool{true, true} || allocated.Values != [2]value{3, 3} {
		t.Fatalf("allocated constant: %#v", allocated)
	}
	wantGlobal, ok := globalToValue(i, ctx.Loader, global)
	if !ok {
		t.Fatal("global value unavailable")
	}
	p.index[global] = uint32(kindGlobal)<<30 | 1
	p.fn.stack = append(p.fn.stack, new(int))
	allocatedGlobal := describeInstruction(p, instr, instr.Operands(nil), nil).Aux.(unaryOpAux)
	if !allocatedGlobal.Global || allocatedGlobal.Constant || allocatedGlobal.Value != wantGlobal {
		t.Fatalf("allocated global: %#v", allocatedGlobal)
	}

	p.index[global] = uint32(kindGlobal)<<30 | 4
	if k, v := descriptionOperand(p, global); k != kindGlobal || v != wantGlobal {
		t.Fatal("static global read depended on stack bounds")
	}
	p.index[global] = uint32(kindGlobal)<<30 | 1
	if k, v := descriptionOperand(p, global); k != kindGlobal || v != wantGlobal {
		t.Fatal("static global read failed")
	}
}

func TestDescriptionPhiGroup(t *testing.T) {
	for _, descriptions := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprint(descriptions), func(t *testing.T) {
			mode := DisableMemo | descriptions
			compiler, i, err := loadTestCompiler(NewContext(mode), "phi_group.go", `package main
func swap(n int) int {
 a, b := 1, 2
 for j := 0; j < n; j++ { a, b = b, a }
 return a*10+b
}
`)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			p := testMainFunc(i, "swap")
			var groups int
			for pc, desc := range p.Code {
				if desc.Op != obj.OpPhi {
					continue
				}
				groups++
				aux := desc.Aux.(phiAux)
				block := compiler.testCompile(p).ssaInstrs[pc].Block()
				if len(aux.Preds) != len(block.Preds) {
					t.Fatal("predecessor count mismatch")
				}
				var phis []*ssa.Phi
				for _, instr := range block.Instrs {
					phi, ok := instr.(*ssa.Phi)
					if !ok {
						continue
					}
					if false {
						break
					}
					phis = append(phis, phi)
				}
				if len(phis) != 3 || len(aux.Results) != len(phis) || len(aux.Edges) != len(phis) {
					t.Fatalf("incomplete Phi group: %#v", aux)
				}
				for j, pred := range block.Preds {
					if aux.Preds[j] != int32(pred.Index) {
						t.Fatal("predecessor order mismatch")
					}
				}
				for k, phi := range phis {
					if aux.Results[k] < 0 || aux.Results[k] != descriptionRegister(compiler.testCompile(p), phi) {
						t.Fatal("result register mismatch")
					}
					if len(aux.Edges[k]) != len(phi.Edges) {
						t.Fatal("edge count mismatch")
					}
					for j, edge := range phi.Edges {
						if aux.Edges[k][j] < 0 || aux.Edges[k][j] != descriptionRegister(compiler.testCompile(p), edge) {
							t.Fatal("edge register mismatch")
						}
					}
				}
				// Execute the selected closure with only the grouped description available
				// to the test oracle. Cyclic inputs must be read before any result is stored.
				initial := append([]value(nil), p.stack...)
				for k, result := range aux.Results {
					initial[result] = 100 + k
				}
				for j, pred := range aux.Preds {
					fr := &frame{pfn: &function{}, pred: pred, stack: append([]value(nil), initial...)}
					original := aux.Edges[0][j]
					if descriptions&EnableInstructionExecution != 0 {
						// The installed description executor must read the description's edges.
						for _, result := range aux.Results {
							if result != original {
								aux.Edges[0][j] = result
								aux.RuntimeEdges[0][j] = result
								break
							}
						}
					}
					want := make([]value, len(aux.Results))
					for k := range want {
						want[k] = fr.reg(aux.Edges[k][j])
					}
					p.Instrs[pc](fr)
					aux.Edges[0][j] = original
					if descriptions&EnableInstructionExecution != 0 {
						aux.RuntimeEdges[0][j] = original
					}
					for k, result := range aux.Results {
						if !reflect.DeepEqual(fr.reg(result), want[k]) {
							t.Fatalf("parallel assignment %d: got %v, want %v", k, fr.reg(result), want[k])
						}
					}
				}
			}
			if descriptions != 0 && groups != 1 {
				t.Fatalf("Phi group count = %d, want 1", groups)
			}
			if descriptions == 0 && len(p.Code) != 0 {
				t.Fatal("default backend generated descriptions")
			}
			for _, n := range []int{0, 1, 2, 3, 10, 11} {
				want := 12
				if n%2 != 0 {
					want = 21
				}
				if got, err := i.RunFunc("swap", n); err != nil || got != want {
					t.Fatalf("swap(%d) = %v, %v; want %d", n, got, err, want)
				}
			}
		})
	}
}

func TestDescriptionCallResultsAndOperandKinds(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions), "call_metadata.go", `package main
func pair(n int) (int, int) { return n, n+1 }
func all(n int) int { a,b := pair(n); return a+b }
func partial(n int) int { _,b := pair(n); return b }
func dynamic(f func(int)(int,int), n int) int { a,b := f(n); return a+b }
func slices(s []int) int { return len(s[:]) }
func closure(n int) int { f := func() int { return n }; return f() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var elided, ordinary, absent, static, builtin, registers int
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		for pc, d := range p.Code {
			if len(d.Args) != len(d.ArgKinds) {
				t.Fatal("operand classification count mismatch")
			}
			operands := compiled.ssaInstrs[pc].Operands(nil)
			if len(operands) != len(d.Args) {
				t.Fatalf("%s pc %d: operand count mismatch", p.metadata.name, pc)
			}
			for j, kind := range d.ArgKinds {
				operand := *operands[j]
				wantKind := obj.OperandRegister
				switch operand.(type) {
				case nil:
					wantKind = obj.OperandAbsent
				case *ssa.Function:
					wantKind = obj.OperandFunction
				case *ssa.Builtin:
					wantKind = obj.OperandBuiltin
				default:
					if _, allocated := compiled.index[operand]; !allocated {
						wantKind = obj.OperandUnallocated
					}
				}
				if kind != wantKind || d.Args[j] != descriptionRegister(compiled, operand) {
					t.Fatalf("%s pc %d operand %d (%T): got kind/register %v/%v, want %v/%v", p.metadata.name, pc, j, operand, kind, d.Args[j], wantKind, descriptionRegister(compiled, operand))
				}
				switch kind {
				case obj.OperandAbsent:
					absent++
					if d.Args[j] != -1 {
						t.Fatal("absent operand has register")
					}
				case obj.OperandFunction:
					static++
				case obj.OperandBuiltin:
					builtin++
				case obj.OperandRegister:
					registers++
					if d.Args[j] < 0 {
						t.Fatal("register operand missing register")
					}
				}
			}
			call, ok := compiled.ssaInstrs[pc].(*ssa.Call)
			if !ok {
				continue
			}
			aux := instructionCallMetadata(d.Aux)
			if false {
				t.Fatal("missing call metadata")
			}
			if aux.ExtractResults == nil {
				ordinary++
				continue
			}
			elided++
			if len(aux.ExtractResults) != callResultCount(&call.Call) {
				t.Fatal("result arity mismatch")
			}
			for _, ref := range *call.Referrers() {
				ex, ok := ref.(*ssa.Extract)
				if !ok {
					continue
				}
				if _, ok := compiled.elidedExtract[ex]; !ok {
					t.Fatal("unexpected extract destination")
				}
				want := register(-1)
				if uses := ex.Referrers(); uses != nil && len(*uses) > 0 {
					want = descriptionRegister(compiled, ex)
				}
				if aux.ExtractResults[ex.Index] != want {
					t.Fatal("extract destination mismatch")
				}
			}
		}
	}
	if elided == 0 || ordinary == 0 || absent == 0 || static == 0 || builtin == 0 || registers == 0 {
		t.Fatalf("missing metadata cases: elided=%d ordinary=%d absent=%d static=%d builtin=%d registers=%d", elided, ordinary, absent, static, builtin, registers)
	}
	for _, name := range []string{"all", "partial", "dynamic"} {
		p := testMainFunc(i, name)
		calls := 0
		for pc, d := range p.Code {
			call, ok := compiler.testCompile(p).ssaInstrs[pc].(*ssa.Call)
			if !ok {
				continue
			}
			calls++
			aux := instructionCallMetadata(d.Aux)
			if len(aux.ExtractResults) != 2 {
				t.Fatalf("%s: expected two result slots, got %v", name, aux.ExtractResults)
			}
			if d.Result != -1 {
				t.Fatalf("%s: elided call result = %d, want -1", name, d.Result)
			}
			for index, dest := range aux.ExtractResults {
				unused := name == "partial" && index == 0
				if (dest < 0) != unused {
					t.Fatalf("%s result %d: register %d, unused=%t", name, index, dest, unused)
				}
			}
			if name == "dynamic" {
				if _, ok := call.Call.Value.(*ssa.Parameter); !ok || d.ArgKinds[0] != obj.OperandRegister {
					t.Fatal("dynamic call target must use a register")
				}
			} else if d.ArgKinds[0] != obj.OperandFunction {
				t.Fatalf("%s: expected static function target", name)
			}
		}
		if calls != 1 {
			t.Fatalf("%s: call count %d, want 1", name, calls)
		}
	}
	if got, err := i.RunFunc("dynamic", func(n int) (int, int) { return n, n + 1 }, 3); err != nil || got != 7 {
		t.Fatalf("dynamic = %v, %v", got, err)
	}
	if got, err := i.RunFunc("slices", []int{1, 2, 3}); err != nil || got != 3 {
		t.Fatalf("slices = %v, %v", got, err)
	}

	for _, name := range []string{"all", "partial", "closure"} {
		want := 7
		if name == "partial" {
			want = 4
		}
		if name == "closure" {
			want = 3
		}
		if got, err := i.RunFunc(name, 3); err != nil || got != want {
			t.Fatalf("%s = %v, %v", name, got, err)
		}
	}
}

func TestDescriptionUnallocatedAndUnelidedOperands(t *testing.T) {
	operand := ssa.Value(&ssa.Parameter{})
	d := describeInstruction(&compileFunction{}, &ssa.DebugRef{}, []*ssa.Value{&operand}, nil)
	if len(d.ArgKinds) != 1 || d.ArgKinds[0] != obj.OperandUnallocated || d.Args[0] != -1 {
		t.Fatalf("unallocated operand = %#v", d)
	}
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions), "unelided.go", `package main
func single(n int) int { return n+1 }
func pair(n int) (int,int) { return n,n+1 }
func use(n int) int { a,b:=pair(n); return single(a)+b }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "use")
	var ordinary, elided int
	for pc, instr := range compiler.testCompile(p).ssaInstrs {
		call, ok := instr.(*ssa.Call)
		if !ok {
			continue
		}
		desc := p.Code[pc]
		aux := instructionCallMetadata(desc.Aux)
		switch call.Call.StaticCallee().Name() {
		case "single":
			ordinary++
			if aux.ExtractResults != nil || desc.Result < 0 || desc.Result != descriptionRegister(compiler.testCompile(p), call) {
				t.Fatalf("ordinary result = %#v", desc)
			}
		case "pair":
			elided++
			if desc.Result != -1 || len(aux.ExtractResults) != 2 {
				t.Fatalf("elided result = %#v", desc)
			}
			for _, ref := range *call.Referrers() {
				if ex, ok := ref.(*ssa.Extract); ok {
					if aux.ExtractResults[ex.Index] < 0 || aux.ExtractResults[ex.Index] != descriptionRegister(compiler.testCompile(p), ex) {
						t.Fatal("cleanup lost extract destination")
					}
				}
			}
		}
	}
	if ordinary != 1 || elided != 1 {
		t.Fatalf("call counts = %d/%d, want 1/1", ordinary, elided)
	}
	if got, err := i.RunFunc("use", 3); err != nil || got != 8 {
		t.Fatalf("use = %v, %v; want 8", got, err)
	}
}

// Snapshot of the closure executor layout before optional instruction metadata.
type closureExecutionLayout struct {
	Instrs           []func(*frame)
	Recover          []func(*frame)
	Blocks           []int
	stack            []value
	base             int
	nres, narg, nenv int
	cacheRegs        []register
	gcRegs           [][]register
	gcReady          []atomic.Bool
	gcPlan           *gcLivenessPlan
	gcMu             sync.Mutex
	clearRanges      []stackRange
	localRefs        []register
	hasGCRegs        bool
	childFrameReg    register
	memoFlags        uint8
	metadata         functionMetadata
}

func TestInstructionDescriptionsColdLayout(t *testing.T) {
	want := reflect.TypeOf(closureExecutionLayout{})
	got := reflect.TypeOf(functionCode{})
	for i := 0; i < want.NumField(); i++ {
		field := want.Field(i)
		actual, ok := got.FieldByName(field.Name)
		if !ok || actual.Offset != field.Offset || actual.Type != field.Type {
			t.Fatalf("closure field %s changed: got %v, want %v", field.Name, actual, field)
		}
	}
}

func TestClosureBackendInstructionDescriptions(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("descriptions=%t", enabled), func(t *testing.T) {
			mode := DisableMemo
			if enabled {
				mode |= EnableInstructionDescriptions
			}
			ctx := NewContext(mode)
			interp, err := ctx.LoadInterp("closure_description.go", executionDescriptionSource)
			if err != nil {
				t.Fatal(err)
			}
			defer interp.UnsafeRelease()
			for _, p := range interp.funcs {
				if !enabled && p.Code != nil {
					t.Fatal("default closure backend retained typed descriptions")
				}
			}
			for _, name := range []string{"phi", "closure", "interfaceCall", "deferred", "recovered", "goroutine"} {
				if got, err := interp.RunFunc(name); err != nil || got != 42 {
					t.Fatalf("%s: got %v, %v; want 42", name, got, err)
				}
			}
			// Description storage is optional even after compilation.
			for _, p := range interp.funcs {
				p.Code = nil
			}
			if got, err := interp.RunFunc("phi"); err != nil || got != 42 {
				t.Fatalf("without descriptions: got %v, %v", got, err)
			}
		})
	}
}

// Compilation and warm-up are excluded so these samples measure the closure
// executor with and without retained typed instruction descriptions.
func BenchmarkClosureInstructionDescriptions(b *testing.B) {
	for _, enabled := range []bool{false, true} {
		b.Run(fmt.Sprintf("descriptions=%t", enabled), func(b *testing.B) {
			for _, name := range []string{"phi", "closure", "interfaceCall", "deferred", "recovered", "goroutine"} {
				b.Run(name, func(b *testing.B) {
					mode := DisableMemo
					if enabled {
						mode |= EnableInstructionDescriptions
					}
					ctx := NewContext(mode)
					ctx.SetLeastCallForEnablePool(0)
					interp, err := ctx.LoadInterp("closure_bench.go", executionDescriptionSource)
					if err != nil {
						b.Fatal(err)
					}
					b.Cleanup(interp.UnsafeRelease)
					if got, err := interp.RunFunc(name); err != nil || got != 42 {
						b.Fatalf("got %v, %v", got, err)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for b.Loop() {
						if got, err := interp.RunFunc(name); err != nil || got != 42 {
							b.Fatalf("got %v, %v", got, err)
						}
					}
				})
			}
		})
	}
}

func TestInstructionDescriptionModeIndependence(t *testing.T) {
	for _, descriptions := range []bool{false, true} {
		for _, plan := range []bool{false, true} {
			t.Run(fmt.Sprintf("descriptions=%t/plan=%t", descriptions, plan), func(t *testing.T) {
				mode := DisableMemo | ExperimentalSupportGC
				if descriptions {
					mode |= EnableInstructionDescriptions
				}
				if plan {
					mode |= EnableGCExecutionPlan
				}
				source := "package main\nimport \"runtime\"\nfunc work(n int) *int { runtime.GC(); p := new(int); *p = n\n"
				for i := 0; i < 1100; i++ {
					source += "*p += 1\n"
				}
				source += "runtime.GC(); return p }"
				_, interp, err := loadTestSource(NewContext(mode), "mode_independence.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer interp.UnsafeRelease()
				p := testMainFunc(interp, "work")
				if got := len(p.Code) != 0; got != descriptions {
					t.Fatalf("descriptions = %t, want %t", got, descriptions)
				}
				// Large functions use lazy GC rows regardless of the compatibility flag.
				if p.gcPlan == nil || len(p.gcReady) != len(p.Instrs) || len(p.gcReady) == 0 || p.gcReady[0].Load() {
					t.Fatal("large function did not retain a lazy GC plan")
				}
				if got, err := interp.RunFunc("work", 2); err != nil {
					t.Fatalf("work = %v, %v", got, err)
				} else if result, ok := got.(*int); !ok || *result != 1102 {
					t.Fatalf("unexpected work result: %v", got)
				}
			})
		}
	}
}

func TestDescriptionValueMetadata(t *testing.T) {
	const source = `package main
 type Inner struct { A int; B string }
 type Outer struct { Padding byte; Inner }
 type Named int
 func identity(v Inner) Inner { return v }
 func field(v Inner) string { return identity(v).B }
 func address(p *Outer) int { p.A++; return p.A }
 func lookup(m map[string]int) int { return m["key"] }
 func lookupOK(m map[string]int) bool { _,ok:=m["key"];return ok }
 func assert(x any) int { return x.(int) }
 func assertOK(x any) bool { _,ok:=x.(Named);return ok }
 func assertInterface(x any) bool { _,ok:=x.(interface{ String() string });return ok }
 func run() int { p:=Outer{Inner:Inner{A:3,B:"value"}}; if field(p.Inner)!="value" { panic("field") }; return address(&p) }
 func named() bool { return assertOK(Named(1)) }
 `
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions|mode), "value_metadata.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			counts := map[obj.Opcode]int{}
			for _, p := range i.funcs {
				for pc, d := range p.Code {
					switch v := compiler.testCompile(p).ssaInstrs[pc].(type) {
					case *ssa.Field:
						aux, ok := d.Aux.(fieldAux)
						if !ok || aux.Index != v.Field {
							t.Fatalf("field = %#v", d)
						}
						counts[d.Op]++
					case *ssa.FieldAddr:
						aux, ok := d.Aux.(fieldAux)
						if !ok || aux.Index != v.Field {
							t.Fatalf("field address = %#v", d)
						}
						counts[d.Op]++
					case *ssa.Lookup:
						aux, ok := d.Aux.(lookupAux)
						if !ok || aux.CommaOk != v.CommaOk {
							t.Fatalf("lookup = %#v", d)
						}
						counts[d.Op]++
					case *ssa.TypeAssert:
						aux, ok := d.Aux.(typeAssertAux)
						if !ok || aux.CommaOk != v.CommaOk || aux.Source != i.preToType(v.X.Type()) || aux.Target != i.preToType(v.AssertedType) {
							t.Fatalf("assertion = %#v", d)
						}
						if aux.Source.Kind() != reflect.Interface {
							t.Fatalf("assertion source = %v, want interface", aux.Source)
						}
						switch p.metadata.shortName {
						case "assert":
							if aux.Target != reflect.TypeOf(int(0)) || aux.CommaOk {
								t.Fatalf("int assertion = %#v", aux)
							}
						case "assertInterface":
							if aux.Target.Kind() != reflect.Interface || aux.Target.NumMethod() != 1 || !aux.CommaOk {
								t.Fatalf("interface assertion = %#v", aux)
							}
							method := aux.Target.Method(0)
							if method.Name != "String" || method.Type.NumIn() != 0 || method.Type.NumOut() != 1 || method.Type.Out(0) != reflect.TypeOf("") {
								t.Fatalf("interface method = %v, want String() string", method)
							}
						}
						counts[d.Op]++
					default:
						continue
					}
					if d.Result < 0 || len(d.Args) == 0 || d.Args[0] < 0 {
						t.Fatalf("missing register operands: %#v", d)
					}
				}
			}
			for _, op := range []obj.Opcode{obj.OpField, obj.OpFieldAddr, obj.OpLookup, obj.OpTypeAssert} {
				if counts[op] == 0 {
					t.Fatalf("missing opcode %d", op)
				}
			}
			cases := []struct {
				name string
				args []value
				want value
			}{
				{"run", nil, 4}, {"named", nil, true},
				{"lookup", []value{map[string]int{"key": 7}}, 7},
				{"lookup", []value{map[string]int(nil)}, 0},
				{"lookupOK", []value{map[string]int{}}, false},
				{"lookupOK", []value{map[string]int{"key": 0}}, true},
				{"assert", []value{42}, 42},
				{"assertOK", []value{1}, false},
				{"assertInterface", []value{1}, false},
			}
			for _, c := range cases {
				got, err := i.RunFunc(c.name, c.args...)
				if err != nil || !reflect.DeepEqual(got, c.want) {
					t.Fatalf("%s = %v, %v; want %v", c.name, got, err, c.want)
				}
			}
			if _, err := i.RunFunc("assert", "wrong"); err == nil {
				t.Fatal("failed assertion should return error")
			}
		})
	}
}

func TestDescriptionTypeMetadata(t *testing.T) {
	const source = `package main
 type Named int
 type Wide interface { A(); B() }
 type Narrow interface { A() }
 func narrow(x Wide) Narrow { return x }
 func named(n int) Named { return Named(n) }
 func number(n int) int64 { return int64(n) }
 func box(n int) any { return n }
 func bytes(s string) []byte { return []byte(s) }
 func text(b []byte) string { return string(b) }
 func pointer(s []int) *[2]int { return (*[2]int)(s) }
 func heap(n int) *int { p:=new(int);*p=n;return p }
 func local(n int) int { p:=new(int);*p=n;return *p }
 func slice(n int) int { s:=make([]int,n,n+1);return cap(s) }
 func mapping(n int) int { m:=make(map[string]int,n);m["x"]=n;return m["x"] }
 func channel(n int) int { c:=make(chan int,n);return cap(c) }
 `
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions|mode), "type_metadata.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			counts := map[obj.Opcode]int{}
			for _, p := range i.funcs {
				for pc, d := range p.Code {
					switch aux := d.Aux.(type) {
					case conversionAux:
						if aux.Source == nil || aux.Target == nil {
							t.Fatalf("missing conversion types: %#v", d)
						}
						switch p.metadata.shortName {
						case "number":
							if aux.Source != reflect.TypeOf(0) || aux.Target != reflect.TypeOf(int64(0)) {
								t.Fatalf("numeric types = %#v", aux)
							}
						case "named":
							if aux.Source.Kind() != reflect.Int || aux.Target.Kind() != reflect.Int {
								t.Fatalf("named types = %#v", aux)
							}
						case "box":
							if aux.Source != reflect.TypeOf(0) || aux.Target.Kind() != reflect.Interface {
								t.Fatalf("box types = %#v", aux)
							}
						case "narrow":
							if aux.Source.Kind() != reflect.Interface || aux.Source.NumMethod() != 2 || aux.Target.Kind() != reflect.Interface || aux.Target.NumMethod() != 1 {
								t.Fatalf("interface types = %#v", aux)
							}
						case "bytes":
							if aux.Source != reflect.TypeOf("") || aux.Target != reflect.TypeOf([]byte(nil)) {
								t.Fatalf("byte conversion = %#v", aux)
							}
						case "text":
							if aux.Source != reflect.TypeOf([]byte(nil)) || aux.Target != reflect.TypeOf("") {
								t.Fatalf("string conversion = %#v", aux)
							}
						case "pointer":
							if aux.Source != reflect.TypeOf([]int(nil)) || aux.Target != reflect.TypeOf((*[2]int)(nil)) {
								t.Fatalf("array pointer conversion = %#v", aux)
							}
						}
					case creationAux:
						if aux.Target == nil {
							t.Fatal("missing creation type")
						}
						switch v := compiler.testCompile(p).ssaInstrs[pc].(type) {
						case *ssa.Alloc:
							if aux.Target.Kind() != reflect.Pointer || aux.Heap != v.Heap {
								t.Fatalf("allocation = %#v", aux)
							}
						case *ssa.MakeSlice:
							if aux.Target != reflect.TypeOf([]int(nil)) || len(d.Args) != 2 {
								t.Fatalf("slice = %#v", d)
							}
						case *ssa.MakeMap:
							if aux.Target != reflect.TypeOf(map[string]int(nil)) || len(d.Args) != 1 {
								t.Fatalf("map = %#v", d)
							}
						case *ssa.MakeChan:
							if aux.Target != reflect.TypeOf((chan int)(nil)) || len(d.Args) != 1 {
								t.Fatalf("chan = %#v", d)
							}
						default:
							t.Fatalf("unexpected creation opcode %T", v)
						}
					default:
						continue
					}
					counts[d.Op]++
					if d.Result < 0 {
						t.Fatalf("missing result: %#v", d)
					}
				}
			}
			for _, op := range []obj.Opcode{obj.OpChangeType, obj.OpConvert, obj.OpChangeInterface, obj.OpMakeInterface, obj.OpAlloc, obj.OpMakeSlice, obj.OpMakeMap, obj.OpMakeChan, obj.OpSliceToArrayPointer} {
				if counts[op] == 0 {
					t.Fatalf("missing metadata opcode %d", op)
				}
			}
			cases := []struct {
				name string
				args []value
				want value
			}{
				{"number", []value{3}, int64(3)}, {"box", []value{3}, 3},
				{"bytes", []value{"ab"}, []byte("ab")}, {"text", []value{[]byte(nil)}, ""},
				{"local", []value{4}, 4}, {"slice", []value{0}, 1}, {"slice", []value{3}, 4},
				{"mapping", []value{0}, 0}, {"channel", []value{0}, 0}, {"channel", []value{2}, 2},
			}
			for _, c := range cases {
				got, err := i.RunFunc(c.name, c.args...)
				if err != nil || !reflect.DeepEqual(got, c.want) {
					t.Fatalf("%s = %v, %v; want %v", c.name, got, err, c.want)
				}
			}
			if got, err := i.RunFunc("heap", 7); err != nil || *got.(*int) != 7 {
				t.Fatalf("heap = %v, %v", got, err)
			}
			if got, err := i.RunFunc("pointer", []int{1, 2}); err != nil || *got.(*[2]int) != [2]int{1, 2} {
				t.Fatalf("pointer = %v, %v", got, err)
			}
			for _, name := range []string{"slice", "channel"} {
				if _, err := i.RunFunc(name, -1); err == nil {
					t.Fatalf("%s negative size should fail", name)
				}
			}
			if _, err := i.RunFunc("pointer", []int{1}); err == nil {
				t.Fatal("short slice should fail")
			}
			if got, err := i.RunFunc("pointer", []int{1, 2, 3}); err != nil || *got.(*[2]int) != [2]int{1, 2} {
				t.Fatalf("long slice = %v, %v", got, err)
			}
			if _, err := i.RunFunc("pointer", []int(nil)); err == nil {
				t.Fatal("nil slice should fail")
			}
		})
	}
}

func TestDescriptionBoundsMetadata(t *testing.T) {
	const source = `package main
 type Record struct { Pad byte; Value int64 }
 type Named []int
 func record(p *Record) int64 { return p.Value }
 func array(a [3]int, n int) int { return a[n] }
 func index(s []int,n int) int { return s[n] }
 func text(s string,n int) byte { return s[n] }
 func all(s []int) []int { return s[:] }
 func full(s []int,a,b,c int) []int { return s[a:b:c] }
 func named(s Named) Named { return s[:] }
 func allocated(n int) []int { a := [3]int{1,2,3}; return a[:n] }
 func ranges(m map[string]int,s string) int { n:=0;for _,v:=range m {n+=v};for _,r:=range s {n+=int(r)};return n }
 func lookup(m map[string]int) int { return m["x"] }
 `
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|EnableInstructionDescriptions|mode).LoadInterp("bounds_metadata.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			var fields, indexes, slices, ranges, lookups int
			for _, p := range i.funcs {
				for _, d := range p.Code {
					switch aux := d.Aux.(type) {
					case fieldAux:
						fields++
						typ := aux.Source
						if typ.Kind() == reflect.Pointer {
							typ = typ.Elem()
						}
						f := typ.Field(aux.Index)
						if aux.Field != f.Type || aux.Offset != f.Offset {
							t.Fatal("field layout mismatch")
						}
						if f.Name == "Value" && (aux.Field != reflect.TypeOf(int64(0)) || aux.Offset == 0) {
							t.Fatal("missing padded field layout")
						}
					case indexAux:
						indexes++
						typ := aux.Source
						if typ.Kind() == reflect.Pointer {
							typ = typ.Elem()
						}
						if typ.Kind() == reflect.Array && typ.Len() != 3 {
							t.Fatal("array length mismatch")
						}
						target := aux.Target
						if target.Kind() == reflect.Pointer {
							target = target.Elem()
						}
						element := reflect.TypeOf(byte(0))
						if typ.Kind() != reflect.String {
							element = typ.Elem()
						}
						if target != element {
							t.Fatal("index element mismatch")
						}
					case sliceAux:
						slices++
						if len(d.Args) != 4 {
							t.Fatal("slice operand positions changed")
						}
						for j, present := range []bool{aux.Low, aux.High, aux.Max} {
							if present != (d.ArgKinds[j+1] != obj.OperandAbsent) {
								t.Fatal("slice omitted boundary mismatch")
							}
						}
						if p.metadata.shortName == "all" && (aux.Low || aux.High || aux.Max) {
							t.Fatal("default boundaries present")
						}
						if p.metadata.shortName == "full" && (!aux.Low || !aux.High || !aux.Max) {
							t.Fatal("three-index boundaries missing")
						}
						if p.metadata.shortName == "allocated" && !aux.MakeSliceCheck {
							t.Fatal("allocation check missing")
						}
						if aux.Target.Kind() != reflect.Slice {
							t.Fatal("slice target missing")
						}
					case rangeAux:
						ranges++
						if aux.Source.Kind() == reflect.Map {
							if aux.Key != reflect.TypeOf("") || aux.Element != reflect.TypeOf(0) {
								t.Fatal("map iterator types")
							}
						} else if aux.Source.Kind() != reflect.String || aux.Key != reflect.TypeOf(0) || aux.Element != reflect.TypeOf(rune(0)) {
							t.Fatal("string iterator types")
						}
					case lookupAux:
						lookups++
						if aux.Source.Kind() == reflect.Map {
							if aux.Key != reflect.TypeOf("") || aux.Element != reflect.TypeOf(0) {
								t.Fatal("map lookup types")
							}
						} else if aux.Source.Kind() != reflect.String || aux.Element != reflect.TypeOf(byte(0)) {
							t.Fatal("string lookup types")
						}
					}
				}
			}
			if fields == 0 || indexes == 0 || slices == 0 || ranges != 2 || lookups == 0 {
				t.Fatalf("missing metadata: %d/%d/%d/%d/%d", fields, indexes, slices, ranges, lookups)
			}
			cases := []struct {
				name string
				args []value
				want value
			}{
				{"array", []value{[3]int{1, 2, 3}, 2}, 3}, {"index", []value{[]int{4}, 0}, 4}, {"text", []value{"ab", 1}, byte('b')},
				{"all", []value{[]int(nil)}, []int(nil)}, {"full", []value{[]int{1, 2, 3}, 1, 2, 2}, []int{2}},
				{"allocated", []value{2}, []int{1, 2}}, {"ranges", []value{map[string]int{"x": 2}, "a"}, 99},
			}
			for _, c := range cases {
				got, err := i.RunFunc(c.name, c.args...)
				if err != nil || !reflect.DeepEqual(got, c.want) {
					t.Fatalf("%s = %v, %v; want %v", c.name, got, err, c.want)
				}
			}
			failures := []struct {
				name string
				args []value
			}{
				{"index", []value{[]int(nil), 0}}, {"index", []value{[]int{1}, -1}}, {"array", []value{[3]int{}, 3}},
				{"text", []value{"", 0}}, {"full", []value{[]int{1}, 0, 1, 2}}, {"full", []value{[]int{1}, 1, 0, 1}}, {"allocated", []value{4}},
			}
			for _, c := range failures {
				if _, err := i.RunFunc(c.name, c.args...); err == nil {
					t.Fatalf("%s invalid bounds should fail", c.name)
				}
			}
		})
	}
}

func TestDescriptionStringLookup(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions), "string_lookup.go", "package main; func f() {}")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "f")
	// Older SSA producers may use Lookup for string indexing.
	instr := &ssa.Lookup{X: ssa.NewConst(constant.MakeString("ab"), types.Typ[types.String]), Index: ssa.NewConst(constant.MakeInt64(1), types.Typ[types.Int])}
	d := describeInstruction(compiler.testCompile(p), instr, instr.Operands(nil), nil)
	aux := d.Aux.(lookupAux)
	if aux.Source != reflect.TypeOf("") || aux.Key != reflect.TypeOf(0) || aux.Element != reflect.TypeOf(byte(0)) || aux.CommaOk {
		t.Fatalf("string lookup = %#v", aux)
	}
}

func TestDescriptionSideEffectMetadata(t *testing.T) {
	const source = `package main
func selectRecv(c chan int) int { select { case v := <-c: return v; default: return 0 } }
func selectSend(c chan int, v int) { select { case c <- v: default: } }
func send(c chan int, v int) { c <- v }
func store(p *int, v int) { *p = v }
func update(m map[string]int, v int) { m["x"] = v }
func panicf(x any) { panic(x) }
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions|mode), "side_effect_metadata.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			counts := map[obj.Opcode]int{}
			var sendStates, recvStates int
			for _, p := range i.funcs {
				for pc, d := range p.Code {
					switch v := compiler.testCompile(p).ssaInstrs[pc].(type) {
					case *ssa.Select:
						aux, ok := d.Aux.(selectAux)
						if !ok || len(aux.States) != len(v.States) || aux.Blocking != v.Blocking {
							t.Fatalf("select = %#v", d)
						}
						for j, state := range v.States {
							wantDir := reflect.SelectRecv
							if state.Dir == types.SendOnly {
								wantDir = reflect.SelectSend
							}
							if aux.States[j].Chan != i.preToType(state.Chan.Type()) || aux.States[j].Dir != wantDir {
								t.Fatalf("select state = %#v", aux.States[j])
							}
							if state.Send == nil && aux.States[j].Send != nil {
								t.Fatal("receive has send type")
							}
							if state.Send != nil && aux.States[j].Send != i.preToType(state.Send.Type()) {
								t.Fatal("send type mismatch")
							}
							if wantDir == reflect.SelectSend {
								if aux.States[j].Send == nil {
									t.Fatal("missing select send value type")
								}
								sendStates++
							} else {
								recvStates++
							}
						}
					case *ssa.Send:
						aux, ok := d.Aux.(sendAux)
						if !ok || aux.Chan != i.preToType(v.Chan.Type()) || aux.Value != i.preToType(v.X.Type()) {
							t.Fatalf("send = %#v", d)
						}
					case *ssa.Store:
						aux, ok := d.Aux.(storeAux)
						if !ok || aux.Address != i.preToType(v.Addr.Type()) || aux.Value != i.preToType(v.Val.Type()) {
							t.Fatalf("store = %#v", d)
						}
					case *ssa.MapUpdate:
						aux, ok := d.Aux.(mapUpdateAux)
						if !ok || aux.Map != i.preToType(v.Map.Type()) || aux.Key != i.preToType(v.Key.Type()) || aux.Value != i.preToType(v.Value.Type()) {
							t.Fatalf("map update = %#v", d)
						}
					case *ssa.Panic:
						aux, ok := d.Aux.(panicAux)
						if !ok || aux.Value != i.preToType(v.X.Type()) {
							t.Fatalf("panic = %#v", d)
						}
					default:
						continue
					}
					counts[d.Op]++
				}
			}
			for _, op := range []obj.Opcode{obj.OpSelect, obj.OpSend, obj.OpStore, obj.OpMapUpdate, obj.OpPanic} {
				if counts[op] == 0 {
					t.Fatalf("missing metadata opcode %d", op)
				}
			}
			if sendStates == 0 || recvStates == 0 {
				t.Fatalf("select directions not covered: send=%d receive=%d", sendStates, recvStates)
			}
			c := make(chan int, 1)
			if _, err := i.RunFunc("send", c, 7); err != nil {
				t.Fatal(err)
			}
			if got := <-c; got != 7 {
				t.Fatalf("sent %d", got)
			}
			m := map[string]int{}
			if _, err := i.RunFunc("update", m, 9); err != nil {
				t.Fatal(err)
			}
			if m["x"] != 9 {
				t.Fatalf("map update = %v", m)
			}
			v := 0
			if _, err := i.RunFunc("store", &v, 5); err != nil {
				t.Fatal(err)
			}
			if v != 5 {
				t.Fatalf("store = %d", v)
			}
			if got, err := i.RunFunc("selectRecv", make(chan int)); err != nil || got != 0 {
				t.Fatalf("select recv = %v, %v", got, err)
			}
			if _, err := i.RunFunc("selectSend", c, 11); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-c:
				if got != 11 {
					t.Fatalf("select sent %d, want 11", got)
				}
			default:
				t.Fatal("select send did not enqueue value")
			}
			// A full buffer must take the default arm without replacing its value.
			c <- 12
			if _, err := i.RunFunc("selectSend", c, 13); err != nil {
				t.Fatal(err)
			}
			if got := <-c; got != 12 {
				t.Fatalf("default select replaced buffered value with %d", got)
			}
			c <- 14
			if got, err := i.RunFunc("selectRecv", c); err != nil || got != 14 {
				t.Fatalf("ready select receive = %v, %v", got, err)
			}
			if _, err := i.RunFunc("panicf", "side-effect panic"); err == nil || !strings.Contains(err.Error(), "side-effect panic") {
				t.Fatalf("panic result = %v", err)
			}
		})
	}
}

func TestDescriptionClosureMetadata(t *testing.T) {
	const source = `package main
func noCapture(n int) int { f:=func(x int) int { return x+1 }; return f(n) }
func captures(a,b int) int { f:=func(x int) int { return x+a+b }; return f(3) }
func nested(a int) func(int) int { return func(x int) int { return x+a } }
func twoCaptures(a,b int) func(int) int { return func(x int) int { return x+a+b } }
func top() func(int) int { return func(x int) int { return x+1 } }
type Counter struct { Base int }
func (c Counter) Add(n int) int { return c.Base+n }
func method(n int) func(int) int { c:=Counter{Base:n};return c.Add }
`
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions), "closure_metadata.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var one, two, methods int
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		for pc, d := range p.Code {
			v, ok := compiled.ssaInstrs[pc].(*ssa.MakeClosure)
			if !ok {
				continue
			}
			aux, ok := d.Aux.(closureAux)
			if !ok || aux.Signature == nil {
				t.Fatalf("closure metadata = %#v", d)
			}
			fn, ok := v.Fn.(*ssa.Function)
			if !ok || fn.Signature == nil {
				t.Fatalf("closure target = %T", v.Fn)
			}
			if aux.Signature != i.preToType(v.Fn.Type()) || aux.Signature.NumIn() != fn.Signature.Params().Len() || aux.Signature.NumOut() != fn.Signature.Results().Len() {
				t.Fatalf("closure signature = %#v", aux)
			}
			if len(aux.Bindings) != len(v.Bindings) || len(aux.Bindings) != len(fn.FreeVars) {
				t.Fatalf("closure bindings = %#v", aux)
			}
			for j, binding := range v.Bindings {
				if aux.Bindings[j] < 0 || aux.Bindings[j] != compiled.regIndex(binding) {
					t.Fatalf("binding %d = %v", j, aux.Bindings[j])
				}
			}
			if p.metadata.shortName == "method" {
				methods++
			}
			switch len(aux.Bindings) {
			case 1:
				one++
			case 2:
				two++
			}
		}
	}
	if one == 0 || two == 0 || methods != 1 {
		t.Fatalf("capture cases = one:%d two:%d methods:%d", one, two, methods)
	}
	// No-capture literals use static SSA functions, so these cases test runtime
	// behavior without exercising MakeClosure metadata.
	for _, c := range []struct {
		name string
		args []value
		want value
	}{
		{"noCapture", []value{4}, 5}, {"captures", []value{2, 4}, 9},
	} {
		if got, err := i.RunFunc(c.name, c.args...); err != nil || got != c.want {
			t.Fatalf("%s = %v, %v; want %v", c.name, got, err, c.want)
		}
	}
	for _, c := range []struct {
		name string
		args []value
		want int
	}{
		{"nested", []value{7}, 10}, {"top", nil, 4}, {"method", []value{8}, 11},
	} {
		got, err := i.RunFunc(c.name, c.args...)
		if err != nil {
			t.Fatal(err)
		}
		fn, ok := got.(func(int) int)
		if !ok {
			t.Fatalf("%s returned %T", c.name, got)
		}
		if result := fn(3); result != c.want {
			t.Fatalf("%s(3) = %d, want %d", c.name, result, c.want)
		}
	}
}

func TestDescriptionCallSiteMetadata(t *testing.T) {
	const source = `package main
 type Value int
 func (v Value) Add(n int) int { return int(v)+n }
 type Adder interface { Add(int) int }
 func static(n int) int { return n+1 }
 func dynamic(f func(int)int,n int)int { return f(n) }
 func invoke(v Adder,n int)int {return v.Add(n)}
 func ordinary()int {return static(2)+invoke(Value(4),3)+dynamic(static,1)}
 func direct()int {return Value(4).Add(1)}
 func bound()int {v:=Value(4);f:=v.Add;return f(3)}
 func async()int { c:=make(chan int,1);go func(){c<-8}();return <-c }
 func delayed()(r int){defer func(){r++}();return 4}
 func builtinLen()int {s:=[]int{1,2};return len(s)}
 func deferredBuiltin()int {c:=make(chan int);defer close(c);return 1}
 `
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions|mode), "call_site.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			kinds := map[obj.CallKind]int{}
			ops := map[obj.Opcode]int{}
			var directCalls, boundCalls int
			for _, p := range i.funcs {
				compiled := compiler.testCompile(p)
				for pc, d := range p.Code {
					var call *ssa.CallCommon
					var aux callSiteAux
					switch v := compiled.ssaInstrs[pc].(type) {
					case *ssa.Call:
						call = &v.Call
						base := instructionCallMetadata(d.Aux)
						aux = base.callSiteAux
					case *ssa.Go:
						call = &v.Call
						base := instructionCallMetadata(d.Aux)
						aux = base.callSiteAux
					case *ssa.Defer:
						call = &v.Call
						base := instructionCallMetadata(d.Aux)
						aux = base.callSiteAux
					default:
						continue
					}
					kinds[aux.Kind]++
					ops[d.Op]++
					if aux.Target != descriptionRegister(compiled, call.Value) || len(aux.Arguments) != len(call.Args) {
						t.Fatalf("call register layout = %#v", aux)
					}
					for j, arg := range call.Args {
						if aux.Arguments[j] != compiled.regIndex(arg) {
							t.Fatal("argument register mismatch")
						}
					}
					if b, ok := call.Value.(*ssa.Builtin); ok {
						if aux.Kind != callBuiltin || aux.Name != b.Name() || aux.Signature != nil {
							t.Fatalf("builtin metadata = %#v", aux)
						}
					} else {
						if aux.Signature == nil || aux.Signature.Kind() != reflect.Func {
							t.Fatalf("function signature = %#v", aux)
						}
						switch {
						case call.IsInvoke():
							if aux.Kind != callInvoke || aux.Name != call.Method.Id() || aux.Target < 0 {
								t.Fatalf("invoke = %#v", aux)
							}
						default:
							if aux.Signature.NumIn() != len(aux.Arguments) {
								t.Fatalf("%s: signature %v has %d inputs for %d arguments", p.metadata.name, aux.Signature, aux.Signature.NumIn(), len(aux.Arguments))
							}
							if p.metadata.shortName == "direct" {
								directCalls++
								if aux.Kind != callStatic || aux.Signature.NumIn() != 2 {
									t.Fatalf("direct method = %#v", aux)
								}
							}
							if p.metadata.shortName == "bound" {
								boundCalls++
								if aux.Kind != callDynamic || aux.Signature.NumIn() != 1 {
									t.Fatalf("bound method = %#v", aux)
								}
							}
							_, static := call.Value.(*ssa.Function)
							want := callDynamic
							if static {
								want = callStatic
							}
							if aux.Kind != want || aux.Name != "" {
								t.Fatalf("call kind = %#v", aux)
							}
						}
						if p.metadata.shortName == "dynamic" && (aux.Kind != callDynamic || aux.Signature != reflect.TypeOf(func(int) int { return 0 })) {
							t.Fatal("dynamic signature mismatch")
						}
					}
				}
			}
			if directCalls != 1 || boundCalls != 1 {
				t.Fatalf("method call coverage direct=%d bound=%d", directCalls, boundCalls)
			}
			for _, kind := range []obj.CallKind{callStatic, callDynamic, callBuiltin, callInvoke} {
				if kinds[kind] == 0 {
					t.Fatalf("missing kind %d", kind)
				}
			}
			for _, op := range []obj.Opcode{obj.OpCall, obj.OpGo, obj.OpDefer} {
				if ops[op] == 0 {
					t.Fatalf("missing call opcode %d", op)
				}
			}
			for _, c := range []struct {
				name string
				want int
			}{{"direct", 5}, {"bound", 7}, {"ordinary", 12}, {"async", 8}, {"delayed", 5}, {"builtinLen", 2}, {"deferredBuiltin", 1}} {
				if got, err := i.RunFunc(c.name); err != nil || got != c.want {
					t.Fatalf("%s = %v, %v; want %d", c.name, got, err, c.want)
				}
			}
		})
	}
}

func TestControlDescriptionExecution(t *testing.T) {
	const source = `package main
 import "runtime"
 type flag bool
 func branch(v flag) int { if v { return 7 }; return 9 }
 func named(n int) int { return branch(flag(n > 0)) }
 func constant(n int) int { for { if true { break } }; return n }
 func choosePointer(n int) int { a,b:=new(int),new(int); *a=7; *b=9; p:=a; if n>0 { p=b }; runtime.GC(); return *p }
 func swap(n int) int { a,b:=1,2; for j:=0;j<n;j++ { a,b=b,a }; return a*10+b }
 func choose(n int) int { x:=3; if n>0 { x=4 } else if n<0 { x=5 };return x }
 `
	for _, descriptionMode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("descriptions=%v/mode=%v", descriptionMode, extra), func(t *testing.T) {
				mode := DisableMemo | extra | descriptionMode
				i, err := NewContext(mode).LoadInterp("control_description.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				gcFunctions := 0
				for _, p := range i.funcs {
					if len(p.gcRegs) > 0 {
						gcFunctions++
					}
					if descriptionMode != 0 {
						for pc, d := range p.Code {
							if d.Op != obj.OpJump && d.Op != obj.OpIf && d.Op != obj.OpPhi {
								continue
							}
							executor := makeInstruction(nil, d)
							if executor == nil {
								t.Fatalf("pc %d: control builder mismatch", pc)
							}
							if descriptionMode&EnableInstructionExecution != 0 {
								name := runtime.FuncForPC(reflect.ValueOf(p.Instrs[pc]).Pointer()).Name()
								helper := "makeInstruction"
								if got, want := strings.Contains(name, helper), descriptionMode&EnableInstructionExecution != 0; got != want {
									t.Fatalf("pc %d: installed %s, description executor=%t, want %t", pc, name, got, want)
								}
							}
						}
					}
					if descriptionMode == 0 && len(p.Code) != 0 {
						t.Fatal("default path generated descriptions")
					}
					if descriptionMode != 0 && len(p.Code) != len(p.Instrs) {
						t.Fatal("description PC count mismatch")
					}
				}
				if extra&ExperimentalSupportGC != 0 && (!i.gcEnabled || gcFunctions == 0) {
					t.Fatal("GC plan was not built")
				}
				for _, c := range []struct {
					name string
					arg  int
					want int
				}{
					{"swap", 0, 12}, {"swap", 1, 21}, {"swap", 10, 12}, {"swap", 11, 21},
					{"choose", 0, 3}, {"choose", 1, 4}, {"choose", -1, 5},
					{"named", 0, 9}, {"named", 1, 7}, {"constant", 42, 42},
					{"choosePointer", 0, 7}, {"choosePointer", 1, 9},
				} {
					if got, err := i.RunFunc(c.name, c.arg); err != nil || got != c.want {
						t.Fatalf("%s(%d)=%v,%v;want %d", c.name, c.arg, got, err, c.want)
					}
				}
			})
		}
	}
}

func TestControlDescriptionBranchAndPhi(t *testing.T) {
	// A named bool must use the runtime boolean accessor.
	type flag bool
	for _, condition := range []value{true, false, flag(true), flag(false)} {
		d := typedInstruction{Op: obj.OpIf, Args: []register{0}, Aux: ifAux{Targets: [2]int32{1, 2}}}
		execute := makeInstruction(nil, d)
		p := &function{}
		p.Blocks = []int{0, 4, 8}
		fr := &frame{pfn: p, stack: []value{condition}}
		execute(fr)
		want := int32(8)
		if reflect.ValueOf(condition).Bool() {
			want = 4
		}
		if fr.ipc != want {
			t.Fatalf("condition %v: pc=%d want %d", condition, fr.ipc, want)
		}
	}
	jump := makeInstruction(nil, typedInstruction{Op: obj.OpJump, Aux: jumpAux{Target: 1}})
	if false {
		t.Fatal("missing Jump executor")
	}
	p := &function{}
	p.Blocks = []int{0, 4}
	jumpFrame := &frame{pfn: p, block: 0}
	jump(jumpFrame)
	if jumpFrame.ipc != 4 || jumpFrame.block != 1 || jumpFrame.pred != 0 {
		t.Fatalf("Jump state: pc=%d block=%d pred=%d", jumpFrame.ipc, jumpFrame.block, jumpFrame.pred)
	}
	d := typedInstruction{Op: obj.OpPhi, Aux: phiAux{Preds: []int32{1}, Results: []register{0, 1}, Edges: [][]register{{1}, {0}}}}
	execute := makeInstruction(nil, d)
	fr := &frame{pred: 1, stack: []value{1, 2}}
	execute(fr)
	if fr.reg(0) != 2 || fr.reg(1) != 1 {
		t.Fatal("Phi assignment is not parallel")
	}
	fr.pred = 99
	execute(fr)
	if fr.reg(0) != 2 || fr.reg(1) != 1 {
		t.Fatal("unknown predecessor changed registers")
	}
}

func BenchmarkControlDescription(b *testing.B) {
	for _, descriptions := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		mode := DisableMemo | descriptions
		b.Run(fmt.Sprintf("descriptions=%v", descriptions), func(b *testing.B) {
			b.Run("execute", func(b *testing.B) {
				ctx := NewContext(mode)
				ctx.SetLeastCallForEnablePool(0)
				i, err := ctx.LoadInterp("control_bench.go", executionDescriptionSource)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if got, err := i.RunFunc("phi"); err != nil || got != 42 {
						b.Fatalf("phi = %v, %v", got, err)
					}
				}
			})
			b.Run("load", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					i, err := NewContext(mode).LoadInterp("control_bench.go", executionDescriptionSource)
					if err != nil {
						b.Fatal(err)
					}
					i.UnsafeRelease()
				}
			})
		})
	}
}

func TestControlDescriptionIfSpecialization(t *testing.T) {
	for _, want := range []bool{false, true} {
		instr := &ssa.If{Cond: ssa.NewConst(constant.MakeBool(want), types.Typ[types.Bool])}
		d := describeInstruction(&compileFunction{}, instr, instr.Operands(nil), nil)
		aux := d.Aux.(ifAux)
		if !aux.Constant || aux.Condition != want || !aux.BasicBool {
			t.Fatalf("constant metadata: %#v", aux)
		}
		aux.Targets = [2]int32{1, 2}
		d.Aux = aux
		execute := makeInstruction(nil, d)
		p := &function{}
		p.Blocks = []int{0, 4, 8}
		fr := &frame{pfn: p}
		execute(fr)
		expected := int32(8)
		if want {
			expected = 4
		}
		if fr.ipc != expected {
			t.Fatalf("constant %t: PC %d, want %d", want, fr.ipc, expected)
		}
	}
	for _, basic := range []bool{false, true} {
		for _, condition := range []bool{false, true} {
			d := typedInstruction{Op: obj.OpIf, Args: []register{0}, Aux: ifAux{Targets: [2]int32{1, 2}, BasicBool: basic}}
			execute := makeInstruction(nil, d)
			p := &function{}
			p.Blocks = []int{0, 4, 8}
			fr := &frame{pfn: p, stack: []value{condition}}
			execute(fr)
			want := int32(8)
			if condition {
				want = 4
			}
			if fr.ipc != want {
				t.Fatalf("basic=%t condition=%t: PC %d want %d", basic, condition, fr.ipc, want)
			}
		}
	}
}

func BenchmarkControlDescriptionBranch(b *testing.B) {
	const source = `package main
 type flag bool
 func basic(v bool) int { if v { return 7 }; return 9 }
 func named(v flag) int { if v { return 7 }; return 9 }
 func loop() int { n:=0; for j:=0;j<100;j++ { if j&1==0 { n+=1 } else { n+=2 } }; return n }
 `
	for _, descriptions := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		mode := DisableMemo | descriptions
		for _, name := range []string{"basic", "named", "loop"} {
			b.Run(fmt.Sprintf("descriptions=%v/%s", descriptions, name), func(b *testing.B) {
				ctx := NewContext(mode)
				ctx.SetLeastCallForEnablePool(0)
				i, err := ctx.LoadInterp("branch_bench.go", source)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				args := []value{true}
				want := 7
				if name == "loop" {
					args = nil
					want = 150
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if got, err := i.RunFunc(name, args...); err != nil || got != want {
						b.Fatalf("%v %v", got, err)
					}
				}
			})
		}
	}
}

func TestControlDescriptionWithoutBlock(t *testing.T) {
	jump := describeInstruction(&compileFunction{}, &ssa.Jump{}, nil, nil)
	if aux, ok := jump.Aux.(jumpAux); jump.Op != obj.OpJump || !ok || aux.Target != 0 {
		t.Fatalf("Jump without block: %#v", jump)
	}
	branch := describeInstruction(&compileFunction{}, &ssa.If{Cond: ssa.NewConst(constant.MakeBool(true), types.Typ[types.Bool])}, nil, nil)
	if aux, ok := branch.Aux.(ifAux); branch.Op != obj.OpIf || !ok || aux.Targets != [2]int32{} || !aux.Constant || !aux.Condition {
		t.Fatalf("If without block: %#v", branch)
	}
}

func TestValueDescriptionExecution(t *testing.T) {
	const source = `package main
 type number int
 type flag bool
 func calc(x int) int { return (x+3)*(10-x)-(-x) }
 func left(x int) int { return 4*x+7-x }
 func negate(x bool) bool { return !x }
 func named(x int) int { n:=number(x); return int(n+3) }
 func namedBool(x bool) bool { return bool(!flag(x)) }
 func divide(x int) int { return 12/x }
 func shift(x int) int { return x<<2 }
 func compare(x int) bool { return x<3 }
 func mixed(x int, n uint8) int { return x<<n }
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("value_execution.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				built := 0
				fallback := 0
				for _, p := range i.funcs {
					for pc, d := range p.Code {
						if d.Op != obj.OpBinOp && d.Op != obj.OpUnOp {
							continue
						}
						switch aux := d.Aux.(type) {
						case binaryOpAux:
							if aux.Type == nil || aux.RightType == nil {
								t.Fatal("missing binary operand types")
							}
							for j, constant := range aux.Constant {
								if constant && !reflect.DeepEqual(aux.Values[j], p.stack[d.Args[j]]) {
									t.Fatal("constant value mismatch")
								}
							}
							if aux.Op == token.LSS && aux.Type != reflect.TypeFor[int]() {
								t.Fatal("comparison records result type instead of operand type")
							}
						case unaryOpAux:
							if aux.Type == nil {
								t.Fatal("missing unary operand type")
							}
						}
						supported := makeInstruction(nil, d)
						name := runtime.FuncForPC(reflect.ValueOf(p.Instrs[pc]).Pointer()).Name()
						if got, want := (strings.Contains(name, "makeInstruction") || strings.Contains(name, "makeBinaryInstruction") || strings.Contains(name, "makeUnaryInstruction")), supported != nil && mode&EnableInstructionExecution != 0; got != want {
							t.Fatalf("pc %d executor %s, want described=%t", pc, name, want)
						}
						if supported != nil {
							built++
						} else {
							fallback++
						}
					}
				}
				if mode != 0 && built == 0 {
					t.Fatalf("supported=%d fallback=%d", built, fallback)
				}
				for _, c := range []struct {
					name      string
					arg, want value
				}{
					{"calc", 0, 30}, {"calc", 5, 45}, {"calc", -3, -3}, {"left", 2, 13}, {"negate", true, false}, {"negate", false, true},
					{"named", 4, 7}, {"namedBool", true, false}, {"divide", 3, 4}, {"shift", 3, 12}, {"compare", 2, true}, {"compare", 4, false},
				} {
					if got, err := i.RunFunc(c.name, c.arg); err != nil || got != c.want {
						t.Fatalf("%s(%v)=%v,%v want %v", c.name, c.arg, got, err, c.want)
					}
				}
			})
		}
	}
}

func TestValueDescriptionConstants(t *testing.T) {
	for _, op := range []token.Token{token.ADD, token.SUB, token.MUL} {
		for _, constants := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			aux := binaryOpAux{Op: op, Type: reflect.TypeFor[int](), Constant: constants, Values: [2]value{7, 3}}
			d := typedInstruction{Op: obj.OpBinOp, Result: 2, Args: []register{0, 1}, Aux: aux}
			execute := makeInstruction(nil, d)
			if execute == nil {
				t.Fatal("missing executor")
			}
			x, y := 11, 5
			if constants[0] {
				x = 7
			}
			if constants[1] {
				y = 3
			}
			want := x + y
			if op == token.SUB {
				want = x - y
			}
			if op == token.MUL {
				want = x * y
			}
			fr := &frame{stack: []value{11, 5, nil}}
			execute(fr)
			if fr.reg(2) != want {
				t.Fatalf("%v constants=%v got %v want %v", op, constants, fr.reg(2), want)
			}
		}
	}
	for _, c := range []struct {
		op          token.Token
		typ         reflect.Type
		input, want value
	}{{token.SUB, reflect.TypeFor[int](), 7, -7}, {token.NOT, reflect.TypeFor[bool](), true, false}} {
		execute := makeInstruction(nil, typedInstruction{Op: obj.OpUnOp, Result: 0, Args: []register{-1}, Aux: unaryOpAux{Op: c.op, Type: c.typ, Constant: true, Value: c.input}})
		if execute == nil {
			t.Fatal("missing unary executor")
		}
		fr := &frame{stack: []value{nil}}
		execute(fr)
		if fr.reg(0) != c.want {
			t.Fatalf("got %v want %v", fr.reg(0), c.want)
		}
	}
}

func TestValueDescriptionIntOverflow(t *testing.T) {
	max := int(^uint(0) >> 1)
	min := -max - 1
	for _, c := range []struct {
		op         token.Token
		x, y, want int
	}{{token.ADD, max, 1, min}, {token.SUB, min, 1, max}, {token.MUL, max, 2, -2}} {
		execute := makeInstruction(nil, typedInstruction{Op: obj.OpBinOp, Result: 2, Args: []register{0, 1}, Aux: binaryOpAux{Op: c.op, Type: reflect.TypeFor[int]()}})
		fr := &frame{stack: []value{c.x, c.y, nil}}
		execute(fr)
		if fr.reg(2) != c.want {
			t.Fatalf("%v: %v want %v", c.op, fr.reg(2), c.want)
		}
	}
	execute := makeInstruction(nil, typedInstruction{Op: obj.OpUnOp, Result: 1, Args: []register{0}, Aux: unaryOpAux{Op: token.SUB, Type: reflect.TypeFor[int]()}})
	fr := &frame{stack: []value{min, nil}}
	execute(fr)
	if fr.reg(1) != min {
		t.Fatalf("negate min: %v", fr.reg(1))
	}
}

func BenchmarkValueDescription(b *testing.B) {
	const source = `package main
 func calc(x int) int { for j:=0;j<100;j++ { x=x*3+7-x }; return x }
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			ctx := NewContext(DisableMemo | mode)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("value_bench.go", source)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := i.RunFunc("calc", 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestBinaryDescriptionMatrix(t *testing.T) {
	groups := []struct {
		types []string
		ops   []string
	}{
		{[]string{"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr"}, []string{"+", "-", "*", "/", "%", "&", "|", "^", "&^", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"float32", "float64"}, []string{"+", "-", "*", "/", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"complex64", "complex128"}, []string{"+", "-", "*", "/", "==", "!="}},
		{[]string{"string"}, []string{"+", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"bool"}, []string{"==", "!="}},
	}
	var source strings.Builder
	source.WriteString("package main\n")
	var names []string
	for _, g := range groups {
		for _, typ := range g.types {
			for _, named := range []bool{false, true} {
				tname := typ
				if named {
					tname = "named" + typ
					fmt.Fprintf(&source, "type %s %s\n", tname, typ)
				}
				fmt.Fprintf(&source, "func id%s(v %s) %s {return v}\n", tname, tname, tname)
				x, y := "7", "3"
				if typ == "string" {
					x, y = `"ab"`, `"cd"`
				}
				if typ == "bool" {
					x, y = "true", "false"
				}
				for _, op := range g.ops {
					for _, shape := range []string{"x OP y", "X OP y", "x OP Y", "X OP Y"} {
						name := fmt.Sprintf("binary%d", len(names))
						names = append(names, name)
						expr := strings.NewReplacer("OP", op, "X", tname+"("+x+")", "Y", tname+"("+y+")").Replace(shape)
						fmt.Fprintf(&source, "func %s() interface{} { x,y:=id%s(%s(%s)),id%s(%s(%s)); _,_=x,y;return %s }\n", name, tname, tname, x, tname, tname, y, expr)
					}
				}
			}
		}
	}
	// Exercise every left/right shift-kind pair, including named operand types.
	ints := groups[0].types
	for _, left := range ints {
		for _, right := range ints {
			for _, op := range []string{"<<", ">>"} {
				for _, shape := range []string{"x OP y", "X OP y", "x OP Y", "X OP Y"} {
					name := fmt.Sprintf("binary%d", len(names))
					names = append(names, name)
					expr := strings.NewReplacer("OP", op, "X", "named"+left+"(7)", "Y", "named"+right+"(2)").Replace(shape)
					fmt.Fprintf(&source, "func %s() interface{} {x,y:=idnamed%s(7),idnamed%s(2);_,_=x,y;return %s}\n", name, left, right, expr)
				}
			}
		}
	}
	load := func(mode Mode) *Interp {
		i, err := NewContext(DisableMemo|mode).LoadInterp("binary_matrix.go", source.String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(i.UnsafeRelease)
		return i
	}
	baseline := load(0)
	want := make([]string, len(names))
	for j, name := range names {
		v, err := baseline.RunFunc(name)
		if err != nil {
			t.Fatal(err)
		}
		want[j] = fmt.Sprint(v)
	}
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution, EnableBytecodeDispatch} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i := load(mode)
			count := 0
			for _, p := range i.funcs {
				for pc, d := range p.Code {
					if d.Op == obj.OpBinOp {
						count++
						execute := makeInstruction(nil, d)
						if execute == nil {
							t.Fatalf("unsupported BinOp at %d", pc)
						}
						name := runtime.FuncForPC(reflect.ValueOf(p.Instrs[pc]).Pointer()).Name()
						if strings.Contains(name, "makeBinaryInstruction") != (mode&EnableInstructionExecution != 0) {
							t.Fatalf("wrong executor %s", name)
						}
					}
				}
			}
			if count == 0 {
				t.Fatal("no binary instructions tested")
			}
			for j, name := range names {
				v, err := i.RunFunc(name)
				if err != nil || fmt.Sprint(v) != want[j] {
					t.Fatalf("%s=%v,%v want %s", name, v, err, want[j])
				}
			}
		})
	}
}

func TestBinaryDescriptionRuntimeEdges(t *testing.T) {
	const source = `package main
 type A [2]int
 type S struct{ X int }
 func edges() bool {
	a,b:=A{1,2},[2]int{1,2};s,t:=S{3},S{3};x:=1;p,q:=&x,&x
	ch:=make(chan int);var r <-chan int=ch
	var sl []int;var m map[int]int;var f func();var i interface{};var j interface{}
	return a==b && s==t && p==q && ch==r && sl==nil && m==nil && f==nil && i==j && !(a!=b) && !(ch!=r)
 }
 func zero() (ok bool) { defer func(){ok=recover()!=nil}(); x:=0; _=7/x;return }
 func negative(n int) (ok bool) { defer func(){ok=recover()!=nil}();x:=7;_=x<<n;return }
 func ifacePanic() (ok bool) {defer func(){ok=recover()!=nil}();var x interface{}=[]int{1};var y interface{}=[]int{1};_=x==y;return}
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("binary_edges.go", source)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"edges", "zero", "negative", "ifacePanic"} {
			args := []value(nil)
			if name == "negative" {
				args = []value{-1}
			}
			if got, err := i.RunFunc(name, args...); err != nil || got != true {
				t.Fatalf("mode %v %s=%v,%v", mode, name, got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestUnaryDescriptionExecution(t *testing.T) {
	const source = `package main
 import "runtime"
 type N int16
 type B bool
 var global=7
 var channel=make(chan int,1)
 func arithmetic() bool {a:=N(3);b:=B(true);return -a==N(-3) && ^a==N(-4) && !b==B(false)}
 func deref() int {p:=new(int);*p=5;return *p+global}
 func nilPointer() (ok bool) {defer func(){ok=recover()!=nil}();var p *int;return *p==0}
 func receive() bool {ch:=make(chan N,1);ch<-N(9);v,ok:=<-ch;close(ch);zero,open:=<-ch;runtime.GC();return v==9&&ok&&zero==0&&!open}
 func single() int {ch:=make(chan int,1);ch<-7;v:=<-ch;close(ch);return v+<-ch}
 func globalReceive() int {channel<-11;return <-channel}
 func skipped() int {var p *[3]int;n:=0;for j:=range *p {n+=j};return n}
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution, EnableBytecodeDispatch} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("%v/%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("unary_execution.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				if _, err := i.RunFunc("init"); err != nil {
					t.Fatal(err)
				}
				for _, p := range i.funcs {
					for pc, d := range p.Code {
						if d.Op == obj.OpUnOp {
							execute := makeInstruction(nil, d)
							if execute == nil {
								t.Fatal("unsupported unary")
							}
							name := runtime.FuncForPC(reflect.ValueOf(p.Instrs[pc]).Pointer()).Name()
							if strings.Contains(name, "makeUnaryInstruction") != (mode&EnableInstructionExecution != 0) {
								t.Fatalf("wrong executor %s", name)
							}
						}
					}
				}
				for _, c := range []struct {
					name string
					want value
				}{{"arithmetic", true}, {"deref", 12}, {"nilPointer", true}, {"receive", true}, {"single", 7}, {"globalReceive", 11}, {"skipped", 3}} {
					if got, err := i.RunFunc(c.name); err != nil || got != c.want {
						t.Fatalf("%s=%v,%v want %v", c.name, got, err, c.want)
					}
				}
			})
		}
	}
}

func TestUnaryDescriptionTypeMatrix(t *testing.T) {
	var source strings.Builder
	source.WriteString("package main\n")
	var names []string
	for _, typ := range []string{"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "complex64", "complex128", "bool"} {
		for _, named := range []bool{false, true} {
			tname := typ
			if named {
				tname = "N" + typ
				fmt.Fprintf(&source, "type %s %s\n", tname, typ)
			}
			fmt.Fprintf(&source, "func id%s(x %s) %s {return x}\n", tname, tname, tname)
			ops := []string{"-"}
			v := "3"
			switch {
			case typ == "bool":
				ops = []string{"!"}
				v = "true"
			case strings.HasPrefix(typ, "int") || strings.HasPrefix(typ, "uint"):
				ops = append(ops, "^")
			}
			for _, op := range ops {
				for _, constant := range []bool{false, true} {
					name := fmt.Sprintf("unary%d", len(names))
					names = append(names, name)
					expr := "x"
					if constant {
						expr = tname + "(" + v + ")"
					}
					// Unsigned constant negation is rejected by the language; dynamic negation wraps.
					if constant && strings.HasPrefix(typ, "uint") && op == "-" {
						names = names[:len(names)-1]
						continue
					}
					fmt.Fprintf(&source, "func %s() interface{} {x:=id%s(%s);_=x;return %s%s}\n", name, tname, v, op, expr)
				}
			}
		}
	}
	var want []string
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("unary_matrix.go", source.String())
		if err != nil {
			t.Fatal(err)
		}
		for j, name := range names {
			v, err := i.RunFunc(name)
			if err != nil {
				t.Fatal(err)
			}
			got := fmt.Sprint(v)
			if mode == 0 {
				want = append(want, got)
			} else if got != want[j] {
				t.Fatalf("%s=%v want %s", name, v, want[j])
			}
		}
		i.UnsafeRelease()
	}
}

// Exercise builder-only constant specializations that SSA normally folds away.
func TestBinaryDescriptionConstantSpecializations(t *testing.T) {
	groups := []struct{ types, ops []string }{
		{[]string{"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr"}, []string{"+", "-", "*", "/", "%", "&", "|", "^", "&^", "<<", ">>", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"float32", "float64"}, []string{"+", "-", "*", "/", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"complex64", "complex128"}, []string{"+", "-", "*", "/", "==", "!="}},
		{[]string{"string"}, []string{"+", "<", "<=", ">", ">=", "==", "!="}},
		{[]string{"bool"}, []string{"==", "!="}},
	}
	var source strings.Builder
	source.WriteString("package main\n")
	for _, g := range groups {
		for _, typ := range g.types {
			for _, named := range []bool{false, true} {
				tname := typ
				if named {
					tname = "C" + typ
					fmt.Fprintf(&source, "type %s %s\n", tname, typ)
				}
				for j, op := range g.ops {
					fmt.Fprintf(&source, "func f%s%d(x,y %s) interface{} {return x %s y}\n", tname, j, tname, op)
				}
			}
		}
	}
	integers := groups[0].types
	for _, left := range integers {
		for _, right := range integers {
			for _, op := range []string{"<<", ">>"} {
				fmt.Fprintf(&source, "func shift%s%s%d(x C%s,y C%s) interface{} {return x %s y}\n", left, right, len(source.String()), left, right, op)
				fmt.Fprintf(&source, "func basic%s%s%d(x %s,y %s) interface{} {return x %s y}\n", left, right, len(source.String()), left, right, op)
			}
		}
	}

	i, err := NewContext(DisableMemo|EnableInstructionDescriptions).LoadInterp("binary_constants.go", source.String())
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	operand := func(typ reflect.Type, n int) value {
		v := reflect.New(typ).Elem()
		switch typ.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v.SetInt(int64(n))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			v.SetUint(uint64(n))
		case reflect.Float32, reflect.Float64:
			v.SetFloat(float64(n))
		case reflect.Complex64, reflect.Complex128:
			v.SetComplex(complex(float64(n), 1))
		case reflect.String:
			v.SetString(fmt.Sprint(n))
		case reflect.Bool:
			v.SetBool(n == 7)
		default:
			t.Fatalf("unsupported %v", typ)
		}
		return v.Interface()
	}
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			if d.Op != obj.OpBinOp {
				continue
			}
			aux := d.Aux.(binaryOpAux)
			x, y := operand(aux.Type, 7), operand(aux.RightType, 3)
			stack := append([]value(nil), p.stack...)
			stack[d.Args[0]], stack[d.Args[1]] = x, y
			fr := &frame{pfn: p, stack: stack}
			p.Instrs[pc](fr)
			want := fr.reg(d.Result)
			for _, c := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
				aux.Constant = c
				aux.Values = [2]value{x, y}
				d.Aux = aux
				execute := makeInstruction(nil, d)
				if execute == nil {
					t.Fatal("missing binary executor")
				}
				fr.stack = append([]value(nil), stack...)
				execute(fr)
				if !reflect.DeepEqual(fr.reg(d.Result), want) {
					t.Fatalf("closure result=%v want %v", fr.reg(d.Result), want)
				}
				fr.stack = append([]value(nil), stack...)
				executeBinaryDispatch(fr, &d)
				if !reflect.DeepEqual(fr.reg(d.Result), want) {
					t.Fatalf("%v %v constants=%v: %v want %v", aux.Type, aux.Op, c, fr.reg(d.Result), want)
				}
				if plan := bindScalarDispatch(&d); plan != nil {
					fr.stack = append([]value(nil), stack...)
					plan.run(fr, plan)
					if !reflect.DeepEqual(fr.reg(d.Result), want) {
						t.Fatalf("specialized result=%v want %v", fr.reg(d.Result), want)
					}
				}
			}
		}
	}
}

func TestUnaryDescriptionConstantSpecializations(t *testing.T) {
	var source strings.Builder
	source.WriteString("package main\n")
	for _, typ := range []string{"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "complex64", "complex128", "bool"} {
		for _, named := range []bool{false, true} {
			name := typ
			if named {
				name = "U" + typ
				fmt.Fprintf(&source, "type %s %s\n", name, typ)
			}
			ops := []string{"-"}
			if typ == "bool" {
				ops = []string{"!"}
			} else if strings.HasPrefix(typ, "int") || strings.HasPrefix(typ, "uint") {
				ops = append(ops, "^")
			}
			for j, op := range ops {
				fmt.Fprintf(&source, "func unary%s%d(x %s) interface{} {return %sx}\n", name, j, name, op)
			}
		}
	}
	i, err := NewContext(DisableMemo|EnableInstructionDescriptions).LoadInterp("unary_constants.go", source.String())
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			if d.Op != obj.OpUnOp || (d.Aux.(unaryOpAux).Op != token.SUB && d.Aux.(unaryOpAux).Op != token.XOR && d.Aux.(unaryOpAux).Op != token.NOT) {
				continue
			}
			aux := d.Aux.(unaryOpAux)
			v := reflect.New(aux.Type).Elem()
			switch aux.Type.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				v.SetInt(3)
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
				v.SetUint(3)
			case reflect.Float32, reflect.Float64:
				v.SetFloat(3.5)
			case reflect.Complex64, reflect.Complex128:
				v.SetComplex(3 + 2i)
			case reflect.Bool:
				v.SetBool(true)
			default:
				t.Fatal(aux.Type)
			}
			stack := append([]value(nil), p.stack...)
			stack[d.Args[0]] = v.Interface()
			fr := &frame{pfn: p, stack: stack}
			p.Instrs[pc](fr)
			want := fr.reg(d.Result)
			for _, c := range []bool{false, true} {
				aux.Constant = c
				aux.Value = v.Interface()
				d.Aux = aux
				execute := makeInstruction(nil, d)
				if execute == nil {
					t.Fatal("missing unary executor")
				}
				fr.stack = append([]value(nil), stack...)
				execute(fr)
				if !reflect.DeepEqual(fr.reg(d.Result), want) {
					t.Fatalf("closure result=%v want %v", fr.reg(d.Result), want)
				}
				fr.stack = append([]value(nil), stack...)
				executeUnaryDispatch(fr, &d)
				if !reflect.DeepEqual(fr.reg(d.Result), want) {
					t.Fatalf("%v %v constant=%t got %v want %v", aux.Type, aux.Op, c, fr.reg(d.Result), want)
				}
				if plan := bindScalarDispatch(&d); plan != nil {
					fr.stack = append([]value(nil), stack...)
					plan.run(fr, plan)
					if !reflect.DeepEqual(fr.reg(d.Result), want) {
						t.Fatalf("specialized result=%v want %v", fr.reg(d.Result), want)
					}
				}
			}
		}
	}
}

func TestUnaryDescriptionGlobalReceive(t *testing.T) {
	for _, global := range []bool{false, true} {
		for _, comma := range []bool{false, true} {
			for _, closed := range []bool{false, true} {
				ch := make(chan int, 1)
				if closed {
					close(ch)
				} else {
					ch <- 9
				}
				d := typedInstruction{Op: obj.OpUnOp, Result: 1, Args: []register{0}, Aux: unaryOpAux{Op: token.ARROW, Type: reflect.TypeFor[chan int](), Global: global, CommaOk: comma, Value: ch}}
				execute := makeInstruction(nil, d)
				if execute == nil {
					t.Fatal("missing receive")
				}
				p := &function{}
				p.Interp = &Interp{}
				fr := &frame{pfn: p, stack: []value{ch, nil}}
				execute(fr)
				var want value = 9
				if closed {
					want = 0
				}
				if comma {
					want = tuple{want, !closed}
				}
				if !reflect.DeepEqual(fr.reg(1), want) {
					t.Fatalf("global=%t comma=%t closed=%t: %v want %v", global, comma, closed, fr.reg(1), want)
				}
			}
		}
	}
}

func TestEmptyPhiDescription(t *testing.T) {
	for _, aux := range []phiAux{{}, {Results: []register{0}}, {Edges: [][]register{{0}}}} {
		execute := makeInstruction(nil, typedInstruction{Op: obj.OpPhi, Aux: aux})
		if execute == nil {
			t.Fatal("empty Phi returned nil executor")
		}
		fr := &frame{stack: []value{1}}
		execute(fr)
		if fr.phiVals != nil || fr.reg(0) != 1 {
			t.Fatalf("empty Phi changed frame: %#v", fr)
		}
	}
}

func TestPhiDirectAssignment(t *testing.T) {
	for _, c := range phiDirectAssignmentCases {
		if len(c.results) == 0 || len(c.edges) == 0 {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			preds := make([]int32, len(c.edges[0]))
			for j := range preds {
				preds[j] = int32(j + 1)
			}
			execute := makeInstruction(nil, typedInstruction{Op: obj.OpPhi, Aux: phiAux{Results: c.results, Edges: c.edges, Preds: preds}})
			unknown := &frame{pred: -1, stack: []value{10, 20, 30, 40}}
			execute(unknown)
			if !reflect.DeepEqual(unknown.stack, []value{10, 20, 30, 40}) || unknown.phiVals != nil {
				t.Fatal("unknown predecessor changed frame")
			}
			for j, pred := range preds {
				initial := []value{10, 20, 30, 40}
				fr := &frame{pred: pred, stack: append([]value(nil), initial...)}
				execute(fr)
				for k, result := range c.results {
					if fr.reg(result) != initial[c.edges[k][j]] {
						t.Fatalf("pred %d result %d=%v want %v", pred, result, fr.reg(result), initial[c.edges[k][j]])
					}
				}
				if c.safe && fr.phiVals != nil {
					t.Fatal("direct assignment allocated scratch")
				}
			}
		})
	}
}

func BenchmarkPhiAssignment(b *testing.B) {
	const source = `package main
 func single(n int) int {x:=1;if n>0{x=2};return x}
 func independent(n int) int {a,c:=1,2;for j:=0;j<n;j++{a=a+1;c=c+2};return a+c}
 func swap(n int) int {a,c:=1,2;for j:=0;j<n;j++{a,c=c,a};return a*10+c}
 func rotate(n int) int {a,c,d:=1,2,3;for j:=0;j<n;j++{a,c,d=c,d,a};return a*100+c*10+d}
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution} {
		for _, c := range []struct {
			name    string
			n, want int
		}{{"single", 100, 2}, {"independent", 100, 303}, {"swap", 100, 12}, {"rotate", 99, 123}} {
			b.Run(fmt.Sprintf("mode=%v/%s", mode, c.name), func(b *testing.B) {
				ctx := NewContext(DisableMemo | mode)
				ctx.SetLeastCallForEnablePool(0)
				i, err := ctx.LoadInterp("phi_assignment.go", source)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				if got, err := i.RunFunc(c.name, c.n); err != nil || got != c.want {
					b.Fatal(got, err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					if got, err := i.RunFunc(c.name, c.n); err != nil || got != c.want {
						b.Fatal(got, err)
					}
				}
			})
		}
	}
}

func TestTypedInstructionDescription(t *testing.T) {
	ctx := NewContext(DisableMemo | EnableInstructionDescriptions)
	compiler, interp, err := loadTestCompiler(ctx, "typed_instruction.go", `package main
func branch(n int) int {
	if n > 0 { return n + 1 }
	return n - 1
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer interp.UnsafeRelease()
	p := testMainFunc(interp, "branch")
	if p == nil {
		t.Fatal("missing branch function")
	}
	if len(p.Code) != len(p.Instrs) || len(p.Code) != len(compiler.testCompile(p).ssaInstrs) {
		t.Fatalf("typed code lengths = %d/%d/%d", len(p.Code), len(p.Instrs), len(compiler.testCompile(p).ssaInstrs))
	}
	if len(p.Code) == 0 {
		t.Fatal("empty typed code")
	}
	var sawBranch bool
	for pc, desc := range p.Code {
		if desc.Op == obj.OpIf || desc.Op == obj.OpJump {
			sawBranch = true
			switch desc.Op {
			case obj.OpIf:
				if _, ok := desc.Aux.(ifAux); !ok {
					t.Fatalf("missing If targets at pc %d", pc)
				}
			case obj.OpJump:
				if _, ok := desc.Aux.(jumpAux); !ok {
					t.Fatalf("missing Jump target at pc %d", pc)
				}
			}
		}
		if desc.Op == obj.OpBinOp {
			aux, ok := desc.Aux.(binaryOpAux)
			if !ok || aux.Op == token.ILLEGAL {
				t.Fatalf("missing binary operator at pc %d", pc)
			}
		}
		if desc.Op == obj.OpInvalid {
			t.Fatalf("invalid opcode at pc %d", pc)
		}
		_ = p.PosForPC(pc) // Some synthetic instructions have no source position.
	}
	if !sawBranch {
		t.Fatal("missing branch instruction")
	}
	if len(p.Blocks) == 0 || p.Blocks[0] != 0 {
		t.Fatalf("block entries = %v", p.Blocks)
	}
	if got := interp.callFunction(&frame{}, p, []value{2}, nil); got != 3 {
		t.Fatalf("branch result = %v, want 3", got)
	}
}

func TestInstructionFunctionReferences(t *testing.T) {
	const source = `package main
 import "strings"
 func first(x int) int {return x+1}
 func second(x int) int {return x+2}
 func recursive(n int) int {if n==0{return 0};return 1+recursive(n-1)}
 func closures(x int) (func(int) int,func(int) int) {return func(y int) int{return x+y},func(y int) int{return x-y}}
 func run() int {a,b:=closures(7);if strings.ToUpper("ab")!="AB"{return -1};return first(1)+second(1)+recursive(3)+a(2)+b(2)}
 `
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|mode), "function_refs.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			bodies := make(map[string]*function)
			var closures []closureAux
			var external reflect.Value
			for _, p := range i.funcs {
				compiled := compiler.testCompile(p)
				for pc, d := range p.Code {
					switch aux := d.Aux.(type) {
					case closureAux:
						if aux.Body == nil {
							t.Fatal("missing closure body")
						}
						if aux.Body != compiler.functionBinding(compiled.ssaInstrs[pc].(*ssa.MakeClosure).Fn.(*ssa.Function)) {
							t.Fatal("wrong closure body")
						}
						closures = append(closures, aux)
					case bodyCallAux:
						call := compiled.ssaInstrs[pc].(*ssa.Call)
						fn := call.Call.Value.(*ssa.Function)
						if aux.Body == nil || aux.Body != compiler.functionBinding(fn) {
							t.Fatalf("wrong target %s", fn)
						}
						bodies[fn.Name()] = aux.Body
					case externalCallAux:
						call := compiled.ssaInstrs[pc].(*ssa.Call)
						if call.Call.StaticCallee().Name() == "ToUpper" {
							external = aux.External
						}
					}
				}
			}
			if bodies["first"] == nil || bodies["second"] == nil || bodies["first"] == bodies["second"] || bodies["recursive"] == nil {
				t.Fatal("function identity lost")
			}
			if len(closures) != 2 || closures[0].Signature != closures[1].Signature || closures[0].Body == closures[1].Body {
				t.Fatal("closure identity lost")
			}
			if !external.IsValid() {
				t.Fatal("missing external target")
			}
			for name, want := range map[string]int{"first": 5, "second": 6, "recursive": 4} {
				got := bodies[name].callFunctionByReflect(reflect.TypeFor[func(int) int](), []reflect.Value{reflect.ValueOf(4)}, nil)
				if len(got) != 1 || got[0].Interface() != want {
					t.Fatalf("%s returned %v", name, got)
				}
			}
			if got := external.Call([]reflect.Value{reflect.ValueOf("ab")})[0].String(); got != "AB" {
				t.Fatal(got)
			}
			for j, aux := range closures {
				capture := 7
				fn := aux.Body.makeFunction(aux.Signature, []value{&capture}).Interface().(func(int) int)
				want := 9
				if j == 1 {
					want = 5
				}
				if got := fn(2); got != want {
					t.Fatalf("closure %d=%d want %d", j, got, want)
				}
			}
			if got, err := i.RunFunc("run"); err != nil || got != 22 {
				t.Fatalf("run=%v,%v", got, err)
			}
		})
	}
}

func TestDescriptionStaticCallExecution(t *testing.T) {
	const source = `package main
 type counter int
 func (c counter) add(x int) int {return int(c)+x}
 func none(p *int) {*p+=1}
 func one(x int) int {return x+1}
 func pair(x int) (int,int) {return x,x+1}
 func triple(x int) (int,int,int) {return x,x+1,x+2}
 func recovered() (v int) {defer func(){if recover()!=nil{v=7}}();panic("test")}
 func deferred(x int) (v int) {defer func(){v++}();return x}
 func factory(x int) func(int) int {return func(y int) int {x+=y;return x}}
 func run() int {n:=0;none(&n);a,b:=pair(2);_,c,_:=triple(3);f:=factory(5);return n+one(1)+a+b+c+recovered()+deferred(3)+counter(2).add(3)+f(2)+f(1)}
 `
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("%v/%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("static_calls.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				calls, closures := 0, 0
				for _, p := range i.funcs {
					for pc, d := range p.Code {
						supported := false
						switch aux := d.Aux.(type) {
						case dynamicCallAux:
							supported = aux.Target >= 0
						case bodyCallAux:
							supported = aux.Body != nil
							if supported {
								calls++
							}
						case closureAux:
							supported = aux.Body != nil
							if supported {
								closures++
							}
						}
						if !supported {
							continue
						}
						// Rebuild to verify that descriptions are sufficient for construction.
						if makeInstruction(i, d) == nil {
							t.Fatal("missing description executor")
						}
						name := runtime.FuncForPC(reflect.ValueOf(p.Instrs[pc]).Pointer()).Name()
						// Only stack execution may use the stack specializer exemption.
						_, specialized := d.Aux.(dynamicCallAux)
						specialized = specialized && mode&EnableInstructionExecution == 0
						if aux, ok := d.Aux.(bodyCallAux); ok && aux.Body.Recover == nil && mode&EnableInstructionExecution == 0 {
							specialized = makeCallSpecializerInstr(i, aux.Body, aux.Arguments, aux.ExtractResults, d.Result) != nil
						}
						if (strings.Contains(name, "makeInstruction") || strings.Contains(name, "makeBodyCallInstruction") || strings.Contains(name, "makeOneArgStackCall")) != (mode&EnableInstructionExecution != 0) && !specialized {
							t.Fatalf("unexpected executor %s", name)
						}
					}
				}
				if mode != 0 && (calls == 0 || closures == 0) {
					t.Fatal("missing call/closure coverage")
				}
				if got, err := i.RunFunc("run"); err != nil || got != 43 {
					t.Fatalf("run=%v,%v want 43", got, err)
				}
			})
		}
	}
}

func TestDescriptionPreservesDirectCall(t *testing.T) {
	const pkgPath = "example.com/instructiondirect"
	calls := 0
	RegisterDirectCalls(pkgPath, map[string]DirectCallAdapter{"Value": func(c DirectCallContext) { calls++; c.SetResult(42) }})
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		file, err := parser.ParseFile(ctx.FileSet, "direct.go", `package instructiondirect
 func Value() int {return 7}
 func Plain() int {return 1}
 func Run() int {return Value()+Plain()}`, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := ctx.LoadAstFile(pkgPath, file)
		if err != nil {
			t.Fatal(err)
		}
		compiler := NewCompiler(ctx, pkg, nil)
		compiler.keepCompileRecords = true
		i, err := compiler.NewInterp()
		if err != nil {
			t.Fatal(err)
		}
		before := calls
		if got, err := i.RunFunc("Run"); err != nil || got != 43 || calls != before+1 {
			t.Fatalf("mode %v=%v,%v calls=%d", mode, got, err, calls-before)
		}
		for _, p := range i.funcs {
			for pc, d := range p.Code {
				if d.Op == obj.OpCall {
					aux := instructionCallMetadata(d.Aux)
					wantDirect := compiler.testCompile(p).ssaInstrs[pc].(*ssa.Call).Call.StaticCallee().Name() == "Value"
					if _, direct := d.Aux.(directCallAux); direct != wantDirect {
						t.Fatal("wrong call aux type")
					}
					if aux.Kind == callStatic && makeInstruction(i, d) == nil {
						t.Fatal("incorrect direct adapter selection")
					}
					if wantDirect {
						fr := &frame{pfn: &function{Interp: i}, stack: make([]value, len(p.stack))}
						makeInstruction(i, d)(fr)
						if got := fr.reg(d.Result); got != 42 {
							t.Fatalf("direct description result=%v", got)
						}
					}
				}
			}
		}
		p := testMainFunc(i, "Run")
		for _, block := range compiler.testCompile(p).Fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok || call.Call.StaticCallee().Name() != "Value" {
					continue
				}
				if _, direct := describeCall(compiler.testCompile(p), &call.Call, nil, nil).(directCallAux); !direct {
					t.Fatal("description did not resolve registered adapter")
				}
				aux := describeCall(compiler.testCompile(p), &call.Call, nil, call).(directCallAux)
				if aux.DeferStack != descriptionRegister(compiler.testCompile(p), call) || aux.DeferStack < 0 {
					t.Fatal("direct adapter lost defer-stack register")
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestDescriptionDirectCallNamedTypeFallback(t *testing.T) {
	const path = "example.com/instructiondirectnamed"
	RegisterDirectCalls(path, map[string]DirectCallAdapter{
		"Take": func(c DirectCallContext) { c.SetResult(42) },
	})
	const source = `package instructiondirectnamed

type MyInt int

func Take(v MyInt) int { return 7 }
func Run(x int) int { return Take(MyInt(x)) }
`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionDescriptions | EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		file, err := parser.ParseFile(ctx.FileSet, "direct_named.go", source, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := ctx.LoadAstFile(path, file)
		if err != nil {
			t.Fatal(err)
		}
		i, err := NewInterp(ctx, pkg)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run", 1)
		if err != nil || got != 7 {
			t.Fatalf("mode %v = %v, %v", mode, got, err)
		}
		for _, p := range i.funcs {
			for _, d := range p.Code {
				if _, direct := d.Aux.(directCallAux); direct {
					t.Fatal("incompatible adapter selected")
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestDescriptionDirectCallResults(t *testing.T) {
	const path = "example.com/instructiondirectresults"
	RegisterDirectCalls(path, map[string]DirectCallAdapter{
		"Store": func(c DirectCallContext) { *DirectCallArg[*int](c, 0) = 5 },
		"Pair":  func(c DirectCallContext) { c.SetResult(tuple{20, 22}) },
		"Sum": func(c DirectCallContext) {
			x := DirectCallArg[int](c, 0)
			for _, n := range DirectCallArg[[]int](c, 1) {
				x += n
			}
			c.SetResult(x)
		},
	})
	const source = `package directresults
 func Store(p *int) { *p = -1 }
 func Pair() (int,int) { return -1,-1 }
 func Sum(x int, rest ...int) int { return -1 }
 func Run() int { x:=0; Store(&x); a,b:=Pair(); return x+a+b+Sum(20,10,12) }`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				ctx := NewContext(DisableMemo | mode | extra)
				file, err := parser.ParseFile(ctx.FileSet, "direct_results.go", source, 0)
				if err != nil {
					t.Fatal(err)
				}
				pkg, err := ctx.LoadAstFile(path, file)
				if err != nil {
					t.Fatal(err)
				}
				i, err := NewInterp(ctx, pkg)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				if got, err := i.RunFunc("Run"); err != nil || got != 89 {
					t.Fatalf("result=%v,%v want 89", got, err)
				}
			})
		}
	}
}

func TestDescriptionDirectCallExecution(t *testing.T) {
	for _, test := range []struct {
		name    string
		args    []value
		adapter DirectCallAdapter
		want    value
	}{
		{"zero", []value{new(int)}, func(c DirectCallContext) { *DirectCallArg[*int](c, 0) = 42 }, nil},
		{"one", []value{20, 22}, func(c DirectCallContext) { c.SetResult(DirectCallArg[int](c, 0) + DirectCallArg[int](c, 1)) }, 42},
		{"tuple", []value{20}, func(c DirectCallContext) { x := DirectCallArg[int](c, 0); c.SetResult(tuple{x, x + 2}) }, tuple{20, 22}},
		{"receiver", []value{new(int), 42}, func(c DirectCallContext) {
			p := DirectCallArg[*int](c, 0)
			*p = DirectCallArg[int](c, 1)
			c.SetResult(*p)
		}, 42},
		{"variadic", []value{20, []int{10, 12}}, func(c DirectCallContext) {
			x := DirectCallArg[int](c, 0)
			for _, n := range DirectCallArg[[]int](c, 1) {
				x += n
			}
			c.SetResult(x)
		}, 42},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := make([]register, len(test.args))
			for n := range args {
				args[n] = register(n)
			}
			result := register(len(args))
			d := typedInstruction{Op: obj.OpCall, Result: result, Aux: directCallAux{callAux: callAux{callSiteAux: callSiteAux{Kind: callStatic, Arguments: args}}, Adapter: test.adapter}}
			interp := &Interp{}
			run := makeInstruction(interp, d)
			if run == nil {
				t.Fatal("missing direct-call executor")
			}
			// No interpreted body, external function, or compilation state is needed.
			p := &function{}
			fr := &frame{pfn: p, stack: append(append([]value(nil), test.args...), nil), deferid: 7}
			run(fr)
			if got := fr.reg(result); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("result=%v want %v", got, test.want)
			}
			if test.name == "zero" && *test.args[0].(*int) != 42 {
				t.Fatal("void adapter was not called")
			}
			if got, ok := interp.deferMap.Load(uint64(7)); !ok || got != fr {
				t.Fatal("defer frame not tracked")
			}
		})
	}
	t.Run("panic", func(t *testing.T) {
		d := typedInstruction{Op: obj.OpCall, Aux: directCallAux{callAux: callAux{callSiteAux: callSiteAux{Kind: callStatic}}, Adapter: func(DirectCallContext) { panic("direct panic") }}}
		defer func() {
			if got := recover(); got != "direct panic" {
				t.Fatalf("panic=%v", got)
			}
		}()
		makeInstruction(&Interp{}, d)(&frame{pfn: &function{}})
	})
}

func TestDescriptionExternalCallExecution(t *testing.T) {
	for _, withFrame := range []bool{false, true} {
		t.Run(fmt.Sprintf("frame=%v", withFrame), func(t *testing.T) {
			external := reflect.ValueOf(func(x int) (int, int) { return x, x + 2 })
			if withFrame {
				external = reflect.ValueOf(func(fr *frame, x int) (int, int) {
					if fr.deferid != 7 {
						t.Fatal("missing caller frame")
					}
					return x, x + 2
				})
			}
			for _, extracted := range []bool{false, true} {
				aux := externalCallAux{callAux: callAux{callSiteAux: callSiteAux{Kind: callStatic, Arguments: []register{0}}}, External: external}
				result := register(1)
				if extracted {
					aux.ExtractResults = []register{1, 2}
					result = -1
				}
				interp := &Interp{}
				run := makeInstruction(interp, typedInstruction{Op: obj.OpCall, Result: result, Aux: aux})
				if run == nil {
					t.Fatal("missing external executor")
				}
				fr := &frame{pfn: &function{}, stack: []value{20, nil, nil}, deferid: 7}
				run(fr)
				if extracted {
					if fr.reg(1) != 20 || fr.reg(2) != 22 {
						t.Fatal("incorrect extracted results")
					}
				} else if !reflect.DeepEqual(fr.reg(1), tuple{20, 22}) {
					t.Fatalf("tuple=%v", fr.reg(1))
				}
				if got, ok := interp.deferMap.Load(uint64(7)); !ok || got != fr {
					t.Fatal("missing defer frame")
				}
			}
		})
	}
	for _, aux := range []instructionAux{directCallAux{}, externalCallAux{}, bodyCallAux{}} {
		if makeInstruction(nil, typedInstruction{Op: obj.OpCall, Aux: aux}) != nil {
			t.Fatal("unresolved target executor")
		}
	}
}

func TestDescriptionCallFallbacks(t *testing.T) {
	if makeInstruction(nil, typedInstruction{Op: obj.OpMakeClosure, Aux: closureAux{}}) != nil {
		t.Fatal("unresolved closure executor")
	}
	for _, kind := range []obj.CallKind{callStatic, callDynamic, callBuiltin, callInvoke} {
		if makeInstruction(nil, typedInstruction{Op: obj.OpCall, Aux: callAux{callSiteAux: callSiteAux{Kind: kind}}}) != nil {
			t.Fatal("unresolved call executor")
		}
	}
	ctx := NewContext(DisableMemo | EnableInstructionExecution)
	compiler, i, err := loadTestCompiler(ctx, "call_recover_shapes.go", `package main
 func zero(p *int){defer func(){*p+=1}()}
 func many(x int)(int,int){defer func(){}();return x,x+1}
 func run()int{x:=0;zero(&x);a,b:=many(2);return x+a+b}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("run"); err != nil || got != 6 {
		t.Fatalf("run=%v,%v", got, err)
	}
	fn := &ssa.Function{Signature: types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(), false)}
	if _, ok := describeCall(compiler.testCompile(testMainFunc(i, "run")), &ssa.CallCommon{Value: fn}, nil, nil).(externalCallAux); ok {
		t.Fatal("unallocated external resolved")
	}
}

func TestDescriptionGoDeferExecution(t *testing.T) {
	const source = `package godefer
 import "sync"
 import "strings"
 type counter struct { n int }
 func (c *counter) Add(n int) { c.n += n }
 func send(ch chan int, n int) { ch <- n }
 func recovered() (r int) { defer func(){if recover()!=nil {r=7}}(); panic("test") }
 func deferred() (r int) {
 c:=&counter{}; n:=2
 defer func(){r=c.n}()
 defer c.Add(n)
 n=9
 defer c.Add(3)
 defer strings.ToUpper("unused")
 return
 }
 func Run() int {
 ch:=make(chan int,1); n:=4
 go send(ch,n); n=20
 x:=<-ch
 c:=&counter{}; defer c.Add(10)
 var wg sync.WaitGroup; wg.Add(1); go wg.Done(); wg.Wait()
 captured:=6; go func(){ch<-captured}(); y:=<-ch
 return x+y+deferred()+recovered()
 }`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				ctx := NewContext(DisableMemo | mode | extra)
				i, err := ctx.LoadInterp("go_defer.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				supported := 0
				for _, p := range i.funcs {
					for _, d := range p.Code {
						if d.Op != obj.OpGo && d.Op != obj.OpDefer {
							continue
						}
						switch d.Aux.(type) {
						case bodyCallAux, externalCallAux:
							if makeInstruction(i, d) == nil {
								t.Fatal("missing static go/defer executor")
							}
							supported++
						}
					}
				}
				if mode != 0 && supported == 0 {
					t.Fatal("no static go/defer descriptions")
				}
				for n := 0; n < 3; n++ {
					if got, err := i.RunFunc("Run"); err != nil || got != 22 {
						t.Fatalf("Run=%v,%v want 22", got, err)
					}
				}
			})
		}
	}
}

func TestDescriptionDeferStackExecution(t *testing.T) {
	interp := &Interp{}
	for _, external := range []bool{false, true} {
		t.Run(fmt.Sprintf("external=%v", external), func(t *testing.T) {
			base := callAux{callSiteAux: callSiteAux{Kind: callStatic, DeferStack: 0, Arguments: []register{1}}}
			body := &function{}
			var aux instructionAux = bodyCallAux{callAux: base, Body: body}
			ext := reflect.ValueOf(func(int) {})
			if external {
				aux = externalCallAux{callAux: base, External: ext}
			}
			run := makeInstruction(interp, typedInstruction{Op: obj.OpDefer, Aux: aux})
			var head *_defer
			fr := &frame{stack: []value{&head, 42}}
			run(fr)
			fr.stack[1] = 99
			if fr._defer != nil || head == nil || len(head.args) != 1 || head.args[0] != 42 {
				t.Fatal("incorrect defer stack or argument snapshot")
			}
			if external {
				if got, ok := head.fn.(reflect.Value); !ok || got.Pointer() != ext.Pointer() {
					t.Fatal("wrong external target")
				}
			} else if head.fn != body {
				t.Fatal("wrong body target")
			}
		})
	}
	for _, op := range []obj.Opcode{obj.OpGo, obj.OpDefer} {
		for _, aux := range []instructionAux{callAux{}, bodyCallAux{}, externalCallAux{}} {
			if makeInstruction(interp, typedInstruction{Op: op, Aux: aux}) != nil {
				t.Fatal("unresolved go/defer should have no executor")
			}
		}
	}
}

func TestDescriptionRangeDefer(t *testing.T) {
	const source = `package rangedefer
 import "strings"
 type adder struct{ p *int }
 func (a adder) Add(n int){*a.p=(*a.p*10+n)%100000000}
 type adding interface{Add(int)}
 func seq(yield func(int)bool){for n:=1;n<=2;n++{if !yield(n){return}}}
 func add(p *int,n int){*p=(*p*10+n)%100000000}
 func Run()(r int){
 var a adding=adder{&r}; f:=add
 for n:=range seq {
 defer add(&r,n)
 defer adder{&r}.Add(n+2)
 defer a.Add(n+4)
 defer f(&r,n+6)
 defer func(x int){r=(r*10+x)%100000000}(n+8)
 defer strings.ToUpper("ab")
 defer close(make(chan int))
 }
 if r!=0 {panic("defer ran in yield")}
 return
 }`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				compiler, i, err := loadTestCompiler(NewContext(DisableMemo|mode|extra), "range_defer.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				kinds := map[obj.CallKind]bool{}
				external, body := false, false
				for _, p := range i.funcs {
					compiled := compiler.testCompile(p)
					for pc, d := range p.Code {
						instr, ok := compiled.ssaInstrs[pc].(*ssa.Defer)
						if !ok || instr.DeferStack == nil {
							continue
						}
						base := instructionCallMetadata(d.Aux)
						if base.DeferStack < 0 || base.DeferStack != descriptionRegister(compiled, instr.DeferStack) {
							t.Fatal("missing enclosing defer stack")
						}
						kinds[base.Kind] = true
						switch d.Aux.(type) {
						case externalCallAux:
							external = true
						case bodyCallAux:
							body = true
						}
						// Missing token must reject execution for every target kind.
						encoded, exists := compiled.index[instr.DeferStack]
						if !exists {
							t.Fatal("unallocated token")
						}
						delete(compiled.index, instr.DeferStack)
						missing := describeInstruction(compiled, instr, nil, nil)
						compiled.index[instr.DeferStack] = encoded
						if _, ok := missing.Aux.(callAux); !ok || makeInstruction(i, missing) != nil {
							t.Fatal("missing token selected an unexpected executor")
						}
					}
				}
				if mode != 0 && (!kinds[callBuiltin] || !kinds[callStatic] || !kinds[callDynamic] || !kinds[callInvoke] || !external || !body) {
					t.Fatalf("missing target kinds %v external=%v body=%v", kinds, external, body)
				}
				if got, err := i.RunFunc("Run"); err != nil || got != 64297531 {
					t.Fatalf("Run=%v,%v", got, err)
				}
			})
		}
	}
}

func TestDescriptionBoxedDeferStack(t *testing.T) {
	var head *_defer
	ext := reflect.ValueOf(func(int) {})
	aux := externalCallAux{callAux: callAux{callSiteAux: callSiteAux{Kind: callStatic, DeferStack: 0, Arguments: []register{1}}}, External: ext}
	run := makeInstruction(&Interp{}, typedInstruction{Op: obj.OpDefer, Aux: aux})
	fr := &frame{stack: []value{unsafe.Pointer(&head), 42}}
	run(fr)
	if head == nil || head.args[0] != 42 || fr._defer != nil {
		t.Fatal("boxed token used wrong stack")
	}
	fr.stack[0] = nil
	defer func() {
		if got := recover(); got != "range-over-func defer: missing deferstack token" {
			t.Fatalf("panic=%v", got)
		}
	}()
	run(fr)
}

func TestDescriptionDynamicCalls(t *testing.T) {
	const source = `package dynamic
 import "strings"
 var F func(int)(int,int)
 func factory(n int)func(int)(int,int){return func(x int)(int,int){n+=x;return n,n+1}}
 func call(f func(int)(int,int),n int)(int,int){return f(n)}
 func recovered(f func())(r int){defer func(){if recover()!=nil{r=7}}();f();return}
 var D func(int)
 func deferred()(r int){D=func(n int){r=r*10+n};f:=D;defer f(2);f=func(n int){r=99};return 1}
 func launch(f func(int),n int){go f(n)}
 func Run()int{
 F=factory(10);a,b:=call(F,2);c,_:=F(3)
 ch:=make(chan int,1);send:=func(n int){ch<-n};launch(send,4);send=func(int){panic("wrong target")};x:=<-ch
 ext:=strings.ToUpper
 return a+b+c+x+len(ext("ab"))+deferred()+recovered(nil)
 }`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution, EnableBytecodeDispatch} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan, DisableDynamicFuncCallAnalysis} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("dynamic.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				ops := map[obj.Opcode]bool{}
				for _, p := range i.funcs {
					for _, d := range p.Code {
						if _, ok := d.Aux.(dynamicCallAux); ok {
							ops[d.Op] = true
							if makeInstruction(i, d) == nil {
								t.Fatal("missing dynamic executor")
							}
						}
					}
				}
				if mode != 0 && (!ops[obj.OpCall] || !ops[obj.OpGo] || !ops[obj.OpDefer]) {
					t.Fatalf("missing dynamic ops %v", ops)
				}
				for n := 0; n < 3; n++ {
					if got, err := i.RunFunc("Run"); err != nil || got != 65 {
						t.Fatalf("Run=%v,%v want 65", got, err)
					}
				}
			})
		}
	}
	for _, op := range []obj.Opcode{obj.OpCall, obj.OpGo, obj.OpDefer} {
		if makeInstruction(nil, typedInstruction{Op: op, Aux: dynamicCallAux{callAux: callAux{callSiteAux: callSiteAux{Target: -1}}}}) != nil {
			t.Fatal("unresolved dynamic target")
		}
	}
}

func TestDescriptionImmediateClosures(t *testing.T) {
	const source = `package immediate
 func Run()(r int){
 x:=1
 r=func(n int)int{return x+n}(2)
 defer func(){r+=x}()
 ch:=make(chan int,1);go func(){ch<-x}();r+=<-ch
 return
 }`
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionExecution), "immediate.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	seen := map[obj.Opcode]bool{}
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			var call *ssa.CallCommon
			switch instr := compiler.testCompile(p).ssaInstrs[pc].(type) {
			case *ssa.Call:
				call = &instr.Call
			case *ssa.Go:
				call = &instr.Call
			case *ssa.Defer:
				call = &instr.Call
			default:
				continue
			}
			if _, ok := call.Value.(*ssa.MakeClosure); !ok {
				continue
			}
			if _, ok := d.Aux.(closureCallAux); !ok || makeInstruction(i, d) == nil {
				t.Fatal("missing dedicated immediate closure executor")
			}
			seen[d.Op] = true
		}
	}
	if !seen[obj.OpCall] || !seen[obj.OpGo] || !seen[obj.OpDefer] {
		t.Fatalf("missing immediate ops %v", seen)
	}
	if got, err := i.RunFunc("Run"); err != nil || got != 5 {
		t.Fatalf("Run=%v,%v", got, err)
	}
}

func TestInstructionGoCallRunContext(t *testing.T) {
	interp := &Interp{}
	state := &interpRun{panics: make(chan PanicError, 1)}
	interp.run.Store(state)
	done := make(chan struct{})
	run := instructionGoCall(interp, callDescription{
		target: reflect.ValueOf(func() { close(done) }),
	}, nil)
	root := &frame{pfn: &function{Interp: interp}, block: -1}
	run(root)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for goroutine")
	}
}

func TestDescriptionBuiltinExecution(t *testing.T) {
	const source = `package builtins

func Run() int {
	a := []int{1}
	a = append(a, 2)
	dst := make([]int, 2)
	n := copy(dst, a)
	l := len(a)
	c := cap(a)
	m := map[int]int{1: 2}
	delete(m, 1)
	ch := make(chan int)
	close(ch)
	z := complex(float64(3), float64(4))
	return a[1] + dst[0] + n + l + c + int(real(z)) + int(imag(z)) + len(m)
}
`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("builtins.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			found := map[string]bool{}
			for _, p := range i.funcs {
				for _, d := range p.Code {
					aux, ok := d.Aux.(builtinCallAux)
					if !ok {
						continue
					}
					found[aux.Name] = true
					if mode&EnableInstructionExecution != 0 && makeInstruction(i, d) == nil {
						t.Fatalf("missing builtin executor for %s", aux.Name)
					}
				}
			}
			for _, name := range []string{"append", "copy", "len", "cap", "delete", "close", "real", "imag"} {
				if !found[name] {
					t.Errorf("missing builtin %s", name)
				}
			}
			want := 16
			if IsLLGo {
				// LLGo retains the backing-array growth capacity after append.
				want = 17
			}
			if got, err := i.RunFunc("Run"); err != nil || got != want {
				t.Fatalf("Run=%v,%v want %d", got, err, want)
			}
		})
	}
}

func TestInstructionBuiltinOutputAndErrors(t *testing.T) {
	ctx := NewContext(0)
	var output bytes.Buffer
	ctx.SetPrintOutput(&output)
	interp := newRuntimeInterp(nil, ctx.runtimeConfig(nil))
	for _, name := range []string{"print", "println"} {
		d := typedInstruction{Op: obj.OpCall, Result: -1, Aux: builtinCallAux{
			callAux:       callAux{callSiteAux: callSiteAux{Name: name, Arguments: []register{0}}},
			InterfaceArgs: []bool{true},
		}}
		run := makeInstruction(interp, d)
		if run == nil {
			t.Fatal("missing print executor")
		}
		run(&frame{stack: []value{42}})
	}
	if output.Len() == 0 || !strings.HasSuffix(output.String(), "\n") {
		t.Fatalf("output=%q", output.String())
	}
	for _, name := range []string{"unknown"} {
		if makeInstruction(interp, typedInstruction{Op: obj.OpCall, Aux: builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: name}}}}) != nil {
			t.Fatalf("unsupported builtin %s selected an unexpected executor", name)
		}
	}
	t.Run("closed channel", func(t *testing.T) {
		ch := make(chan int)
		close(ch)
		d := typedInstruction{Op: obj.OpCall, Result: -1, Aux: builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: "close", Arguments: []register{0}}}}}
		defer func() {
			if recover() == nil {
				t.Fatal("missing close panic")
			}
		}()
		makeInstruction(interp, d)(&frame{stack: []value{ch}})
	})
}

func TestInstructionBuiltinFastPaths(t *testing.T) {
	interp := newRuntimeInterp(nil, NewContext(0).runtimeConfig(nil))
	for _, test := range []struct {
		name string
		args []value
		want value
	}{
		{"append", []value{[]int{1}}, []int{1}},
		{"append", []value{[]byte("a"), "bc"}, []byte("abc")},
		{"copy", []value{make([]byte, 2), "ab"}, 2},
		{"real", []value{complex64(3 + 4i)}, float32(3)},
		{"imag", []value{complex64(3 + 4i)}, float32(4)},
		{"complex", []value{float32(3), float32(4)}, complex64(3 + 4i)},
		{"complex", []value{float64(3), float64(4)}, complex128(3 + 4i)},
		{"max", []value{3, 2, 5}, 5},
		{"min", []value{uint(3), uint(2), uint(5)}, uint(2)},
		{"max", []value{float64(3), float64(2), float64(5)}, float64(5)},
		{"min", []value{"b", "a", "c"}, "a"},
		{"Sizeof", nil, uintptr(24)},
		{"Alignof", nil, uintptr(24)},
		{"Offsetof", nil, uintptr(24)},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := make([]register, len(test.args))
			for n := range args {
				args[n] = register(n + 1)
			}
			aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: test.name, Arguments: args}}, Constant: 24}
			run := makeInstruction(interp, typedInstruction{Op: obj.OpCall, Result: 0, Aux: aux})
			fr := &frame{stack: append([]value{nil}, test.args...)}
			run(fr)
			if !reflect.DeepEqual(fr.reg(0), test.want) {
				t.Fatalf("result=%v want %v", fr.reg(0), test.want)
			}
		})
	}
	for _, value := range []value{[]int{1, 2}, map[int]int{1: 2}} {
		aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: "clear", Arguments: []register{0}}}}
		makeInstruction(interp, typedInstruction{Op: obj.OpCall, Result: -1, Aux: aux})(&frame{stack: []any{value}})
		if v := reflect.ValueOf(value); v.Kind() == reflect.Map && v.Len() != 0 || v.Kind() == reflect.Slice && v.Index(0).Int() != 0 {
			t.Fatal("clear failed")
		}
	}
	fr := &frame{stack: make([]value, 1)}
	aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: "ssa:deferstack"}}}
	makeInstruction(interp, typedInstruction{Op: obj.OpCall, Result: 0, Aux: aux})(fr)
	if fr.reg(0) != &fr._defer {
		t.Fatal("incorrect deferstack owner")
	}
}

func TestDescriptionBuiltinUnsafeAndTypes(t *testing.T) {
	const source = `package builtins

import "unsafe"

func size[T any](x T) uintptr  { return unsafe.Sizeof(x) }
func align[T any](x T) uintptr { return unsafe.Alignof(x) }
func Run() int {
	b := []byte("ab")
	p := unsafe.SliceData(b)
	s := unsafe.String(p, 2)
	sl := unsafe.Slice(p, 2)
	p2 := unsafe.StringData(s)
	q := (*byte)(unsafe.Add(unsafe.Pointer(p), 1))
	var z []byte
	var zp *byte
	empty := unsafe.Slice(zp, 0)
	es := unsafe.String(zp, 0)
	_ = unsafe.SliceData(z)
	_ = unsafe.SliceData(make([]byte, 0))
	a := []int{1, 2}
	clear(a)
	m := map[int]int{1: 2}
	clear(m)
	c := complex(float32(3), float32(4))
	d := complex(float64(3), float64(4))
	n := int(real(c)+imag(c)) + int(real(d)+imag(d))
	n += max(1, 2, 3) + min(1, 2, 3) + int(max(uint(1), uint(2))) + int(min(uint(1), uint(2)))
	n += int(max(1.0, 2.0)) + int(min(1.0, 2.0)) + len(max("a", "b")) + len(min("a", "b"))
	return n + len(s) + len(sl) + int(*p2) + int(*q) + len(empty) + len(es) + a[0] + len(m) + int(size(int64(0))) + int(align(int64(0)))
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("builtin_unsafe.go", source)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range i.funcs {
			for _, d := range p.Code {
				if aux, ok := d.Aux.(builtinCallAux); ok {
					found = true
					if makeInstruction(i, d) == nil {
						t.Fatalf("missing builtin executor %s", aux.Name)
					}
				}
			}
		}
		if mode != 0 && !found {
			t.Fatal("no builtin descriptions")
		}
		got, err := i.RunFunc("Run")
		want := 225 + int(unsafe.Sizeof(int64(0))) + int(unsafe.Alignof(int64(0)))
		if err != nil || got != want {
			i.UnsafeRelease()
			t.Fatalf("mode=%v Run=%v,%v", mode, got, err)
		}
		i.UnsafeRelease()
	}
}

func TestInstructionBuiltinBranchCoverage(t *testing.T) {
	_, i, err := loadTestSource(NewContext(DisableMemo), "builtin_frame.go", "package p; func Run(){}")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "Run")
	for _, tc := range []struct {
		name string
		args []value
		bad  bool
	}{
		{"real", []value{3}, true}, {"imag", []value{3}, true}, {"complex", []value{3, 4}, true},
		{"ssa:wrapnilchk", []value{new(int), "main.T", "M"}, false},
		{"ssa:wrapnilchk", []value{(*int)(nil), "main.T", "M"}, true},
		{"ssa:wrapnilchk", []value{(*int)(nil), 42, "M"}, true},
		{"Slice", []value{(*int)(nil), 1}, true}, {"Slice", []value{new(int), -1}, true},
		{"String", []value{(*byte)(nil), 1}, true}, {"String", []value{new(byte), -1}, true},
		{"panic", []value{"bad"}, true},
	} {
		for _, hook := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hook=%v", tc.name, hook), func(t *testing.T) {
				called := false
				i.config.PanicFunc = nil
				if hook {
					i.config.PanicFunc = func(info *PanicInfo) { called = true }
				}
				args := make([]register, len(tc.args))
				for n := range args {
					args[n] = register(n + 1)
				}
				aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: tc.name, Arguments: args}}}
				fr := &frame{pfn: p, caller: rootFrame(), stack: append([]value{nil}, tc.args...), block: 0}
				func() {
					defer func() {
						r := recover()
						if (r != nil) != tc.bad {
							t.Fatalf("panic=%v bad=%v", r, tc.bad)
						}
					}()
					makeInstruction(i, typedInstruction{Op: obj.OpCall, Result: 0, Aux: aux})(fr)
				}()
				if hook && tc.bad && (tc.name == "panic" || tc.name == "Slice" || tc.name == "String" || tc.name == "ssa:wrapnilchk") && !called {
					t.Fatal("panic callback was not called")
				}
			})
		}
	}
	i.config.PanicFunc = nil
	for _, name := range []string{"min", "max"} {
		for _, vs := range [][]value{{3, 1, 5}, {uint(3), uint(1), uint(5)}, {float64(3), float64(1), float64(5)}, {"b", "a", "c"}} {
			// Later arguments deliberately occupy register zero.
			aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: name, Arguments: []register{1, 0, 2}}}}
			fr := &frame{stack: []value{vs[1], vs[0], vs[2], nil}}
			makeInstruction(i, typedInstruction{Op: obj.OpCall, Result: 3, Aux: aux})(fr)
			want := vs[1]
			if name == "max" {
				want = vs[2]
			}
			if fr.reg(3) != want {
				t.Fatalf("%s=%v want %v", name, fr.reg(3), want)
			}
		}
	}
	aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{Name: "Offsetof"}}, Error: "test layout error"}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("missing layout error")
			}
		}()
		makeInstruction(i, typedInstruction{Op: obj.OpCall, Result: 0, Aux: aux})(&frame{pfn: p, stack: []value{nil}})
	}()
}

func TestDescriptionBuiltinOffsetAndRegisterZero(t *testing.T) {
	const src = `package p

import "unsafe"

func offset[T any](x struct {
	A byte
	B T
}) uintptr { return unsafe.Offsetof(x.B) }
func f(a, b int) {
	if max(b, a) != 5 || min(b, a) != 1 {
		panic("register zero skipped")
	}
}
func Run() int {
	f(5, 1)
	f(1, 5)
	return int(offset(struct {
		A byte
		B int64
	}{}))
}
`
	var layout struct {
		A byte
		B int64
	}
	want := unsafe.Offsetof(layout.B)
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("offset.go", src)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range i.funcs {
			for _, d := range p.Code {
				if aux, ok := d.Aux.(builtinCallAux); ok && aux.Name == "Offsetof" {
					found = true
					if aux.Constant != want || makeInstruction(i, d) == nil {
						t.Fatal("offset description not resolved")
					}
				}
			}
		}
		if mode != 0 && !found {
			t.Fatal("missing generic Offsetof")
		}
		if got, err := i.RunFunc("Run"); err != nil || got != int(want) {
			t.Fatalf("Run=%v,%v", got, err)
		}
		i.UnsafeRelease()
	}
}

func TestInstructionBuiltinPanicCompatibility(t *testing.T) {
	const src = `package p

import "unsafe"

func Run(n int) { var p *byte; _ = unsafe.Slice(p, n) }
`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		called := false
		ctx.SetPanic(func(info *PanicInfo) {
			if fn, ok := info.funcInstr.(functionInfo); ok {
				if fn.Name() != "Run" || fn.String() != "p.Run" || !fn.Pos().IsValid() {
					t.Errorf("function-level callback target = %v at %v", fn, info.Position())
				}
				return
			}
			called = true
			if info.String() != "builtin Slice" {
				t.Errorf("builtin identity=%s", info.String())
			}
			if _, ok := info.funcInstr.(*ssa.Builtin); mode == 0 && !ok {
				t.Errorf("callback target=%T", info.funcInstr)
			}
		})
		i, err := ctx.LoadInterp("panic_builtin.go", src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := i.RunFunc("Run", 1); err == nil {
			t.Fatal("missing unsafe Slice error")
		}
		if !called {
			t.Fatal("missing panic callback")
		}
		i.UnsafeRelease()
	}
}

func TestBuiltinMinMaxSemantics(t *testing.T) {
	const source = `package minmax

import "math"

type signed int64
type unsigned uint64
type floating float64
type text string

func check[T interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~string
}](a, b, c T) {
	if min(c, b, a) != a || max(a, b, c) != c || min(a) != a || max(c) != c || min(b, b) != b || max(b, b) != b {
		panic("ordered operands")
	}
}
func regzero(a, b int) {
	if min(b, a) != 1 || max(b, a) != 5 {
		panic("register zero")
	}
}
func floats(a, b float64) {
	if !math.IsNaN(min(a, b)) || !math.IsNaN(max(a, b)) {
		panic("NaN propagation")
	}
}
func floats32(a, b float32) {
	if !math.IsNaN(float64(min(a, b))) || !math.IsNaN(float64(max(a, b))) {
		panic("float32 NaN")
	}
}
func zeros32(a, b float32) {
	if !math.Signbit(float64(min(a, b))) || math.Signbit(float64(max(a, b))) {
		panic("float32 zero")
	}
}
func named(a, b floating) {
	if !math.IsNaN(float64(min(a, b))) || !math.IsNaN(float64(max(a, b))) {
		panic("named NaN")
	}
}
func zeros(a, b float64) {
	if !math.Signbit(min(a, b)) || math.Signbit(max(a, b)) {
		panic("signed zero")
	}
}
func Run() int {
	check[int](-3, 1, 5)
	check[int8](-3, 1, 5)
	check[int16](-3, 1, 5)
	check[int32](-3, 1, 5)
	check[int64](-3, 1, 5)
	check[uint](0, 1, 5)
	check[uint8](0, 1, 5)
	check[uint16](0, 1, 5)
	check[uint32](0, 1, 5)
	check[uint64](0, 1, 5)
	check[uintptr](0, 1, 5)
	check[float32](-3, 1, 5)
	check[float64](-3, 1, 5)
	check[string]("a", "b", "c")
	check[signed](-3, 1, 5)
	check[unsigned](0, 1, 5)
	check[floating](-3, 1, 5)
	check[text]("a", "b", "c")
	regzero(5, 1)
	regzero(1, 5)
	floats(1, math.NaN())
	floats(math.NaN(), 1)
	floats32(1, float32(math.NaN()))
	floats32(float32(math.NaN()), 1)
	named(1, floating(math.NaN()))
	named(floating(math.NaN()), 1)
	zeros32(0, float32(math.Copysign(0, -1)))
	zeros32(float32(math.Copysign(0, -1)), 0)
	zeros(0, math.Copysign(0, -1))
	zeros(math.Copysign(0, -1), 0)
	check[float64](math.Inf(-1), 0, math.Inf(1))
	return 42
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("minmax.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			found := map[string]bool{}
			for _, p := range i.funcs {
				for _, d := range p.Code {
					if aux, ok := d.Aux.(builtinCallAux); ok && (aux.Name == "min" || aux.Name == "max") {
						found[aux.Name] = true
						if makeInstruction(i, d) == nil {
							t.Fatal("missing min/max executor")
						}
					}
				}
			}
			if mode != 0 && (!found["min"] || !found["max"]) {
				t.Fatal("missing min/max descriptions")
			}
			if got, err := i.RunFunc("Run"); err != nil || got != 42 {
				t.Fatalf("Run=%v,%v", got, err)
			}
		})
	}
}

func TestInstructionBuiltinMixedOutput(t *testing.T) {
	ctx := NewContext(0)
	var output bytes.Buffer
	ctx.SetPrintOutput(&output)
	interp := newRuntimeInterp(nil, ctx.runtimeConfig(nil))
	for _, name := range []string{"print", "println"} {
		output.Reset()
		aux := builtinCallAux{callAux: callAux{callSiteAux: callSiteAux{
			Name: name, Arguments: []register{0, 1, 2},
		}}, InterfaceArgs: []bool{false, true, false}}
		makeInstruction(interp, typedInstruction{Op: obj.OpCall, Result: -1, Aux: aux})(
			&frame{stack: []value{"value", 42, true}})
		var iface bytes.Buffer
		writeinterface(&iface, 42)
		want := "value" + iface.String() + "true"
		if name == "println" {
			want = "value " + iface.String() + " true\n"
		}
		if got := output.String(); got != want {
			t.Fatalf("%s output=%q want %q", name, got, want)
		}
	}
}

func TestDescriptionBuiltinOffsetComparison(t *testing.T) {
	const source = `package offset

import "unsafe"

func offset[T any](x struct {
	A byte
	B T
}) uintptr {
	return unsafe.Offsetof(x.B)
}

func Run() {
	var x struct {
		A byte
		B int64
	}
	if offset(x) != unsafe.Offsetof(x.B) {
		panic("generic Offsetof differs from non-generic Offsetof")
	}
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("offset_comparison.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if _, err := i.RunFunc("Run"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDescriptionInvokeExecution(t *testing.T) {
	const source = `package invoke

import "bytes"

type pair interface{ Pair(int) (int, int) }
type first int

func (x first) Pair(n int) (int, int) { return int(x) + n, n }

type second int

func (x second) Pair(n int) (int, int) { return int(x) * n, n }
func call(x pair) int                  { a, b := x.Pair(2); return a + b }

type action interface{ Add(int) }
type counter struct {
	n  int
	ch chan int
}

func (c *counter) Add(n int) {
	c.n += n
	if c.ch != nil {
		c.ch <- c.n
	}
}
func launch(a action)   { go a.Add(5) }
func deferred(a action) { defer a.Add(3); a = &counter{} }
func nilCall() (r int) {
	defer func() {
		if recover() != nil {
			r = 7
		}
	}()
	var x pair
	x.Pair(1)
	return
}
func Run() int {
	n := call(first(3)) + call(second(4)) + call(first(1))
	c := &counter{ch: make(chan int, 1)}
	launch(c)
	n += <-c.ch
	c.ch = nil
	deferred(c)
	n += c.n
	var b interface{ Len() int } = bytes.NewBufferString("abc")
	n += b.Len() + nilCall()
	return n
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("invoke.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				ops := map[obj.Opcode]bool{}
				for _, p := range i.funcs {
					for _, d := range p.Code {
						if _, ok := d.Aux.(invokeCallAux); ok {
							if makeInstruction(i, d) == nil {
								t.Fatal("missing invoke executor")
							}
							ops[d.Op] = true
						}
					}
				}
				if mode != 0 && (!ops[obj.OpCall] || !ops[obj.OpGo] || !ops[obj.OpDefer]) {
					t.Fatalf("missing invoke ops %v", ops)
				}
				for n := 0; n < 3; n++ {
					if got, err := i.RunFunc("Run"); err != nil || got != 45 {
						t.Fatalf("Run=%v,%v", got, err)
					}
				}
			})
		}
	}
	for _, op := range []obj.Opcode{obj.OpCall, obj.OpGo, obj.OpDefer} {
		for _, aux := range []invokeCallAux{{}, {callAux: callAux{callSiteAux: callSiteAux{Target: -1}}, Method: "M"}} {
			if makeInstruction(nil, typedInstruction{Op: op, Aux: aux}) != nil {
				t.Fatal("unresolved invoke selected an unexpected executor")
			}
		}
	}
}

func TestDescriptionInvokeMethodEdges(t *testing.T) {
	const source = `package edges

type reader interface{ Read() int }
type inner struct{ n int }

func (p *inner) Read() int {
	if p == nil {
		return 7
	}
	return p.n
}

type outer struct{ *inner }
type private interface{ value() int }

func (p *inner) value() int {
	if p == nil {
		return 11
	}
	return p.n
}
func read(r reader) int    { return r.Read() }
func hidden(r private) int { return r.value() }
func nilValue() (r int) {
	defer func() {
		if recover() != nil {
			r = 13
		}
	}()
	var p *valueReceiver
	var x reader = p
	return x.Read()
}

type valueReceiver int

func (v valueReceiver) Read() int  { return int(v) }
func deferred(x reader, out *int)  { defer func() { *out = x.Read() }() }
func launch(x reader, ch chan int) { go func() { ch <- x.Read() }() }
func Run() int {
	var p *inner
	x := outer{&inner{5}}
	n := read(p) + hidden(p) + read(x) + hidden(x) + nilValue()
	out := 0
	deferred(p, &out)
	ch := make(chan int, 1)
	launch(x, ch)
	return n + out + <-ch
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("invoke_edges.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				privateFound := false
				for _, p := range i.funcs {
					for _, d := range p.Code {
						if aux, ok := d.Aux.(invokeCallAux); ok && aux.Method == "value" {
							privateFound = true
							if aux.Name == aux.Method {
								t.Fatal("private method ID lost package identity")
							}
						}
					}
				}
				if mode != 0 && !privateFound {
					t.Fatal("missing private invoke")
				}
				for n := 0; n < 3; n++ {
					if got, err := i.RunFunc("Run"); err != nil || got != 53 {
						t.Fatalf("Run=%v,%v want 53", got, err)
					}
				}
			})
		}
	}
}

func TestDescriptionInvokeDirectAdapters(t *testing.T) {
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			calls := 0
			registerHostDirectCalls(map[string]DirectCallAdapter{
				testCounterSelector: func(ctx DirectCallContext) {
					calls++
					ctx.SetResult(-1)
				},
			})
			const source = `package adapters

import host "github.com/goplus/ixgo/testdata/direct_call/host"

type counter interface{ Value() int }

func value(c counter) int { return c.Value() }
func deferred(c counter)  { defer c.Value() }
func launched(c counter)  { go c.Value() }
func Run() int {
	c := host.Counter(7)
	f := host.FallbackCounter(9)
	deferred(&c)
	launched(&c)
	return value(&c) + value(&f) + value(&c) + value(&f)
}
`
			i, err := NewContext(DisableMemo|mode).LoadInterp("invoke_adapter.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n := 0; n < 3; n++ {
				if got, err := i.RunFunc("Run"); err != nil || got != 16 {
					t.Fatalf("Run=%v,%v want 16", got, err)
				}
			}
			if calls != 6 {
				t.Fatalf("adapter calls=%d want 6", calls)
			}
		})
	}
}

func TestDescriptionImmediateClosureResults(t *testing.T) {
	const source = `package closures

func Run() int {
	x := 2
	func(n int) { x += n }(3)
	a, b := func(n int) (int, int) { return x + n, x }(4)
	_, c := func() (int, int) { return x, x + 1 }()
	r := func() (r int) {
		defer func() {
			if recover() != nil {
				r = x
			}
		}()
		panic("test")
	}()
	ch := make(chan int, 1)
	go func(n int) { ch <- x + n }(2)
	y := <-ch
	defer func(n int) { x += n }(10)
	return a + b + c + r + y
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprintf("mode=%v/extra=%v", mode, extra), func(t *testing.T) {
				i, err := NewContext(DisableMemo|mode|extra).LoadInterp("closure_results.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				for n := 0; n < 3; n++ {
					if got, err := i.RunFunc("Run"); err != nil || got != 32 {
						t.Fatalf("Run=%v,%v want 32", got, err)
					}
				}
			})
		}
	}
	for _, op := range []obj.Opcode{obj.OpCall, obj.OpGo, obj.OpDefer} {
		if makeInstruction(nil, typedInstruction{Op: op, Aux: closureCallAux{}}) != nil {
			t.Fatal("unresolved closure selected an unexpected executor")
		}
	}
}

func TestInstructionInvokeLookupFallbacks(t *testing.T) {
	for _, mapped := range []bool{false, true} {
		for _, missing := range []bool{false, true} {
			t.Run(fmt.Sprintf("mapped=%v/missing=%v", mapped, missing), func(t *testing.T) {
				_, i, err := loadTestSource(NewContext(DisableMemo), "lookup.go", "package lookup\n\nfunc Run() {}\n")
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				receiver := bytes.NewBufferString("abc")
				if mapped {
					i.msets[reflect.TypeOf(receiver)] = map[string]*function{}
				}
				name := "Len"
				if missing {
					name = "Missing"
				}
				aux := invokeCallAux{callAux: callAux{callSiteAux: callSiteAux{Target: 0}}, Method: name}
				run := makeInstruction(i, typedInstruction{Op: obj.OpCall, Result: 1, Aux: aux})
				fr := &frame{pfn: testMainFunc(i, "Run"), stack: []value{receiver, nil}, ipc: 1}
				for n := 0; n < 2; n++ {
					func() {
						defer func() {
							r := recover()
							if (r != nil) != missing {
								t.Fatalf("panic=%v missing=%v", r, missing)
							}
							if missing && !strings.Contains(fmt.Sprint(r), "no code for method:") {
								t.Fatalf("unexpected lookup error: %v", r)
							}
						}()
						run(fr)
						if fr.reg(1) != 3 {
							t.Fatalf("result=%v", fr.reg(1))
						}
					}()
				}
			})
		}
	}
}

func TestDescriptionClosureMissingMetadata(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(DisableMemo|EnableInstructionDescriptions), "binding.go", `package binding

func Run() int {
	x := 1
	return func() int { return x }()
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	found := false
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		for _, block := range compiled.Fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok {
					continue
				}
				closure, ok := call.Call.Value.(*ssa.MakeClosure)
				if !ok || len(closure.Bindings) == 0 {
					continue
				}
				found = true
				binding := closure.Bindings[0]
				saved := compiled.index[binding]
				delete(compiled.index, binding)
				aux := describeCall(compiled, &call.Call, nil, nil)
				compiled.index[binding] = saved
				if _, ok := aux.(callAux); !ok {
					t.Fatal("missing binding selected an unexpected executor")
				}
				fn := closure.Fn.(*ssa.Function)
				body := compiler.funcs[fn]
				delete(compiler.funcs, fn)
				aux = describeCall(compiled, &call.Call, nil, nil)
				compiler.funcs[fn] = body
				if _, ok := aux.(callAux); !ok {
					t.Fatal("missing body selected an unexpected executor")
				}
			}
		}
	}
	if !found {
		t.Fatal("missing captured closure")
	}
}

func TestDescriptionClosureBindingLayouts(t *testing.T) {
	const source = `package layouts

func recursive(n int) int {
	if n == 0 {
		return 1
	}
	return n * func(k int) int { return recursive(k) }(n-1)
}

func Run() int {
	a, b := 2, 3
	call := func(x int) (int, int) { return a + x, b + x }
	first, second := call(4)
	ch := make(chan int, 1)
	go func(x, y int) { ch <- x + y }(a, b)
	defer func(x, y int) { a += x; b += y }(first, second)
	return first + second + <-ch + recursive(4)
}
`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | EnableInstructionExecution} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("closure_layouts.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			foundCaptures := false
			for _, p := range i.funcs {
				for _, d := range p.Code {
					if aux, ok := d.Aux.(closureCallAux); ok {
						if len(aux.Bindings) >= 2 {
							foundCaptures = true
						}
						if makeInstruction(i, d) == nil {
							t.Fatal("missing closure executor")
						}
					}
				}
			}
			if mode != 0 && !foundCaptures {
				t.Fatal("missing multi-capture closure")
			}
			if got, err := i.RunFunc("Run"); err != nil || got != 42 {
				t.Fatalf("Run=%v,%v want 42", got, err)
			}
		})
	}
}

func TestDescriptionDirectCallTupleLoop(t *testing.T) {
	const path = "example.com/instructiondirecttupleloop"
	RegisterDirectCalls(path, map[string]DirectCallAdapter{
		"Pair": func(c DirectCallContext) { c.SetResult(tuple{1, 2}) },
	})
	const source = `package instructiondirecttupleloop

func Pair() (int, int) { return 0, 0 }
func Run(n int) int {
	total := 0
	for i := 0; i < n; i++ {
		a, b := Pair()
		total += a + b
	}
	return total
}
`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionDescriptions | EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		file, err := parser.ParseFile(ctx.FileSet, "direct_tuple_loop.go", source, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := ctx.LoadAstFile(path, file)
		if err != nil {
			t.Fatal(err)
		}
		i, err := NewInterp(ctx, pkg)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run", 3)
		if err != nil || got != 9 {
			t.Fatalf("mode %v = %v, %v; want 9", mode, got, err)
		}
		i.UnsafeRelease()
	}
}

func TestDescriptionReviewedExecution(t *testing.T) {
	const source = `package main

func pointer(s []int) *[2]int { return (*[2]int)(s) }
func zero(s []int) *[0]int { return (*[0]int)(s) }
func assertString(x any) (string, bool) { v, ok := x.(string); return v, ok }
func assertInt(x any) (int, bool) { v, ok := x.(int); return v, ok }
func mustString(x any) string { return x.(string) }
func number(x int) int64 { return int64(x) }
func boxed(x int) any { return x }
func sliced(s []int, l, h int) []int { return s[l:h] }
`
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableInstructionExecution | EnableCachedReg, EnableInstructionExecution | ExperimentalSupportGC} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|EnableInstructionDescriptions|mode).LoadInterp("reviewed.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if mode&EnableInstructionExecution != 0 {
				seen := map[obj.Opcode]bool{}
				for _, p := range i.funcs {
					for _, d := range p.Code {
						if d.Op == obj.OpTypeAssert || d.Op == obj.OpSliceToArrayPointer {
							if !d.RuntimeBound || makeInstruction(i, d) == nil {
								t.Fatalf("opcode %d has no bound executor", d.Op)
							}
							seen[d.Op] = true
						}
					}
				}
				if !seen[obj.OpTypeAssert] || !seen[obj.OpSliceToArrayPointer] {
					t.Fatal("missing reviewed execution opcodes")
				}
			}
			for _, tc := range []struct {
				name string
				args []value
				want value
			}{
				{"assertString", []value{nil}, tuple{"", false}},
				{"assertInt", []value{nil}, tuple{0, false}},
				{"assertString", []value{"ok"}, tuple{"ok", true}},
				{"assertString", []value{1}, tuple{"", false}},
				{"number", []value{7}, int64(7)},
				{"boxed", []value{7}, 7},
				{"sliced", []value{[]int{1, 2, 3}, 1, 3}, []int{2, 3}},
			} {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("%s = %#v, %v; want %#v", tc.name, got, err, tc.want)
				}
			}
			for _, s := range [][]int{nil, {}, {1}} {
				if _, err := i.RunFunc("pointer", s); err == nil || !strings.Contains(err.Error(), "cannot convert slice") {
					t.Fatalf("pointer(%v): %v", s, err)
				}
			}
			s := []int{1, 2, 3}
			got, err := i.RunFunc("pointer", s)
			if err != nil {
				t.Fatal(err)
			}
			got.(*[2]int)[1] = 9
			if s[1] != 9 {
				t.Fatal("array pointer lost backing storage")
			}
			got, err = i.RunFunc("zero", []int(nil))
			if err != nil || got != (*[0]int)(nil) {
				t.Fatalf("zero nil = %v, %v", got, err)
			}
			got, err = i.RunFunc("zero", []int{})
			if err != nil || got.(*[0]int) == nil {
				t.Fatalf("zero empty = %v, %v", got, err)
			}
			if _, err := i.RunFunc("mustString", nil); err == nil {
				t.Fatal("nil assertion succeeded")
			}
			if _, err := i.RunFunc("mustString", 1); err == nil {
				t.Fatal("invalid assertion succeeded")
			}
		})
	}
}

func TestDescriptionNilArrayPointerIndex(t *testing.T) {
	const source = `package main

func index(p *[2]int) int { return p[0] }
func indexAddr(p *[2]int) *int { return &p[0] }
`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		i, err := NewContext(DisableMemo|EnableInstructionDescriptions|mode).LoadInterp("nil_index.go", source)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"index", "indexAddr"} {
			if _, err := i.RunFunc(name, (*[2]int)(nil)); err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
				t.Fatalf("mode %v %s: %v", mode, name, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestInstructionRuntimeRegisterSelection(t *testing.T) {
	for _, bound := range []bool{false, true} {
		d := typedInstruction{Op: obj.OpConvert, Result: 4, Args: []register{2}, Aux: conversionAux{Source: reflect.TypeOf(0), Target: reflect.TypeOf(int64(0))}}
		if bound {
			bindRuntimeRegisters(&d)
			d.Result, d.Args = 0, []register{0}
		}
		fr := &frame{stack: []value{99, nil, 7, nil, nil}}
		makeInstruction(nil, d)(fr)
		if fr.stack[4] != int64(7) || fr.stack[0] != 99 {
			t.Fatalf("bound=%t: registers=%v", bound, fr.stack)
		}
	}
	if _, ok := reflect.TypeFor[function]().FieldByName("descriptionIndex"); ok {
		t.Fatal("runtime function retains compile-time description registers")
	}
}

func TestInstructionExclusiveBackend(t *testing.T) {
	const source = `package main
func pair(n int) (int, int) { return n, n+1 }
func Run() (result int) {
 defer func() { result++ }()
 m := make(map[int]int)
 s := make([]int, 2, 4)
 for i := range s { a,b := pair(i); s[i] = a+b; m[i] = s[i] }
 ch := make(chan int, 1)
 ch <- m[1]
 select { case n := <-ch: result = n; default: result = -10 }
 for _, n := range m { result += n }
 for _, r := range "a" { result += int(r)-97 }
 return
}`
	for _, mode := range []Mode{0, EnableInstructionDescriptions, EnableInstructionExecution} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("exclusive.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			got, err := i.RunFunc("Run")
			if err != nil || got != 8 {
				t.Fatalf("Run=%v,%v; want 8", got, err)
			}
			for _, p := range i.funcs {
				if mode&EnableInstructionExecution != 0 {
					for pc, d := range p.Code {
						if makeInstruction(i, d) == nil {
							t.Fatalf("missing executor at %s:%d", p.metadata.name, pc)
						}
					}
				}
			}
		})
	}
}

func TestInstructionExclusiveTestdata(t *testing.T) {
	for _, name := range []string{"boundmeth.go", "complit.go", "coverage.go", "defer.go", "fieldprom.go", "ifaceconv.go", "ifaceprom.go", "initorder.go", "methprom.go", "mrvchain.go", "range.go", "recover.go", "reflect.go", "static.go", "recover2.go", "issue23536.go", "issue5963.go"} {
		t.Run(name, func(t *testing.T) {
			for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
				t.Run(fmt.Sprint(mode), func(t *testing.T) {
					if _, err := Run("testdata/"+name, nil, DisableMemo|mode); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

func TestInstructionRejectsStackLowering(t *testing.T) {
	defer func() {
		if got := recover(); got != "stack lowering called with instruction or bytecode dispatch execution enabled" {
			t.Fatalf("panic=%v", got)
		}
	}()
	makeInstr(nil, &Interp{config: &InterpConfig{Mode: EnableInstructionExecution}}, nil, nil)
}

func TestInstructionExclusiveGCAndDebug(t *testing.T) {
	const source = `package main
import "runtime"
func Run(n int) int {
 p,q := new(int),new(int)
 *p,*q = 7,9
 if n > 0 { p=q }
 runtime.GC()
 return *p
}`
	for _, extra := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(extra), func(t *testing.T) {
			ctx := NewContext(EnableInstructionExecution | extra)
			callbacks := 0
			ctx.SetDebug(func(info *DebugInfo) { callbacks++ })
			i, err := ctx.LoadInterp("exclusive_debug.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for _, n := range []int{0, 1, 0, 1} {
				got, err := i.RunFunc("Run", n)
				want := 7
				if n > 0 {
					want = 9
				}
				if err != nil || got != want {
					t.Fatalf("Run(%d)=%v,%v; want %d", n, got, err, want)
				}
			}
			if callbacks == 0 {
				t.Fatal("debug callback was not invoked")
			}
		})
	}
}

func TestInstructionExclusiveBlankFields(t *testing.T) {
	const source = `package main
import "reflect"
var calls int
func value() int { calls++; return 9 }
func Run() int {
 v := struct { _ int; X int }{value(),3}
 if reflect.ValueOf(v).Field(0).Int()!=0 { panic("blank field was written") }
 return calls+v.X
}`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		i, err := NewContext(mode).LoadInterp("blank.go", source)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		i.UnsafeRelease()
		if err != nil || got != 4 {
			t.Fatalf("mode %v: %v,%v", mode, got, err)
		}
	}
}

func TestInstructionExclusiveLinknameInit(t *testing.T) {
	const source = `package main
import (_ "unsafe"; _ "pkg")
//go:linkname a pkg.v
var a int=200
func main() {}`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		ctx := NewContext(mode)
		ctx.AddImportFile("pkg", "pkg.go", "package pkg; var v int=100")
		_, err := ctx.RunFile("main.go", source, nil)
		if err == nil || err.Error() != `duplicated definition of symbol pkg.v, from main and pkg` {
			t.Fatalf("mode %v: %v", mode, err)
		}
	}
}

func TestInstructionExclusiveDirectGoDefer(t *testing.T) {
	const path = "example.com/instructiondirectgodefer"
	RegisterDirectCalls(path, map[string]DirectCallAdapter{"Send": func(c DirectCallContext) { DirectCallArg[chan int](c, 0) <- 99 }})
	const source = `package p
func Send(ch chan int) { ch<-7 }
func Run() int {
 ch:=make(chan int,2)
 func(){defer Send(ch)}()
 go Send(ch)
 return <-ch + <-ch
}`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		ctx := NewContext(mode)
		file, err := parser.ParseFile(ctx.FileSet, "direct_go_defer.go", source, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := ctx.LoadAstFile(path, file)
		if err != nil {
			t.Fatal(err)
		}
		i, err := NewInterp(ctx, pkg)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		i.UnsafeRelease()
		if err != nil || got != 14 {
			t.Fatalf("mode %v: %v,%v", mode, got, err)
		}
	}
}

// checkInstructionLayout validates the instruction backend's own frame contract.
func checkInstructionLayout(t *testing.T, p *function, compiled *compileFunction, gc bool) {
	t.Helper()
	check := func(r register) {
		t.Helper()
		if r < -1 || int(r) >= len(p.stack) {
			t.Fatalf("%s: register %d outside frame of %d slots", p.metadata.name, r, len(p.stack))
		}
	}
	if len(p.Code) != len(p.Instrs) || len(compiled.ssaInstrs) != len(p.Instrs) {
		t.Fatalf("%s: instruction/source alignment mismatch", p.metadata.name)
	}
	if gc && p.hasGCRegs && (len(p.gcRegs) != len(p.Instrs) || len(p.gcReady) != len(p.Instrs)) {
		t.Fatalf("%s: GC metadata does not cover every PC", p.metadata.name)
	}
	for _, d := range p.Code {
		if !d.RuntimeBound {
			t.Fatalf("%s: unbound instruction", p.metadata.name)
		}
		check(d.Result)
		check(d.RuntimeResult)
		for _, r := range d.Args {
			check(r)
		}
		for _, r := range d.RuntimeArgs {
			check(r)
		}
		if aux, ok := d.Aux.(fieldAux); ok && aux.Cached {
			check(aux.ReceiverCache)
		}
		if aux, ok := d.Aux.(phiAux); ok {
			for _, r := range aux.Results {
				check(r)
			}
			for _, r := range aux.RuntimeResults {
				check(r)
			}
			for _, edges := range aux.RuntimeEdges {
				for _, r := range edges {
					check(r)
				}
			}
		}
	}
	for pc := range p.gcRegs {
		for _, r := range p.gcRegsForPC(pc) {
			check(r)
		}
	}
	for _, pc := range p.Blocks {
		if pc < 0 || pc >= len(p.Instrs) {
			t.Fatalf("%s: block PC %d out of range", p.metadata.name, pc)
		}
	}
}

func TestInstructionCreationErrors(t *testing.T) {
	const source = `package main
func channel(n int) { _=make(chan int,n) }
func slice(n,c int) { _=make([]int,n,c) }
func recoverSlice(n,c int) (ok bool) { defer func(){ok=recover()!=nil}(); slice(n,c); return }
`
	i, err := NewContext(EnableInstructionExecution|DisableMemo).LoadInterp("creation_errors.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, tc := range []struct {
		name    string
		args    []any
		message string
	}{
		{"channel", []any{-1}, "makechan: size out of range"},
		{"slice", []any{-1, 0}, "makeslice: len out of range"},
		{"slice", []any{0, -1}, "makeslice: cap out of range"},
	} {
		_, err := i.RunFunc(tc.name, tc.args...)
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Fatalf("%s%v: %v", tc.name, tc.args, err)
		}
	}
	got, err := i.RunFunc("recoverSlice", 2, 1)
	if err != nil || got != true {
		t.Fatalf("recoverSlice: %v,%v", got, err)
	}
	// Directional channel types are supported by the runtime factory even though
	// ordinary SSA make instructions generally use a bidirectional channel.
	for _, dir := range []reflect.ChanDir{reflect.RecvDir, reflect.SendDir} {
		typ := reflect.ChanOf(dir, reflect.TypeOf(0))
		run := makeInstruction(i, typedInstruction{Op: obj.OpMakeChan, Result: 1, Args: []register{0}, Aux: creationAux{Target: typ}})
		fr := &frame{stack: []value{1, nil}}
		run(fr)
		if reflect.TypeOf(fr.reg(1)) != typ {
			t.Fatal("directional channel type lost")
		}
	}
}

func TestInstructionReviewedCallDestinations(t *testing.T) {
	const source = `package main
import "strings"
func pair(x int) (int,int) { return x,x+1 }
func pair2(x,y int) (int,int) { return x+y,x-y }
func recovered(x int) (a,b int) { defer func(){ if recover()!=nil { a,b=x,x+1 } }(); panic(x) }
type source interface { Pair(int) (int,int) }
type item int
func (v item) Pair(x int) (int,int) { return int(v)+x,x }
func Run(n int) int {
 total:=0
 f:=pair
 var v source=item(3)
 for x:=0;x<n;x++ {
	a,b:=pair(x); total+=a+b
	c,d:=pair2(x,2); total+=c+d
	e,_:=pair(x); total+=e
	g,h:=f(x); total+=g+h
	j,k:=v.Pair(x); total+=j+k
	l,m:=recovered(x); total+=l+m
	s,_,ok:=strings.Cut("a:b",":"); if !ok { panic("cut") }; total+=len(s)
	captured:=x
	q,r:=func(y int)(int,int){ return captured+y,y }(2); total+=q+r
	pair(x)
 }
 return total
}`
	var want interface{}
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableInstructionExecution | EnableCachedReg, EnableInstructionExecution | ExperimentalSupportGC} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		compiler, i, err := loadTestCompiler(ctx, "review_calls.go", source)
		if err != nil {
			t.Fatal(err)
		}
		if mode&EnableInstructionExecution != 0 {
			var elided int
			for _, fn := range i.funcs {
				compiled := compiler.testCompile(fn)
				elided += len(compiled.elidedExtract)
				for _, instr := range compiled.ssaInstrs {
					if ex, ok := instr.(*ssa.Extract); ok {
						if _, found := compiled.elidedExtract[ex]; found {
							t.Fatalf("elided Extract still executes in %s", fn.metadata.name)
						}
					}
				}
				if len(compiled.elidedTuples) > 0 && fn.childFrameReg != compiled.elidedTuples[0] {
					t.Fatalf("%s has no reusable tuple slot", fn.metadata.name)
				}
			}
			if elided == 0 {
				t.Fatal("no call Extracts elided")
			}
		}
		for repeat := 0; repeat < 3; repeat++ {
			got, runErr := i.RunFunc("Run", 10)
			if runErr != nil {
				t.Fatal(runErr)
			}
			if mode == 0 {
				want = got
			} else if got != want {
				t.Fatalf("mode %v: got %v want %v", mode, got, want)
			}
		}
		i.UnsafeRelease()
	}
}

func TestInstructionReviewedBodySpecializers(t *testing.T) {
	const source = `package main
func one(x int)(int,int){return x,x+1}
func two(x,y int)(int,int){return x+y,x-y}
func recovering(x int)(a,b int){defer func(){recover()}();return x,x}
func Run() int {a,b:=one(5);c,d:=two(a,b);return c+d}`
	i, err := NewContext(DisableMemo|EnableInstructionExecution).LoadInterp("review_specializers.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, fn := range i.funcs {
		switch fn.metadata.shortName {
		case "one", "two":
			args := []register{0}
			if fn.metadata.shortName == "two" {
				args = append(args, 1)
			}
			if makeInstructionBodyCallSpecializer(fn, args, []register{2, 3}) == nil {
				t.Fatalf("missing specializer for %s", fn.metadata.name)
			}
			if makeInstructionBodyCallSpecializer(fn, args, []register{2, -1}) != nil {
				t.Fatal("specialized discarded result")
			}
			atomic.StoreInt32(&fn.cached, 1)
			caller := &frame{pfn: &function{}, stack: []value{5, 6, nil, nil, nil}}
			caller.pfn.childFrameReg = 4
			run := makeInstructionBodyCallSpecializer(fn, args, []register{2, 3})
			run(caller)
			spare, ok := caller.stack[4].(*frame)
			if !ok || spare.caller != nil || caller.callee != nil {
				t.Fatalf("%s did not cache a detached child", fn.metadata.name)
			}
			run(caller)
			if caller.stack[4] != spare {
				t.Fatalf("%s did not reuse its child", fn.metadata.name)
			}
		case "recovering":
			if makeInstructionBodyCallSpecializer(fn, []register{0}, []register{2, 3}) != nil {
				t.Fatal("specialized recovering body")
			}
		}
	}
	got, err := i.RunFunc("Run")
	if err != nil || got != 10 {
		t.Fatalf("got %v, %v; want 10", got, err)
	}
}

func TestPR598FieldAddrOffsetExecution(t *testing.T) {
	type record struct {
		padding byte
		hidden  int
	}
	typ := reflect.TypeFor[record]()
	field := typ.Field(1)
	for _, cached := range []bool{false, true} {
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("cached=%t/bound=%t", cached, bound), func(t *testing.T) {
				left, right := &record{hidden: 7}, &record{hidden: 11}
				d := typedInstruction{
					Op: obj.OpFieldAddr, Result: 1, Args: []register{0},
					Aux: fieldAux{Index: -1, Source: reflect.TypeFor[*record](), Field: field.Type, Offset: field.Offset, Cached: cached, ReceiverCache: 2},
				}
				if bound {
					bindRuntimeRegisters(&d)
					d.Result, d.Args = 99, nil
				}
				execute := makeInstruction(nil, d)
				fr := &frame{stack: []value{left, nil, nil}}
				for _, receiver := range []*record{left, left, right, right, left} {
					fr.stack[0] = receiver
					execute(fr)
					if got := fr.stack[1].(*int); got != &receiver.hidden {
						t.Fatalf("address = %p, want %p", got, &receiver.hidden)
					}
				}
				if cached && fr.stack[2] != left {
					t.Fatalf("receiver cache = %v, want %v", fr.stack[2], left)
				}
			})
		}
	}
}

func TestPR598FieldExecutionModes(t *testing.T) {
	const source = `package main
import "runtime"
type inner struct { hidden int }
type record struct { padding byte; inner }
type pointer *record
func identity(v inner) inner { return v }
func read(v inner) int { return identity(v).hidden }
func update() int {
 left, right := &record{inner:inner{hidden:1}}, &record{inner:inner{hidden:10}}
 for i:=0; i<6; i++ {
	current:=pointer(left)
	if i>=3 { current=pointer(right) }
	current.hidden += i
	runtime.GC()
 }
 return read(left.inner)*100+read(right.inner)
}
func nilAfterValid() {
 current:=new(record)
 for i:=0; i<2; i++ {
	if i>0 { current=nil }
	_=&current.hidden
 }
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC, ExperimentalSupportGC | EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan | EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(DisableMemo | EnableInstructionExecution | mode)
			ctx.SetLeastCallForEnablePool(0)
			_, i, err := loadTestSource(ctx, "pr598_fields.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			p := testMainFunc(i, "update")
			cachedFields := 0
			for _, d := range p.Code {
				if d.Op != obj.OpFieldAddr {
					continue
				}
				aux := d.Aux.(fieldAux)
				if aux.Cached != (mode&EnableCachedReg != 0) {
					t.Fatalf("unexpected cache metadata: %#v", aux)
				}
				if aux.Cached {
					cachedFields++
					found := false
					for _, reg := range p.cacheRegs {
						found = found || reg == aux.ReceiverCache
					}
					if !found {
						t.Fatalf("cache register %d is not GC tracked", aux.ReceiverCache)
					}
				}
			}
			if mode&EnableCachedReg != 0 && cachedFields == 0 {
				t.Fatal("missing cached field instructions")
			}
			for n := 0; n < 3; n++ {
				if got, err := i.RunFunc("update"); err != nil || got != 422 {
					t.Fatalf("update = %v, %v; want 422", got, err)
				}
			}
			if _, err := i.RunFunc("nilAfterValid"); err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
				t.Fatalf("nil receiver error = %v", err)
			}
		})
	}
}

func TestPR598ChangeTypeNilZero(t *testing.T) {
	type pointer *int
	type slice []int
	type mapping map[string]int
	type channel chan int
	type function func() int
	type record struct{ hidden int }
	for _, target := range []reflect.Type{
		reflect.TypeFor[pointer](), reflect.TypeFor[slice](), reflect.TypeFor[mapping](),
		reflect.TypeFor[channel](), reflect.TypeFor[function](), reflect.TypeFor[record](),
		reflect.TypeFor[[3]int](), reflect.TypeFor[any](), reflect.TypeFor[int](),
	} {
		t.Run(target.String(), func(t *testing.T) {
			for _, bound := range []bool{false, true} {
				d := typedInstruction{Op: obj.OpChangeType, Result: 1, Args: []register{0}, Aux: conversionAux{Source: target, Target: target}}
				if bound {
					bindRuntimeRegisters(&d)
					d.Result, d.Args = 99, nil
				}
				execute := makeInstruction(nil, d)
				fr := &frame{stack: []value{nil, nil}}
				want := reflect.Zero(target).Interface()
				for n := 0; n < 3; n++ {
					execute(fr)
					if !reflect.DeepEqual(fr.stack[1], want) || reflect.TypeOf(fr.stack[1]) != reflect.TypeOf(want) {
						t.Fatalf("zero = %#v (%T), want %#v (%T)", fr.stack[1], fr.stack[1], want, want)
					}
				}
				if allocs := testing.AllocsPerRun(100, func() { execute(fr) }); allocs != 0 {
					t.Fatalf("nil ChangeType allocated %v times", allocs)
				}
			}
		})
	}
}

func TestPR598FieldAddrDescriptionIsIdempotent(t *testing.T) {
	const source = `package main

type record struct { padding byte; hidden int }
func Run(p *record) *int { return &p.hidden }
`
	ctx := NewContext(DisableMemo | EnableInstructionExecution | EnableCachedReg)
	compiler, i, err := loadTestCompiler(ctx, "pr598_field_addr_description.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := testMainFunc(i, "Run")
	var field *ssa.FieldAddr
	for _, instr := range compiler.testCompile(p).ssaInstrs {
		if v, ok := instr.(*ssa.FieldAddr); ok {
			field = v
			break
		}
	}
	if field == nil {
		t.Fatal("missing FieldAddr")
	}
	beforeStack, beforeCache := len(p.stack), len(p.cacheRegs)
	want := describeInstruction(compiler.testCompile(p), field, field.Operands(nil), nil)
	for n := 0; n < 100; n++ {
		got := describeInstruction(compiler.testCompile(p), field, field.Operands(nil), nil)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("description %d changed: %#v != %#v", n, got, want)
		}
	}
	if len(p.stack) != beforeStack || len(p.cacheRegs) != beforeCache {
		t.Fatalf("repeated descriptions grew layout: stack %d/%d cache %d/%d", len(p.stack), beforeStack, len(p.cacheRegs), beforeCache)
	}
}

func TestInstructionReviewedInvokeAdapterDestinations(t *testing.T) {
	receiver := reflect.TypeOf((*bytes.Buffer)(nil))
	methods := new(sync.Map)
	methods.Store("ReadByte", DirectCallAdapter(func(c DirectCallContext) { c.SetResult(tuple{byte(42), nil}) }))
	old, existed := directCallMethods.Load(receiver)
	directCallMethods.Store(receiver, methods)
	defer func() {
		if existed {
			directCallMethods.Store(receiver, old)
		} else {
			directCallMethods.Delete(receiver)
		}
	}()
	const source = `package main
import("bytes";"io")
func Run() int {
 var r io.ByteReader=bytes.NewBufferString("abc")
 total:=0
 for j:=0;j<3;j++ { b,err:=r.ReadByte();if err!=nil {panic(err)};total+=int(b) }
 return total
}`
	i, err := NewContext(DisableMemo|EnableInstructionExecution).LoadInterp("review_invoke_adapter.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	got, err := i.RunFunc("Run")
	if err != nil || got != 126 {
		t.Fatalf("got %v, %v; want 126", got, err)
	}
}

func TestInstructionSelectZeroLayout(t *testing.T) {
	const source = `package main
 type large struct{ Data [128]int }
 func Run() int {
	a,b:=make(chan large,1),make(chan large)
	close(b)
	a<-large{Data:[128]int{7}}
	var disabled chan large
	select {case x:=<-a: if x.Data[0]!=7 {panic("value")}; case <-disabled: }
	select {case x,ok:=<-b: if ok || x.Data[0]!=0 {panic("closed")}; default: panic("default")}
	select {case x:=<-a: return x.Data[0]; default: return 42}
 }`
	i, err := NewContext(EnableInstructionExecution|DisableMemo).LoadInterp("select_zero.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for n := 0; n < 20; n++ {
		got, err := i.RunFunc("Run")
		if err != nil || got != 42 {
			t.Fatalf("Run=%v,%v", got, err)
		}
	}
}

func TestPR598SliceAssertLazyInstruction(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			for _, tc := range []struct {
				name string
				d    typedInstruction
				in   []value
				want value
			}{
				{"slice", typedInstruction{Op: obj.OpSlice, Result: 3, Args: []register{0, 1, 2}, Aux: sliceAux{Low: true, High: true, Target: reflect.TypeFor[[]int]()}}, []value{[]int{1, 2, 3}, 1, 2, nil}, []int{2}},
				{"string", typedInstruction{Op: obj.OpSlice, Result: 3, Args: []register{0, 1, 2}, Aux: sliceAux{Low: true, High: true, Target: reflect.TypeFor[string]()}}, []value{"abc", 1, 2, nil}, "b"},
				{"assert", typedInstruction{Op: obj.OpTypeAssert, Result: 1, Args: []register{0}, Aux: typeAssertAux{Source: reflect.TypeFor[any](), Target: reflect.TypeFor[int](), AssertedType: types.Typ[types.Int]}}, []value{42, nil}, 42},
				{"assertCommaOK", typedInstruction{Op: obj.OpTypeAssert, Result: 1, Args: []register{0}, Aux: typeAssertAux{Source: reflect.TypeFor[any](), Target: reflect.TypeFor[int](), AssertedType: types.Typ[types.Int], CommaOk: true}}, []value{42, nil}, tuple{42, true}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					d := tc.d
					if bound {
						bindRuntimeRegisters(&d)
						d.Result, d.Args = 99, nil
					}
					execute := makeInstruction(nil, d)
					// A nil function makes a runtime function lookup panic.
					fr := &frame{stack: tc.in}
					execute(fr)
					if got := fr.stack[tc.d.Result]; !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %#v, want %#v", got, tc.want)
					}
					if tc.name == "assert" {
						if allocs := testing.AllocsPerRun(100, func() { execute(fr) }); allocs != 0 {
							t.Fatalf("successful assertion allocated %v times", allocs)
						}
					}
					if tc.name == "slice" || tc.name == "string" {
						// The result header is boxed once; lazy diagnostics add no allocation.
						if allocs := testing.AllocsPerRun(100, func() { execute(fr) }); allocs != 1 {
							t.Fatalf("slice executor allocations = %v, want one result box", allocs)
						}
					}
				})
			}
		})
	}
}

func TestPR598SliceAssertPanicIdentity(t *testing.T) {
	const source = `package main
func Slice(n int) []int { return []int{1,2,3}[:n] }
func Slice3(n int) []int { return []int{1,2,3}[0:1:n] }
func Assert(v any) int { return v.(int) }
func CommaOK(v any) bool { _, ok := v.(int); return ok }
`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(DisableMemo | mode)
			var seen []funcInstr
			replacement := fmt.Errorf("replacement panic")
			ctx.SetPanic(func(info *PanicInfo) {
				switch info.funcInstr.(type) {
				case *ssa.Slice, *ssa.TypeAssert, obj.Source, *obj.Source:
					seen = append(seen, info.funcInstr)
					if info.Position().Filename != "pr598_slice_assert.go" {
						t.Errorf("invalid panic position: %v", info.Position())
					}
					if info.Error == nil {
						t.Error("missing panic error")
					}
					info.Error = replacement
				case functionInfo:
					fn := info.Parent()
					if fn.String() != "main."+fn.Name() || !fn.Pos().IsValid() || info.Position().Filename != "pr598_slice_assert.go" {
						t.Errorf("function-level callback target = %v at %v", fn, info.Position())
					}
				default:
					t.Errorf("panic callback identity = %T", info.funcInstr)
				}
			})
			compiler, i, err := loadTestCompiler(ctx, "pr598_slice_assert.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for _, tc := range []struct {
				name string
				arg  value
			}{
				{"Slice", 4}, {"Slice3", 4}, {"Assert", "bad"}, {"Assert", nil}, {"CommaOK", "bad"}, {"CommaOK", nil},
			} {
				seen = nil
				got, err := i.RunFunc(tc.name, tc.arg)
				if tc.name == "CommaOK" {
					if err != nil || got != false {
						t.Fatalf("CommaOK = %v, %v", got, err)
					}
				} else if err == nil || !strings.Contains(err.Error(), replacement.Error()) {
					t.Fatalf("%s error = %v", tc.name, err)
				}
				if len(seen) != 1 {
					t.Fatalf("%s callbacks = %d, want 1", tc.name, len(seen))
				}
				p := testMainFunc(i, tc.name)
				found := false
				for _, block := range compiler.testCompile(p).Fn.Blocks {
					for _, instr := range block.Instrs {
						if instr == seen[0] {
							found = true
						}
					}
				}
				if mode == 0 && !found {
					t.Fatalf("%s callback did not receive original SSA instruction", tc.name)
				}
			}
		})
	}
}

func TestSharedMissingInitRule(t *testing.T) {
	ctx := NewContext(DisableMemo)
	i, err := ctx.LoadInterp("missing_init.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	prog := ssa.NewProgram(token.NewFileSet(), 0)
	pkg := prog.CreatePackage(types.NewPackage("example.com/sharedmissinginit", "missing"), nil, nil, true)
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	fn := prog.NewFunction("init", sig, "package initializer")
	fn.Pkg = pkg
	if !skipMissingInit(i, fn, ctx) {
		t.Fatal("missing package initializer must be omitted")
	}
	key := fn.String()
	directCallBindings.Store(key, DirectCallAdapter(func(DirectCallContext) {}))
	defer directCallBindings.Delete(key)
	if skipMissingInit(i, fn, ctx) {
		t.Fatal("direct initializer must not be omitted")
	}
	// Overrides disable direct adapters, even when they are not reflected functions.
	i.config.Externals.Store(key, struct{}{})
	if !skipMissingInit(i, fn, ctx) {
		t.Fatal("disabled direct initializer without reflected code must be omitted")
	}
	i.config.Externals.Store(key, reflect.ValueOf(func() {}))
	if skipMissingInit(i, fn, ctx) {
		t.Fatal("reflected initializer must not be omitted")
	}
	i.config.Externals.Delete(key)
	directCallBindings.Delete(key)
	fn.Blocks = []*ssa.BasicBlock{{}}
	if skipMissingInit(i, fn, ctx) {
		t.Fatal("source initializer must not be omitted")
	}
	ordinary := prog.NewFunction("ordinary", sig, "")
	ordinary.Pkg = pkg
	if skipMissingInit(i, ordinary, ctx) {
		t.Fatal("missing ordinary function must not be omitted")
	}
}

func TestPR598ExecutorBoundaryCoverage(t *testing.T) {
	type ints []int
	cases := []struct {
		name  string
		d     typedInstruction
		stack []value
		want  value
	}{
		{"index", typedInstruction{Op: obj.OpIndex, Result: 2, Args: []register{0, 1}, Aux: indexAux{}}, []value{[]int{3, 9}, 1, nil}, 9},
		{"stringLookup", typedInstruction{Op: obj.OpLookup, Result: 2, Args: []register{0, 1}, Aux: lookupAux{}}, []value{"abc", 1, nil}, byte('b')},
		{"mapLookup", typedInstruction{Op: obj.OpLookup, Result: 2, Args: []register{0, 1}, Aux: lookupAux{Element: reflect.TypeFor[int]()}}, []value{map[string]int{"x": 7}, "x", nil}, 7},
		{"threeIndexSlice", typedInstruction{Op: obj.OpSlice, Result: 4, Args: []register{0, 1, 2, 3}, Aux: sliceAux{Low: true, High: true, Max: true, Target: reflect.TypeFor[[]int]()}}, []value{[]int{1, 2, 3}, 0, 2, 2, nil}, []int{1, 2}},
		{"namedSlice", typedInstruction{Op: obj.OpSlice, Result: 3, Args: []register{0, 1, 2}, Aux: sliceAux{Low: true, High: true, Target: reflect.TypeFor[ints]()}}, []value{ints{1, 2, 3}, 1, 2, nil}, ints{2}},
		{"arrayPointer", typedInstruction{Op: obj.OpSliceToArrayPointer, Result: 1, Args: []register{0}, Aux: conversionAux{Target: reflect.TypeFor[*[2]int]()}}, []value{[]int{3, 4}, nil}, &[2]int{3, 4}},
		{"interfaceMove", typedInstruction{Op: obj.OpMakeInterface, Result: 1, Args: []register{0}, Aux: conversionAux{}}, []value{42, nil}, 42},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := makeInstruction(nil, tc.d)
			fr := &frame{stack: tc.stack}
			run(fr)
			if !reflect.DeepEqual(fr.reg(tc.d.Result), tc.want) {
				t.Fatalf("got %#v want %#v", fr.reg(tc.d.Result), tc.want)
			}
		})
	}
	for _, d := range []typedInstruction{
		{Op: obj.OpDebugRef},
		{Op: obj.OpRange, Args: []register{0}, Aux: rangeAux{Source: reflect.TypeFor[int]()}},
		{Op: obj.OpFieldAddr, Args: []register{0}, Aux: fieldAux{}},
		{Op: obj.OpSlice, Args: []register{-1}, Aux: sliceAux{}},
		{Op: obj.OpChangeType, Args: []register{-1}, Aux: conversionAux{}},
		{Op: obj.OpConvert, Args: []register{-1}, Aux: conversionAux{}},
		{Op: obj.OpSliceToArrayPointer, Args: []register{-1}, Aux: conversionAux{}},
		{Op: obj.OpMakeInterface, Args: []register{-1}, Aux: conversionAux{}},
		{Op: obj.OpTypeAssert, Args: []register{-1}, Aux: typeAssertAux{}},
	} {
		if makeInstruction(nil, d) != nil {
			t.Fatalf("accepted incomplete opcode %v", d.Op)
		}
	}
	fr := &frame{stack: []value{tuple{1}}}
	makeInstruction(nil, typedInstruction{Op: obj.OpExtract, Result: -1, Args: []register{0}, Aux: extractAux{Index: 0}})(fr)
	ch := make(chan any, 1)
	makeInstruction(&Interp{}, typedInstruction{Op: obj.OpSend, Args: []register{0, 1}, Aux: sendAux{}})(&frame{stack: []value{ch, nil}})
	if got := <-ch; got != nil {
		t.Fatalf("sent %#v", got)
	}
	var out any = 42
	makeInstruction(nil, typedInstruction{Op: obj.OpStore, Args: []register{0, 1}, Aux: storeAux{}})(&frame{stack: []value{&out, nil}})
	if out != nil {
		t.Fatalf("stored %#v", out)
	}
}

func TestPR598SelectNilSendGC(t *testing.T) {
	const source = `package main
 func Run() bool {
	ch:=make(chan any,1)
	select {case ch<-nil:default:panic("send")}
	select {case v:=<-ch:return v==nil;default:panic("receive")}
 }`
	i, err := NewContext(EnableInstructionExecution|ExperimentalSupportGC|EnableGCExecutionPlan).LoadInterp("select_gc.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	got, err := i.RunFunc("Run")
	if err != nil || got != true {
		t.Fatalf("Run=%v,%v", got, err)
	}
}

func TestInstructionScalarChangeType(t *testing.T) {
	type namedBool bool
	type otherBool bool
	type namedInt int
	type otherInt int
	type namedInt8 int8
	type otherInt8 int8
	type namedInt16 int16
	type otherInt16 int16
	type namedInt32 int32
	type otherInt32 int32
	type namedInt64 int64
	type otherInt64 int64
	type namedUint uint
	type otherUint uint
	type namedUint8 uint8
	type otherUint8 uint8
	type namedUint16 uint16
	type otherUint16 uint16
	type namedUint32 uint32
	type otherUint32 uint32
	type namedUint64 uint64
	type otherUint64 uint64
	type namedUintptr uintptr
	type otherUintptr uintptr
	type namedFloat32 float32
	type otherFloat32 float32
	type namedFloat64 float64
	type otherFloat64 float64
	type namedComplex64 complex64
	type otherComplex64 complex64
	type namedComplex128 complex128
	type otherComplex128 complex128
	type namedString string
	type otherString string
	cases := []struct{ basic, named, other value }{
		{bool(true), namedBool(true), otherBool(true)},
		{int(-7), namedInt(-7), otherInt(-7)},
		{int8(-127), namedInt8(-127), otherInt8(-127)},
		{int16(-32767), namedInt16(-32767), otherInt16(-32767)},
		{int32(-2147483647), namedInt32(-2147483647), otherInt32(-2147483647)},
		{int64(-9223372036854775807), namedInt64(-9223372036854775807), otherInt64(-9223372036854775807)},
		{uint(42), namedUint(42), otherUint(42)},
		{uint8(255), namedUint8(255), otherUint8(255)},
		{uint16(65535), namedUint16(65535), otherUint16(65535)},
		{uint32(4294967295), namedUint32(4294967295), otherUint32(4294967295)},
		{uint64(18446744073709551615), namedUint64(18446744073709551615), otherUint64(18446744073709551615)},
		{uintptr(42), namedUintptr(42), otherUintptr(42)},
		{float32(-1.25), namedFloat32(-1.25), otherFloat32(-1.25)},
		{float64(-3.5), namedFloat64(-3.5), otherFloat64(-3.5)},
		{complex64(complex(1.5, -2.5)), namedComplex64(complex(1.5, -2.5)), otherComplex64(complex(1.5, -2.5))},
		{complex128(complex(-3.5, 4.5)), namedComplex128(complex(-3.5, 4.5)), otherComplex128(complex(-3.5, 4.5))},
		{string("hello"), namedString("hello"), otherString("hello")},
	}
	for _, tc := range cases {
		for _, from := range []value{tc.basic, tc.named} {
			for _, want := range []value{tc.basic, tc.named, tc.other} {
				for _, bound := range []bool{false, true} {
					target := reflect.TypeOf(want)
					t.Run(fmt.Sprintf("%T_to_%T/bound=%t", from, want, bound), func(t *testing.T) {
						d := typedInstruction{Op: obj.OpChangeType, Result: 2, Args: []register{1}, Aux: conversionAux{Source: reflect.TypeOf(from), Target: target}}
						if bound {
							bindRuntimeRegisters(&d)
							d.Result = 0
							d.Args = []register{0}
						}
						run := makeInstruction(nil, d)
						fr := &frame{stack: []value{"sentinel", from, nil}}
						run(fr)
						if got := fr.reg(2); reflect.TypeOf(got) != target || !reflect.DeepEqual(got, want) {
							t.Fatalf("got %#v (%T), want %#v (%T)", got, got, want, want)
						}
						fr.stack[1] = nil
						run(fr)
						if got := fr.reg(2); !reflect.DeepEqual(got, reflect.Zero(target).Interface()) {
							t.Fatalf("nil input: %#v", got)
						}
						if fr.reg(0) != "sentinel" {
							t.Fatal("wrong register written")
						}
					})
				}
			}
		}
	}
	type counter int
	d := typedInstruction{Op: obj.OpChangeType, Result: 1, Args: []register{0}, Aux: conversionAux{Source: reflect.TypeFor[counter](), Target: reflect.TypeFor[int]()}}
	fr := &frame{stack: []value{counter(42), nil}}
	run := makeInstruction(nil, d)
	if IsLLGo {
		t.Skip("LLGo allocation behavior is not comparable to the Go runtime")
	}
	if n := testing.AllocsPerRun(1000, func() { run(fr) }); n != 0 {
		t.Fatalf("counter to int allocated %v times", n)
	}
}

func BenchmarkInstructionScalarInterface(b *testing.B) {
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			ctx := NewContext(DisableMemo | mode)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("scalar_bench.go", executionDescriptionSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			for n := 0; n < 10; n++ {
				if v, e := i.RunFunc("interfaceCall"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if v, e := i.RunFunc("interfaceCall"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
		})
	}
}

func TestInstructionScalarChangeTypeSSA(t *testing.T) {
	const source = `package main
 type number int
 type text string
 type flag bool
 type imaginary complex128
 func Run() bool {
	n:=number(42);s:=text("ok");b:=flag(true);z:=imaginary(1+2i)
	return int(n)==42 && string(s)=="ok" && bool(b) && complex128(z)==1+2i
 }`
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("scalar_ssa.go", source)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil || got != true {
			t.Fatalf("mode %v: %v,%v", mode, got, err)
		}
		if mode != 0 {
			found := false
			for _, p := range i.funcs {
				for _, d := range p.Code {
					if d.Op == obj.OpChangeType {
						found = true
					}
				}
			}
			if !found {
				t.Fatal("no SSA ChangeType executed")
			}
		}
		i.UnsafeRelease()
	}
}

func TestDirectClosureMaterialization(t *testing.T) {
	const source = `package main
import "runtime"
func Direct(n int) int { x:=n; f:=func(v int)int{x+=v;return x}; f(2);runtime.GC();return f(3) }
func Escape(n int) func()int {return func()int{return n}}
func UseEscape()int {f:=Escape(7);return f()}
var saved func()int
func Stored(n int)int {f:=func()int{return n};saved=f;return f()+saved()}
func Passed(n int)int {f:=func()int{return n};return apply(f)}
func apply(f func()int)int{return f()}
func Deferred(n int)(r int) {f:=func(){r=n};defer f();return}
func Goroutine(n int)int {ch:=make(chan int,1);f:=func(){ch<-n};go f();return <-ch}
`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionExecution | ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			compiler, i, err := loadTestCompiler(NewContext(DisableMemo|mode), "direct_closure.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for _, tc := range []struct {
				name string
				args []any
				want int
			}{{"Direct", []any{10}, 15}, {"UseEscape", nil, 7}, {"Stored", []any{8}, 16}, {"Passed", []any{9}, 9}, {"Deferred", []any{11}, 11}, {"Goroutine", []any{12}, 12}} {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil || got != tc.want {
					t.Fatalf("%s=%v,%v", tc.name, got, err)
				}
			}
			direct, retained := 0, 0
			for _, p := range i.funcs {
				compiled := compiler.testCompile(p)
				for _, b := range compiled.Fn.Blocks {
					for _, instr := range b.Instrs {
						if c, ok := instr.(*ssa.MakeClosure); ok && p.metadata.shortName == "Direct" {
							if !skipCallOnlyClosure(c) {
								t.Fatal("direct closure not eligible")
							}
							direct++
						}
					}
				}
				for _, instr := range compiled.ssaInstrs {
					if _, ok := instr.(*ssa.MakeClosure); ok {
						if p.metadata.shortName == "Direct" {
							t.Fatal("direct closure materialized")
						}
						retained++
					}
				}
			}
			if direct == 0 || retained == 0 {
				t.Fatalf("direct=%d retained=%d", direct, retained)
			}
		})
	}
}

func BenchmarkDirectClosureMaterialization(b *testing.B) {
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			ctx := NewContext(DisableMemo | mode)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("closure_perf.go", executionDescriptionSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			for n := 0; n < 10; n++ {
				if v, e := i.RunFunc("closure"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if v, e := i.RunFunc("closure"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
		})
	}
}

func TestDirectClosureDebugObservability(t *testing.T) {
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		seen := false
		ctx.SetDebug(func(info *DebugInfo) {
			if _, v, ok := info.AsVar(); ok && reflect.TypeOf(v) != nil && reflect.TypeOf(v).Kind() == reflect.Func {
				seen = true
			}
		})
		compiler, i, err := loadTestCompiler(ctx, "closure_debug.go", `package main
func Run(n int)int { f:=func()int{return n};return f() }`)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run", 7)
		if err != nil || got != 7 {
			t.Fatalf("%v,%v", got, err)
		}
		// DebugRef makes the function value observable to debug callbacks.
		retained := false
		for _, p := range i.funcs {
			for _, instr := range compiler.testCompile(p).ssaInstrs {
				if _, ok := instr.(*ssa.MakeClosure); ok {
					retained = true
				}
			}
		}
		if !retained {
			t.Fatal("debug-visible closure was elided")
		}
		if !seen {
			t.Fatal("debug callback did not observe function value")
		}
		i.UnsafeRelease()
	}
}

func TestDirectClosureLoopBindings(t *testing.T) {
	const source = `package main
import "runtime"
type number int
func(n number)Value()int{return int(n)}
func Run()int {
 x:=0; f:=func()int{runtime.GC();return x};sum:=0
 for j:=0;j<3;j++ {x=j;sum+=f()}
 for j:=0;j<3;j++ {g:=func()int{return j};sum+=g();n:=number(j);m:=n.Value;sum+=m()}
 return sum
}
func Phi()int {
 var old func()int
 sum:=0
 for j:=0;j<3;j++ {n:=j;f:=func()int{return n};if old!=nil {sum+=old()};old=f}
 return sum+old()
}
func Both()int {n:=new(int);*n=7;f:=func(g any)int{return *n};return f(f)}
`
	for _, backend := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution} {
		for _, gc := range []Mode{0, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
			mode := backend | gc
			t.Run(fmt.Sprint(mode), func(t *testing.T) {
				compiler, i, err := loadTestCompiler(NewContext(DisableMemo|mode), "loop_closure.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				for _, tc := range []struct {
					name string
					want int
				}{{"Run", 9}, {"Phi", 3}, {"Both", 7}} {
					got, err := i.RunFunc(tc.name)
					if err != nil || got != tc.want {
						t.Fatalf("%s=%v,%v", tc.name, got, err)
					}
				}
				for _, p := range i.funcs {
					if p.metadata.shortName == "Both" || p.metadata.shortName == "Phi" {
						found := false
						for _, instr := range compiler.testCompile(p).ssaInstrs {
							if _, ok := instr.(*ssa.MakeClosure); ok {
								found = true
							}
						}
						if !found {
							t.Fatalf("%s lost observable closure", p.metadata.name)
						}
					}
				}
			})
		}
	}
}

func TestDeferClosureMaterialization(t *testing.T) {
	const source = `package main
import "runtime"
func Snapshot()(r int) {
 x:=1; f:=func(v int){runtime.GC();r=r*10+x+v}
 defer f(x)
 x=4
 defer f(2)
 runtime.GC()
 return
}
func Loop()(r int) {
 for j:=0;j<3;j++ {v:=j;defer func(){runtime.GC();r=r*10+v}()}
 return
}
func Recover()(r int) {
 defer func(){if recover()!=nil {r=42}}()
 panic("test")
}
func Mixed()(r int) { f:=func(){r++}; f();defer f();return }
type receiver struct{n int;out *int}
func(v receiver)Add(){*v.out=*v.out*10+v.n}
func Methods()(r int){for j:=0;j<3;j++ {v:=receiver{j,&r};f:=v.Add;defer f();v.n=9};runtime.GC();return}
func GoDefer()(r int){ch:=make(chan int,2);f:=func(){ch<-7};go f();defer f();return <-ch}
var saved func()
func Escape()(r int) { f:=func(){r++}; saved=f;defer f();return }
`
	for _, backend := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution} {
		for _, gc := range []Mode{0, ExperimentalSupportGC, ExperimentalSupportGC | EnableGCExecutionPlan} {
			t.Run(fmt.Sprint(backend|gc), func(t *testing.T) {
				compiler, i, err := loadTestCompiler(NewContext(DisableMemo|backend|gc), "defer_closure.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				for _, tc := range []struct {
					name string
					want int
				}{{"Snapshot", 65}, {"Loop", 210}, {"Recover", 42}, {"Mixed", 2}, {"Escape", 1}, {"Methods", 210}, {"GoDefer", 7}} {
					got, err := i.RunFunc(tc.name)
					if err != nil || got != tc.want {
						t.Fatalf("%s=%v,%v;want %d", tc.name, got, err, tc.want)
					}
				}
				for _, p := range i.funcs {
					compiled := compiler.testCompile(p)
					if p.metadata.shortName == "Snapshot" || p.metadata.shortName == "Loop" || p.metadata.shortName == "Recover" || p.metadata.shortName == "Mixed" {
						for _, instr := range compiled.ssaInstrs {
							if _, ok := instr.(*ssa.MakeClosure); ok {
								t.Fatalf("%s materializes defer-only closure", p.metadata.name)
							}
						}
					}
					if p.metadata.shortName == "Escape" || p.metadata.shortName == "GoDefer" {
						found := false
						for _, instr := range compiled.ssaInstrs {
							if _, ok := instr.(*ssa.MakeClosure); ok {
								found = true
							}
						}
						if !found {
							t.Fatal("escaping defer closure was elided")
						}
					}
				}
			})
		}
	}
}

func BenchmarkDeferClosureMaterialization(b *testing.B) {
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			ctx := NewContext(DisableMemo | mode)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("defer_perf.go", executionDescriptionSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			for n := 0; n < 10; n++ {
				if v, e := i.RunFunc("deferred"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if v, e := i.RunFunc("deferred"); e != nil || v != 42 {
					b.Fatalf("%v,%v", v, e)
				}
			}
		})
	}
}

func TestDeferClosureDebugObservability(t *testing.T) {
	const source = `package main
func Run(n int)(r int) {f:=func(){r=n};defer f();return}`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		seen := false
		ctx.SetDebug(func(info *DebugInfo) {
			if _, v, ok := info.AsVar(); ok && reflect.TypeOf(v) != nil && reflect.TypeOf(v).Kind() == reflect.Func {
				seen = true
			}
		})
		compiler, i, err := loadTestCompiler(ctx, "defer_debug.go", source)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run", 42)
		if err != nil || got != 42 {
			t.Fatalf("%v,%v", got, err)
		}
		if !seen {
			t.Fatal("debug-visible deferred function was lost")
		}
		retained := false
		for _, p := range i.funcs {
			for _, instr := range compiler.testCompile(p).ssaInstrs {
				if _, ok := instr.(*ssa.MakeClosure); ok {
					retained = true
				}
			}
		}
		if !retained {
			t.Fatal("debug-visible defer closure was elided")
		}
		i.UnsafeRelease()
	}
}

func TestInstructionInvokeKnownBody(t *testing.T) {
	const source = `package main
import "runtime"
type target interface { Value()int; Pair()(int,int); Touch(*int) }
type first int
type second int
func(v first)Value()int {runtime.GC();return int(v)}
func(v first)Pair()(int,int){return int(v),2}
func(v first)Touch(p *int){*p+=int(v)}
func(v second)Value()(r int){defer func(){if recover()!=nil {r=int(v)}}();panic("method")}
func(v second)Pair()(a,b int){defer func(){b++}();return int(v),1}
func(v second)Touch(p *int){defer func(){*p+=int(v)}()}
func Run(n int)int {
 var v target=first(40)
 if n!=0 {v=second(40)}
 p:=0;v.Touch(&p)
 a,b:=v.Pair()
 return v.Value()+a+b+p
}
func Discard(n int) {var v target=first(n);v.Value();v.Pair();v.Touch(new(int))}
func Nil()int {var v target;return v.Value()}
`
	for _, extra := range []Mode{0, ExperimentalSupportGC | EnableGCExecutionPlan} {
		for _, instrument := range []string{"plain", "hooks", "tracker", "debug"} {
			t.Run(fmt.Sprintf("%v/%s", extra, instrument), func(t *testing.T) {
				ctx := NewContext(DisableMemo | EnableInstructionExecution | extra)
				entries, leaves, events, debug := 0, 0, 0, 0
				switch instrument {
				case "hooks":
					ctx.SetFuncHook(func(info *FuncInfo) {
						if info.Signature.Recv() != nil {
							entries++
						}
					}, func(info *FuncInfo) {
						if info.Signature.Recv() != nil {
							leaves++
						}
					})
				case "tracker":
					tracker := NewExecutionTracker(func(ExecutionPosition) { events++ })
					defer tracker.Close()
					ctx.SetExecutionTracker(tracker)
				case "debug":
					ctx.SetDebug(func(*DebugInfo) { debug++ })
				}
				i, err := ctx.LoadInterp("invoke_body.go", source)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				for _, n := range []int{0, 1, 0, 1} {
					got, err := i.RunFunc("Run", n)
					if err != nil || got != 122 {
						t.Fatalf("Run(%d)=%v,%v", n, got, err)
					}
				}
				if _, err := i.RunFunc("Discard", 3); err != nil {
					t.Fatal(err)
				}
				if _, err := i.RunFunc("Nil"); err == nil || !strings.Contains(err.Error(), "invalid memory address") {
					t.Fatalf("nil invoke: %v", err)
				}
				switch instrument {
				case "hooks":
					if entries == 0 || leaves == 0 {
						t.Fatalf("hooks=%d/%d", entries, leaves)
					}
				case "tracker":
					if events == 0 {
						t.Fatal("no tracker events")
					}
				case "debug":
					if debug == 0 {
						t.Fatal("no debug events")
					}
				}
			})
		}
	}
}

func TestInstructionDirectPhiPlan(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprint(bound), func(t *testing.T) {
			aux := phiAux{Results: []register{0, 1}, Edges: [][]register{{2, 4, 6}, {3, 5, 7}}, Preds: []int32{3, 8, 12}}
			d := typedInstruction{Op: obj.OpPhi, Aux: aux}
			if bound {
				bindRuntimeRegisters(&d)
				aux = d.Aux.(phiAux)
			}
			run := makeInstruction(nil, d)
			for _, tc := range []struct {
				pred int32
				want []value
			}{{3, []value{20, 30}}, {8, []value{40, 50}}, {12, []value{60, 70}}, {99, []value{0, 1}}} {
				fr := &frame{pred: tc.pred, stack: []value{0, 1, 20, 30, 40, 50, 60, 70}}
				run(fr)
				if !reflect.DeepEqual(fr.stack[:2], tc.want) {
					t.Fatalf("pred %d=%v want %v", tc.pred, fr.stack[:2], tc.want)
				}
				if allocs := testing.AllocsPerRun(100, func() { run(fr) }); allocs != 0 {
					t.Fatalf("execution allocated %v times", allocs)
				}
				if fr.phiVals != nil {
					t.Fatal("direct Phi used cyclic scratch storage")
				}
			}
			// Direct plans snapshot the bound mapping; rewriting metadata requires
			// rebuilding the executor, including its parallel-assignment analysis.
			aux.Edges[0][0] = 7
			if bound {
				aux.RuntimeEdges[0][0] = 6
			}
			fr := &frame{pred: 3, stack: []value{0, 1, 20, 30, 40, 50, 60, 70}}
			run(fr)
			if fr.reg(0) != 20 {
				t.Fatal("compiled plan changed with metadata")
			}
			run = makeInstruction(nil, typedInstruction{Op: obj.OpPhi, Aux: aux, RuntimeBound: bound})
			run(fr)
			want := 70
			if bound {
				want = 60
			}
			if fr.reg(0) != want {
				t.Fatalf("rebuilt plan got %v want %d", fr.reg(0), want)
			}
		})
	}
}

func TestElidedClosureHasNoFrameSlot(t *testing.T) {
	const source = `package main
func Direct(n int)int {f:=func()int{return n};return f()}
func Deferred(n int)(r int){defer func(){r=n}();return}
func Escaping(n int)func()int{return func()int{return n}}
func Run()int{return Direct(7)+Deferred(8)+Escaping(9)()}
`
	for _, mode := range []Mode{EnableInstructionDescriptions, EnableInstructionExecution, EnableInstructionDescriptions | ExperimentalSupportGC, EnableInstructionExecution | ExperimentalSupportGC | EnableGCExecutionPlan} {
		compiler, i, err := loadTestCompiler(NewContext(DisableMemo|mode), "closure_slots.go", source)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil || got != 24 {
			t.Fatalf("mode %v: %v,%v", mode, got, err)
		}
		elided, retained := 0, 0
		for _, p := range i.funcs {
			compiled := compiler.testCompile(p)
			for _, block := range compiled.Fn.Blocks {
				for _, instr := range block.Instrs {
					c, ok := instr.(*ssa.MakeClosure)
					if !ok {
						continue
					}
					_, allocated := compiled.index[c]
					if skipCallOnlyClosure(c) {
						elided++
						if allocated || descriptionRegister(compiled, c) != -1 {
							t.Fatalf("%s: elided closure owns frame slot", p.metadata.name)
						}
						for _, binding := range c.Bindings {
							if _, ok := compiled.index[binding]; !ok {
								t.Fatalf("%s: capture not allocated", p.metadata.name)
							}
						}
					} else {
						retained++
						if !allocated {
							t.Fatalf("%s: observable closure has no slot", p.metadata.name)
						}
					}
				}
			}
		}
		if elided < 2 || retained == 0 {
			t.Fatalf("elided=%d retained=%d", elided, retained)
		}
		i.UnsafeRelease()
	}
}

func TestInstructionCoverageConversionsAndDiagnostics(t *testing.T) {
	type function func() int
	type record struct{ N int }
	type array [2]int
	for _, tc := range []struct {
		in     value
		target reflect.Type
		check  func(value) bool
	}{
		{func() int { return 7 }, reflect.TypeFor[function](), func(v value) bool { return v.(function)() == 7 }},
		{struct{ N int }{9}, reflect.TypeFor[record](), func(v value) bool { return v.(record).N == 9 }},
		{[2]int{3, 4}, reflect.TypeFor[array](), func(v value) bool { return v.(array) == array{3, 4} }},
	} {
		fr := &frame{stack: []value{tc.in, nil}}
		run := makeInstruction(nil, typedInstruction{Op: obj.OpChangeType, Result: 1, Args: []register{0}, Aux: conversionAux{Source: reflect.TypeOf(tc.in), Target: tc.target}})
		run(fr)
		if !tc.check(fr.reg(1)) {
			t.Fatalf("conversion to %v: %#v", tc.target, fr.reg(1))
		}
	}
	for _, op := range []obj.Opcode{obj.OpGo, obj.OpDefer} {
		if makeInstruction(nil, typedInstruction{Op: op, Aux: directCallAux{callAux: callAux{callSiteAux: callSiteAux{Target: -1}}}}) != nil {
			t.Fatal("accepted missing direct call target")
		}
	}
	compiler, i, err := loadTestCompiler(NewContext(EnableInstructionExecution), "lazy_position.go", `package main;func Run()int{return 7}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		if p.metadata.shortName == "Run" {
			source := p.Code[0].Source
			want := compiled.ssaInstrs[0]
			if source.Pos() != want.Pos() || source.FunctionName() != compiled.Fn.String() || !strings.HasPrefix(source.String(), "bytecode ") {
				t.Fatal("native source mismatch")
			}

		}
	}
}

func TestInstructionCoverageSelectGCTrackerAndDynamicRecover(t *testing.T) {
	const source = `package main
import "runtime"
func factory()func()int{return func()(r int){defer func(){if recover()!=nil{r=42}}();panic("recover")}}
func Run()int{
 runtime.GC()
 ch:=make(chan int,1)
 select{case ch<-1:default:panic("send")}
 select{case <-ch:default:panic("receive")}
 f:=factory();return f()
}`
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			tracker := NewExecutionTracker(func(ExecutionPosition) { t.Error("filtered tracker reported a position") }, ExecutionOptions{Filter: func(token.Position) bool { return false }})
			defer tracker.Close()
			ctx := NewContext(mode | ExperimentalSupportGC | EnableGCExecutionPlan | DisableMemo)
			ctx.SetExecutionTracker(tracker)
			i, err := ctx.LoadInterp("select_gc_dynamic.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if !i.gcEnabled {
				t.Fatal("runtime.GC did not enable root cleanup")
			}
			for n := 0; n < 3; n++ {
				got, err := i.RunFunc("Run")
				if err != nil || got != 42 {
					t.Fatalf("Run=%v,%v", got, err)
				}
			}
		})
	}
}

func TestInstructionMetadataHasNoSSAFields(t *testing.T) {
	const source = `package main
func Run(n int)int{a:=make([]int,n);f:=func()int{return len(a)};return f()}`
	ctx := NewContext(EnableInstructionExecution)
	ctx.SetDebug(func(*DebugInfo) {})
	i, err := ctx.LoadInterp("ssa_free.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	instructionType := reflect.TypeFor[ssa.Instruction]()
	valueType := reflect.TypeFor[ssa.Value]()
	var check func(reflect.Type)
	check = func(typ reflect.Type) {
		if typ.Implements(instructionType) || typ.Implements(valueType) {
			t.Fatalf("bytecode field retains SSA: %v", typ)
		}
		switch typ.Kind() {
		case reflect.Struct:
			for n := 0; n < typ.NumField(); n++ {
				check(typ.Field(n).Type)
			}
		case reflect.Slice, reflect.Array:
			check(typ.Elem())
		}
	}
	check(reflect.TypeFor[typedInstruction]())
	for _, p := range i.funcs {
		for _, d := range p.Code {
			if d.Aux != nil {
				check(reflect.TypeOf(d.Aux))
			}
		}
	}
	got, err := i.RunFunc("Run", 3)
	if err != nil || got != 3 {
		t.Fatalf("Run=%v,%v", got, err)
	}
}

func TestInstructionCallbacksWithoutSSASourceTable(t *testing.T) {
	ctx := NewContext(EnableInstructionExecution | DisableMemo)
	debugEvents, panicEvents := 0, 0
	ctx.SetDebug(func(info *DebugInfo) {
		if info.Position().Filename != "native_source.go" {
			return
		}
		debugEvents++
	})
	ctx.SetPanic(func(info *PanicInfo) {
		if _, ok := info.funcInstr.(*obj.Source); ok {
			panicEvents++
			if info.Position().Filename != "native_source.go" {
				t.Errorf("bad native source: %v", info.Position())
			}
		}
	})
	i, err := ctx.LoadInterp("native_source.go", `package main
func Run(n int)[]int {x:=[]int{1,2};return x[:n]}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if _, err := i.RunFunc("Run", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := i.RunFunc("Run", 3); err == nil {
		t.Fatal("missing bounds error")
	}
	if debugEvents == 0 || panicEvents != 1 {
		t.Fatalf("debug=%d panic=%d", debugEvents, panicEvents)
	}
}

func TestPR599DebugRefNoPosition(t *testing.T) {
	for _, aux := range []instructionDebugRefAux{{}, {Object: types.NewVar(token.NoPos, nil, "x", types.Typ[types.Int])}} {
		run := makeInstruction(nil, typedInstruction{Op: obj.OpDebugRef, Aux: aux})
		if run == nil {
			t.Fatal("no-position debug instruction must remain executable")
		}
		run(nil)
	}
}

func TestPR599DebugRefVariableOperands(t *testing.T) {
	fset := token.NewFileSet()
	pos := fset.AddFile("debug.go", -1, 10).Pos(1)
	variable := types.NewVar(pos, nil, "x", types.Typ[types.Int])
	for _, tc := range []struct {
		name        string
		args        []register
		runtimeArgs []register
		bound       bool
		want        bool
	}{
		{name: "missing"},
		{name: "negative", args: []register{-1}},
		{name: "valid", args: []register{1}, want: true},
		{name: "boundMissing", args: []register{0}, bound: true},
		{name: "boundNegative", args: []register{0}, runtimeArgs: []register{-1}, bound: true},
		{name: "boundValid", args: []register{0}, runtimeArgs: []register{1}, bound: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := NewContext(0)
			ctx.FileSet = fset
			calls := 0
			ctx.SetDebug(func(info *DebugInfo) {
				calls++
				if info.Object() != variable || info.Pos() != pos {
					t.Fatal("missing debug metadata")
				}
				v, got, ok := info.AsVar()
				if ok != tc.want {
					t.Fatalf("AsVar available = %v, want %v", ok, tc.want)
				}
				if ok {
					if v != variable || got != 42 {
						t.Fatalf("AsVar = (%v, %v, true)", v, got)
					}
				} else if v != nil || got != nil {
					t.Fatalf("unavailable AsVar = (%v, %v, false)", v, got)
				}
			})
			run := makeInstruction(newRuntimeInterp(nil, ctx.runtimeConfig(nil)), typedInstruction{
				Op: obj.OpDebugRef, Args: tc.args, RuntimeArgs: tc.runtimeArgs, RuntimeBound: tc.bound,
				Aux: instructionDebugRefAux{Pos: pos, Object: variable},
			}, ctx.debugFunc)
			run(&frame{stack: []value{"wrong register", 42}})
			if calls != 1 {
				t.Fatalf("callbacks = %d, want 1", calls)
			}
		})
	}
}

func TestInstructionUnaryDerefWithoutSSASourceTable(t *testing.T) {
	const source = `package main
func Run(p *int) int {
	return *p
}`
	for _, global := range []bool{false, true} {
		t.Run(fmt.Sprintf("global=%t", global), func(t *testing.T) {
			ctx := NewContext(EnableInstructionExecution | DisableMemo)
			panicEvents := 0
			ctx.SetPanic(func(info *PanicInfo) {
				if fn, ok := info.funcInstr.(functionInfo); ok {
					if global || fn.String() != "main.Run" || info.Position().Line != 2 {
						t.Errorf("unexpected function-level callback: %v at %v", fn, info.Position())
					}
					return
				}
				panicEvents++
				source, ok := info.funcInstr.(*obj.Source)
				if !ok {
					t.Errorf("panic source = %T, want *obj.Source", info.funcInstr)
					return
				}
				if pos := info.Position(); pos.Filename != "unary_native_source.go" || pos.Line != 3 {
					t.Errorf("panic position = %v", pos)
				}
				if source.String() == "" {
					t.Error("missing unary source text")
				}
				if !strings.Contains(info.Error.Error(), "invalid memory address or nil pointer dereference") {
					t.Errorf("panic error = %v", info.Error)
				}
			})
			i, err := ctx.LoadInterp("unary_native_source.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			var p *function
			var sourceInfo obj.Source
			for _, fn := range i.funcs {
				for _, d := range fn.Code {
					if d.Op == obj.OpUnOp && d.Aux.(unaryOpAux).Op == token.MUL && d.Source.Position.IsValid() {
						p, sourceInfo = fn, d.Source
					}
				}
			}
			if p == nil {
				t.Fatal("missing unary dereference")
			}
			if global {
				d := typedInstruction{Op: obj.OpUnOp, Source: sourceInfo, Result: 1, Args: []register{0}, Aux: unaryOpAux{Op: token.MUL, Global: true, Value: (*int)(nil)}}
				execute := makeUnaryInstruction(d)
				func() {
					defer func() {
						if got := recover(); got == nil {
							t.Error("missing nil dereference panic")
						}
					}()
					execute(&frame{pfn: p, stack: []value{nil, nil}})
				}()
			} else if _, err := i.RunFunc("Run", (*int)(nil)); err == nil {
				t.Fatal("missing nil dereference error")
			}
			if panicEvents != 1 {
				t.Fatalf("panic events = %d, want 1", panicEvents)
			}
		})
	}
}

func TestInstructionUnaryReceiveWithoutSSASourceTable(t *testing.T) {
	const source = `package main
var Ch chan int
func Single(ch chan int) int { return <-ch }
func CommaOK(ch chan int) bool { v, ok := <-ch; return v == 0 && !ok }
func GlobalSingle() int { return <-Ch }
func GlobalCommaOK() bool { v, ok := <-Ch; return v == 0 && !ok }
func Run() bool {
	Ch = make(chan int)
	close(Ch)
	return Single(Ch) == 0 && CommaOK(Ch) && GlobalSingle() == 0 && GlobalCommaOK()
}`
	ctx := NewContext(EnableInstructionExecution | DisableMemo)
	i, err := ctx.LoadInterp("unary_closed_channel.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("Run"); err != nil || got != true {
		t.Fatalf("Run = %v, %v", got, err)
	}
}

func TestNativeCallbackFunctionNames(t *testing.T) {
	for _, mode := range []Mode{0, EnableInstructionExecution} {
		ctx := NewContext(DisableMemo | mode)
		seenDebug, seenPanic := false, false
		ctx.SetDebug(func(info *DebugInfo) {
			if info.Position().Filename == "function_names.go" {
				seenDebug = true
				if !strings.Contains(info.FunctionName(), "Run") {
					t.Errorf("debug function=%q", info.FunctionName())
				}
			}
		})
		ctx.SetPanic(func(info *PanicInfo) {
			if info.Position().Filename == "function_names.go" {
				seenPanic = true
				if !strings.Contains(info.FunctionName(), "Run") {
					t.Errorf("panic function=%q type=%T", info.FunctionName(), info.funcInstr)
				}
			}
		})
		i, err := ctx.LoadInterp("function_names.go", `package main;func Run(n int)int{x:=[]int{1};return x[n]}`)
		if err != nil {
			t.Fatal(err)
		}
		_, err = i.RunFunc("Run", 3)
		i.UnsafeRelease()
		if err == nil || !seenDebug || !seenPanic {
			t.Fatalf("mode %v: err=%v debug=%v panic=%v", mode, err, seenDebug, seenPanic)
		}
	}
	if (&PanicInfo{}).FunctionName() != "" || (*PanicInfo)(nil).FunctionName() != "" || (*DebugInfo)(nil).FunctionName() != "" {
		t.Fatal("empty function name")
	}
}

func TestInstructionFunctionNameCache(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(EnableInstructionExecution|DisableMemo), "name_cache.go", `package main;func Run(n int)int{return n+1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, p := range i.funcs {
		compiled := compiler.testCompile(p)
		if p.metadata.shortName == "Run" {
			want := compiled.Fn.String()
			if p.metadata.name != want {
				t.Fatalf("cached name: runtime=%q, want %q", p.metadata.name, want)
			}
			for _, d := range p.Code {
				if d.Source.Function != want {
					t.Fatalf("instruction name=%q", d.Source.Function)
				}
				if d.Source.Text != "" || d.Source.Opcode != uint16(d.Op) {
					t.Fatalf("unexpected source metadata: %+v", d.Source)
				}
			}
			p.UnsafeRelease()
			if p.metadata.name != "" {
				t.Fatal("function name cache retained after release")
			}
			return
		}
	}
	t.Fatal("Run not compiled")
}

func TestInstructionOpcodeNames(t *testing.T) {
	cases := []struct {
		op   obj.Opcode
		name string
	}{
		{obj.OpInvalid, "invalid"}, {obj.OpAlloc, "alloc"}, {obj.OpPhi, "phi"},
		{obj.OpCall, "call"}, {obj.OpBinOp, "binop"}, {obj.OpUnOp, "unop"},
		{obj.OpChangeInterface, "changeinterface"}, {obj.OpChangeType, "changetype"},
		{obj.OpConvert, "convert"}, {obj.OpMakeInterface, "makeinterface"},
		{obj.OpMakeClosure, "makeclosure"}, {obj.OpMakeChan, "makechan"},
		{obj.OpMakeMap, "makemap"}, {obj.OpMakeSlice, "makeslice"}, {obj.OpSlice, "slice"},
		{obj.OpFieldAddr, "fieldaddr"}, {obj.OpField, "field"},
		{obj.OpIndexAddr, "indexaddr"}, {obj.OpIndex, "index"}, {obj.OpLookup, "lookup"},
		{obj.OpSelect, "select"}, {obj.OpSliceToArrayPointer, "slicetoarraypointer"},
		{obj.OpRange, "range"}, {obj.OpNext, "next"}, {obj.OpTypeAssert, "typeassert"},
		{obj.OpExtract, "extract"}, {obj.OpJump, "jump"}, {obj.OpIf, "if"},
		{obj.OpReturn, "return"}, {obj.OpRunDefers, "rundefers"}, {obj.OpPanic, "panic"},
		{obj.OpGo, "go"}, {obj.OpDefer, "defer"}, {obj.OpSend, "send"},
		{obj.OpStore, "store"}, {obj.OpMapUpdate, "mapupdate"}, {obj.OpDebugRef, "debugref"},
		{obj.Opcode(65535), "unknown"},
	}
	if len(cases) != int(obj.OpDebugRef)+2 {
		t.Fatal("opcode name cases need updating")
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.op.String(); got != c.name {
				t.Fatalf("opcode %d: got %q want %q", c.op, got, c.name)
			}
			source := obj.Source{Opcode: uint16(c.op)}
			if got := source.String(); got != "bytecode "+c.name {
				t.Fatalf("source: %q", got)
			}
			source.Text = "explicit diagnostic"
			if got := source.String(); got != source.Text {
				t.Fatalf("explicit source: %q", got)
			}
		})
	}
}

func TestInstructionConstructionAllocations(t *testing.T) {
	for _, c := range []struct {
		name   string
		d      typedInstruction
		budget float64
	}{
		{"arithmetic", typedInstruction{Op: obj.OpBinOp, Result: 2, Args: []register{0, 1}, Aux: binaryOpAux{Op: token.ADD, Type: reflect.TypeFor[int]()}}, 1},
		{"index", typedInstruction{Op: obj.OpIndex, Result: 2, Args: []register{0, 1}, Aux: indexAux{}}, 2},
		{"indexaddr", typedInstruction{Op: obj.OpIndexAddr, Result: 2, Args: []register{0, 1}, Aux: indexAux{}}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			if IsLLGo {
				t.Skip("LLGo allocation behavior is not comparable to the Go runtime")
			}
			// Build outside execution to catch descriptor and diagnostic captures.
			var execute func(*frame)
			allocs := testing.AllocsPerRun(1000, func() { execute = makeInstruction(nil, c.d) })
			if execute == nil {
				t.Fatal("missing executor")
			}
			if allocs > c.budget {
				t.Fatalf("construction allocations=%v, budget=%v", allocs, c.budget)
			}
		})
	}
}

func TestInstructionPlannerIncompleteMetadata(t *testing.T) {
	compiler, i, err := loadTestCompiler(NewContext(EnableInstructionExecution|DisableMemo), "planner_edges.go", `package main
import "unsafe"
func offset[T any](x struct{ A byte; B T })uintptr{return unsafe.Offsetof(x.B)}
func Dynamic(f func()int)int{return f()}
func Layout()uintptr{return offset(struct{A byte;B int64}{})}
func pair()(int,int){return 1,2}
func Run()int{a,b:=pair();return a+b}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var p *function
	for _, fn := range i.funcs {
		if fn.metadata.shortName == "Run" {
			p = fn
		}
	}
	if p == nil {
		t.Fatal("missing Run")
	}
	x := &ssa.Parameter{}
	for _, encoded := range []uint32{uint32(kindConst) << 30, 0xffffff} {
		fake := &compileFunction{functions: compiler.functionIndex, fn: &function{Interp: i}, index: map[ssa.Value]uint32{x: encoded}}
		if k, v := descriptionOperand(fake, x); k != kindInvalid || v != nil {
			t.Fatalf("operand=%v,%v", k, v)
		}
	}
	d := typedInstruction{Aux: callAux{callSiteAux: callSiteAux{Target: 3, Arguments: []register{4, 5}}, ExtractResults: []register{6, 7}}}
	bindRuntimeRegisters(&d)
	bound := d.Aux.(callAux)
	if bound.runtime.Target != 3 || !reflect.DeepEqual(bound.runtime.Arguments, []register{4, 5}) || !reflect.DeepEqual(bound.runtime.ExtractResults, []register{6, 7}) {
		t.Fatalf("bound=%+v", bound)
	}
	bound.Arguments[0] = 99
	if bound.runtime.Arguments[0] != 4 {
		t.Fatal("runtime arguments alias plan")
	}
	foundPair := false
	for _, block := range compiler.testCompile(p).Fn.Blocks {
		for _, instr := range block.Instrs {
			if call, ok := instr.(*ssa.Call); ok && call.Call.StaticCallee() != nil && call.Call.StaticCallee().Name() == "pair" {
				foundPair = true
				copyCall := *call
				refs := copyCall.Referrers()
				*refs = append(append([]ssa.Instruction(nil), *refs...), &ssa.Return{})
				got := describeCallResults(compiler.testCompile(p), &copyCall)
				if got != nil {
					t.Fatalf("non-extract tuple use=%v", got)
				}
			}
		}
	}
	if !foundPair {
		t.Fatal("missing tuple call")
	}
	var foundOffset, foundDynamic bool
	for _, fn := range i.funcs {
		compiled := compiler.testCompile(fn)
		for _, block := range compiled.Fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(*ssa.Call)
				if !ok {
					continue
				}
				if builtin, ok := call.Call.Value.(*ssa.Builtin); ok && builtin.Name() == "Offsetof" {
					foundOffset = true
					aux := describeCall(compiled, &ssa.CallCommon{Value: builtin, Args: []ssa.Value{ssa.NewConst(constant.MakeInt64(0), types.Typ[types.Int])}}, nil, nil).(builtinCallAux)
					if aux.Error == "" {
						t.Fatal("Offsetof with missing source accepted")
					}
				}
				if fn.metadata.shortName == "Dynamic" {
					foundDynamic = true
					fake := &compileFunction{fn: &function{Interp: i}}
					aux, ok := describeCall(fake, &call.Call, nil, nil).(callAux)
					if !ok || aux.Target != -1 || aux.Kind != callDynamic {
						t.Fatalf("incomplete dynamic call=%+v", aux)
					}
				}
			}
		}
	}
	if !foundOffset || !foundDynamic {
		t.Fatalf("offset=%v dynamic=%v", foundOffset, foundDynamic)
	}
	if got := (&PanicInfo{Frame: &frame{pfn: p}}).FunctionName(); got != compiler.testCompile(p).Fn.String() {
		t.Fatalf("fallback name=%q", got)
	}
}

func TestInstructionNativeErrorBranches(t *testing.T) {
	i, err := NewContext(EnableInstructionExecution|DisableMemo).LoadInterp("native_errors.go", `package main;func Run(){panic("sentinel")}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var p *function
	for _, fn := range i.funcs {
		if fn.metadata.shortName == "Run" {
			p = fn
		}
	}
	if p == nil {
		t.Fatal("missing Run")
	}
	seen := 0
	i.config.PanicFunc = func(info *PanicInfo) {
		seen++
		if info.FunctionName() != "main.Run" {
			t.Errorf("function=%q", info.FunctionName())
		}
		if _, ok := info.funcInstr.(*obj.Source); !ok {
			t.Errorf("source=%T", info.funcInstr)
		}
	}
	if _, err := i.RunFunc("Run"); err == nil || seen == 0 {
		t.Fatalf("panic err=%v callbacks=%d", err, seen)
	}
	for _, tc := range []struct {
		name  string
		d     typedInstruction
		stack []value
		want  string
	}{
		{"field", typedInstruction{Op: obj.OpField, Result: 1, Args: []register{0}, Aux: fieldAux{}}, []value{(*struct{ X int })(nil), nil}, "invalid memory address or nil pointer dereference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.d.Source.Function = "main.Run"
			run := makeInstruction(i, tc.d)
			if run == nil {
				t.Fatal("missing executor")
			}
			defer func() {
				v := recover()
				if v == nil || !strings.Contains(fmt.Sprint(v), tc.want) {
					t.Errorf("panic=%v want %q", v, tc.want)
				}
			}()
			run(&frame{pfn: p, stack: tc.stack})
		})
	}
}

func TestBytecodeDispatchModes(t *testing.T) {
	const source = `package main
 type I interface{Add(int)int};type N int
 func(n N)Add(x int)int{return int(n)+x}
 func pair(n int)(int,int){return n+1,n+2}
 func recoverer()(r int){defer func(){if recover()!=nil{r=17}}();panic("test")}
 func deferred(n int)(r int){defer func(){r+=n}();return 2}
 func Run(n int)int{
 a,b:=1,2
 for j:=0;j<n;j++{a,b=b,a+b}
 x,y:=pair(n)
 var i I=N(3)
 f:=func(z int)int{return z+a}
 ch:=make(chan int,1);go func(){ch<-4}();v:=<-ch
 m:=map[int]int{1:5};s:=[]int{2,3}
 return f(x)+y+b+i.Add(2)+recoverer()+deferred(n)+v+m[1]+s[0]
 }
 func Recurse(n int)int{if n==0{return 1};return n*Recurse(n-1)}
 func Bits(x,y int)int{return (x&y)+(x|y)+(x^y)+(x&^y)+(x-y)+x*y}
 func Compare(x,y int)int{r:=0;if x==y{r++};if x!=y{r+=2};if x<y{r+=4};if x<=y{r+=8};if x>y{r+=16};if x>=y{r+=32};return r}
 `
	tests := []struct {
		name string
		args []Value
	}{{"Run", []Value{0}}, {"Run", []Value{8}}, {"Recurse", []Value{6}}, {"Bits", []Value{13, 6}}, {"Compare", []Value{1, 2}}, {"Compare", []Value{2, 1}}, {"Compare", []Value{2, 2}}}
	var want []Value
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch, EnableBytecodeDispatch | EnableInstructionExecution, EnableBytecodeDispatch | EnableCachedReg, EnableBytecodeDispatch | ExperimentalSupportGC | EnableGCExecutionPlan} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := NewContext(DisableMemo | mode)
			ctx.SetLeastCallForEnablePool(0)
			i, err := ctx.LoadInterp("dispatch_modes.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if mode&EnableBytecodeDispatch != 0 {
				direct, host := 0, 0
				for _, p := range i.funcs {
					if len(p.Code) != len(p.dispatch) {
						t.Fatalf("plan lengths %d != %d", len(p.Code), len(p.dispatch))
					}
					for _, entry := range p.dispatch {
						if entry.execute == nil {
							direct++
						} else {
							host++
						}
					}
				}
				if direct == 0 || host != 0 {
					t.Fatalf("direct=%d host=%d", direct, host)
				}
			} else {
				for _, p := range i.funcs {
					if p.dispatch != nil {
						t.Fatal("closure backend allocated dispatch plan")
					}
				}
			}
			for j, tc := range tests {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil {
					t.Fatal(err)
				}
				if mode == 0 {
					want = append(want, got)
				} else if !reflect.DeepEqual(got, want[j]) {
					t.Fatalf("%s%v=%v want %v", tc.name, tc.args, got, want[j])
				}
			}
		})
	}
}

func TestBytecodeDispatchHooks(t *testing.T) {
	for _, tracing := range []Mode{0, EnableTracing} {
		t.Run(fmt.Sprint(tracing), func(t *testing.T) {
			entries, leaves := 0, 0
			ctx := NewContext(EnableBytecodeDispatch | DisableMemo | tracing)
			ctx.SetFuncHook(func(*FuncInfo) { entries++ }, func(*FuncInfo) { leaves++ })
			i, err := ctx.LoadInterp("dispatch_hooks.go", `package main
 func Run()(r int){for j:=0;j<3;j++{r+=j};return}`)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			entries, leaves = 0, 0
			if got, err := i.RunFunc("Run"); err != nil || got != 3 {
				t.Fatalf("got=%v err=%v", got, err)
			}
			if entries != 1 || leaves != 1 {
				t.Fatalf("entry=%d leave=%d", entries, leaves)
			}
		})
	}
}

func TestBytecodeDispatchDebugAndREPL(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, EnableBytecodeDispatch|DisableMemo)
	defer tracker.Close()
	debugCalls := 0
	ctx.SetDebug(func(*DebugInfo) { debugCalls++ })
	i := loadExecution(t, ctx, executionTestSource)
	defer i.UnsafeRelease()
	runExecution(t, i, "Root", 42, 41)
	if debugCalls == 0 {
		t.Fatal("missing debug callbacks")
	}
	recorder.mu.Lock()
	events := len(recorder.events)
	recorder.mu.Unlock()
	if events == 0 {
		t.Fatal("missing execution events")
	}
	repl := NewRepl(NewContext(EnableBytecodeDispatch | DisableMemo))
	for _, tc := range []struct{ source, want string }{{"a := 1", "[]"}, {"b := 2", "[]"}, {"a+b", "[3 int]"}, {"a += 4", "[]"}, {"a+b", "[7 int]"}, {"func inc(n int)int{return n+1}", "[]"}, {"inc(a)", "[6 int]"}, {"for j:=0;j<2;j++{a=inc(a)}", "[]"}, {"inc(a)", "[8 int]"}} {
		_, v, err := repl.Eval(tc.source)
		if err != nil || fmt.Sprint(v) != tc.want {
			t.Fatalf("Eval(%q)=%v,%v want %s", tc.source, v, err, tc.want)
		}
	}
}

func TestBytecodeDispatchCallShapes(t *testing.T) {
	const source = `package main
var total int
func zero(n int){total=n}
func pair(a,b int)(int,int){return a+b,a-b}
func triple(a int)(int,int,int){return a,a+1,a+2}
func factory(n int)func(int)int{return func(x int)int{return n+x}}
func Run(n int)int{zero(n);a,b:=pair(n,2);_,c,_:=triple(n);f:=factory(n);return total+a+b+c+f(3)}
func crash(a,b int)(int,int){panic("child")}
func Recover()(r int){defer func(){if recover()!=nil{r=42}}();a,b:=crash(1,2);return a+b}
`
	for _, pooled := range []bool{false, true} {
		ctx := NewContext(EnableBytecodeDispatch | DisableMemo)
		if pooled {
			ctx.SetLeastCallForEnablePool(0)
		}
		i, err := ctx.LoadInterp("dispatch_calls.go", source)
		if err != nil {
			t.Fatal(err)
		}
		for n := 0; n < 10; n++ {
			if got, err := i.RunFunc("Run", n); err != nil || got != 5*n+4 {
				t.Fatalf("pool=%v n=%d got=%v err=%v", pooled, n, got, err)
			}
			if got, err := i.RunFunc("Recover"); err != nil || got != 42 {
				t.Fatalf("recover=%v,%v", got, err)
			}
		}
		for _, p := range i.funcs {
			p.UnsafeRelease()
			if p.dispatch != nil {
				t.Fatal("dispatch plan retained after release")
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeDispatchIntegerShapes(t *testing.T) {
	for _, op := range []token.Token{token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ} {
		for shape := 0; shape < 4; shape++ {
			for _, pair := range [][2]int{{13, 6}, {-17, 3}, {0, -1}, {int(^uint(0) >> 1), 1}} {
				aux := binaryOpAux{Op: op, Type: reflect.TypeFor[int](), Constant: [2]bool{shape&1 != 0, shape&2 != 0}, Values: [2]value{pair[0], pair[1]}}
				d := typedInstruction{Op: obj.OpBinOp, Result: 2, Args: []register{0, 1}, Aux: aux}
				entry, ok := lowerDispatch(&d)
				if !ok {
					t.Fatalf("cannot lower %s shape %d", op, shape)
				}
				reference := &frame{stack: []value{pair[0], pair[1], nil}}
				makeInstruction(nil, d)(reference)
				p := &function{Interp: &Interp{}, functionCode: functionCode{bytecodeExecution: bytecodeExecution{dispatch: []dispatchInstruction{entry, {op: dispatchReturn, aux: []register(nil)}}}}}
				fr := &frame{pfn: p, stack: []value{pair[0], pair[1], nil}}
				runBytecodeDispatch(fr)
				if !reflect.DeepEqual(fr.stack[2], reference.stack[2]) {
					t.Fatalf("%v %s %v shape=%d got=%v want=%v", pair[0], op, pair[1], shape, fr.stack[2], reference.stack[2])
				}
			}
		}
	}
}

func TestBytecodeDispatchBoundOperands(t *testing.T) {
	d := typedInstruction{Op: obj.OpBinOp, Result: 0, Args: []register{0, 0}, RuntimeBound: true, RuntimeResult: 2, RuntimeArgs: []register{0, 1}, Aux: binaryOpAux{Op: token.ADD, Type: reflect.TypeFor[int]()}}
	entry, ok := lowerDispatch(&d)
	if !ok || entry.result != 2 || entry.x != 0 || entry.y != 1 || entry.op != dispatchAdd {
		t.Fatalf("entry=%+v ok=%v", entry, ok)
	}
	// Execution uses the lowered operands after planning metadata is released.
	p := &function{Interp: &Interp{}, functionCode: functionCode{bytecodeExecution: bytecodeExecution{dispatch: []dispatchInstruction{entry, {op: dispatchReturn, aux: []register(nil)}}}}}
	fr := &frame{pfn: p, stack: []value{11, 31, nil}}
	runBytecodeDispatch(fr)
	if fr.stack[2] != 42 {
		t.Fatalf("result=%v", fr.stack[2])
	}
	for _, bad := range []typedInstruction{
		{Op: obj.OpAlloc},
	} {
		if _, ok := lowerDispatch(&bad); ok {
			t.Fatalf("unexpected direct lowering: %+v", bad)
		}
	}
}

func TestBytecodeDispatchFusedComparisons(t *testing.T) {
	for op := dispatchEq; op <= dispatchGeBoth; op++ {
		for _, inputs := range [][2]int{{2, 3}, {3, 2}, {2, 2}, {-1, 0}} {
			compare := dispatchInstruction{op: op, result: 2, x: 0, y: 1, left: inputs[0], right: inputs[1]}
			branch := dispatchInstruction{op: dispatchIf, x: 2, left: 1, right: 2}
			base := []dispatchInstruction{compare, branch, {op: dispatchReturnOne, x: 0}, {op: dispatchReturnOne, x: 1}}
			fused := append([]dispatchInstruction(nil), base...)
			fuseDispatchBranches(fused)
			if fused[0].op != dispatchEqBranch+(op-dispatchEq) {
				t.Fatalf("not fused: %v", op)
			}
			run := func(code []dispatchInstruction) []value {
				p := &function{Interp: &Interp{}, functionCode: functionCode{bytecodeExecution: bytecodeExecution{dispatch: code}, Blocks: []int{0, 2, 3}}}
				fr := &frame{pfn: p, stack: []value{inputs[0], inputs[1], nil}}
				runBytecodeDispatch(fr)
				return fr.stack
			}
			if got, want := run(fused), run(base); !reflect.DeepEqual(got, want) {
				t.Fatalf("opcode=%v inputs=%v got=%v want=%v", op, inputs, got, want)
			}
			wrapped := append([]dispatchInstruction(nil), base...)
			wrapped[1].execute = func(*frame) {}
			fuseDispatchBranches(wrapped)
			if wrapped[0].op != op {
				t.Fatal("fused across wrapper")
			}
		}
	}
}

func TestBytecodeDispatchPhiPlan(t *testing.T) {
	for _, cyclic := range []bool{false, true} {
		edges := [][]register{{2}, {3}}
		if cyclic {
			edges = [][]register{{1}, {0}}
		}
		d := typedInstruction{Op: obj.OpPhi, Aux: phiAux{Preds: []int32{7}, Results: []register{0, 1}, Edges: edges}}
		lowered, ok := lowerDispatch(&d)
		if !ok {
			t.Fatal("missing phi plan")
		}
		plan := lowered.aux.(*dispatchPhiPlan)
		if plan.direct == cyclic {
			t.Fatalf("cyclic=%v direct=%v", cyclic, plan.direct)
		}
		fr := &frame{pred: 7, stack: []value{10, 20, 30, 40}}
		executeDispatchPhi(fr, plan)
		want := []value{30, 40}
		if cyclic {
			want = []value{20, 10}
		}
		if !reflect.DeepEqual(fr.stack[:2], want) {
			t.Fatalf("got=%v want=%v", fr.stack[:2], want)
		}
	}
}

func TestBytecodeDispatchPCSynchronization(t *testing.T) {
	const source = `package main
func child(n int)int{return []int{1}[n]}
func Run(n int)int{x:=n+1;return child(x-1)}
func Recover()(r int){defer func(){if recover()!=nil{r=42}}();return Run(2)}
`
	ctx := NewContext(EnableBytecodeDispatch | DisableMemo)
	positions := 0
	ctx.SetPanic(func(info *PanicInfo) {
		if info.FunctionName() == "main.child" {
			positions++
			if !info.Pos().IsValid() || info.Position().Filename != "dispatch_pc.go" || info.Position().Line != 2 {
				t.Errorf("child panic position=%v", info.Position())
			}
		}
	})
	i, err := ctx.LoadInterp("dispatch_pc.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("Recover"); err != nil || got != 42 {
		t.Fatalf("recover=%v,%v", got, err)
	}
	if positions == 0 {
		t.Fatal("missing child panic position")
	}
	// A direct operation can panic before crossing a host boundary.
	p := &function{Interp: &Interp{}, functionCode: functionCode{bytecodeExecution: bytecodeExecution{dispatch: []dispatchInstruction{{op: dispatchAdd, result: 2, x: 0, y: 1}}}}}
	fr := &frame{pfn: p, stack: []value{"wrong", 1, nil}}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("missing type panic")
			}
			if fr.ipc != 1 {
				t.Errorf("fault PC=%d want 1", fr.ipc)
			}
		}()
		runBytecodeDispatch(fr)
	}()
}

func TestBytecodeDispatchLeafInlining(t *testing.T) {
	const source = `package main
func left(x int)int{return 17-x}
func right(x int)int{return x+3}
func both(x,y int)int{return x^y}
func divide(x int)int{return 10/x}
func Run(x int)int{return left(x)+right(x)+both(x,7)}
func Unsafe(x int)int{return divide(x)}
`
	for _, hooks := range []bool{false, true} {
		t.Run(fmt.Sprint(hooks), func(t *testing.T) {
			ctx := NewContext(EnableBytecodeDispatch | DisableMemo)
			calls := 0
			if hooks {
				ctx.SetFuncHook(func(*FuncInfo) { calls++ }, nil)
			}
			i, err := ctx.LoadInterp("leaf_inline.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			inlined := 0
			for _, p := range i.funcs {
				for pc, d := range p.Code {
					if aux, ok := d.Aux.(bodyCallAux); ok && d.Op == obj.OpCall && aux.Body != nil {
						entry := p.dispatch[pc]
						if aux.Body.metadata.shortName == "divide" && entry.op != dispatchRuntime {
							t.Fatal("inlined possibly panicking division")
						}
						if entry.op != dispatchRuntime {
							inlined++
						}
					}
				}
			}
			if hooks && inlined != 0 || !hooks && inlined < 3 {
				t.Fatalf("hooks=%v inlined=%d", hooks, inlined)
			}
			calls = 0
			for _, x := range []int{-5, 0, 1, 100} {
				want := 17 - x + x + 3 + (x ^ 7)
				if got, err := i.RunFunc("Run", x); err != nil || got != want {
					t.Fatalf("x=%d got=%v err=%v want=%d", x, got, err, want)
				}
			}
			if hooks && calls != 16 {
				t.Fatalf("hook calls=%d want 16", calls)
			}
		})
	}
}

func TestBytecodeDispatchScalarBinding(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](), reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](), reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[bool]()} {
		d := typedInstruction{Op: obj.OpBinOp, Args: []register{0, 1}, Result: 2, RuntimeBound: true, RuntimeArgs: []register{1, 2}, RuntimeResult: 0, Aux: binaryOpAux{Type: typ, RightType: typ, Op: token.EQL}}
		plan := bindScalarDispatch(&d)
		if plan == nil || plan.run == nil || plan.result != 0 || plan.x != 1 || plan.y != 2 {
			t.Fatalf("%v: %+v", typ, plan)
		}
		if entry, ok := lowerDispatch(&d); !ok || entry.op != dispatchScalarValue {
			t.Fatalf("%v: entry=%+v ok=%v", typ, entry, ok)
		}
	}
}

func TestBytecodeNumericSlots(t *testing.T) {
	const source = `package main
 type N int64
 func Int(n int)int{x:=1;for j:=0;j<n;j++{x=(x+3)*2-1};return x}
 func Narrow(x int8)int8{return (x+7)*3}
 func Float(x float32)float32{return (x+3)*2-1}
 func Double(x float64)float64{return (x+3)*2-1}
 func Complex(x complex128)complex128{return (x+3i)*(2-1i)}
 func SmallComplex(x complex64)complex64{return (x+3i)*(2-1i)}
 func Named(x N)N{return (x+3)*2-1}
 func Bool(x bool)bool{return !x}
 func Swap(n int)int{a,b:=1,2;for j:=0;j<n;j++{a,b=b,a};return a*10+b}
 func Divide(x int)int{return 10/x}
 func Object(x *int)int{return *x}
 `
	tests := []struct {
		name string
		args []Value
	}{{"Int", []Value{40}}, {"Narrow", []Value{int8(120)}}, {"Float", []Value{float32(-0.25)}}, {"Double", []Value{float64(-0.25)}}, {"Complex", []Value{complex(2., -1.)}}, {"SmallComplex", []Value{complex64(2 - 1i)}}, {"Bool", []Value{true}}, {"Swap", []Value{3}}, {"Divide", []Value{2}}}
	var wants []string
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("numeric_slots.go", source)
		if err != nil {
			t.Fatal(err)
		}
		for j, tc := range tests {
			for repeat := 0; repeat < 3; repeat++ {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil {
					t.Fatal(err)
				}
				if mode == 0 {
					if repeat == 0 {
						wants = append(wants, fmt.Sprint(got))
					}
				} else if fmt.Sprint(got) != wants[j] {
					t.Fatalf("mode=%v %s got=%v want=%s", mode, tc.name, got, wants[j])
				}
			}
		}
		if mode == EnableBytecodeDispatch {
			for _, p := range i.funcs {
				switch p.metadata.shortName {
				case "Int", "Narrow", "Float", "Double", "Complex", "SmallComplex", "Bool", "Swap", "Divide", "Named":
					if p.numeric == nil {
						t.Errorf("%s has no numeric plan", p.metadata.shortName)
					}
				case "Object":
					if p.numeric == nil {
						t.Error("pointer function has no mixed plan")
					}
				}
			}
		}
		if _, err := i.RunFunc("Divide", 0); err == nil {
			t.Fatal("division by zero succeeded")
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericBits(t *testing.T) {
	type Named int16
	values := []Value{false, true, int(-1), int8(-128), int16(-32768), int32(-123), int64(-1), uint(7), uint8(255), uint16(65535), uint32(1 << 31), uint64(1 << 63), uintptr(11), float32(-0.25), float64(-0.5), complex64(2 - 3i), complex128(2 - 3i), Named(-23)}
	for _, v := range values {
		bits := numericBits(v)
		got := numericValue(reflect.TypeOf(v), bits[:])
		if !reflect.DeepEqual(got, v) {
			t.Fatalf("%T roundtrip=%v want %v", v, got, v)
		}
	}
}

func TestBytecodeNumericOperations(t *testing.T) {
	types := []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](), reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](), reflect.TypeFor[complex128](), reflect.TypeFor[bool]()}
	valueOf := func(typ reflect.Type, n int) value {
		v := reflect.New(typ).Elem()
		switch typ.Kind() {
		case reflect.Bool:
			v.SetBool(n == 7)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v.SetInt(int64(n))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			v.SetUint(uint64(n))
		case reflect.Float32, reflect.Float64:
			v.SetFloat(float64(n) / 2)
		case reflect.Complex64, reflect.Complex128:
			v.SetComplex(complex(float64(n), 1))
		}
		return v.Interface()
	}
	for _, typ := range types {
		for _, op := range []token.Token{token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ} {
			for shape := 0; shape < 4; shape++ {
				x, y := valueOf(typ, 7), valueOf(typ, 3)
				d := typedInstruction{Op: obj.OpBinOp, Result: 2, Args: []register{0, 1}, Aux: binaryOpAux{Type: typ, RightType: typ, Op: op, Constant: [2]bool{shape&1 != 0, shape&2 != 0}, Values: [2]value{x, y}}}
				run := bindNumericOperation(&d)
				if run == nil {
					continue
				}
				fr := &frame{stack: []value{x, y, nil}}
				makeBinaryInstruction(d)(fr)
				xb, yb := numericBits(x), numericBits(y)
				slots := make([]uint64, 6)
				copy(slots, xb[:])
				copy(slots[2:], yb[:])
				n := numericInstruction{result: 4, x: 0, y: 2, left: xb, right: yb}
				run(slots, &n)
				target := typ
				if op == token.EQL || op == token.NEQ || op == token.LSS || op == token.LEQ || op == token.GTR || op == token.GEQ {
					target = reflect.TypeFor[bool]()
				}
				if got := numericValue(target, slots[4:]); !reflect.DeepEqual(got, fr.stack[2]) {
					t.Fatalf("%v %v shape=%d got=%v want=%v", typ, op, shape, got, fr.stack[2])
				}
			}
		}
	}
}

func TestBytecodeNumericSpecialBits(t *testing.T) {
	for _, bits := range []uint64{0, 1 << 63, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000123} {
		x := math.Float64frombits(bits)
		encoded := numericBits(x)
		got := numericValue(reflect.TypeFor[float64](), encoded[:]).(float64)
		if math.Float64bits(got) != bits {
			t.Fatalf("bits=%x want %x", math.Float64bits(got), bits)
		}
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[int8](), reflect.TypeFor[int64](), reflect.TypeFor[uint64](), reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](), reflect.TypeFor[complex128](), reflect.TypeFor[bool]()} {
		for _, op := range []token.Token{token.SUB, token.XOR, token.NOT} {
			for _, constant := range []bool{false, true} {
				v := reflect.New(typ).Elem()
				switch typ.Kind() {
				case reflect.Bool:
					v.SetBool(true)
				case reflect.Int8, reflect.Int64:
					v.SetInt(-7)
				case reflect.Uint64:
					v.SetUint(7)
				case reflect.Float32, reflect.Float64:
					v.SetFloat(-0.25)
				case reflect.Complex64, reflect.Complex128:
					v.SetComplex(2 - 3i)
				}
				x := v.Interface()
				d := typedInstruction{Op: obj.OpUnOp, Result: 1, Args: []register{0}, Aux: unaryOpAux{Op: op, Type: typ, Constant: constant, Value: x}}
				run := bindNumericOperation(&d)
				if run == nil {
					continue
				}
				fr := &frame{stack: []value{x, nil}}
				makeUnaryInstruction(d)(fr)
				b := numericBits(x)
				slots := []uint64{b[0], b[1], 0, 0}
				n := numericInstruction{x: 0, result: 2, left: b}
				run(slots, &n)
				if got := numericValue(typ, slots[2:]); !reflect.DeepEqual(got, fr.stack[1]) {
					t.Fatalf("%v %v const=%v got=%v want=%v", typ, op, constant, got, fr.stack[1])
				}
			}
		}
	}
}

func TestBytecodeNumericCompactLayout(t *testing.T) {
	const src = `package main
func Mixed(n int,x complex128)(complex128,int){a,b:=x,x+1i;for j:=0;j<n;j++{a,b=b,a};return a,n+1}
func Scalar(n int)int{return n+1}`
	i, err := NewContext(EnableBytecodeDispatch|DisableMemo).LoadInterp("numeric_layout.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, p := range i.funcs {
		if p.metadata.shortName != "Mixed" && p.metadata.shortName != "Scalar" {
			continue
		}
		if p.numeric == nil {
			t.Fatalf("%s no numeric plan", p.metadata.shortName)
		}
		plan := p.numeric
		next := register(0)
		for j, r := range plan.offsets {
			if r != next {
				t.Fatalf("slot %d offset=%d want %d", j, r, next)
			}
			want := uint8(1)
			if typ := plan.types[register(j)]; typ != nil && typ.Kind() == reflect.Complex128 {
				want = 2
			}
			if plan.widths[j] != want {
				t.Fatalf("slot %d width=%d want %d", j, plan.widths[j], want)
			}
			next += register(want)
		}
		if int(next) != len(plan.initial) {
			t.Fatalf("layout size=%d initial=%d", next, len(plan.initial))
		}
	}
	for n := 0; n < 4; n++ {
		got, err := i.RunFunc("Mixed", n, complex128(2-3i))
		want := complex128(2 - 3i)
		if n%2 != 0 {
			want += 1i
		}
		if err != nil || !reflect.DeepEqual(got, Tuple{want, n + 1}) {
			t.Fatalf("n=%d got=%v err=%v", n, got, err)
		}
	}
}

func TestBytecodeNumericMixed(t *testing.T) {
	const src = `package main
import "runtime"
type N int64
type I interface{Add(int)int};type Box int
func(b Box)Add(x int)int{return int(b)+x}
func pair(x int)(int,int){return x+1,x+2}
func Run(n int)(int,string){
 x:=0;s:=[]int{1,2,3};m:=map[int]int{};var object interface{}
 for j:=0;j<n;j++ {x=x*2+j;a,b:=pair(x);m[j]=a;s=append(s,b);object=N(x);x=int(object.(N));var i I=Box(2);x=i.Add(x);p:=&x;*p+=3;f:=func()int{return *p+1};x=f()}
 runtime.GC()
 return x+m[0]+s[0],"ok"
}
func MixedPhi(n int)(int,string){x:=1;s:="a";for j:=0;j<n;j++{x=x+2;if j%2==0{s="b"}else{s="c"}};return x,s}
func Channel(n int)int{c:=make(chan int,1);x:=n*2;go func(v int){c<-v+1}(x);return <-c}
func Deferred(n int)(r int){defer func(){r+=n}();x:=n*2;return x}
func Recover()(r int){defer func(){if recover()!=nil{r=42}}();x:=[]int{1};return x[2]}
func Named(n int)N{x:=N(n);return (x+3)*2-1}
`
	cases := []struct {
		name string
		args []Value
	}{{"Run", []Value{6}}, {"MixedPhi", []Value{5}}, {"Channel", []Value{7}}, {"Deferred", []Value{4}}, {"Recover", nil}, {"Named", []Value{8}}}
	var wants []string
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch, EnableBytecodeDispatch | ExperimentalSupportGC | EnableGCExecutionPlan} {
		ctx := NewContext(mode | DisableMemo)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("mixed_numeric.go", src)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		for j, tc := range cases {
			for repeat := 0; repeat < 3; repeat++ {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil {
					t.Fatal(err)
				}
				if mode == 0 {
					if repeat == 0 {
						wants = append(wants, fmt.Sprint(got))
					}
				} else if fmt.Sprint(got) != wants[j] {
					t.Fatalf("mode=%v %s=%v want %v", mode, tc.name, got, wants[j])
				}
			}
		}
		if mode&EnableBytecodeDispatch != 0 {
			for _, p := range i.funcs {
				if p.metadata.shortName == "Run" || p.metadata.shortName == "MixedPhi" || p.metadata.shortName == "Channel" {
					if p.numeric == nil {
						t.Fatalf("%s missing mixed plan", p.metadata.shortName)
					}
				}
			}
		}
	}
}

func TestBytecodeNumericLiveAcrossHost(t *testing.T) {
	const src = `package main
 type N int64
 func pair(n int)(int,int){return n+1,n+2}
 func Run(n int)(N,string,int){x:=n*7+300;y:=n*9+400;a,b:=pair(n);s:=[]int{a,b};z:=x+y;return N(z),"ok",s[0]+s[1]}
 func Phi(n int)(int,string){x,s:=1,"a";for j:=0;j<n;j++{x=x*3+1;if j%2==0{s="b"}};return x,s}
 `
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("numeric_live.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 5; j++ {
			got, err := i.RunFunc("Run", 2)
			if err != nil || fmt.Sprint(got) != "[732 ok 7]" {
				t.Fatalf("mode=%v got=%v err=%v", mode, got, err)
			}
			got, err = i.RunFunc("Phi", 4)
			if err != nil || fmt.Sprint(got) != "[121 b]" {
				t.Fatalf("mode=%v phi=%v err=%v", mode, got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericCalls(t *testing.T) {
	const src = `package main
func add(x int)int{return x+1}
func pair(x int)(int,int){return x+1,x+2}
func rec(n int)int{if n==0{return 1};return n*rec(n-1)}
func wide(x complex128)complex128{return x*(2+1i)}
func Run(n int)int{x:=0;for j:=0;j<n;j++{a,b:=pair(add(x));x=a+b};return x+rec(5)}
func Complex(x complex128)complex128{return wide(x)+1}
func crash(n int)int{return 10/n}
func Recover()(r int){defer func(){if recover()!=nil{r=42}}();return crash(0)}`
	var want string
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("numeric_calls.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 5; j++ {
			got, err := i.RunFunc("Run", 10)
			if err != nil {
				t.Fatal(err)
			}
			if mode == EnableInstructionExecution {
				want = fmt.Sprint(got)
			} else if fmt.Sprint(got) != want {
				t.Fatalf("got %v want %s", got, want)
			}
			got, err = i.RunFunc("Complex", complex128(2-3i))
			if err != nil || got != complex128(8-4i) {
				t.Fatalf("complex=%v,%v", got, err)
			}
			got, err = i.RunFunc("Recover")
			if err != nil || got != 42 {
				t.Fatalf("recover=%v,%v", got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericLeafCalls(t *testing.T) {
	const src = `package main
 type N int32
 func leaf(x N) N { return (x+3)*2 ^ 7 }
 func pair(x int)(int,int){return x+1,x+2}
 func wide(x complex128)complex128{return x*(2+1i)}
 func div(x int)int{return 10/x}
 func shift(x,n int)int{return x<<n}
 func branch(x int)int{if x>0{return x};return -x}
 func Run(x int)int{a,b:=pair(x);c,d:=pair(a+b);return int(leaf(N(c)))+d}
 func Complex(x complex128)complex128{return wide(wide(x))}
 func Recover()(r int){defer func(){if recover()!=nil{r=42}}();return div(0)}
 func RecoverShift()(r int){defer func(){if recover()!=nil{r=43}}();return shift(1,-1)}`
	for _, pool := range []int{0, 100000} {
		ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
		ctx.SetLeastCallForEnablePool(pool)
		i, err := ctx.LoadInterp("numeric_leaf.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range i.funcs {
			switch p.metadata.shortName {
			case "leaf", "pair", "wide":
				if p.numeric == nil || !p.numeric.leaf {
					t.Fatalf("%s missing leaf plan", p.metadata.shortName)
				}
			case "div", "shift":
				if p.numeric != nil && p.numeric.leaf {
					t.Fatalf("%s requires a frame", p.metadata.shortName)
				}
			}
		}
		for j := 0; j < 5; j++ {
			got, err := i.RunFunc("Run", 5)
			if err != nil || got != 52 {
				t.Fatalf("run=%v,%v", got, err)
			}
			got, err = i.RunFunc("Complex", complex128(2-3i))
			if err != nil || got != complex128(18-1i) {
				t.Fatalf("complex=%v,%v", got, err)
			}
			got, err = i.RunFunc("Recover")
			if err != nil || got != 42 {
				t.Fatalf("recover=%v,%v", got, err)
			}
			got, err = i.RunFunc("RecoverShift")
			if err != nil || got != 43 {
				t.Fatalf("shift=%v,%v", got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericConversions(t *testing.T) {
	const src = `package main
 type N int32; type B bool
 func Run(x int64) int64 { var n N=N(x); return int64(uint16(n))+int64(float32(n))+int64(uint8(x)) }
 func Complex(x complex128)complex128{return complex128(complex64(x))}
 func Bool(x bool)bool{return bool(B(x))}
 func Text(x int)string{return string(rune(x))}`
	var wants []string
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("numeric_conversions.go", src)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name string
			arg  interface{}
		}{{"Run", int64(-1234567)}, {"Run", int64(1<<40 + 123)}, {"Complex", complex128(1.23456789 - 9.87654321i)}, {"Bool", true}, {"Bool", false}, {"Text", 65}}
		for j, tc := range cases {
			for repeat := 0; repeat < 3; repeat++ {
				got, err := i.RunFunc(tc.name, tc.arg)
				if err != nil {
					t.Fatal(err)
				}
				if mode == EnableInstructionExecution {
					if repeat == 0 {
						wants = append(wants, fmt.Sprint(got))
					}
				} else if fmt.Sprint(got) != wants[j] {
					t.Fatalf("%s=%v want %s", tc.name, got, wants[j])
				}
			}
		}
		if mode == EnableBytecodeDispatch {
			count := 0
			for _, p := range i.funcs {
				if p.numeric == nil {
					continue
				}
				for _, n := range p.numeric.code {
					if (n.op == obj.OpConvert || n.op == obj.OpChangeType) && n.run != nil {
						count++
					}
				}
			}
			if count < 8 {
				t.Fatalf("only %d raw conversions", count)
			}
		}
		i.UnsafeRelease()
	}
}

func TestNumericConversionMatrix(t *testing.T) {
	values := []interface{}{int(-37), int8(-37), int16(-37), int32(-37), int64(-37), uint(237), uint8(237), uint16(237), uint32(237), uint64(237), uintptr(237), float32(-37.75), float64(-37.75), complex64(3.25 - 7.5i), complex128(3.25 - 7.5i)}
	for _, source := range values {
		for _, target := range values {
			st, tt := reflect.TypeOf(source), reflect.TypeOf(target)
			if !st.ConvertibleTo(tt) {
				continue
			}
			t.Run(st.String()+"To"+tt.String(), func(t *testing.T) {
				run := bindNumericConversion(conversionAux{Source: st, Target: tt})
				if run == nil {
					t.Fatal("missing raw conversion")
				}
				slots := make([]uint64, 4)
				bits := numericBits(source)
				copy(slots, bits[:])
				n := numericInstruction{x: 0, result: 2}
				run(slots, &n)
				got := numericValue(tt, slots[2:])
				want := reflect.ValueOf(source).Convert(tt).Interface()
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("got %v want %v", got, want)
				}
			})
		}
	}
}

func TestBytecodeDispatchObjectInstructions(t *testing.T) {
	const src = `package main
 type S struct{N int; A [3]int};type N int;type I interface{Get()int};func(n N)Get()int{return int(n)}
 func Objects(n int)int{
	p:=new(S);p.N=n;p.A[1]=n+1;a:=p.A
	s:=make([]int,3,5);s[0]=a[1];s[1]=p.N;v:=s[0:2:4];q:=(*[2]int)(v)
	m:=make(map[int]int,2);m[1]=q[0];m[2]=v[1];r:=0
	for k,x:=range m{r+=k+x};for _,c:=range "a世"{r+=int(c)}
	x,ok:=m[1];if ok{r+=x};var z interface{}=N(n);b,ok:=z.(N);if ok{r+=int(b)}
	var i I=N(n);r+=i.Get();ch:=make(chan int,1);ch<-r
	select{case x:=<-ch:r=x+1;default:r=-1};select{case ch<-2:default:};close(ch)
	return r
 }
 func Async(n int)int{ch:=make(chan int);go func(){ch<-n+3}();return <-ch}
 func Recover()(r int){defer func(){if recover()!=nil{r=42}}();panic("x")}
 func Closure(n int)int{f:=func(x int)int{return x+n};return f(3)}
 func Missing()int{ch:=make(chan int);select{case <-ch:return 1;default:return 2}}
 func NilAssert()bool{var x interface{};_,ok:=x.(int);return ok}`
	cases := []struct {
		name string
		args []Value
	}{{"Objects", []Value{7}}, {"Async", []Value{8}}, {"Recover", nil}, {"Closure", []Value{9}}, {"Missing", nil}, {"NilAssert", nil}}
	var wants []Value
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch, EnableBytecodeDispatch | ExperimentalSupportGC | EnableGCExecutionPlan} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("all_objects.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j, tc := range cases {
			for repeat := 0; repeat < 3; repeat++ {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil {
					t.Fatal(err)
				}
				if mode == 0 {
					if repeat == 0 {
						wants = append(wants, got)
					}
				} else if !reflect.DeepEqual(got, wants[j]) {
					t.Fatalf("mode %v %s=%v want %v", mode, tc.name, got, wants[j])
				}
			}
		}
		if mode&EnableBytecodeDispatch != 0 {
			for _, p := range i.funcs {
				for pc, d := range p.dispatch {
					if d.execute != nil || d.op == dispatchHost {
						t.Fatalf("%s pc %d retained closure fallback", p.metadata.shortName, pc)
					}
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericMemory(t *testing.T) {
	const src = `package main
 type N int32
 var g complex128
 func Run(x int)int{n:=N(x);p:=&n;*p+=3;g=complex(float64(*p),2);return int(*p)+int(real(g))}
 func Nil()(r int){defer func(){if recover()!=nil{r=42}}();var p *int;return *p}`
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch, EnableBytecodeDispatch | ExperimentalSupportGC | EnableGCExecutionPlan} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("numeric_memory.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 3; j++ {
			got, err := i.RunFunc("Run", 7)
			if err != nil || got != 20 {
				t.Fatalf("run=%v,%v", got, err)
			}
			got, err = i.RunFunc("Nil")
			if err != nil || got != 42 {
				t.Fatalf("nil=%v,%v", got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericMemoryTypes(t *testing.T) {
	values := []interface{}{true, int(-37), int8(-37), int16(-37), int32(-37), int64(-37), uint(237), uint8(237), uint16(237), uint32(237), uint64(237), uintptr(237), float32(-37.75), float64(-37.75), complex64(3.25 - 7.5i), complex128(3.25 - 7.5i)}
	for _, want := range values {
		t.Run(reflect.TypeOf(want).String(), func(t *testing.T) {
			typ := reflect.TypeOf(want)
			ptr := reflect.New(typ)
			p := numericMemoryPlan{typ: typ, store: true, global: true, value: ptr.Interface()}
			slots := make([]uint64, 2)
			bits := numericBits(want)
			copy(slots, bits[:])
			executeNumericMemory(nil, slots, &p)
			if !reflect.DeepEqual(ptr.Elem().Interface(), want) {
				t.Fatalf("store=%v want %v", ptr.Elem().Interface(), want)
			}
			clear(slots)
			p.store = false
			executeNumericMemory(nil, slots, &p)
			if got := numericValue(typ, slots); !reflect.DeepEqual(got, want) {
				t.Fatalf("load=%v want %v", got, want)
			}
		})
	}
}

func TestBytecodeNumericSliceEdges(t *testing.T) {
	const src = `package main
 type N int16
 func Run(n int)int{s:=make([]N,n,n+3);for j:=range s{s[j]=N(j+2)};r:=len(s)+cap(s);for j:=range s{r+=int(s[j])};return r}
 func Bounds(n int)(r int){defer func(){if recover()!=nil{r=42}}();s:=[]int{1,2};return s[n]}
 func Unsigned(n uint64)(r int){defer func(){if recover()!=nil{r=43}}();s:=[]int{1,2};return s[n]}
 func NilArray()(r int){defer func(){if recover()!=nil{r=44}}();var p *[2]int;return p[0]}
 func Text()int{s:="abc";return int(s[1])+len(s)}
 func Nil()int{var s []int;return len(s)+cap(s)}
 `
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch, EnableBytecodeDispatch | ExperimentalSupportGC | EnableGCExecutionPlan} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("slice_edges.go", src)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name string
			args []Value
			want int
		}{{"Run", []Value{0}, 3}, {"Run", []Value{4}, 25}, {"Bounds", []Value{-1}, 42}, {"Bounds", []Value{2}, 42}, {"Unsigned", []Value{uint64(1 << 63)}, 43}, {"NilArray", nil, 44}, {"Text", nil, 101}, {"Nil", nil, 0}}
		for _, tc := range cases {
			got, err := i.RunFunc(tc.name, tc.args...)
			if err != nil || got != tc.want {
				t.Fatalf("%v %s=%v,%v want %d", mode, tc.name, got, err, tc.want)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeInvokePolymorphicCache(t *testing.T) {
	const src = `package main
 type I interface{Next(int)int};type A struct{};type B struct{}
 func(A)Next(x int)int{return x+1};func(B)Next(x int)int{return x+2}
 func call(i I,x int)int{return i.Next(x)}
 func Run(n int)int{x:=0;for j:=0;j<n;j++{x=call(A{},x);x=call(B{},x)};return x}
 func Nil()(r int){defer func(){if recover()!=nil{r=42}}();var i I;return call(i,0)}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("invoke_cache.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for j := 0; j < 10; j++ {
		got, err := i.RunFunc("Run", 20)
		if err != nil || got != 60 {
			t.Fatalf("run=%v,%v", got, err)
		}
	}
	got, err := i.RunFunc("Nil")
	if err != nil || got != 42 {
		t.Fatalf("nil=%v,%v", got, err)
	}
}

func TestBytecodeNumericBoundCalls(t *testing.T) {
	const src = `package main
 func branch(x int)int{if x<0{return -x};return x+1}
 func rec(n int)int{if n==0{return 1};return n*rec(n-1)}
 func complexRec(n int,x complex128)complex128{if n==0{return x};return complexRec(n-1,x*(1+1i))}
 func pair(x int)(int,int){return branch(x),rec(5)}
 func Run(x int)int{a,b:=pair(x);return a+b+rec(7)}
 func Complex()complex128{return complexRec(3,2-1i)}`
	for _, pool := range []int{0, 100000} {
		ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
		ctx.SetLeastCallForEnablePool(pool)
		i, err := ctx.LoadInterp("bound_calls.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 10; j++ {
			got, err := i.RunFunc("Run", -3)
			if err != nil || got != 5163 {
				t.Fatalf("run=%v,%v", got, err)
			}
			got, err = i.RunFunc("Complex")
			if err != nil || got != complex128(-2+6i) {
				t.Fatalf("complex=%v,%v", got, err)
			}
		}
		bound := 0
		for _, p := range i.funcs {
			if p.numeric == nil {
				continue
			}
			for _, n := range p.numeric.code {
				if n.call != nil && n.call.layout.Load() != nil {
					bound++
				}
			}
		}
		if bound < 3 {
			t.Fatalf("only %d bound calls", bound)
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeNumericChildReuse(t *testing.T) {
	const src = `package main
 func branch(x int)int{if x<0{return -x};return x+1}
 func other(x int)int{if x>0{return x+2};return 2}
 func rec(n int)int{if n==0{return 1};return n*rec(n-1)}
 func General(n int)int{x:=0;for j:=0;j<n;j++{x=branch(x)};return x}
 func Mixed(n int)int{x:=0;for j:=0;j<n;j++{x=branch(x);x=other(x)};return x+rec(5)}
 func Fail(n int)int{if n==0{panic("x")};return Fail(n-1)}
 func Recover()(r int){defer func(){if recover()!=nil{r=42}}();return Fail(3)}`
	for _, pool := range []int{0, 100000} {
		ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
		ctx.SetLeastCallForEnablePool(pool)
		i, err := ctx.LoadInterp("child_reuse.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 10; j++ {
			for _, tc := range []struct {
				name string
				args []Value
				want int
			}{{"General", []Value{40}, 40}, {"Mixed", []Value{10}, 150}, {"Recover", nil, 42}} {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil || got != tc.want {
					t.Fatalf("pool=%d %s=%v,%v", pool, tc.name, got, err)
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestDispatchDescriptionValidation(t *testing.T) {
	for _, op := range []obj.Opcode{obj.OpChangeInterface, obj.OpMakeInterface} {
		for _, bound := range []bool{false, true} {
			d := typedInstruction{Op: op, RuntimeBound: bound, Aux: conversionAux{RuntimeSource: -1}}
			if supportedDispatchDescription(&d) {
				t.Fatalf("accepted %s bound=%v", op, bound)
			}
			if _, ok := lowerDispatch(&d); ok {
				t.Fatalf("lowered missing %s source", op)
			}
			if bound {
				a := d.Aux.(conversionAux)
				a.RuntimeSource = 0
				d.Aux = a
			} else {
				d.Args = []register{0}
			}
			if !supportedDispatchDescription(&d) {
				t.Fatalf("rejected valid %s", op)
			}
			if _, ok := lowerDispatch(&d); !ok {
				t.Fatalf("failed valid %s", op)
			}
		}
	}
	for _, d := range []typedInstruction{
		{Op: obj.OpBinOp, Args: []register{0, 1}, Aux: binaryOpAux{Op: token.ADD, Type: reflect.TypeFor[bool]()}},
		{Op: obj.OpUnOp, Args: []register{0}, Aux: unaryOpAux{Op: token.NOT, Type: reflect.TypeFor[int]()}},
	} {
		if supportedDispatchDescription(&d) {
			t.Fatalf("accepted unsupported %s", d.Op)
		}
	}
}

func TestNumericImportParametersOnly(t *testing.T) {
	plan := &numericPlan{initial: []uint64{7, 0, 13, 0}, offsets: []register{0, 1, 2, 3}, widths: []uint8{1, 1, 1, 1}, registers: []register{0, 1, 2, 3}}
	p := &function{functionCode: functionCode{bytecodeExecution: bytecodeExecution{numeric: plan}}}
	p.nres, p.narg = 1, 1
	p.stack = make([]value, 4)
	fr := &frame{pfn: p, stack: []value{"stale-result", int(42), "stale-constant", "stale-local"}}
	got := prepareNumeric(fr)
	if !reflect.DeepEqual(got, []uint64{7, 42, 13, 0}) {
		t.Fatalf("slots=%v", got)
	}
	fr.stack[1] = int(-3)
	got = prepareNumeric(fr)
	if got[0] != 7 || got[1] != uint64(^uint64(2)) || got[2] != 13 || got[3] != 0 {
		t.Fatalf("second slots=%v", got)
	}
}

func TestNumericReturnOperandLimit(t *testing.T) {
	const src = `package main;func Result(x int)int{return x+1}`
	for _, bound := range []bool{false, true} {
		i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("return_limit.go", src)
		if err != nil {
			t.Fatal(err)
		}
		var body *function
		for _, p := range i.funcs {
			if p.metadata.shortName == "Result" {
				body = p
				break
			}
		}
		if body == nil || body.numeric == nil {
			t.Fatal("missing numeric plan")
		}
		for pc := range body.Code {
			d := &body.Code[pc]
			if d.Op != obj.OpReturn {
				continue
			}
			a := d.Aux.(returnAux)
			r := d.Args
			if d.RuntimeBound && a.RuntimeResults != nil {
				r = a.RuntimeResults
			}
			r = append(append([]register(nil), r...), r[0])
			d.RuntimeBound = bound
			if bound {
				a.RuntimeResults = r
			} else {
				d.Args = r
			}
			d.Aux = a
		}
		bindNumericPlan(body, *body.export.numeric)
		for _, n := range body.numeric.code {
			if n.op == obj.OpReturn && len(n.aux.([]register)) != 1 {
				t.Fatalf("untrimmed results: %v", n.aux)
			}
		}
		got, err := i.RunFunc("Result", 41)
		if err != nil || got != 42 {
			t.Fatalf("result=%v,%v", got, err)
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeRawLengthPlans(t *testing.T) {
	const src = `package main
 func Run(s []int)int{return len(s)+cap(s)}
 func Text(s string)int{return len(s)}
 func Channel(c chan int)int{return len(c)+cap(c)}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("raw_length.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	count := 0
	for _, p := range i.funcs {
		if p.numeric == nil {
			continue
		}
		for _, n := range p.numeric.code {
			if n.length != nil {
				count++
				if n.length.source < 0 {
					t.Fatal("invalid source")
				}
			}
		}
	}
	if count != 5 {
		t.Fatalf("raw length plans=%d want 5", count)
	}
	ch := make(chan int, 3)
	ch <- 1
	for _, tc := range []struct {
		name string
		arg  Value
		want int
	}{{"Run", make([]int, 2, 5), 7}, {"Run", []int(nil), 0}, {"Text", "abc", 3}, {"Channel", ch, 4}} {
		got, err := i.RunFunc(tc.name, tc.arg)
		if err != nil || got != tc.want {
			t.Fatalf("%s=%v,%v", tc.name, got, err)
		}
	}
}

func TestBytecodeChildCacheDepth(t *testing.T) {
	const src = `package main;func Rec(n int)int{if n==0{return 1};return Rec(n-1)+1};func Run(n int)int{return Rec(n)}`
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("cache_depth.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	var body *function
	for _, p := range i.funcs {
		if p.metadata.shortName == "Run" {
			body = p
		}
	}
	if body == nil {
		t.Fatal("missing Run")
	}
	caller := &frame{}
	for _, n := range []int{300, 2, 400} {
		fr := body.allocFrame(caller)
		fr.stack[body.nres] = n
		runBytecodeDispatch(fr)
		if fr.stack[0] != n+1 {
			t.Fatalf("result=%v", fr.stack[0])
		}
		child := fr.extension.child
		if child == nil {
			t.Fatal("missing cached child")
		}
		if child.extension != nil && child.extension.child != nil {
			t.Fatal("retained recursive child chain")
		}
		body.deleteFrame(caller, fr)
	}
}

func TestBytecodeRangeFuncInjectedDefers(t *testing.T) {
	const src = `package main
 var sum int
 func seq(yield func(int)bool){for j:=1;j<=3;j++{if !yield(j){return}}}
 func Run()int{sum=0;for v:=range seq{defer func(x int){sum=sum*10+x}(v)};return 7}
 func Sum()int{return sum}
 func Named()(r int){for v:=range seq{defer func(x int){r+=x}(v)};return 10}`
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|DisableRecover|mode).LoadInterp("injected_defer.go", src)
		if err != nil {
			t.Fatal(err)
		}
		if mode == EnableBytecodeDispatch {
			wrapped := false
			for _, p := range i.funcs {
				for _, d := range p.dispatch {
					if d.execute != nil {
						wrapped = true
						if p.numeric != nil {
							t.Fatal("numeric plan bypasses wrapper")
						}
					}
				}
			}
			if !wrapped {
				t.Fatal("test did not exercise injected wrapper")
			}
		}
		for j := 0; j < 3; j++ {
			for _, tc := range []struct {
				name string
				want int
			}{{"Run", 7}, {"Sum", 321}, {"Named", 16}} {
				got, err := i.RunFunc(tc.name)
				if err != nil || got != tc.want {
					t.Fatalf("mode %v %s=%v,%v", mode, tc.name, got, err)
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeBoundedBranchCalls(t *testing.T) {
	const src = `package main
 func branch(x int)(int,int){if x<0{return -x,3};if x==0{return 7,4};return x+1,5}
 func loop(n int)int{x:=0;for j:=0;j<n;j++{x+=j};return x}
 func Run(x int)int{a,b:=branch(x);return a+b}
 func Rec(n int)int{if n==0{return 1};return Rec(n-1)+1}`
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("bounded_branch.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, p := range i.funcs {
		if p.metadata.shortName == "branch" && (p.numeric == nil || !p.numeric.leaf) {
			t.Fatal("missing bounded branch plan")
		}
		if p.metadata.shortName == "loop" && p.numeric != nil && p.numeric.leaf {
			t.Fatal("loop must retain frame")
		}
	}
	for _, tc := range []struct{ x, want int }{{-9, 12}, {0, 11}, {10, 16}} {
		got, err := i.RunFunc("Run", tc.x)
		if err != nil || got != tc.want {
			t.Fatalf("run=%v,%v", got, err)
		}
	}
	for j := 0; j < 10; j++ {
		got, err := i.RunFunc("Rec", 30)
		if err != nil || got != 31 {
			t.Fatalf("rec=%v,%v", got, err)
		}
	}
}

func TestBytecodeBranchLeafEdges(t *testing.T) {
	const src = `package main
 type B bool
 func Phi(x int)int{if x<0{x=-x};return x}
 func Constant(x int)int{if true{return x+1};return 0}
 func Nested(a,b B)int{if a{if b{return 1}};return 2}
 func Float(x float64)int{if x<0{return 1};if x==x{return 2};return 3}
 func Leaf(x int)int{return x+1}
 func Calls(x int)int{return Leaf(x)+2}
 func Run(x int)int{return Phi(x)+Calls(x)+Constant(x)}`
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("branch_edges.go", src)
		if err != nil {
			t.Fatal(err)
		}
		if mode == EnableBytecodeDispatch {
			for _, p := range i.funcs {
				switch p.metadata.shortName {
				case "Phi", "Calls":
					if p.numeric == nil || p.numeric.leaf {
						t.Fatalf("%s must use full frame", p.metadata.shortName)
					}
				case "Constant", "Nested", "Float":
					if p.numeric == nil || !p.numeric.leaf {
						t.Fatalf("%s missing leaf plan", p.metadata.shortName)
					}
				}
			}
		}
		for _, tc := range []struct {
			name string
			args []Value
			want int
		}{{"Run", []Value{-5}, -1}, {"Nested", []Value{true, true}, 1}, {"Nested", []Value{true, false}, 2}, {"Nested", []Value{false, true}, 2}, {"Float", []Value{math.NaN()}, 3}, {"Float", []Value{math.Inf(-1)}, 1}, {"Float", []Value{0.0}, 2}, {"Constant", []Value{7}, 8}} {
			got, err := i.RunFunc(tc.name, tc.args...)
			if err != nil || got != tc.want {
				t.Fatalf("%s=%v,%v want %d", tc.name, got, err, tc.want)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeFramePoolUnique(t *testing.T) {
	const src = `package main;func Rec(n int)int{if n==0{return 1};return Rec(n-1)+1};func Run(n int)int{return Rec(n)}`
	ctx := NewContext(DisableMemo | EnableBytecodeDispatch)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("pool_unique.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, n := range []int{100, 2, 150, 3} {
		got, err := i.RunFunc("Run", n)
		if err != nil || got != n+1 {
			t.Fatal(got, err)
		}
	}
	var body *function
	for _, p := range i.funcs {
		if p.metadata.shortName == "Rec" {
			body = p
		}
	}
	seen := make(map[*frame]bool)
	var held []*frame
	for j := 0; j < 160; j++ {
		fr := body.pool.Get().(*frame)
		if seen[fr] {
			t.Fatal("duplicate pooled frame")
		}
		seen[fr] = true
		held = append(held, fr)
		if fr.caller != nil || fr.callee != nil || fr._defer != nil || fr._panic != nil {
			t.Fatal("pooled frame retained active state")
		}
		if fr.extension != nil && fr.extension.child != nil {
			t.Fatal("recursive pool frame retained descendant")
		}
	}
	for _, fr := range held {
		body.pool.Put(fr)
	}
	// Root frames returned through the host path may retain one idle child.
	for _, p := range i.funcs {
		if p.metadata.shortName != "Run" {
			continue
		}
		fr := p.pool.Get().(*frame)
		if fr.extension != nil {
			child := fr.extension.child
			if child != nil && child.extension != nil && child.extension.child != nil {
				t.Fatal("host pool frame retained deep chain")
			}
		}
		p.pool.Put(fr)
	}
}

func TestBytecodeLengthNamedAndNil(t *testing.T) {
	const src = `package main
 type S []int;type T string;type M map[int]int;type C chan int
 func Run(s S,t T,m M,c C)int{return len(s)+cap(s)+len(t)+len(m)+len(c)+cap(c)}`
	var want Value
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("length_named.go", src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run", []int(nil), "abc", map[int]int(nil), (chan int)(nil))
		if err != nil || got != 3 {
			t.Fatal(got, err)
		}
		ch := make(chan int, 4)
		ch <- 1
		got, err = i.RunFunc("Run", make([]int, 2, 5), "abc", map[int]int{1: 2}, ch)
		if err != nil {
			t.Fatal(err)
		}
		if mode == 0 {
			want = got
		} else if got != want {
			t.Fatalf("got %v want %v", got, want)
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeRecursiveReturnOperands(t *testing.T) {
	const src = `package main
 func Pair(n int)(int,int){if n==0{return 2,3};a,b:=Pair(n-1);if n%2==0{return b,a+b};return a+b,a}
 func Wide(n int,x complex128)complex128{if n==0{return x};return Wide(n-1,x*(1+1i))+1}
 func Fibonacci(n int)int{if n<2{return n};return Fibonacci(n-1)+Fibonacci(n-2)}
 func Run(n int)int{a,b:=Pair(n);return a*100+b}`
	var wants []Value
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("recursive_operands.go", src)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name string
			args []Value
		}{{"Run", []Value{0}}, {"Run", []Value{7}}, {"Run", []Value{8}}, {"Wide", []Value{5, complex128(2 - 3i)}}, {"Fibonacci", []Value{12}}}
		for j, tc := range cases {
			for repeat := 0; repeat < 5; repeat++ {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil {
					t.Fatal(err)
				}
				if mode == EnableInstructionExecution {
					if repeat == 0 {
						wants = append(wants, got)
					}
				} else if !reflect.DeepEqual(got, wants[j]) {
					t.Fatalf("%s=%v want %v", tc.name, got, wants[j])
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestNumericRejectedCallLayout(t *testing.T) {
	const src = `package main;func pair(x int)(int,string){return x+1,"ok"};func Run(x int)int{a,s:=pair(x);return a+len(s)}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("rejected_call.go", src)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for j := 0; j < 5; j++ {
		got, err := i.RunFunc("Run", 40)
		if err != nil || got != 43 {
			t.Fatal(got, err)
		}
	}
	found := false
	for _, p := range i.funcs {
		if p.metadata.shortName != "Run" || p.numeric == nil {
			continue
		}
		for _, n := range p.numeric.code {
			if n.call != nil && n.call.body.metadata.shortName == "pair" {
				found = true
				if n.call.layout.Load() != rejectedNumericCallLayout {
					t.Fatal("missing rejected layout cache")
				}
			}
		}
	}
	if !found {
		t.Fatal("missing numeric call site")
	}
}

func TestBytecodeBuiltinCoverage(t *testing.T) {
	const src = `package main
 import "unsafe"
 func Builtins()int{
	a:=[]int{1,2};a=append(a);a=append(a,3,4);b:=make([]int,4);n:=copy(b,a)
	text:=append([]byte("a"),"bc"...);n+=copy(text,"xy")
	m:=map[int]int{1:2,3:4};delete(m,1);n+=len(m);clear(m);clear(b);n+=b[0]+len(m)
	c:=make(chan int,2);c<-5;n+=len(c)+cap(c);close(c);n+=<-c
	var v interface{}="value";print("p",1);println("q",v)
	x:=float32(2);y:=float64(3);z:=complex(x,x+1);w:=complex(y,y+1)
	n+=int(real(z)+imag(z))+int(real(w)+imag(w))
	n+=max(1,4,2)+min(3,1,2)+int(max(uint(2),uint(5)))+int(min(uint(2),uint(5)))
	n+=int(max(x,float32(4)))+int(min(y,float64(2)))+len(max("a","bb"))+len(min("a","bb"))
	return n+len(text)
 }
 func Unsafe()int{
	a:=[]byte{7,8,9};p:=unsafe.SliceData(a);s:=unsafe.Slice(p,3);t:=unsafe.String(p,3)
	q:=(*byte)(unsafe.Add(unsafe.Pointer(p),1));r:=unsafe.StringData(t)
	empty:=unsafe.Slice((*int)(nil),0);zero:=unsafe.String((*byte)(nil),0)
	var nils []int;z:=unsafe.SliceData(nils);spare:=make([]int,0);e:=unsafe.SliceData(spare)
	n:=int(s[2])+int(*q)+int(*r)+len(empty)+len(zero);if z==nil{n++};if e!=nil{n++};return n
 }
 func BadSlice()(r int){defer func(){if recover()!=nil{r=42}}();return len(unsafe.Slice((*int)(nil),1))}
 func BadString()(r int){defer func(){if recover()!=nil{r=43}}();return len(unsafe.String((*byte)(nil),1))}`
	wants := []Value{51, 26, 42, 43}
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		var buf bytes.Buffer
		ctx.SetPrintOutput(&buf)
		i, err := ctx.LoadInterp("builtin_coverage.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for j, name := range []string{"Builtins", "Unsafe", "BadSlice", "BadString"} {
			got, err := i.RunFunc(name)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, wants[j]) {
				t.Fatalf("%s=%v want %v", name, got, wants[j])
			}
		}
		if !strings.HasPrefix(buf.String(), "p1q (") || !strings.HasSuffix(buf.String(), ")\n") {
			t.Fatalf("unexpected print output %q", buf.String())
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeObjectConversionsCoverage(t *testing.T) {
	const src = `package main
 import "unsafe"
 type S []int;type M map[int]int;type C chan int;type F func(int)int;type A [2]int;type R struct{X int};type P *int
 func Run()int{
	s:=S([]int{2,3});m:=M(map[int]int{1:4});c:=C(make(chan int,1));c<-5
	f:=F(func(x int)int{return x+1});a:=A([2]int{6,7});r:=R(struct{X int}{8})
	x:=9;p:=P(&x);u:=unsafe.Pointer(p);q:=(*int)(u)
	text:=string([]byte{'a','b'});runes:=[]rune(text);var empty S
	return s[0]+m[1]+<-c+f(a[0])+r.X+*q+len(runes)+len(empty)
 }`
	var want Value = 37
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("object_conversions.go", src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v want %v", got, want)
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeObjectInvokeCoverage(t *testing.T) {
	const src = `package main
 type I interface{Text(string)(string,int)};type T struct{Prefix string}
 func(t T)Text(s string)(string,int){return t.Prefix+s,len(s)}
 func Run()string{var i I=T{"p"};s,n:=i.Text("abc");if n!=3{panic(n)};return s}
 func Async()string{ch:=make(chan string,1);var i I=T{"g"};go func(){s,_:=i.Text("o");ch<-s}();return <-ch}`
	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("object_invoke.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ name, want string }{{"Run", "pabc"}, {"Async", "go"}} {
			got, err := i.RunFunc(tc.name)
			if err != nil || got != tc.want {
				t.Fatal(got, err)
			}
		}
		i.UnsafeRelease()
	}
}

func TestDispatchObjectRejectedDescriptions(t *testing.T) {
	for _, d := range []typedInstruction{
		{Op: obj.OpInvalid},
		{Op: obj.OpField, Aux: fieldAux{}}, {Op: obj.OpFieldAddr, Args: []register{0}, Aux: fieldAux{}},
		{Op: obj.OpIndex, Args: []register{0}, Aux: indexAux{}}, {Op: obj.OpIndexAddr, Aux: indexAux{}},
		{Op: obj.OpLookup, Args: []register{0}, Aux: lookupAux{}},
		{Op: obj.OpSlice, Aux: sliceAux{}}, {Op: obj.OpSlice, Args: []register{0}, Aux: sliceAux{Low: true}},
		{Op: obj.OpSlice, RuntimeBound: true, Aux: sliceAux{RuntimeSource: -1}},
		{Op: obj.OpSliceToArrayPointer, Aux: conversionAux{Target: reflect.TypeFor[int]()}},
		{Op: obj.OpRange}, {Op: obj.OpNext}, {Op: obj.OpMapUpdate}, {Op: obj.OpSend}, {Op: obj.OpStore},
	} {
		t.Run(d.Op.String()+fmt.Sprint(d.RuntimeBound), func(t *testing.T) {
			if _, ok := bindDispatchObject(&d); ok {
				t.Fatal("accepted incomplete description")
			}
		})
	}
	for _, d := range []typedInstruction{
		{Op: obj.OpConvert, Aux: conversionAux{}},
		{Op: obj.OpConvert, Args: []register{0}, Aux: conversionAux{Source: reflect.TypeFor[int]()}},
		{Op: obj.OpConvert, RuntimeBound: true, Aux: conversionAux{RuntimeSource: -1, Source: reflect.TypeFor[int](), Target: reflect.TypeFor[int64]()}},
	} {
		if _, ok := bindDispatchConversion(&d); ok {
			t.Fatal("accepted incomplete conversion")
		}
	}
}

func TestBytecodeMinMaxRuntimeTypes(t *testing.T) {
	const src = `package main
 func Signed(a,b int)int{return max(a,b,3)+min(a,b,3)}
 func Unsigned(a,b uint)uint{return max(a,b,3)+min(a,b,3)}
 func Float32(a,b float32)float32{return max(a,b,3)+min(a,b,3)}
 func Float64(a,b float64)float64{return max(a,b,3)+min(a,b,3)}
 func Text(a,b string)string{return max(a,b,"m")+min(a,b,"m")}`
	cases := []struct {
		name string
		args []Value
		want Value
	}{{"Signed", []Value{1, 7}, 8}, {"Unsigned", []Value{uint(1), uint(7)}, uint(8)}, {"Float32", []Value{float32(1), float32(7)}, float32(8)}, {"Float64", []Value{float64(1), float64(7)}, float64(8)}, {"Text", []Value{"a", "z"}, "za"}}
	for _, tc := range append([]struct {
		name string
		args []Value
		want Value
	}(nil), cases...) {
		tc.args = []Value{tc.args[1], tc.args[0]}
		cases = append(cases, tc)
	}

	for _, mode := range []Mode{EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("runtime_minmax.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range cases {
			got, err := i.RunFunc(tc.name, tc.args...)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s=%v,%v want %v", tc.name, got, err, tc.want)
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeMinMaxFloatEdges(t *testing.T) {
	const src = `package main
 func Max(a,b float64)float64{return max(a,b)}
 func Min(a,b float64)float64{return min(a,b)}
 func Max32(a,b float32)float32{return max(a,b)}
 func Min32(a,b float32)float32{return min(a,b)}`
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("float_edges.go", src)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]float64{{7, 1}, {1, 7}, {math.NaN(), 1}, {1, math.NaN()}, {0, math.Copysign(0, -1)}, {math.Copysign(0, -1), 0}} {
			for _, name := range []string{"Max", "Min", "Max32", "Min32"} {
				want := max(pair[0], pair[1])
				if strings.HasPrefix(name, "Min") {
					want = min(pair[0], pair[1])
				}
				args := []Value{pair[0], pair[1]}
				if strings.HasSuffix(name, "32") {
					args = []Value{float32(pair[0]), float32(pair[1])}
				}
				got, err := i.RunFunc(name, args...)
				if err != nil {
					t.Fatal(err)
				}
				v := reflect.ValueOf(got).Convert(reflect.TypeFor[float64]()).Float()
				if math.IsNaN(want) {
					if !math.IsNaN(v) {
						t.Fatalf("%s=%v want NaN", name, v)
					}
				} else if v != want || math.Signbit(v) != math.Signbit(want) {
					t.Fatalf("%s=%v sign=%v want %v sign=%v", name, v, math.Signbit(v), want, math.Signbit(want))
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeDeferredAndObjectEdges(t *testing.T) {
	const src = `package main
 import "unsafe"
 type I interface{Add(int)};type T struct{P *int};func(t T)Add(x int){*t.P+=x}
 func Deferred()(r int){ch:=make(chan int,1);defer func(){if _,ok:=<-ch;ok{panic("not closed")};r+=len(ch)+cap(ch)}();defer close(ch);var i I=T{&r};defer i.Add(3);f:=func(){r+=4};defer f();return 1}
 func Closure()int{s:=make([]int,2,5);f:=func()int{return len(s)+cap(s)};return f()}
 func Read(p *int)int{return *p}
 func Nil()(r int){defer func(){if recover()!=nil{r=41}}();return Read(nil)}
 func ObjectIndex(n int)(r int){defer func(){if recover()!=nil{r=42}}();s:=[]string{"a"};return len(s[n])}
 func NilArray()(r int){defer func(){if recover()!=nil{r=43}}();var p *[2]string;return len(p[0])}
 func Channel(n int)(r int){defer func(){if recover()!=nil{r=44}}();return cap(make(chan string,n))}
 func Array()(r int){defer func(){if recover()!=nil{r=45}}();s:=[]string{"a"};return len((*[2]string)(s)[0])}
 func Send()bool{ch:=make(chan interface{},1);ch<-nil;return <-ch==nil}
 func Slice(n int)(r int){defer func(){if recover()!=nil{r=46}}();x:=1;return len(unsafe.Slice(&x,n))}
 func String(n int)(r int){defer func(){if recover()!=nil{r=47}}();x:=byte(1);return len(unsafe.String(&x,n))}
 func Local(n int)int{var a [3]int;if n==0{return a[1]};a[1]=n;return a[1]+Local(n-1)}`
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		ctx := NewContext(DisableMemo | mode)
		ctx.SetLeastCallForEnablePool(0)
		i, err := ctx.LoadInterp("deferred_edges.go", src)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name string
			args []Value
			want Value
		}{{"Deferred", nil, 9}, {"Closure", nil, 7}, {"Nil", nil, 41}, {"ObjectIndex", []Value{-1}, 42}, {"ObjectIndex", []Value{1}, 42}, {"NilArray", nil, 43}, {"Channel", []Value{-1}, 44}, {"Array", nil, 45}, {"Send", nil, true}, {"Slice", []Value{-1}, 46}, {"String", []Value{-1}, 47}, {"Local", []Value{8}, 36}}
		for repeat := 0; repeat < 3; repeat++ {
			for _, tc := range cases {
				got, err := i.RunFunc(tc.name, tc.args...)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("mode=%v %s=%v,%v want %v", mode, tc.name, got, err, tc.want)
				}
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeConversionDynamicTypes(t *testing.T) {
	const src = `package main
 import "fmt"
 import "unsafe"
 type S []int;type M map[int]int;type C chan int;type F func(int)int;type A [2]int;type R struct{X int};type P *int
 func Run()string{x:=3;s:=S([]int{1});m:=M(map[int]int{});c:=C(make(chan int));f:=F(func(x int)int{return x});a:=A([2]int{2,3});r:=R(struct{X int}{4});p:=P(&x);q:=(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(p))));return fmt.Sprintf("%T %T %T %T %T %T %T %d",s,m,c,f,a,r,p,*q)}`
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("conversion_types.go", src)
		if err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil || got != "main.S main.M main.C main.F main.A main.R main.P 3" {
			t.Fatal(got, err)
		}
		i.UnsafeRelease()
	}
}

func TestDispatchGoContextPanic(t *testing.T) {
	interp := &Interp{}
	state := &interpRun{panics: make(chan PanicError, 1)}
	interp.run.Store(state)
	root := &frame{pfn: &function{Interp: interp}, block: -1}
	atomic.StoreInt32(&interp.goroutines, 1)
	interp.runGo(state, root, func() { panic("dispatch goroutine panic") })
	select {
	case err := <-state.panics:
		if err.Value != "dispatch goroutine panic" {
			t.Fatalf("panic=%v", err.Value)
		}
	default:
		t.Fatal("missing goroutine panic")
	}
	if atomic.LoadInt32(&interp.goroutines) != 0 {
		t.Fatal("goroutine count not released")
	}
}

func TestBytecodeNilMemoryDiagnostic(t *testing.T) {
	const src = "package main\nfunc Read(p *int)int{return *p}\nfunc Run()int{return Read(nil)}"
	for _, mode := range []Mode{0, EnableInstructionExecution, EnableBytecodeDispatch} {
		i, err := NewContext(DisableMemo|mode).LoadInterp("nil_memory_diagnostic.go", src)
		if err != nil {
			t.Fatal(err)
		}
		_, err = i.RunFunc("Run")
		if err == nil || !strings.Contains(err.Error(), "invalid memory address or nil pointer dereference") {
			t.Fatalf("mode=%v err=%v", mode, err)
		}
		if mode == EnableBytecodeDispatch {
			found := false
			for _, p := range i.funcs {
				if p.metadata.shortName == "Read" && p.numeric != nil {
					for _, n := range p.numeric.code {
						if n.memory != nil {
							found = true
						}
					}
				}
			}
			if !found {
				t.Fatal("missing raw memory path")
			}
		}
		i.UnsafeRelease()
	}
}

func TestBytecodeMemoPlugin(t *testing.T) {
	old := memoPlugin
	t.Cleanup(func() { RegisterMemoPlugin(old) })
	installs := 0
	steps := 0
	RegisterMemoPlugin(func(installer MemoInstaller, fn *ssa.Function) {
		if fn.Name() != "fib" {
			return
		}
		installs++
		p := installer.(*compileFunction).fn
		for pc := range p.Instrs {
			original := p.Instrs[pc]
			p.Instrs[pc] = func(fr *frame) { steps++; original(fr) }
		}
		installer.InstallScalarMemo()
	})
	const src = `package main;func fib(n int)int{if n<2{return n};return fib(n-1)+fib(n-2)};func Run(n int)int{return fib(n)}`
	for _, pool := range []int{0, 100000} {
		for _, mode := range []Mode{EnableBytecodeDispatch | DisableMemo, EnableBytecodeDispatch, EnableBytecodeDispatch | EnableInstructionExecution, EnableInstructionExecution} {
			before := installs
			ctx := NewContext(mode)
			ctx.SetLeastCallForEnablePool(pool)
			_, i, err := loadTestSource(ctx, "bytecode_memo.go", src)
			if err != nil {
				t.Fatal(err)
			}
			enabled := mode&EnableBytecodeDispatch != 0 && mode&DisableMemo == 0
			if (installs > before) != enabled {
				t.Fatalf("mode=%v installs=%d", mode, installs-before)
			}
			body := testMainFunc(i, "fib")
			if enabled && (body.memoFlags == 0 || body.numeric != nil) {
				t.Fatal("memo wrapper not preserved")
			}
			for repeat := 0; repeat < 3; repeat++ {
				steps = 0
				got, err := i.RunFunc("Run", 20)
				if err != nil || got != 6765 {
					t.Fatal(got, err)
				}
				if enabled {
					if steps == 0 || steps > 1500 {
						t.Fatalf("memo instruction count=%d", steps)
					}
				}
			}
			i.UnsafeRelease()
		}
	}
}

func TestBytecodeMemoEntryLeaf(t *testing.T) {
	old := memoPlugin
	t.Cleanup(func() { RegisterMemoPlugin(old) })
	RegisterMemoPlugin(func(installer MemoInstaller, fn *ssa.Function) {
		if fn.Name() == "fib" {
			installer.InstallScalarMemo()
		}
	})
	const src = `package main
func inc(n int)int{return n+1}
func fib(n int)int{m:=inc(n);if n<2{return n};return fib(m-2)+fib(m-3)}
func Run(n int)int{return fib(n)}`
	for _, pool := range []int{0, 100000} {
		ctx := NewContext(EnableBytecodeDispatch)
		ctx.SetLeastCallForEnablePool(pool)
		_, i, err := loadTestSource(ctx, "memo_entry_leaf.go", src)
		if err != nil {
			t.Fatal(err)
		}
		body := testMainFunc(i, "fib")
		if body.Code[0].Op != obj.OpCall || body.dispatch[0].execute == nil || body.memoFlags == 0 {
			t.Fatal("memo entry call wrapper was replaced")
		}
		if _, ok := inlineDispatchLeaf(body, &body.Code[0]); !ok {
			t.Fatal("entry callee must be inlineable")
		}
		for j := 0; j < 3; j++ {
			got, err := i.RunFunc("Run", 10)
			if err != nil || got != 55 {
				t.Fatal(got, err)
			}
		}
		// A recursive child must replay the parent's seeded cache before its first call.
		parent := &frame{pfn: body, extension: &frameExtension{memo: &interpreterMemo{values: map[uint64][]value{10: {12345}}}}}
		child := body.allocFrame(parent)
		child.stack[body.nres] = 10
		runBytecodeDispatch(child)
		if child.ipc != -1 || child.stack[0] != 12345 {
			t.Fatalf("cache miss: pc=%d result=%v", child.ipc, child.stack[0])
		}
		body.deleteFrame(parent, child)
		i.UnsafeRelease()
	}
}

func TestBytecodeMemoLinearRecursion(t *testing.T) {
	old := memoPlugin
	t.Cleanup(func() { RegisterMemoPlugin(old) })
	RegisterMemoPlugin(func(installer MemoInstaller, fn *ssa.Function) {
		if fn.Name() == "sum" {
			installer.InstallScalarMemo()
		}
	})
	const src = `package main;func sum(n int)int{if n==0{return 0};return n+sum(n-1)};func Run(n int)int{return sum(n)}`
	for _, mode := range []Mode{0, EnableBytecodeDispatch, EnableBytecodeDispatch | DisableMemo} {
		_, i, err := loadTestSource(NewContext(mode), "linear_memo.go", src)
		if err != nil {
			t.Fatal(err)
		}
		body := testMainFunc(i, "sum")
		if mode == 0 {
			if body.memoFlags == 0 {
				t.Fatal("stack eligibility changed")
			}
		} else if body.memoFlags != 0 || body.numeric == nil {
			t.Fatal("linear dispatch lost numeric path")
		}
		got, err := i.RunFunc("Run", 200)
		if err != nil || got != 20100 {
			t.Fatal(got, err)
		}
		i.UnsafeRelease()
	}
}

func TestInstructionDescriptionSourceWithoutRuntimeBinding(t *testing.T) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("source.go", `package main; func Run() int { return 42 }`)
	if err != nil {
		t.Fatal(err)
	}
	fn := pkg.Func("Run")
	instr := fn.Blocks[0].Instrs[0]
	d := describeInstruction(&compileFunction{Fn: fn}, instr, nil, nil)
	if d.Source.Function != fn.String() {
		t.Fatalf("instruction source function = %q; want %q", d.Source.Function, fn.String())
	}
}

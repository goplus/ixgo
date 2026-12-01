//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/json"
	"go/constant"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"
)

func bytecodeAuxRoundTrip(t *testing.T, in instructionAux) instructionAux {
	t.Helper()
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("aux.go", "package main")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	e := &bytecodeEncoder{interp: i, types: newBytecodeTypeEncoder()}
	wire := e.aux(in)
	if e.err != nil {
		t.Fatal(e.err)
	}
	b, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	var restored bytecodeAux
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	td, err := newBytecodeTypeDecoder(e.types.table())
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
		fieldAux{Cached: true, ReceiverCache: 7, Index: 2, Offset: 16, RuntimeSource: -1},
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
	if d.aux(bytecodeAux{Kind: "unknown"}) != nil || d.err == nil {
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
	e = &bytecodeEncoder{types: newBytecodeTypeEncoder()}
	e.aux(instructionDebugRefAux{Object: types.NewTypeName(0, nil, "T", types.Typ[types.Int])})
	if e.err == nil {
		t.Fatal("unsupported debug object accepted")
	}
	for _, input := range []bytecodeAux{
		{Kind: "instructionDebugRefAux", Expr: "("},
		{Kind: "instructionDebugRefAux", Object: bytecodeDebugObject{Kind: "unsupported"}},
	} {
		td, err := newBytecodeTypeDecoder(bytecodeTypeTable{})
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
	e := &bytecodeEncoder{types: newBytecodeTypeEncoder(), functions: map[*function]uint32{body: 1}}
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

//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
)

// bytecodeAux contains only data; Kind selects the fields used by an instruction.
// Slices deliberately have no omitempty tags: nil and empty are distinct.
type bytecodeAux struct {
	Kind            string
	Op              token.Token
	Type            bytecodeTypeID
	RightType       bytecodeTypeID
	Source          bytecodeTypeID
	Target          bytecodeTypeID
	Key             bytecodeTypeID
	Element         bytecodeTypeID
	Field           bytecodeTypeID
	Chan            bytecodeTypeID
	Address         bytecodeTypeID
	Map             bytecodeTypeID
	Signature       bytecodeTypeID
	GoType          bytecodeTypeID
	Constant        [2]bool
	Values          [2]bytecodeValue
	CommaOk         bool
	Global          bool
	Cached          bool
	Condition       bool
	BasicBool       bool
	IsString        bool
	Low             bool
	High            bool
	Max             bool
	MakeSliceCheck  bool
	Heap            bool
	Blocking        bool
	IsAddr          bool
	Preds           []int32
	Results         int
	Index           int
	Targets         [2]int32
	JumpTarget      int32
	Registers       []register
	RuntimeResults  []register
	Edges           [][]register
	RuntimeEdges    [][]register
	ReceiverCache   register
	RuntimeSource   register
	RuntimeKey      register
	RuntimeIndex    register
	RuntimeLow      register
	RuntimeHigh     register
	RuntimeMax      register
	RuntimeChan     register
	RuntimeValue    register
	RuntimeAddress  register
	Offset          uintptr
	States          []bytecodeSelectState
	Body            uint32
	Call            bytecodeCallAux
	Symbol          string
	Method          string
	Error           string
	InterfaceArgs   []bool
	BuiltinConstant uintptr
	BuiltinRuntime  builtinRuntimeRegisters
	Pos             token.Pos
	Object          bytecodeDebugObject
	Expr            string
}

type bytecodeSelectState struct {
	Chan, Send bytecodeTypeID
	Dir        reflect.SelectDir
}

type bytecodeCallAux struct {
	DeferStack     register
	Kind           callKind
	Signature      bytecodeTypeID
	Target         register
	Arguments      []register
	Name           string
	ExtractResults []register
	Runtime        callRuntimeRegisters
}

// bytecodeDebugObject preserves the basic declaration identity used by callbacks.
type bytecodeDebugObject struct {
	Kind, Name, PackagePath, PackageName, Constant string
	Pos                                            token.Pos
	Type                                           bytecodeTypeID
}

func bytecodeAuxClone[T any](in []T) []T {
	if in == nil {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}

func bytecodeAuxEdges(in [][]register) [][]register {
	if in == nil {
		return nil
	}
	out := make([][]register, len(in))
	for i := range in {
		out[i] = bytecodeAuxClone(in[i])
	}
	return out
}

func (e *bytecodeEncoder) auxBody(body *function) uint32 {
	if body == nil {
		return 0
	}
	id, ok := e.functions[body]
	if !ok || id == 0 {
		if e.err == nil {
			e.err = fmt.Errorf("bytecode: auxiliary function is not indexed")
		}
	}
	return id
}

func (e *bytecodeEncoder) auxCall(in callAux) bytecodeCallAux {
	return bytecodeCallAux{
		DeferStack: in.DeferStack, Kind: in.Kind, Signature: e.reflectType(in.Signature),
		Target: in.Target, Arguments: bytecodeAuxClone(in.Arguments), Name: in.Name,
		ExtractResults: bytecodeAuxClone(in.ExtractResults),
		Runtime: callRuntimeRegisters{DeferStack: in.runtime.DeferStack, Target: in.runtime.Target,
			Arguments: bytecodeAuxClone(in.runtime.Arguments), ExtractResults: bytecodeAuxClone(in.runtime.ExtractResults)},
	}
}

func (d *bytecodeDecoder) auxCall(in bytecodeCallAux) callAux {
	return callAux{
		callSiteAux: callSiteAux{DeferStack: in.DeferStack, Kind: in.Kind, Signature: d.reflectType(in.Signature),
			Target: in.Target, Arguments: bytecodeAuxClone(in.Arguments), Name: in.Name},
		ExtractResults: bytecodeAuxClone(in.ExtractResults),
		runtime: callRuntimeRegisters{DeferStack: in.Runtime.DeferStack, Target: in.Runtime.Target,
			Arguments: bytecodeAuxClone(in.Runtime.Arguments), ExtractResults: bytecodeAuxClone(in.Runtime.ExtractResults)},
	}
}

func (e *bytecodeEncoder) aux(in instructionAux) bytecodeAux {
	switch a := in.(type) {
	case nil:
		return bytecodeAux{}
	case binaryOpAux:
		return bytecodeAux{Kind: "binaryOpAux", Type: e.reflectType(a.Type), RightType: e.reflectType(a.RightType), Op: a.Op, Constant: a.Constant, Values: [2]bytecodeValue{e.value(a.Values[0]), e.value(a.Values[1])}}
	case unaryOpAux:
		return bytecodeAux{Kind: "unaryOpAux", Type: e.reflectType(a.Type), Op: a.Op, CommaOk: a.CommaOk, Global: a.Global, Constant: [2]bool{a.Constant}, Values: [2]bytecodeValue{e.value(a.Value)}}
	case phiAux:
		return bytecodeAux{Kind: "phiAux", Preds: bytecodeAuxClone(a.Preds), Registers: bytecodeAuxClone(a.Results), RuntimeResults: bytecodeAuxClone(a.RuntimeResults), Edges: bytecodeAuxEdges(a.Edges), RuntimeEdges: bytecodeAuxEdges(a.RuntimeEdges)}
	case jumpAux:
		return bytecodeAux{Kind: "jumpAux", JumpTarget: a.Target}
	case ifAux:
		return bytecodeAux{Kind: "ifAux", Targets: a.Targets, Condition: a.Condition, BasicBool: a.BasicBool, Constant: [2]bool{a.Constant}}
	case returnAux:
		return bytecodeAux{Kind: "returnAux", Results: a.Results, RuntimeResults: bytecodeAuxClone(a.RuntimeResults)}
	case extractAux:
		return bytecodeAux{Kind: "extractAux", Index: a.Index}
	case nextAux:
		return bytecodeAux{Kind: "nextAux", IsString: a.IsString}
	case fieldAux:
		return bytecodeAux{Kind: "fieldAux", Source: e.reflectType(a.Source), Field: e.reflectType(a.Field), Cached: a.Cached, ReceiverCache: a.ReceiverCache, Index: a.Index, Offset: a.Offset, RuntimeSource: a.RuntimeSource}
	case lookupAux:
		return bytecodeAux{Kind: "lookupAux", Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element), CommaOk: a.CommaOk, RuntimeSource: a.RuntimeSource, RuntimeKey: a.RuntimeKey}
	case indexAux:
		return bytecodeAux{Kind: "indexAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: a.RuntimeSource, RuntimeIndex: a.RuntimeIndex}
	case sliceAux:
		return bytecodeAux{Kind: "sliceAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), Low: a.Low, High: a.High, Max: a.Max, MakeSliceCheck: a.MakeSliceCheck, RuntimeSource: a.RuntimeSource, RuntimeLow: a.RuntimeLow, RuntimeHigh: a.RuntimeHigh, RuntimeMax: a.RuntimeMax}
	case rangeAux:
		return bytecodeAux{Kind: "rangeAux", Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element)}
	case typeAssertAux:
		return bytecodeAux{Kind: "typeAssertAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), CommaOk: a.CommaOk, RuntimeSource: a.RuntimeSource, GoType: e.types.add(a.AssertedType)}
	case conversionAux:
		return bytecodeAux{Kind: "conversionAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: a.RuntimeSource}
	case creationAux:
		return bytecodeAux{Kind: "creationAux", Target: e.reflectType(a.Target), Heap: a.Heap}
	case sendAux:
		return bytecodeAux{Kind: "sendAux", Chan: e.reflectType(a.Chan), Type: e.reflectType(a.Value), RuntimeChan: a.RuntimeChan, RuntimeValue: a.RuntimeValue}
	case storeAux:
		return bytecodeAux{Kind: "storeAux", Address: e.reflectType(a.Address), Type: e.reflectType(a.Value), RuntimeAddress: a.RuntimeAddress, RuntimeValue: a.RuntimeValue}
	case mapUpdateAux:
		return bytecodeAux{Kind: "mapUpdateAux", Map: e.reflectType(a.Map), Key: e.reflectType(a.Key), Type: e.reflectType(a.Value)}
	case panicAux:
		return bytecodeAux{Kind: "panicAux", Type: e.reflectType(a.Value), RuntimeValue: a.RuntimeValue}
	case closureAux:
		return bytecodeAux{Kind: "closureAux", Signature: e.reflectType(a.Signature), Body: e.auxBody(a.Body), Registers: bytecodeAuxClone(a.Bindings)}
	case callSiteAux:
		return bytecodeAux{Kind: "callSiteAux", Call: e.auxCall(callAux{callSiteAux: a})}
	case callAux:
		return bytecodeAux{Kind: "callAux", Call: e.auxCall(a)}
	case directCallAux:
		return bytecodeAux{Kind: "directCallAux", Call: e.auxCall(a.callAux), Symbol: e.auxAdapter(a.Adapter)}
	case externalCallAux:
		return bytecodeAux{Kind: "externalCallAux", Call: e.auxCall(a.callAux), Symbol: e.externalFunction(a.External)}
	case dynamicCallAux:
		return bytecodeAux{Kind: "dynamicCallAux", Call: e.auxCall(a.callAux)}
	case closureCallAux:
		return bytecodeAux{Kind: "closureCallAux", Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body), Registers: bytecodeAuxClone(a.Bindings)}
	case invokeCallAux:
		return bytecodeAux{Kind: "invokeCallAux", Call: e.auxCall(a.callAux), Method: a.Method}
	case builtinCallAux:
		return bytecodeAux{Kind: "builtinCallAux", Call: e.auxCall(a.callAux), InterfaceArgs: bytecodeAuxClone(a.InterfaceArgs), BuiltinConstant: a.Constant, Error: a.Error, BuiltinRuntime: builtinRuntimeRegisters{Arguments: bytecodeAuxClone(a.Runtime.Arguments), Result: a.Runtime.Result, Bound: a.Runtime.Bound}}
	case bodyCallAux:
		return bytecodeAux{Kind: "bodyCallAux", Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body)}
	case selectAux:
		out := bytecodeAux{Kind: "selectAux", Blocking: a.Blocking}
		if a.States != nil {
			out.States = make([]bytecodeSelectState, len(a.States))
			for i, s := range a.States {
				out.States[i] = bytecodeSelectState{e.reflectType(s.Chan), e.reflectType(s.Send), s.Dir}
			}
		}
		return out
	case instructionDebugRefAux:
		return e.auxDebug(a)
	default:
		if e.err == nil {
			e.err = fmt.Errorf("bytecode: unsupported instruction auxiliary %T", in)
		}
		return bytecodeAux{}
	}
}

func (d *bytecodeDecoder) aux(in bytecodeAux) instructionAux {
	switch in.Kind {
	case "":
		return nil
	case "binaryOpAux":
		return binaryOpAux{Type: d.reflectType(in.Type), RightType: d.reflectType(in.RightType), Op: in.Op, Constant: in.Constant, Values: [2]value{d.value(in.Values[0]), d.value(in.Values[1])}}
	case "unaryOpAux":
		return unaryOpAux{Type: d.reflectType(in.Type), Op: in.Op, CommaOk: in.CommaOk, Global: in.Global, Constant: in.Constant[0], Value: d.value(in.Values[0])}
	case "phiAux":
		return phiAux{Preds: bytecodeAuxClone(in.Preds), Results: bytecodeAuxClone(in.Registers), RuntimeResults: bytecodeAuxClone(in.RuntimeResults), Edges: bytecodeAuxEdges(in.Edges), RuntimeEdges: bytecodeAuxEdges(in.RuntimeEdges)}
	case "jumpAux":
		return jumpAux{Target: in.JumpTarget}
	case "ifAux":
		return ifAux{Targets: in.Targets, Condition: in.Condition, BasicBool: in.BasicBool, Constant: in.Constant[0]}
	case "returnAux":
		return returnAux{Results: in.Results, RuntimeResults: bytecodeAuxClone(in.RuntimeResults)}
	case "extractAux":
		return extractAux{Index: in.Index}
	case "nextAux":
		return nextAux{IsString: in.IsString}
	case "fieldAux":
		return fieldAux{Source: d.reflectType(in.Source), Field: d.reflectType(in.Field), Cached: in.Cached, ReceiverCache: in.ReceiverCache, Index: in.Index, Offset: in.Offset, RuntimeSource: in.RuntimeSource}
	case "lookupAux":
		return lookupAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element), CommaOk: in.CommaOk, RuntimeSource: in.RuntimeSource, RuntimeKey: in.RuntimeKey}
	case "indexAux":
		return indexAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: in.RuntimeSource, RuntimeIndex: in.RuntimeIndex}
	case "sliceAux":
		return sliceAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), Low: in.Low, High: in.High, Max: in.Max, MakeSliceCheck: in.MakeSliceCheck, RuntimeSource: in.RuntimeSource, RuntimeLow: in.RuntimeLow, RuntimeHigh: in.RuntimeHigh, RuntimeMax: in.RuntimeMax}
	case "rangeAux":
		return rangeAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element)}
	case "typeAssertAux":
		return typeAssertAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), CommaOk: in.CommaOk, RuntimeSource: in.RuntimeSource, AssertedType: d.auxType(in.GoType)}
	case "conversionAux":
		return conversionAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: in.RuntimeSource}
	case "creationAux":
		return creationAux{Target: d.reflectType(in.Target), Heap: in.Heap}
	case "sendAux":
		return sendAux{Chan: d.reflectType(in.Chan), Value: d.reflectType(in.Type), RuntimeChan: in.RuntimeChan, RuntimeValue: in.RuntimeValue}
	case "storeAux":
		return storeAux{Address: d.reflectType(in.Address), Value: d.reflectType(in.Type), RuntimeAddress: in.RuntimeAddress, RuntimeValue: in.RuntimeValue}
	case "mapUpdateAux":
		return mapUpdateAux{Map: d.reflectType(in.Map), Key: d.reflectType(in.Key), Value: d.reflectType(in.Type)}
	case "panicAux":
		return panicAux{Value: d.reflectType(in.Type), RuntimeValue: in.RuntimeValue}
	case "closureAux":
		return closureAux{Signature: d.reflectType(in.Signature), Body: d.auxBody(in.Body), Bindings: bytecodeAuxClone(in.Registers)}
	case "callSiteAux":
		return d.auxCall(in.Call).callSiteAux
	case "callAux":
		return d.auxCall(in.Call)
	case "directCallAux":
		return directCallAux{callAux: d.auxCall(in.Call), Adapter: d.auxAdapter(in.Symbol)}
	case "externalCallAux":
		return externalCallAux{callAux: d.auxCall(in.Call), External: d.externalFunction(in.Symbol)}
	case "dynamicCallAux":
		return dynamicCallAux{callAux: d.auxCall(in.Call)}
	case "closureCallAux":
		return closureCallAux{callAux: d.auxCall(in.Call), Body: d.auxBody(in.Body), Bindings: bytecodeAuxClone(in.Registers)}
	case "invokeCallAux":
		return invokeCallAux{callAux: d.auxCall(in.Call), Method: in.Method}
	case "builtinCallAux":
		return builtinCallAux{callAux: d.auxCall(in.Call), InterfaceArgs: bytecodeAuxClone(in.InterfaceArgs), Constant: in.BuiltinConstant, Error: in.Error, Runtime: builtinRuntimeRegisters{Arguments: bytecodeAuxClone(in.BuiltinRuntime.Arguments), Result: in.BuiltinRuntime.Result, Bound: in.BuiltinRuntime.Bound}}
	case "bodyCallAux":
		return bodyCallAux{callAux: d.auxCall(in.Call), Body: d.auxBody(in.Body)}
	case "selectAux":
		out := selectAux{Blocking: in.Blocking}
		if in.States != nil {
			out.States = make([]selectStateAux, len(in.States))
			for i, s := range in.States {
				out.States[i] = selectStateAux{d.reflectType(s.Chan), d.reflectType(s.Send), s.Dir}
			}
		}
		return out
	case "instructionDebugRefAux":
		return d.auxDebug(in)
	default:
		if d.err == nil {
			d.err = fmt.Errorf("bytecode: unknown instruction auxiliary kind %q", in.Kind)
		}
		return nil
	}
}

func (d *bytecodeDecoder) auxType(id bytecodeTypeID) types.Type {
	typ, err := d.types.typ(id)
	if err != nil && d.err == nil {
		d.err = err
	}
	return typ
}

func (e *bytecodeEncoder) auxDebug(in instructionDebugRefAux) bytecodeAux {
	out := bytecodeAux{Kind: "instructionDebugRefAux", Pos: in.Pos, IsAddr: in.IsAddr}
	if in.Expr != nil {
		var buf bytes.Buffer
		if err := format.Node(&buf, token.NewFileSet(), in.Expr); err != nil {
			if e.err == nil {
				e.err = fmt.Errorf("bytecode: debug expression: %w", err)
			}
		} else {
			out.Expr = buf.String()
		}
	}
	if in.Object != nil {
		obj := in.Object
		out.Object = bytecodeDebugObject{Name: obj.Name(), Pos: obj.Pos(), Type: e.types.add(obj.Type())}
		if pkg := obj.Pkg(); pkg != nil {
			out.Object.PackagePath, out.Object.PackageName = pkg.Path(), pkg.Name()
		}
		switch obj := obj.(type) {
		case *types.Var:
			out.Object.Kind = "var"
		case *types.Const:
			out.Object.Kind = "const"
			if obj.Val().Kind() == constant.Unknown {
				if e.err == nil {
					e.err = fmt.Errorf("bytecode: unsupported unknown debug constant")
				}
			} else {
				out.Object.Constant = obj.Val().ExactString()
			}
		default:
			if e.err == nil {
				e.err = fmt.Errorf("bytecode: unsupported debug object %T", obj)
			}
		}
	}
	return out
}

func (d *bytecodeDecoder) auxDebug(in bytecodeAux) instructionDebugRefAux {
	out := instructionDebugRefAux{Pos: in.Pos, IsAddr: in.IsAddr}
	if in.Expr != "" {
		expr, err := parser.ParseExpr(in.Expr)
		if err != nil && d.err == nil {
			d.err = fmt.Errorf("bytecode: debug expression: %w", err)
		}
		out.Expr = expr
	}
	obj := in.Object
	if obj.Kind == "" {
		return out
	}
	var pkg *types.Package
	if obj.PackagePath != "" {
		pkg = types.NewPackage(obj.PackagePath, obj.PackageName)
	}
	typ := d.auxType(obj.Type)
	switch obj.Kind {
	case "var":
		out.Object = types.NewVar(obj.Pos, pkg, obj.Name, typ)
	case "const":
		expr, err := parser.ParseExpr(obj.Constant)
		val := constant.MakeUnknown()
		if err == nil {
			val = bytecodeAuxConstant(expr)
		}
		if err != nil || val.Kind() == constant.Unknown {
			if d.err == nil {
				d.err = fmt.Errorf("bytecode: invalid debug constant %q", obj.Constant)
			}
		} else {
			out.Object = types.NewConst(obj.Pos, pkg, obj.Name, typ, val)
		}
	default:
		if d.err == nil {
			d.err = fmt.Errorf("bytecode: unknown debug object kind %q", obj.Kind)
		}
	}
	return out
}

// ExactString represents floats as ratios and complex values as sums.
func bytecodeAuxConstant(expr ast.Expr) (out constant.Value) {
	out = constant.MakeUnknown()
	defer func() {
		if recover() != nil {
			out = constant.MakeUnknown()
		}
	}()
	switch x := expr.(type) {
	case *ast.BasicLit:
		return constant.MakeFromLiteral(x.Value, x.Kind, 0)
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return constant.MakeBool(x.Name == "true")
		}
	case *ast.ParenExpr:
		return bytecodeAuxConstant(x.X)
	case *ast.UnaryExpr:
		if x.Op == token.ADD || x.Op == token.SUB {
			return constant.UnaryOp(x.Op, bytecodeAuxConstant(x.X), 0)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			return constant.BinaryOp(bytecodeAuxConstant(x.X), x.Op, bytecodeAuxConstant(x.Y))
		}
	}
	return out
}

func (d *bytecodeDecoder) auxBody(id uint32) *function {
	if id == 0 {
		return nil
	}
	return d.function(id)
}

func (e *bytecodeEncoder) auxAdapter(adapter DirectCallAdapter) string {
	if adapter == nil {
		return ""
	}
	return e.directAdapter(adapter)
}

func (d *bytecodeDecoder) auxAdapter(symbol string) DirectCallAdapter {
	if symbol == "" {
		return nil
	}
	return d.directAdapter(symbol)
}

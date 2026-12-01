//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
)

func bytecodeAuxClone[T any](in []T) []T {
	if in == nil {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}

func bytecodeCloneRegisters(in []obj.Register) []obj.Register {
	if in == nil {
		return nil
	}
	if len(in) == 0 {
		return []obj.Register{}
	}
	return append([]obj.Register(nil), in...)
}
func bytecodeCloneEdges(in [][]obj.Register) [][]obj.Register {
	if in == nil {
		return nil
	}
	if len(in) == 0 {
		return [][]obj.Register{}
	}
	out := make([][]obj.Register, len(in))
	for i, v := range in {
		out[i] = bytecodeCloneRegisters(v)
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

func (e *bytecodeEncoder) auxCall(in callAux) bc.CallAux {
	return bc.CallAux{
		DeferStack: obj.Register(in.DeferStack), Kind: in.Kind, Signature: e.reflectType(in.Signature),
		Target: obj.Register(in.Target), Arguments: bytecodeCloneRegisters(in.Arguments), Name: in.Name,
		ExtractResults: bytecodeCloneRegisters(in.ExtractResults),
		Runtime: bc.CallRegisters{DeferStack: obj.Register(in.runtime.DeferStack), Target: obj.Register(in.runtime.Target),
			Arguments: bytecodeCloneRegisters(in.runtime.Arguments), ExtractResults: bytecodeCloneRegisters(in.runtime.ExtractResults)},
	}
}

func (d *bytecodeDecoder) auxCall(in bc.CallAux) callAux {
	return callAux{
		callSiteAux: callSiteAux{DeferStack: obj.Register(in.DeferStack), Kind: in.Kind, Signature: d.reflectType(in.Signature),
			Target: obj.Register(in.Target), Arguments: d.registersFromWire(in.Arguments), Name: in.Name},
		ExtractResults: d.registersFromWire(in.ExtractResults),
		runtime: callRuntimeRegisters{DeferStack: obj.Register(in.Runtime.DeferStack), Target: obj.Register(in.Runtime.Target),
			Arguments: d.registersFromWire(in.Runtime.Arguments), ExtractResults: d.registersFromWire(in.Runtime.ExtractResults)},
	}
}

func (e *bytecodeEncoder) aux(in instructionAux) bc.Aux {
	switch a := in.(type) {
	case nil:
		return bc.Aux{}
	case binaryOpAux:
		return bc.Aux{Kind: "binaryOpAux", Type: e.reflectType(a.Type), RightType: e.reflectType(a.RightType), Op: a.Op, Constant: a.Constant, Values: [2]bc.Value{e.value(a.Values[0]), e.value(a.Values[1])}}
	case unaryOpAux:
		return bc.Aux{Kind: "unaryOpAux", Type: e.reflectType(a.Type), Op: a.Op, CommaOk: a.CommaOk, Global: a.Global, Constant: [2]bool{a.Constant}, Values: [2]bc.Value{e.value(a.Value)}}
	case phiAux:
		return bc.Aux{Kind: "phiAux", Preds: bytecodeAuxClone(a.Preds), Registers: bytecodeCloneRegisters(a.Results), RuntimeResults: bytecodeCloneRegisters(a.RuntimeResults), Edges: bytecodeCloneEdges(a.Edges), RuntimeEdges: bytecodeCloneEdges(a.RuntimeEdges)}
	case jumpAux:
		return bc.Aux{Kind: "jumpAux", JumpTarget: a.Target}
	case ifAux:
		return bc.Aux{Kind: "ifAux", Targets: a.Targets, Condition: a.Condition, BasicBool: a.BasicBool, Constant: [2]bool{a.Constant}}
	case returnAux:
		return bc.Aux{Kind: "returnAux", Results: a.Results, RuntimeResults: bytecodeCloneRegisters(a.RuntimeResults)}
	case extractAux:
		return bc.Aux{Kind: "extractAux", Index: a.Index}
	case nextAux:
		return bc.Aux{Kind: "nextAux", IsString: a.IsString}
	case fieldAux:
		return bc.Aux{Kind: "fieldAux", Source: e.reflectType(a.Source), Field: e.reflectType(a.Field), Cached: a.Cached, ReceiverCache: obj.Register(a.ReceiverCache), Index: a.Index, Offset: a.Offset, RuntimeSource: obj.Register(a.RuntimeSource)}
	case lookupAux:
		return bc.Aux{Kind: "lookupAux", Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element), CommaOk: a.CommaOk, RuntimeSource: obj.Register(a.RuntimeSource), RuntimeKey: obj.Register(a.RuntimeKey)}
	case indexAux:
		return bc.Aux{Kind: "indexAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource), RuntimeIndex: obj.Register(a.RuntimeIndex)}
	case sliceAux:
		return bc.Aux{Kind: "sliceAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), Low: a.Low, High: a.High, Max: a.Max, MakeSliceCheck: a.MakeSliceCheck, RuntimeSource: obj.Register(a.RuntimeSource), RuntimeLow: obj.Register(a.RuntimeLow), RuntimeHigh: obj.Register(a.RuntimeHigh), RuntimeMax: obj.Register(a.RuntimeMax)}
	case rangeAux:
		return bc.Aux{Kind: "rangeAux", Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element)}
	case typeAssertAux:
		return bc.Aux{Kind: "typeAssertAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), CommaOk: a.CommaOk, RuntimeSource: obj.Register(a.RuntimeSource), GoType: e.types.Add(a.AssertedType)}
	case conversionAux:
		return bc.Aux{Kind: "conversionAux", Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource)}
	case creationAux:
		return bc.Aux{Kind: "creationAux", Target: e.reflectType(a.Target), Heap: a.Heap}
	case sendAux:
		return bc.Aux{Kind: "sendAux", Chan: e.reflectType(a.Chan), Type: e.reflectType(a.Value), RuntimeChan: obj.Register(a.RuntimeChan), RuntimeValue: obj.Register(a.RuntimeValue)}
	case storeAux:
		return bc.Aux{Kind: "storeAux", Address: e.reflectType(a.Address), Type: e.reflectType(a.Value), RuntimeAddress: obj.Register(a.RuntimeAddress), RuntimeValue: obj.Register(a.RuntimeValue)}
	case mapUpdateAux:
		return bc.Aux{Kind: "mapUpdateAux", Map: e.reflectType(a.Map), Key: e.reflectType(a.Key), Type: e.reflectType(a.Value)}
	case panicAux:
		return bc.Aux{Kind: "panicAux", Type: e.reflectType(a.Value), RuntimeValue: obj.Register(a.RuntimeValue)}
	case closureAux:
		return bc.Aux{Kind: "closureAux", Signature: e.reflectType(a.Signature), Body: e.auxBody(a.Body), Registers: bytecodeCloneRegisters(a.Bindings)}
	case callSiteAux:
		return bc.Aux{Kind: "callSiteAux", Call: e.auxCall(callAux{callSiteAux: a})}
	case callAux:
		return bc.Aux{Kind: "callAux", Call: e.auxCall(a)}
	case directCallAux:
		return bc.Aux{Kind: "directCallAux", Call: e.auxCall(a.callAux), Symbol: e.auxAdapter(a.Adapter)}
	case externalCallAux:
		return bc.Aux{Kind: "externalCallAux", Call: e.auxCall(a.callAux), Symbol: e.externalFunction(a.External)}
	case dynamicCallAux:
		return bc.Aux{Kind: "dynamicCallAux", Call: e.auxCall(a.callAux)}
	case closureCallAux:
		return bc.Aux{Kind: "closureCallAux", Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body), Registers: bytecodeCloneRegisters(a.Bindings)}
	case invokeCallAux:
		return bc.Aux{Kind: "invokeCallAux", Call: e.auxCall(a.callAux), Method: a.Method}
	case builtinCallAux:
		return bc.Aux{Kind: "builtinCallAux", Call: e.auxCall(a.callAux), InterfaceArgs: bytecodeAuxClone(a.InterfaceArgs), BuiltinConstant: a.Constant, Error: a.Error, BuiltinRuntime: bc.BuiltinRegisters{Arguments: bytecodeCloneRegisters(a.Runtime.Arguments), Result: obj.Register(a.Runtime.Result), Bound: a.Runtime.Bound}}
	case bodyCallAux:
		return bc.Aux{Kind: "bodyCallAux", Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body)}
	case selectAux:
		out := bc.Aux{Kind: "selectAux", Blocking: a.Blocking}
		if a.States != nil {
			out.States = make([]bc.SelectState, len(a.States))
			for i, s := range a.States {
				out.States[i] = bc.SelectState{e.reflectType(s.Chan), e.reflectType(s.Send), s.Dir}
			}
		}
		return out
	case instructionDebugRefAux:
		return e.auxDebug(a)
	default:
		if e.err == nil {
			e.err = fmt.Errorf("bytecode: unsupported instruction auxiliary %T", in)
		}
		return bc.Aux{}
	}
}

func (d *bytecodeDecoder) aux(in bc.Aux) instructionAux {
	switch in.Kind {
	case "":
		return nil
	case "binaryOpAux":
		return binaryOpAux{Type: d.reflectType(in.Type), RightType: d.reflectType(in.RightType), Op: in.Op, Constant: in.Constant, Values: [2]value{d.value(in.Values[0]), d.value(in.Values[1])}}
	case "unaryOpAux":
		return unaryOpAux{Type: d.reflectType(in.Type), Op: in.Op, CommaOk: in.CommaOk, Global: in.Global, Constant: in.Constant[0], Value: d.value(in.Values[0])}
	case "phiAux":
		return phiAux{Preds: bytecodeAuxClone(in.Preds), Results: d.registersFromWire(in.Registers), RuntimeResults: d.registersFromWire(in.RuntimeResults), Edges: bytecodeCloneEdges(in.Edges), RuntimeEdges: bytecodeCloneEdges(in.RuntimeEdges)}
	case "jumpAux":
		return jumpAux{Target: in.JumpTarget}
	case "ifAux":
		return ifAux{Targets: in.Targets, Condition: in.Condition, BasicBool: in.BasicBool, Constant: in.Constant[0]}
	case "returnAux":
		return returnAux{Results: in.Results, RuntimeResults: d.registersFromWire(in.RuntimeResults)}
	case "extractAux":
		return extractAux{Index: in.Index}
	case "nextAux":
		return nextAux{IsString: in.IsString}
	case "fieldAux":
		return fieldAux{Source: d.reflectType(in.Source), Field: d.reflectType(in.Field), Cached: in.Cached, ReceiverCache: obj.Register(in.ReceiverCache), Index: in.Index, Offset: in.Offset, RuntimeSource: obj.Register(in.RuntimeSource)}
	case "lookupAux":
		return lookupAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element), CommaOk: in.CommaOk, RuntimeSource: obj.Register(in.RuntimeSource), RuntimeKey: obj.Register(in.RuntimeKey)}
	case "indexAux":
		return indexAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource), RuntimeIndex: obj.Register(in.RuntimeIndex)}
	case "sliceAux":
		return sliceAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), Low: in.Low, High: in.High, Max: in.Max, MakeSliceCheck: in.MakeSliceCheck, RuntimeSource: obj.Register(in.RuntimeSource), RuntimeLow: obj.Register(in.RuntimeLow), RuntimeHigh: obj.Register(in.RuntimeHigh), RuntimeMax: obj.Register(in.RuntimeMax)}
	case "rangeAux":
		return rangeAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element)}
	case "typeAssertAux":
		return typeAssertAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), CommaOk: in.CommaOk, RuntimeSource: obj.Register(in.RuntimeSource), AssertedType: d.auxType(in.GoType)}
	case "conversionAux":
		return conversionAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource)}
	case "creationAux":
		return creationAux{Target: d.reflectType(in.Target), Heap: in.Heap}
	case "sendAux":
		return sendAux{Chan: d.reflectType(in.Chan), Value: d.reflectType(in.Type), RuntimeChan: obj.Register(in.RuntimeChan), RuntimeValue: obj.Register(in.RuntimeValue)}
	case "storeAux":
		return storeAux{Address: d.reflectType(in.Address), Value: d.reflectType(in.Type), RuntimeAddress: obj.Register(in.RuntimeAddress), RuntimeValue: obj.Register(in.RuntimeValue)}
	case "mapUpdateAux":
		return mapUpdateAux{Map: d.reflectType(in.Map), Key: d.reflectType(in.Key), Value: d.reflectType(in.Type)}
	case "panicAux":
		return panicAux{Value: d.reflectType(in.Type), RuntimeValue: obj.Register(in.RuntimeValue)}
	case "closureAux":
		return closureAux{Signature: d.reflectType(in.Signature), Body: d.auxBody(in.Body), Bindings: d.registersFromWire(in.Registers)}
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
		return closureCallAux{callAux: d.auxCall(in.Call), Body: d.auxBody(in.Body), Bindings: d.registersFromWire(in.Registers)}
	case "invokeCallAux":
		return invokeCallAux{callAux: d.auxCall(in.Call), Method: in.Method}
	case "builtinCallAux":
		return builtinCallAux{callAux: d.auxCall(in.Call), InterfaceArgs: bytecodeAuxClone(in.InterfaceArgs), Constant: in.BuiltinConstant, Error: in.Error, Runtime: builtinRuntimeRegisters{Arguments: d.registersFromWire(in.BuiltinRuntime.Arguments), Result: obj.Register(in.BuiltinRuntime.Result), Bound: in.BuiltinRuntime.Bound}}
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

func (d *bytecodeDecoder) auxType(id bc.TypeID) types.Type {
	typ, err := d.types.Type(id)
	if err != nil && d.err == nil {
		d.err = err
	}
	return typ
}

func (e *bytecodeEncoder) auxDebug(in instructionDebugRefAux) bc.Aux {
	out := bc.Aux{Kind: "instructionDebugRefAux", Pos: in.Pos, IsAddr: in.IsAddr}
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
		var err error
		out.Object, err = bc.EncodeDebugObject(in.Object, e.types.Add(in.Object.Type()))
		if err != nil && e.err == nil {
			e.err = err
		}
	}

	return out
}

func (d *bytecodeDecoder) auxDebug(in bc.Aux) instructionDebugRefAux {
	out := instructionDebugRefAux{Pos: in.Pos, IsAddr: in.IsAddr}
	if in.Expr != "" {
		expr, err := parser.ParseExpr(in.Expr)
		if err != nil && d.err == nil {
			d.err = fmt.Errorf("bytecode: debug expression: %w", err)
		}
		out.Expr = expr
	}
	if in.Object.Kind != "" {
		var err error
		out.Object, err = bc.DecodeDebugObject(in.Object, d.auxType(in.Object.Type))
		if err != nil && d.err == nil {
			d.err = err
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

// Register blocks belong to one loaded interpreter. Full slice expressions keep
// each converted range independent when callers append to it.
func (d *bytecodeDecoder) registersFromWire(in []obj.Register) []obj.Register {
	if in == nil {
		return nil
	}
	if len(in) == 0 {
		return []obj.Register{}
	}
	if cap(d.registers)-len(d.registers) < len(in) {
		d.registers = make([]obj.Register, 0, max(256, len(in)))
	}
	start := len(d.registers)
	d.registers = d.registers[:start+len(in)]
	out := d.registers[start:len(d.registers):len(d.registers)]
	for j, r := range in {
		out[j] = obj.Register(r)
	}
	return out
}

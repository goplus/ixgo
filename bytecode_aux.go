//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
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
	return e.instructionAux(in, nil, nil)
}

func (e *bytecodeEncoder) instructionAux(in instructionAux, args []obj.Register, symbols map[obj.Register]bc.Value) bc.Aux {
	switch a := in.(type) {
	case nil:
		return bc.Aux{}
	case binaryOpAux:
		return bc.Aux{Flags: bc.AuxConstantFlags(a.Constant), Kind: bc.AuxBinaryOp, Type: e.reflectType(a.Type), RightType: e.reflectType(a.RightType), Op: a.Op, Values: [2]bc.Value{e.value(a.Values[0]), e.value(a.Values[1])}}
	case unaryOpAux:
		var v bc.Value
		if a.Global && len(args) > 0 {
			v = symbols[args[0]]
		}
		if v.Kind != bc.ValueGlobal {
			v = e.value(a.Value)
		}
		return bc.Aux{Flags: bc.AuxFlag(a.CommaOk, bc.AuxCommaOk) | bc.AuxFlag(a.Global, bc.AuxGlobal) | bc.AuxConstantFlags([2]bool{a.Constant}), Kind: bc.AuxUnaryOp, Type: e.reflectType(a.Type), Op: a.Op, Values: [2]bc.Value{v}}
	case phiAux:
		return bc.Aux{Kind: bc.AuxPhi, Preds: bytecodeAuxClone(a.Preds), Registers: bytecodeCloneRegisters(a.Results), RuntimeResults: bytecodeCloneRegisters(a.RuntimeResults), Edges: bytecodeCloneEdges(a.Edges), RuntimeEdges: bytecodeCloneEdges(a.RuntimeEdges)}
	case jumpAux:
		return bc.Aux{Kind: bc.AuxJump, JumpTarget: a.Target}
	case ifAux:
		return bc.Aux{Flags: bc.AuxFlag(a.Condition, bc.AuxCondition) | bc.AuxFlag(a.BasicBool, bc.AuxBasicBool) | bc.AuxConstantFlags([2]bool{a.Constant}), Kind: bc.AuxIf, Targets: a.Targets}
	case returnAux:
		return bc.Aux{Kind: bc.AuxReturn, Results: a.Results, RuntimeResults: bytecodeCloneRegisters(a.RuntimeResults)}
	case extractAux:
		return bc.Aux{Kind: bc.AuxExtract, Index: a.Index}
	case nextAux:
		return bc.Aux{Flags: bc.AuxFlag(a.IsString, bc.AuxIsString), Kind: bc.AuxNext}
	case fieldAux:
		return bc.Aux{Flags: bc.AuxFlag(a.Cached, bc.AuxCached), Kind: bc.AuxField, Source: e.reflectType(a.Source), Field: e.reflectType(a.Field), ReceiverCache: obj.Register(a.ReceiverCache), Index: a.Index, Offset: a.Offset, RuntimeSource: obj.Register(a.RuntimeSource)}
	case lookupAux:
		return bc.Aux{Flags: bc.AuxFlag(a.CommaOk, bc.AuxCommaOk), Kind: bc.AuxLookup, Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element), RuntimeSource: obj.Register(a.RuntimeSource), RuntimeKey: obj.Register(a.RuntimeKey)}
	case indexAux:
		return bc.Aux{Kind: bc.AuxIndex, Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource), RuntimeIndex: obj.Register(a.RuntimeIndex)}
	case sliceAux:
		return bc.Aux{Flags: bc.AuxFlag(a.MakeSliceCheck, bc.AuxMakeSliceCheck), Kind: bc.AuxSlice, Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource), RuntimeLow: obj.Register(a.RuntimeLow), RuntimeHigh: obj.Register(a.RuntimeHigh), RuntimeMax: obj.Register(a.RuntimeMax)}
	case rangeAux:
		return bc.Aux{Kind: bc.AuxRange, Source: e.reflectType(a.Source), Key: e.reflectType(a.Key), Element: e.reflectType(a.Element)}
	case typeAssertAux:
		return bc.Aux{Flags: bc.AuxFlag(a.CommaOk, bc.AuxCommaOk), Kind: bc.AuxTypeAssert, Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource), GoType: e.types.Add(a.AssertedType)}
	case conversionAux:
		return bc.Aux{Kind: bc.AuxConversion, Source: e.reflectType(a.Source), Target: e.reflectType(a.Target), RuntimeSource: obj.Register(a.RuntimeSource)}
	case creationAux:
		return bc.Aux{Flags: bc.AuxFlag(a.Heap, bc.AuxHeap), Kind: bc.AuxCreation, Target: e.reflectType(a.Target)}
	case sendAux:
		return bc.Aux{Kind: bc.AuxSend, Chan: e.reflectType(a.Chan), Type: e.reflectType(a.Value), RuntimeChan: obj.Register(a.RuntimeChan), RuntimeValue: obj.Register(a.RuntimeValue)}
	case storeAux:
		return bc.Aux{Kind: bc.AuxStore, Address: e.reflectType(a.Address), Type: e.reflectType(a.Value), RuntimeAddress: obj.Register(a.RuntimeAddress), RuntimeValue: obj.Register(a.RuntimeValue)}
	case mapUpdateAux:
		return bc.Aux{Kind: bc.AuxMapUpdate, Map: e.reflectType(a.Map), Key: e.reflectType(a.Key), Type: e.reflectType(a.Value)}
	case panicAux:
		return bc.Aux{Kind: bc.AuxPanic, Type: e.reflectType(a.Value), RuntimeValue: obj.Register(a.RuntimeValue)}
	case closureAux:
		return bc.Aux{Kind: bc.AuxClosure, Signature: e.reflectType(a.Signature), Body: e.auxBody(a.Body), Registers: bytecodeCloneRegisters(a.Bindings)}
	case callSiteAux:
		return bc.Aux{Kind: bc.AuxCallSite, Call: e.auxCall(callAux{callSiteAux: a})}
	case callAux:
		return bc.Aux{Kind: bc.AuxCall, Call: e.auxCall(a)}
	case directCallAux:
		symbol := symbols[a.Target].Text
		if symbol == "" {
			symbol = e.auxAdapter(a.Adapter)
		}
		return bc.Aux{Kind: bc.AuxDirectCall, Call: e.auxCall(a.callAux), Symbol: symbol}
	case externalCallAux:
		symbol := symbols[a.Target].Text
		if symbol == "" {
			symbol = e.externalFunction(a.External)
		}
		return bc.Aux{Kind: bc.AuxExternalCall, Call: e.auxCall(a.callAux), Symbol: symbol}
	case dynamicCallAux:
		return bc.Aux{Kind: bc.AuxDynamicCall, Call: e.auxCall(a.callAux)}
	case closureCallAux:
		return bc.Aux{Kind: bc.AuxClosureCall, Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body), Registers: bytecodeCloneRegisters(a.Bindings)}
	case invokeCallAux:
		return bc.Aux{Kind: bc.AuxInvokeCall, Call: e.auxCall(a.callAux), Method: a.Method}
	case builtinCallAux:
		return bc.Aux{Kind: bc.AuxBuiltinCall, Call: e.auxCall(a.callAux), InterfaceArgs: bytecodeAuxClone(a.InterfaceArgs), BuiltinConstant: a.Constant, Error: a.Error, BuiltinRuntime: bc.BuiltinRegisters{Arguments: bytecodeCloneRegisters(a.Runtime.Arguments), Result: obj.Register(a.Runtime.Result), Bound: a.Runtime.Bound}}
	case bodyCallAux:
		return bc.Aux{Kind: bc.AuxBodyCall, Call: e.auxCall(a.callAux), Body: e.auxBody(a.Body)}
	case selectAux:
		out := bc.Aux{Flags: bc.AuxFlag(a.Blocking, bc.AuxBlocking), Kind: bc.AuxSelect}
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
	case bc.AuxNone:
		return nil
	case bc.AuxBinaryOp:
		return binaryOpAux{Type: d.reflectType(in.Type), RightType: d.reflectType(in.RightType), Op: in.Op, Constant: in.Constant(), Values: [2]value{d.value(in.Values[0]), d.value(in.Values[1])}}
	case bc.AuxUnaryOp:
		return unaryOpAux{Type: d.reflectType(in.Type), Op: in.Op, CommaOk: in.CommaOk(), Global: in.Global(), Constant: in.Constant()[0], Value: d.value(in.Values[0])}
	case bc.AuxPhi:
		return phiAux{Preds: bytecodeAuxClone(in.Preds), Results: d.registersFromWire(in.Registers), RuntimeResults: d.registersFromWire(in.RuntimeResults), Edges: bytecodeCloneEdges(in.Edges), RuntimeEdges: bytecodeCloneEdges(in.RuntimeEdges)}
	case bc.AuxJump:
		return jumpAux{Target: in.JumpTarget}
	case bc.AuxIf:
		return ifAux{Targets: in.Targets, Condition: in.Condition(), BasicBool: in.BasicBool(), Constant: in.Constant()[0]}
	case bc.AuxReturn:
		return returnAux{Results: in.Results, RuntimeResults: d.registersFromWire(in.RuntimeResults)}
	case bc.AuxExtract:
		return extractAux{Index: in.Index}
	case bc.AuxNext:
		return nextAux{IsString: in.IsString()}
	case bc.AuxField:
		return d.bindField(in.Source, in.Field, in.Index, in.Cached(), in.ReceiverCache, in.RuntimeSource)
	case bc.AuxLookup:
		return lookupAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element), CommaOk: in.CommaOk(), RuntimeSource: obj.Register(in.RuntimeSource), RuntimeKey: obj.Register(in.RuntimeKey)}
	case bc.AuxIndex:
		return indexAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource), RuntimeIndex: obj.Register(in.RuntimeIndex)}
	case bc.AuxSlice:
		return sliceAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), Low: in.RuntimeLow >= 0, High: in.RuntimeHigh >= 0, Max: in.RuntimeMax >= 0, MakeSliceCheck: in.MakeSliceCheck(), RuntimeSource: obj.Register(in.RuntimeSource), RuntimeLow: obj.Register(in.RuntimeLow), RuntimeHigh: obj.Register(in.RuntimeHigh), RuntimeMax: obj.Register(in.RuntimeMax)}
	case bc.AuxRange:
		return rangeAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element)}
	case bc.AuxTypeAssert:
		return typeAssertAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), CommaOk: in.CommaOk(), RuntimeSource: obj.Register(in.RuntimeSource), AssertedType: d.auxType(in.GoType)}
	case bc.AuxConversion:
		return conversionAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource)}
	case bc.AuxCreation:
		return creationAux{Target: d.reflectType(in.Target), Heap: in.Heap()}
	case bc.AuxSend:
		return sendAux{Chan: d.reflectType(in.Chan), Value: d.reflectType(in.Type), RuntimeChan: obj.Register(in.RuntimeChan), RuntimeValue: obj.Register(in.RuntimeValue)}
	case bc.AuxStore:
		return storeAux{Address: d.reflectType(in.Address), Value: d.reflectType(in.Type), RuntimeAddress: obj.Register(in.RuntimeAddress), RuntimeValue: obj.Register(in.RuntimeValue)}
	case bc.AuxMapUpdate:
		return mapUpdateAux{Map: d.reflectType(in.Map), Key: d.reflectType(in.Key), Value: d.reflectType(in.Type)}
	case bc.AuxPanic:
		return panicAux{Value: d.reflectType(in.Type), RuntimeValue: obj.Register(in.RuntimeValue)}
	case bc.AuxClosure:
		return closureAux{Signature: d.reflectType(in.Signature), Body: d.auxBody(in.Body), Bindings: d.registersFromWire(in.Registers)}
	case bc.AuxCallSite:
		return d.auxCall(in.Call).callSiteAux
	case bc.AuxCall:
		return d.auxCall(in.Call)
	case bc.AuxDirectCall:
		return directCallAux{callAux: d.auxCall(in.Call), Adapter: d.auxAdapter(in.Symbol)}
	case bc.AuxExternalCall:
		return externalCallAux{callAux: d.auxCall(in.Call), External: d.externalFunction(in.Symbol)}
	case bc.AuxDynamicCall:
		return dynamicCallAux{callAux: d.auxCall(in.Call)}
	case bc.AuxClosureCall:
		return closureCallAux{callAux: d.auxCall(in.Call), Body: d.auxBody(in.Body), Bindings: d.registersFromWire(in.Registers)}
	case bc.AuxInvokeCall:
		return invokeCallAux{callAux: d.auxCall(in.Call), Method: in.Method}
	case bc.AuxBuiltinCall:
		return builtinCallAux{callAux: d.auxCall(in.Call), InterfaceArgs: bytecodeAuxClone(in.InterfaceArgs), Constant: in.BuiltinConstant, Error: in.Error, Runtime: builtinRuntimeRegisters{Arguments: d.registersFromWire(in.BuiltinRuntime.Arguments), Result: obj.Register(in.BuiltinRuntime.Result), Bound: in.BuiltinRuntime.Bound}}
	case bc.AuxBodyCall:
		return bodyCallAux{callAux: d.auxCall(in.Call), Body: d.auxBody(in.Body)}
	case bc.AuxSelect:
		out := selectAux{Blocking: in.Blocking()}
		if in.States != nil {
			out.States = make([]selectStateAux, len(in.States))
			for i, s := range in.States {
				out.States[i] = selectStateAux{d.reflectType(s.Chan), d.reflectType(s.Send), s.Dir}
			}
		}
		return out
	case bc.AuxInstructionDebugRef:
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
	out := bc.Aux{Flags: bc.AuxFlag(in.IsAddr, bc.AuxIsAddr), Kind: bc.AuxInstructionDebugRef, Pos: in.Pos}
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
	out := instructionDebugRefAux{Pos: in.Pos, IsAddr: in.IsAddr()}
	if in.Expr != "" {
		expr, err := parser.ParseExpr(in.Expr)
		if err != nil && d.err == nil {
			d.err = fmt.Errorf("bytecode: debug expression: %w", err)
		}
		out.Expr = expr
	}
	if in.Object.Kind != bc.DebugObjectNone {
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

// Recompute layout-dependent offsets with the loading toolchain. Wire offsets
// are advisory and must never reach unsafe field access directly.
func (d *bytecodeDecoder) bindField(source, field bc.TypeID, index int, cached bool, receiver, runtimeSource obj.Register) fieldAux {
	out := fieldAux{Checked: !d.skipRuntimeChecks, Source: d.reflectType(source), Field: d.reflectType(field), Index: index, Cached: cached, ReceiverCache: receiver, RuntimeSource: runtimeSource}
	if d.err != nil {
		return out
	}
	record := out.Source
	if record != nil && record.Kind() == reflect.Pointer {
		record = record.Elem()
	}
	if record == nil || record.Kind() != reflect.Struct || index < 0 || index >= record.NumField() {
		d.err = fmt.Errorf("ixgo bytecode: invalid field source or index %d", index)
		return out
	}
	actual := record.Field(index)
	if actual.Type != out.Field {
		d.err = fmt.Errorf("ixgo bytecode: field %d type mismatch", index)
		return out
	}
	out.Offset = actual.Offset
	return out
}

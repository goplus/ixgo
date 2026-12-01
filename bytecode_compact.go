//go:build instruction

package ixgo

import "go/token"

// bytecodePackedAux retains only fields used by an auxiliary kind. The v2 codec
// expands one temporary descriptor at a time, preserving the on-disk schema.
type bytecodePackedAux struct {
	Kind string
	data any
}
type bytecodePackedBinary struct {
	Op        token.Token
	Type      bytecodeTypeID
	RightType bytecodeTypeID
	Constant  [2]bool
	Values    [2]bytecodeValue
}
type bytecodePackedUnary struct {
	Op       token.Token
	Type     bytecodeTypeID
	CommaOk  bool
	Global   bool
	Constant [2]bool
	Values   [2]bytecodeValue
}
type bytecodePackedPhi struct {
	Preds          []int32
	Registers      []register
	RuntimeResults []register
	Edges          [][]register
	RuntimeEdges   [][]register
}
type bytecodePackedJump struct {
	JumpTarget int32
}
type bytecodePackedIf struct {
	Targets   [2]int32
	Condition bool
	BasicBool bool
	Constant  [2]bool
}
type bytecodePackedReturn struct {
	Results        int
	RuntimeResults []register
}
type bytecodePackedExtract struct {
	Index int
}
type bytecodePackedNext struct {
	IsString bool
}
type bytecodePackedField struct {
	Source        bytecodeTypeID
	Field         bytecodeTypeID
	Cached        bool
	ReceiverCache register
	Index         int
	Offset        uintptr
	RuntimeSource register
}
type bytecodePackedLookup struct {
	Source        bytecodeTypeID
	Key           bytecodeTypeID
	Element       bytecodeTypeID
	CommaOk       bool
	RuntimeSource register
	RuntimeKey    register
}
type bytecodePackedIndex struct {
	Source        bytecodeTypeID
	Target        bytecodeTypeID
	RuntimeSource register
	RuntimeIndex  register
}
type bytecodePackedSlice struct {
	Source         bytecodeTypeID
	Target         bytecodeTypeID
	Low            bool
	High           bool
	Max            bool
	MakeSliceCheck bool
	RuntimeSource  register
	RuntimeLow     register
	RuntimeHigh    register
	RuntimeMax     register
}
type bytecodePackedRange struct {
	Source  bytecodeTypeID
	Key     bytecodeTypeID
	Element bytecodeTypeID
}
type bytecodePackedAssert struct {
	Source        bytecodeTypeID
	Target        bytecodeTypeID
	CommaOk       bool
	RuntimeSource register
	GoType        bytecodeTypeID
}
type bytecodePackedConversion struct {
	Source        bytecodeTypeID
	Target        bytecodeTypeID
	RuntimeSource register
}
type bytecodePackedCreation struct {
	Target bytecodeTypeID
	Heap   bool
}
type bytecodePackedSend struct {
	Chan         bytecodeTypeID
	Type         bytecodeTypeID
	RuntimeChan  register
	RuntimeValue register
}
type bytecodePackedStore struct {
	Address        bytecodeTypeID
	Type           bytecodeTypeID
	RuntimeAddress register
	RuntimeValue   register
}
type bytecodePackedMap struct {
	Map  bytecodeTypeID
	Key  bytecodeTypeID
	Type bytecodeTypeID
}
type bytecodePackedPanic struct {
	Type         bytecodeTypeID
	RuntimeValue register
}
type bytecodePackedClosure struct {
	Signature bytecodeTypeID
	Body      uint32
	Registers []register
}
type bytecodePackedCall struct {
	Call            bytecodeCallAux
	Symbol          string
	Body            uint32
	Registers       []register
	Method          string
	InterfaceArgs   []bool
	BuiltinConstant uintptr
	Error           string
	BuiltinRuntime  builtinRuntimeRegisters
}
type bytecodePackedSelect struct {
	Blocking bool
	States   []bytecodeSelectState
}
type bytecodePackedDebug struct {
	Pos    token.Pos
	IsAddr bool
	Expr   string
	Object bytecodeDebugObject
}

func packBytecodeAux(a bytecodeAux) bytecodePackedAux {
	rest := a
	rest.Kind = ""
	var data any
	switch a.Kind {
	case "":
	case "binaryOpAux":
		v := bytecodePackedBinary{Op: a.Op, Type: a.Type, RightType: a.RightType, Constant: a.Constant, Values: a.Values}
		var zeroOp token.Token
		rest.Op = zeroOp
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		var zeroRightType bytecodeTypeID
		rest.RightType = zeroRightType
		var zeroConstant [2]bool
		rest.Constant = zeroConstant
		var zeroValues [2]bytecodeValue
		rest.Values = zeroValues
		data = &v
	case "unaryOpAux":
		v := bytecodePackedUnary{Op: a.Op, Type: a.Type, CommaOk: a.CommaOk, Global: a.Global, Constant: a.Constant, Values: a.Values}
		var zeroOp token.Token
		rest.Op = zeroOp
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		var zeroCommaOk bool
		rest.CommaOk = zeroCommaOk
		var zeroGlobal bool
		rest.Global = zeroGlobal
		var zeroConstant [2]bool
		rest.Constant = zeroConstant
		var zeroValues [2]bytecodeValue
		rest.Values = zeroValues
		data = &v
	case "phiAux":
		v := bytecodePackedPhi{Preds: a.Preds, Registers: a.Registers, RuntimeResults: a.RuntimeResults, Edges: a.Edges, RuntimeEdges: a.RuntimeEdges}
		var zeroPreds []int32
		rest.Preds = zeroPreds
		var zeroRegisters []register
		rest.Registers = zeroRegisters
		var zeroRuntimeResults []register
		rest.RuntimeResults = zeroRuntimeResults
		var zeroEdges [][]register
		rest.Edges = zeroEdges
		var zeroRuntimeEdges [][]register
		rest.RuntimeEdges = zeroRuntimeEdges
		data = &v
	case "jumpAux":
		v := bytecodePackedJump{JumpTarget: a.JumpTarget}
		var zeroJumpTarget int32
		rest.JumpTarget = zeroJumpTarget
		data = &v
	case "ifAux":
		v := bytecodePackedIf{Targets: a.Targets, Condition: a.Condition, BasicBool: a.BasicBool, Constant: a.Constant}
		var zeroTargets [2]int32
		rest.Targets = zeroTargets
		var zeroCondition bool
		rest.Condition = zeroCondition
		var zeroBasicBool bool
		rest.BasicBool = zeroBasicBool
		var zeroConstant [2]bool
		rest.Constant = zeroConstant
		data = &v
	case "returnAux":
		v := bytecodePackedReturn{Results: a.Results, RuntimeResults: a.RuntimeResults}
		var zeroResults int
		rest.Results = zeroResults
		var zeroRuntimeResults []register
		rest.RuntimeResults = zeroRuntimeResults
		data = &v
	case "extractAux":
		v := bytecodePackedExtract{Index: a.Index}
		var zeroIndex int
		rest.Index = zeroIndex
		data = &v
	case "nextAux":
		v := bytecodePackedNext{IsString: a.IsString}
		var zeroIsString bool
		rest.IsString = zeroIsString
		data = &v
	case "fieldAux":
		v := bytecodePackedField{Source: a.Source, Field: a.Field, Cached: a.Cached, ReceiverCache: a.ReceiverCache, Index: a.Index, Offset: a.Offset, RuntimeSource: a.RuntimeSource}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroField bytecodeTypeID
		rest.Field = zeroField
		var zeroCached bool
		rest.Cached = zeroCached
		var zeroReceiverCache register
		rest.ReceiverCache = zeroReceiverCache
		var zeroIndex int
		rest.Index = zeroIndex
		var zeroOffset uintptr
		rest.Offset = zeroOffset
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		data = &v
	case "lookupAux":
		v := bytecodePackedLookup{Source: a.Source, Key: a.Key, Element: a.Element, CommaOk: a.CommaOk, RuntimeSource: a.RuntimeSource, RuntimeKey: a.RuntimeKey}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroKey bytecodeTypeID
		rest.Key = zeroKey
		var zeroElement bytecodeTypeID
		rest.Element = zeroElement
		var zeroCommaOk bool
		rest.CommaOk = zeroCommaOk
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeKey register
		rest.RuntimeKey = zeroRuntimeKey
		data = &v
	case "indexAux":
		v := bytecodePackedIndex{Source: a.Source, Target: a.Target, RuntimeSource: a.RuntimeSource, RuntimeIndex: a.RuntimeIndex}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroTarget bytecodeTypeID
		rest.Target = zeroTarget
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeIndex register
		rest.RuntimeIndex = zeroRuntimeIndex
		data = &v
	case "sliceAux":
		v := bytecodePackedSlice{Source: a.Source, Target: a.Target, Low: a.Low, High: a.High, Max: a.Max, MakeSliceCheck: a.MakeSliceCheck, RuntimeSource: a.RuntimeSource, RuntimeLow: a.RuntimeLow, RuntimeHigh: a.RuntimeHigh, RuntimeMax: a.RuntimeMax}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroTarget bytecodeTypeID
		rest.Target = zeroTarget
		var zeroLow bool
		rest.Low = zeroLow
		var zeroHigh bool
		rest.High = zeroHigh
		var zeroMax bool
		rest.Max = zeroMax
		var zeroMakeSliceCheck bool
		rest.MakeSliceCheck = zeroMakeSliceCheck
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeLow register
		rest.RuntimeLow = zeroRuntimeLow
		var zeroRuntimeHigh register
		rest.RuntimeHigh = zeroRuntimeHigh
		var zeroRuntimeMax register
		rest.RuntimeMax = zeroRuntimeMax
		data = &v
	case "rangeAux":
		v := bytecodePackedRange{Source: a.Source, Key: a.Key, Element: a.Element}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroKey bytecodeTypeID
		rest.Key = zeroKey
		var zeroElement bytecodeTypeID
		rest.Element = zeroElement
		data = &v
	case "typeAssertAux":
		v := bytecodePackedAssert{Source: a.Source, Target: a.Target, CommaOk: a.CommaOk, RuntimeSource: a.RuntimeSource, GoType: a.GoType}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroTarget bytecodeTypeID
		rest.Target = zeroTarget
		var zeroCommaOk bool
		rest.CommaOk = zeroCommaOk
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroGoType bytecodeTypeID
		rest.GoType = zeroGoType
		data = &v
	case "conversionAux":
		v := bytecodePackedConversion{Source: a.Source, Target: a.Target, RuntimeSource: a.RuntimeSource}
		var zeroSource bytecodeTypeID
		rest.Source = zeroSource
		var zeroTarget bytecodeTypeID
		rest.Target = zeroTarget
		var zeroRuntimeSource register
		rest.RuntimeSource = zeroRuntimeSource
		data = &v
	case "creationAux":
		v := bytecodePackedCreation{Target: a.Target, Heap: a.Heap}
		var zeroTarget bytecodeTypeID
		rest.Target = zeroTarget
		var zeroHeap bool
		rest.Heap = zeroHeap
		data = &v
	case "sendAux":
		v := bytecodePackedSend{Chan: a.Chan, Type: a.Type, RuntimeChan: a.RuntimeChan, RuntimeValue: a.RuntimeValue}
		var zeroChan bytecodeTypeID
		rest.Chan = zeroChan
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		var zeroRuntimeChan register
		rest.RuntimeChan = zeroRuntimeChan
		var zeroRuntimeValue register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case "storeAux":
		v := bytecodePackedStore{Address: a.Address, Type: a.Type, RuntimeAddress: a.RuntimeAddress, RuntimeValue: a.RuntimeValue}
		var zeroAddress bytecodeTypeID
		rest.Address = zeroAddress
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		var zeroRuntimeAddress register
		rest.RuntimeAddress = zeroRuntimeAddress
		var zeroRuntimeValue register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case "mapUpdateAux":
		v := bytecodePackedMap{Map: a.Map, Key: a.Key, Type: a.Type}
		var zeroMap bytecodeTypeID
		rest.Map = zeroMap
		var zeroKey bytecodeTypeID
		rest.Key = zeroKey
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		data = &v
	case "panicAux":
		v := bytecodePackedPanic{Type: a.Type, RuntimeValue: a.RuntimeValue}
		var zeroType bytecodeTypeID
		rest.Type = zeroType
		var zeroRuntimeValue register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case "closureAux":
		v := bytecodePackedClosure{Signature: a.Signature, Body: a.Body, Registers: a.Registers}
		var zeroSignature bytecodeTypeID
		rest.Signature = zeroSignature
		var zeroBody uint32
		rest.Body = zeroBody
		var zeroRegisters []register
		rest.Registers = zeroRegisters
		data = &v
	case "callSiteAux", "callAux", "directCallAux", "externalCallAux", "dynamicCallAux", "closureCallAux", "invokeCallAux", "builtinCallAux", "bodyCallAux":
		v := bytecodePackedCall{Call: a.Call, Symbol: a.Symbol, Body: a.Body, Registers: a.Registers, Method: a.Method, InterfaceArgs: a.InterfaceArgs, BuiltinConstant: a.BuiltinConstant, Error: a.Error, BuiltinRuntime: a.BuiltinRuntime}
		var zeroCall bytecodeCallAux
		rest.Call = zeroCall
		var zeroSymbol string
		rest.Symbol = zeroSymbol
		var zeroBody uint32
		rest.Body = zeroBody
		var zeroRegisters []register
		rest.Registers = zeroRegisters
		var zeroMethod string
		rest.Method = zeroMethod
		var zeroInterfaceArgs []bool
		rest.InterfaceArgs = zeroInterfaceArgs
		var zeroBuiltinConstant uintptr
		rest.BuiltinConstant = zeroBuiltinConstant
		var zeroError string
		rest.Error = zeroError
		var zeroBuiltinRuntime builtinRuntimeRegisters
		rest.BuiltinRuntime = zeroBuiltinRuntime
		data = &v
	case "selectAux":
		v := bytecodePackedSelect{Blocking: a.Blocking, States: a.States}
		var zeroBlocking bool
		rest.Blocking = zeroBlocking
		var zeroStates []bytecodeSelectState
		rest.States = zeroStates
		data = &v
	case "instructionDebugRefAux":
		v := bytecodePackedDebug{Pos: a.Pos, IsAddr: a.IsAddr, Expr: a.Expr, Object: a.Object}
		var zeroPos token.Pos
		rest.Pos = zeroPos
		var zeroIsAddr bool
		rest.IsAddr = zeroIsAddr
		var zeroExpr string
		rest.Expr = zeroExpr
		var zeroObject bytecodeDebugObject
		rest.Object = zeroObject
		data = &v
	default:
		return packBytecodeAuxFallback(a)
	}
	if !codecbytecodeAuxZero(&rest) {
		return packBytecodeAuxFallback(a)
	}
	return bytecodePackedAux{a.Kind, data}
}
func (p bytecodePackedAux) expand() bytecodeAux {
	a := bytecodeAux{Kind: p.Kind}
	switch v := p.data.(type) {
	case nil:
	case *bytecodePackedBinary:
		a.Op = v.Op
		a.Type = v.Type
		a.RightType = v.RightType
		a.Constant = v.Constant
		a.Values = v.Values
	case *bytecodePackedUnary:
		a.Op = v.Op
		a.Type = v.Type
		a.CommaOk = v.CommaOk
		a.Global = v.Global
		a.Constant = v.Constant
		a.Values = v.Values
	case *bytecodePackedPhi:
		a.Preds = v.Preds
		a.Registers = v.Registers
		a.RuntimeResults = v.RuntimeResults
		a.Edges = v.Edges
		a.RuntimeEdges = v.RuntimeEdges
	case *bytecodePackedJump:
		a.JumpTarget = v.JumpTarget
	case *bytecodePackedIf:
		a.Targets = v.Targets
		a.Condition = v.Condition
		a.BasicBool = v.BasicBool
		a.Constant = v.Constant
	case *bytecodePackedReturn:
		a.Results = v.Results
		a.RuntimeResults = v.RuntimeResults
	case *bytecodePackedExtract:
		a.Index = v.Index
	case *bytecodePackedNext:
		a.IsString = v.IsString
	case *bytecodePackedField:
		a.Source = v.Source
		a.Field = v.Field
		a.Cached = v.Cached
		a.ReceiverCache = v.ReceiverCache
		a.Index = v.Index
		a.Offset = v.Offset
		a.RuntimeSource = v.RuntimeSource
	case *bytecodePackedLookup:
		a.Source = v.Source
		a.Key = v.Key
		a.Element = v.Element
		a.CommaOk = v.CommaOk
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeKey = v.RuntimeKey
	case *bytecodePackedIndex:
		a.Source = v.Source
		a.Target = v.Target
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeIndex = v.RuntimeIndex
	case *bytecodePackedSlice:
		a.Source = v.Source
		a.Target = v.Target
		a.Low = v.Low
		a.High = v.High
		a.Max = v.Max
		a.MakeSliceCheck = v.MakeSliceCheck
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeLow = v.RuntimeLow
		a.RuntimeHigh = v.RuntimeHigh
		a.RuntimeMax = v.RuntimeMax
	case *bytecodePackedRange:
		a.Source = v.Source
		a.Key = v.Key
		a.Element = v.Element
	case *bytecodePackedAssert:
		a.Source = v.Source
		a.Target = v.Target
		a.CommaOk = v.CommaOk
		a.RuntimeSource = v.RuntimeSource
		a.GoType = v.GoType
	case *bytecodePackedConversion:
		a.Source = v.Source
		a.Target = v.Target
		a.RuntimeSource = v.RuntimeSource
	case *bytecodePackedCreation:
		a.Target = v.Target
		a.Heap = v.Heap
	case *bytecodePackedSend:
		a.Chan = v.Chan
		a.Type = v.Type
		a.RuntimeChan = v.RuntimeChan
		a.RuntimeValue = v.RuntimeValue
	case *bytecodePackedStore:
		a.Address = v.Address
		a.Type = v.Type
		a.RuntimeAddress = v.RuntimeAddress
		a.RuntimeValue = v.RuntimeValue
	case *bytecodePackedMap:
		a.Map = v.Map
		a.Key = v.Key
		a.Type = v.Type
	case *bytecodePackedPanic:
		a.Type = v.Type
		a.RuntimeValue = v.RuntimeValue
	case *bytecodePackedClosure:
		a.Signature = v.Signature
		a.Body = v.Body
		a.Registers = v.Registers
	case *bytecodePackedCall:
		a.Call = v.Call
		a.Symbol = v.Symbol
		a.Body = v.Body
		a.Registers = v.Registers
		a.Method = v.Method
		a.InterfaceArgs = v.InterfaceArgs
		a.BuiltinConstant = v.BuiltinConstant
		a.Error = v.Error
		a.BuiltinRuntime = v.BuiltinRuntime
	case *bytecodePackedSelect:
		a.Blocking = v.Blocking
		a.States = v.States
	case *bytecodePackedDebug:
		a.Pos = v.Pos
		a.IsAddr = v.IsAddr
		a.Expr = v.Expr
		a.Object = v.Object
	case *bytecodeAux:
		return *v
	}
	return a
}

func packBytecodeAuxFallback(a bytecodeAux) bytecodePackedAux {
	full := new(bytecodeAux)
	*full = a
	return bytecodePackedAux{a.Kind, full}
}

func (d *bytecodeDecoder) packedAux(p bytecodePackedAux) instructionAux {
	switch in := p.data.(type) {
	case *bytecodePackedBinary:
		return binaryOpAux{Type: d.reflectType(in.Type), RightType: d.reflectType(in.RightType), Op: in.Op, Constant: in.Constant, Values: [2]value{d.value(in.Values[0]), d.value(in.Values[1])}}
	case *bytecodePackedUnary:
		return unaryOpAux{Type: d.reflectType(in.Type), Op: in.Op, CommaOk: in.CommaOk, Global: in.Global, Constant: in.Constant[0], Value: d.value(in.Values[0])}
	case *bytecodePackedPhi:
		return phiAux{Preds: bytecodeAuxClone(in.Preds), Results: bytecodeAuxClone(in.Registers), RuntimeResults: bytecodeAuxClone(in.RuntimeResults), Edges: bytecodeAuxEdges(in.Edges), RuntimeEdges: bytecodeAuxEdges(in.RuntimeEdges)}
	case *bytecodePackedJump:
		return jumpAux{Target: in.JumpTarget}
	case *bytecodePackedIf:
		return ifAux{Targets: in.Targets, Condition: in.Condition, BasicBool: in.BasicBool, Constant: in.Constant[0]}
	case *bytecodePackedReturn:
		return returnAux{Results: in.Results, RuntimeResults: bytecodeAuxClone(in.RuntimeResults)}
	case *bytecodePackedExtract:
		return extractAux{Index: in.Index}
	case *bytecodePackedNext:
		return nextAux{IsString: in.IsString}
	case *bytecodePackedField:
		return fieldAux{Source: d.reflectType(in.Source), Field: d.reflectType(in.Field), Cached: in.Cached, ReceiverCache: in.ReceiverCache, Index: in.Index, Offset: in.Offset, RuntimeSource: in.RuntimeSource}
	case *bytecodePackedLookup:
		return lookupAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element), CommaOk: in.CommaOk, RuntimeSource: in.RuntimeSource, RuntimeKey: in.RuntimeKey}
	case *bytecodePackedIndex:
		return indexAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: in.RuntimeSource, RuntimeIndex: in.RuntimeIndex}
	case *bytecodePackedSlice:
		return sliceAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), Low: in.Low, High: in.High, Max: in.Max, MakeSliceCheck: in.MakeSliceCheck, RuntimeSource: in.RuntimeSource, RuntimeLow: in.RuntimeLow, RuntimeHigh: in.RuntimeHigh, RuntimeMax: in.RuntimeMax}
	case *bytecodePackedRange:
		return rangeAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element)}
	case *bytecodePackedAssert:
		return typeAssertAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), CommaOk: in.CommaOk, RuntimeSource: in.RuntimeSource, AssertedType: d.auxType(in.GoType)}
	case *bytecodePackedConversion:
		return conversionAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: in.RuntimeSource}
	case *bytecodePackedCreation:
		return creationAux{Target: d.reflectType(in.Target), Heap: in.Heap}
	case *bytecodePackedSend:
		return sendAux{Chan: d.reflectType(in.Chan), Value: d.reflectType(in.Type), RuntimeChan: in.RuntimeChan, RuntimeValue: in.RuntimeValue}
	case *bytecodePackedStore:
		return storeAux{Address: d.reflectType(in.Address), Value: d.reflectType(in.Type), RuntimeAddress: in.RuntimeAddress, RuntimeValue: in.RuntimeValue}
	case *bytecodePackedMap:
		return mapUpdateAux{Map: d.reflectType(in.Map), Key: d.reflectType(in.Key), Value: d.reflectType(in.Type)}
	case *bytecodePackedPanic:
		return panicAux{Value: d.reflectType(in.Type), RuntimeValue: in.RuntimeValue}
	case *bytecodePackedClosure:
		return closureAux{Signature: d.reflectType(in.Signature), Body: d.auxBody(in.Body), Bindings: bytecodeAuxClone(in.Registers)}
	}
	return d.aux(p.expand())
}

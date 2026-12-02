//go:build instruction

package ixgo

import (
	"errors"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"reflect"
	"unsafe"
)

import bc "github.com/goplus/ixgo/internal/bytecode"

func (d *bytecodeDecoder) packedAux(p bc.PackedAux) instructionAux {
	switch in := p.Data.(type) {
	case *bc.PackedBinary:
		return binaryOpAux{Type: d.reflectType(in.Type), RightType: d.reflectType(in.RightType), Op: in.Op, Constant: in.Constant, Values: [2]value{d.value(in.Values[0]), d.value(in.Values[1])}}
	case *bc.PackedUnary:
		return unaryOpAux{Type: d.reflectType(in.Type), Op: in.Op, CommaOk: in.CommaOk, Global: in.Global, Constant: in.Constant[0], Value: d.value(in.Values[0])}
	case *bc.PackedPhi:
		return phiAux{Preds: bytecodeAuxClone(in.Preds), Results: d.registersFromWire(in.Registers), RuntimeResults: d.registersFromWire(in.RuntimeResults), Edges: bytecodeCloneEdges(in.Edges), RuntimeEdges: bytecodeCloneEdges(in.RuntimeEdges)}
	case *bc.PackedJump:
		return jumpAux{Target: in.JumpTarget}
	case *bc.PackedIf:
		return ifAux{Targets: in.Targets, Condition: in.Condition, BasicBool: in.BasicBool, Constant: in.Constant[0]}
	case *bc.PackedReturn:
		return returnAux{Results: in.Results, RuntimeResults: d.registersFromWire(in.RuntimeResults)}
	case *bc.PackedExtract:
		return extractAux{Index: in.Index}
	case *bc.PackedNext:
		return nextAux{IsString: in.IsString}
	case *bc.PackedField:
		return d.bindField(in.Source, in.Field, in.Index, in.Cached, in.ReceiverCache, in.RuntimeSource)
	case *bc.PackedLookup:
		return lookupAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element), CommaOk: in.CommaOk, RuntimeSource: obj.Register(in.RuntimeSource), RuntimeKey: obj.Register(in.RuntimeKey)}
	case *bc.PackedIndex:
		return indexAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource), RuntimeIndex: obj.Register(in.RuntimeIndex)}
	case *bc.PackedSlice:
		return sliceAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), Low: in.RuntimeLow >= 0, High: in.RuntimeHigh >= 0, Max: in.RuntimeMax >= 0, MakeSliceCheck: in.MakeSliceCheck, RuntimeSource: obj.Register(in.RuntimeSource), RuntimeLow: obj.Register(in.RuntimeLow), RuntimeHigh: obj.Register(in.RuntimeHigh), RuntimeMax: obj.Register(in.RuntimeMax)}
	case *bc.PackedRange:
		return rangeAux{Source: d.reflectType(in.Source), Key: d.reflectType(in.Key), Element: d.reflectType(in.Element)}
	case *bc.PackedAssert:
		return typeAssertAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), CommaOk: in.CommaOk, RuntimeSource: obj.Register(in.RuntimeSource), AssertedType: d.auxType(in.GoType)}
	case *bc.PackedConversion:
		return conversionAux{Source: d.reflectType(in.Source), Target: d.reflectType(in.Target), RuntimeSource: obj.Register(in.RuntimeSource)}
	case *bc.PackedCreation:
		return creationAux{Target: d.reflectType(in.Target), Heap: in.Heap}
	case *bc.PackedSend:
		return sendAux{Chan: d.reflectType(in.Chan), Value: d.reflectType(in.Type), RuntimeChan: obj.Register(in.RuntimeChan), RuntimeValue: obj.Register(in.RuntimeValue)}
	case *bc.PackedStore:
		return storeAux{Address: d.reflectType(in.Address), Value: d.reflectType(in.Type), RuntimeAddress: obj.Register(in.RuntimeAddress), RuntimeValue: obj.Register(in.RuntimeValue)}
	case *bc.PackedMap:
		return mapUpdateAux{Map: d.reflectType(in.Map), Key: d.reflectType(in.Key), Value: d.reflectType(in.Type)}
	case *bc.PackedPanic:
		return panicAux{Value: d.reflectType(in.Type), RuntimeValue: obj.Register(in.RuntimeValue)}
	case *bc.PackedClosure:
		return closureAux{Signature: d.reflectType(in.Signature), Body: d.auxBody(in.Body), Bindings: d.registersFromWire(in.Registers)}
	}
	return d.aux(p.Expand())
}

func checkedFieldAddrAt(v interface{}, offset uintptr, typ, source reflect.Type) (interface{}, error) {
	if source != nil && reflect.TypeOf(v) == source {
		if p := reflect.ValueOf(v).UnsafePointer(); p != nil {
			return reflect.NewAt(typ, unsafe.Add(p, offset)).Interface(), nil
		}
	}
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return nil, errors.New("invalid memory address or nil pointer dereference")
	}
	// Host and interpreted named types can have distinct identities with the
	// same underlying layout. Pointer convertibility permits that safe case.
	if rv.Type() != source && (rv.Kind() != reflect.Ptr || source == nil || source.Kind() != reflect.Ptr || !rv.Type().ConvertibleTo(source)) {
		return nil, fmt.Errorf("field address receiver type mismatch: got %v, expected %v", rv.Type(), source)
	}
	if rv.IsNil() {
		return nil, errors.New("invalid memory address or nil pointer dereference")
	}
	return reflect.NewAt(typ, unsafe.Add(unsafe.Pointer(rv.Pointer()), offset)).Interface(), nil
}

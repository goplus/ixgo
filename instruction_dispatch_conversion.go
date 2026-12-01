//go:build instruction

package ixgo

import (
	"github.com/goplus/ixgo/internal/obj"
	"github.com/visualfc/xtype"
	"reflect"
)

type dispatchConversionPlan struct {
	op                 obj.Opcode
	source, result     obj.Register
	sourceType, target reflect.Type
	targetType         xtype.Type
	zero               value
}

func bindDispatchConversion(d *typedInstruction) (*dispatchConversionPlan, bool) {
	a := d.Aux.(conversionAux)
	source, result := a.RuntimeSource, d.Result
	if d.RuntimeBound {
		result = d.RuntimeResult
	} else if len(d.Args) > 0 {
		source = d.Args[0]
	} else {
		source = -1
	}
	if source < 0 || a.Source == nil || a.Target == nil {
		return nil, false
	}
	return &dispatchConversionPlan{op: d.Op, source: source, result: result, sourceType: a.Source, target: a.Target, targetType: xtype.TypeOfType(a.Target), zero: reflect.Zero(a.Target).Interface()}, true
}

func executeDispatchConversion(fr *frame, p *dispatchConversionPlan) {
	v := fr.reg(p.source)
	if p.op == obj.OpChangeType {
		if v == nil {
			fr.setReg(p.result, p.zero)
			return
		}
		switch p.target.Kind() {
		case reflect.Ptr, reflect.Chan, reflect.Map, reflect.Slice, reflect.UnsafePointer:
			v = xtype.ConvertPtr(p.targetType, v)
		case reflect.Func:
			v = xtype.ConvertFunc(p.targetType, v)
		case reflect.Struct, reflect.Array:
			v = xtype.ConvertDirect(p.targetType, v)
		default:
			v = reflect.ValueOf(v).Convert(p.target).Interface()
		}
	} else {
		switch {
		case p.target.Kind() == reflect.UnsafePointer && p.sourceType.Kind() == reflect.Uintptr:
			v = xtype.ConvertPtr(p.targetType, toUnsafePointer(fr.uintptr(p.source)))
		case p.target.Kind() == reflect.UnsafePointer && p.sourceType.Kind() == reflect.Ptr:
			v = xtype.ConvertPtr(p.targetType, v)
		case p.target.Kind() == reflect.Uintptr && p.sourceType.Kind() == reflect.UnsafePointer:
			v = xtype.MakeUintptr(p.targetType, uintptr(fr.pointer(p.source)))
		case p.target.Kind() == reflect.Ptr && p.sourceType.Kind() == reflect.UnsafePointer:
			v = xtype.Make(p.targetType, v)
		default:
			v = convert(v, p.target)
		}
	}
	fr.setReg(p.result, v)
}

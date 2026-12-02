//go:build instruction

package ixgo

import (
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"reflect"
	"strings"

	"github.com/visualfc/xtype"
)

type dispatchObjectPlan struct {
	op         obj.Opcode
	result     obj.Register
	a, b, c, d obj.Register
	aux        interface{}
	source     obj.Source
}

func bindDispatchObject(d *typedInstruction) (interface{}, bool) {
	result := d.Result
	args := d.Args
	if d.RuntimeBound {
		result, args = d.RuntimeResult, d.RuntimeArgs
	}
	p := &dispatchObjectPlan{op: d.Op, result: result, aux: d.Aux, source: d.Source, a: -1, b: -1, c: -1, d: -1}
	for i, r := range args {
		switch i {
		case 0:
			p.a = r
		case 1:
			p.b = r
		case 2:
			p.c = r
		case 3:
			p.d = r
		}
	}
	switch d.Op {
	case obj.OpAlloc, obj.OpMakeChan, obj.OpMakeMap, obj.OpMakeSlice, obj.OpRange, obj.OpNext, obj.OpMapUpdate,
		obj.OpField, obj.OpFieldAddr, obj.OpIndex, obj.OpIndexAddr, obj.OpLookup, obj.OpSlice,
		obj.OpSliceToArrayPointer, obj.OpSend, obj.OpStore:
		// validated below
	default:
		return nil, false
	}
	if d.RuntimeBound {
		switch a := d.Aux.(type) {
		case sendAux:
			p.a, p.b = a.RuntimeChan, a.RuntimeValue
		case storeAux:
			p.a, p.b = a.RuntimeAddress, a.RuntimeValue
		}
	}
	if d.Op == obj.OpField || d.Op == obj.OpFieldAddr {
		a := d.Aux.(fieldAux)
		if d.RuntimeBound {
			p.a = a.RuntimeSource
		} else if len(d.Args) == 0 {
			return nil, false
		}
		if d.RuntimeBound {
			p.result = d.RuntimeResult
		}
		if d.Op == obj.OpFieldAddr && a.Field == nil {
			return nil, false
		}
	}
	if d.Op == obj.OpIndex || d.Op == obj.OpIndexAddr {
		a := d.Aux.(indexAux)
		if d.RuntimeBound {
			p.a, p.b = a.RuntimeSource, a.RuntimeIndex
		} else if len(d.Args) < 2 {
			return nil, false
		}
		if d.RuntimeBound {
			p.result = d.RuntimeResult
		}
	}
	if d.Op == obj.OpLookup {
		a := d.Aux.(lookupAux)
		if d.RuntimeBound {
			p.a, p.b = a.RuntimeSource, a.RuntimeKey
		} else if len(d.Args) < 2 {
			return nil, false
		}
		if d.RuntimeBound {
			p.result = d.RuntimeResult
		}
	}
	if d.Op == obj.OpSlice {
		a := d.Aux.(sliceAux)
		if d.RuntimeBound {
			p.a, p.b, p.c, p.d = a.RuntimeSource, a.RuntimeHigh, a.RuntimeLow, a.RuntimeMax
		} else {
			pos := 1
			if len(d.Args) == 0 {
				return nil, false
			}
			p.a = d.Args[0]
			if (a.Low && pos >= len(d.Args)) || (a.High && pos >= len(d.Args)) || (a.Max && pos >= len(d.Args)) {
				return nil, false
			}
			if a.Low {
				p.c = d.Args[pos]
				pos++
			}
			if a.High {
				p.b = d.Args[pos]
				pos++
			}
			if a.Max {
				p.d = d.Args[pos]
			}
		}
		if p.a < 0 || (a.Low && p.c < 0) || (a.High && p.b < 0) || (a.Max && p.d < 0) {
			return nil, false
		}
		if d.RuntimeBound {
			p.result = d.RuntimeResult
		}
	}
	if d.Op == obj.OpSliceToArrayPointer && (d.Aux.(conversionAux).Target == nil || d.Aux.(conversionAux).Target.Kind() != reflect.Pointer || d.Aux.(conversionAux).Target.Elem().Kind() != reflect.Array) {
		return nil, false
	}
	if d.Op == obj.OpRange && len(args) < 1 {
		return nil, false
	}
	if d.Op == obj.OpNext && len(args) < 1 {
		return nil, false
	}
	if d.Op == obj.OpMapUpdate || d.Op == obj.OpSend || d.Op == obj.OpStore {
		if len(args) < 2 && !d.RuntimeBound {
			return nil, false
		}
	}
	return p, true
}

func executeDispatchObject(fr *frame, plan interface{}) {
	p := plan.(*dispatchObjectPlan)
	sourceInfo := &p.source
	switch p.op {
	case obj.OpAlloc:
		a := p.aux.(creationAux)
		typ := a.Target
		t, pt := xtype.TypeOfType(typ.Elem()), xtype.TypeOfType(typ)
		if a.Heap {
			fr.setReg(p.result, xtype.New(t, pt))
			return
		}
		zero := reflect.Zero(typ.Elem())
		if v := fr.reg(p.result); v != nil {
			reflect.ValueOf(v).Elem().Set(zero)
		} else {
			fr.setReg(p.result, xtype.New(t, pt))
		}
	case obj.OpMakeChan:
		a := p.aux.(creationAux)
		typ := a.Target
		ct := typ
		if typ.ChanDir() != reflect.BothDir {
			ct = reflect.ChanOf(reflect.BothDir, typ.Elem())
		}
		n := asInt(fr.reg(p.a))
		if n < 0 {
			panic(fr.runtimeError(sourceInfo, "makechan: size out of range"))
		}
		ch := reflect.MakeChan(ct, n)
		if ct != typ {
			ch = ch.Convert(typ)
		}
		fr.setReg(p.result, ch.Interface())
	case obj.OpMakeMap:
		t := p.aux.(creationAux).Target
		if p.a < 0 {
			fr.setReg(p.result, reflect.MakeMap(t).Interface())
		} else {
			fr.setReg(p.result, reflect.MakeMapWithSize(t, asInt(fr.reg(p.a))).Interface())
		}
	case obj.OpMakeSlice:
		a := p.aux.(creationAux)
		n := asInt(fr.reg(p.a))
		if n < 0 || n >= maxMemLen {
			panic(fr.runtimeError(sourceInfo, "makeslice: len out of range"))
		}
		c := asInt(fr.reg(p.b))
		if c < 0 || c >= maxMemLen {
			panic(fr.runtimeError(sourceInfo, "makeslice: cap out of range"))
		}
		fr.setReg(p.result, reflect.MakeSlice(a.Target, n, c).Interface())
	case obj.OpRange:
		if p.aux.(rangeAux).Source.Kind() == reflect.String {
			fr.setReg(p.result, &stringIter{Reader: strings.NewReader(fr.string(p.a))})
		} else {
			fr.setReg(p.result, &mapIter{iter: reflect.ValueOf(fr.reg(p.a)).MapRange()})
		}
	case obj.OpNext:
		if p.aux.(nextAux).IsString {
			fr.setReg(p.result, fr.reg(p.a).(*stringIter).next())
		} else {
			fr.setReg(p.result, fr.reg(p.a).(*mapIter).next())
		}
	case obj.OpMapUpdate:
		setMapIndex(reflect.ValueOf(fr.reg(p.a)), fr.reg(p.b), fr.reg(p.c))
	case obj.OpField, obj.OpFieldAddr:
		a := p.aux.(fieldAux)
		var v interface{}
		var err error
		if p.op == obj.OpFieldAddr {
			if a.Cached && fr.reg(p.result) != nil && fr.reg(a.ReceiverCache) == fr.reg(p.a) {
				return
			}
			if a.Checked {
				v, err = checkedFieldAddrAt(fr.reg(p.a), a.Offset, a.Field, a.Source)
			} else {
				v, err = fieldAddrAt(fr.reg(p.a), a.Offset, a.Field)
			}
			if err == nil && a.Cached {
				fr.setReg(a.ReceiverCache, fr.reg(p.a))
			}
		} else {
			v, err = fieldX(fr.reg(p.a), a.Index)
		}
		if err != nil {
			panic(fr.runtimeError(sourceInfo, err.Error()))
		}
		fr.setReg(p.result, v)
	case obj.OpIndex, obj.OpIndexAddr:
		v := reflect.ValueOf(fr.reg(p.a))
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		if !v.IsValid() {
			panic(fr.runtimeError(sourceInfo, "invalid memory address or nil pointer dereference"))
		}
		idx := asBound(fr.reg(p.b))
		if !idx.ok || idx.n >= v.Len() {
			panicIndexBound(fr, sourceInfo, idx, v.Len())
		}
		if p.op == obj.OpIndexAddr {
			fr.setReg(p.result, v.Index(idx.n).Addr().Interface())
		} else {
			fr.setReg(p.result, v.Index(idx.n).Interface())
		}
	case obj.OpLookup:
		a := p.aux.(lookupAux)
		rv := reflect.ValueOf(fr.reg(p.a))
		if rv.Kind() == reflect.String {
			fr.setReg(p.result, rv.String()[asInt(fr.reg(p.b))])
			return
		}
		mv := rv.MapIndex(mapKeyValue(rv, fr.reg(p.b)))
		ok := mv.IsValid()
		var v value
		if ok {
			v = mv.Interface()
		} else {
			v = reflect.Zero(rv.Type().Elem()).Interface()
		}
		if a.CommaOk {
			fr.setReg(p.result, tuple{v, ok})
		} else {
			fr.setReg(p.result, v)
		}
	case obj.OpSlice:
		a := p.aux.(sliceAux)
		v := slice(fr, sourceInfo, sliceOperands{low: a.Low, high: a.High, max: a.Max}, a.MakeSliceCheck, p.a, p.b, p.c, p.d)
		if a.Target.Kind() == reflect.Slice && a.Target != reflect.SliceOf(a.Target.Elem()) {
			v = v.Convert(a.Target)
		}
		fr.setReg(p.result, v.Interface())
	case obj.OpSliceToArrayPointer:
		a := p.aux.(conversionAux)
		rv := reflect.ValueOf(fr.reg(p.a))
		if rv.Len() < a.Target.Elem().Len() {
			panic(fr.runtimeError(sourceInfo, fmt.Sprintf(errSliceToArrayPointer, rv.Len(), a.Target.Elem().Len())))
		}
		fr.setReg(p.result, rv.Convert(a.Target).Interface())
	case obj.OpSend:
		if fr.pfn.Interp.gcEnabled {
			fr.gcFrames()
		}
		ch := reflect.ValueOf(fr.reg(p.a))
		if fr.reg(p.b) == nil {
			ch.Send(reflect.New(ch.Type().Elem()).Elem())
		} else {
			ch.Send(reflect.ValueOf(fr.reg(p.b)))
		}
	case obj.OpStore:
		x, v := reflect.ValueOf(fr.reg(p.a)), reflect.ValueOf(fr.reg(p.b))
		if !x.IsValid() || x.IsNil() {
			panic(fr.runtimeError(sourceInfo, "invalid memory address or nil pointer dereference"))
		}
		if v.IsValid() {
			SetValue(x.Elem(), v)
		} else {
			SetValue(x.Elem(), reflect.Zero(x.Elem().Type()))
		}
	}
}

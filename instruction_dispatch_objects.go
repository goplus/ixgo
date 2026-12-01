//go:build instruction

package ixgo

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/visualfc/xtype"
)

type dispatchObjectPlan struct {
	op         instructionOpcode
	result     register
	a, b, c, d register
	aux        interface{}
	source     bytecodeSource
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
	case opAlloc, opMakeChan, opMakeMap, opMakeSlice, opRange, opNext, opMapUpdate,
		opField, opFieldAddr, opIndex, opIndexAddr, opLookup, opSlice,
		opSliceToArrayPointer, opSend, opStore:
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
	if d.Op == opField || d.Op == opFieldAddr {
		a := d.Aux.(fieldAux)
		if d.RuntimeBound {
			p.a = a.RuntimeSource
		} else if len(d.Args) == 0 {
			return nil, false
		}
		if d.RuntimeBound {
			p.result = d.RuntimeResult
		}
		if d.Op == opFieldAddr && a.Field == nil {
			return nil, false
		}
	}
	if d.Op == opIndex || d.Op == opIndexAddr {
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
	if d.Op == opLookup {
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
	if d.Op == opSlice {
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
	if d.Op == opSliceToArrayPointer && (d.Aux.(conversionAux).Target == nil || d.Aux.(conversionAux).Target.Kind() != reflect.Pointer || d.Aux.(conversionAux).Target.Elem().Kind() != reflect.Array) {
		return nil, false
	}
	if d.Op == opRange && len(args) < 1 {
		return nil, false
	}
	if d.Op == opNext && len(args) < 1 {
		return nil, false
	}
	if d.Op == opMapUpdate || d.Op == opSend || d.Op == opStore {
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
	case opAlloc:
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
	case opMakeChan:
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
	case opMakeMap:
		t := p.aux.(creationAux).Target
		if p.a < 0 {
			fr.setReg(p.result, reflect.MakeMap(t).Interface())
		} else {
			fr.setReg(p.result, reflect.MakeMapWithSize(t, asInt(fr.reg(p.a))).Interface())
		}
	case opMakeSlice:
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
	case opRange:
		if p.aux.(rangeAux).Source.Kind() == reflect.String {
			fr.setReg(p.result, &stringIter{Reader: strings.NewReader(fr.string(p.a))})
		} else {
			fr.setReg(p.result, &mapIter{iter: reflect.ValueOf(fr.reg(p.a)).MapRange()})
		}
	case opNext:
		if p.aux.(nextAux).IsString {
			fr.setReg(p.result, fr.reg(p.a).(*stringIter).next())
		} else {
			fr.setReg(p.result, fr.reg(p.a).(*mapIter).next())
		}
	case opMapUpdate:
		setMapIndex(reflect.ValueOf(fr.reg(p.a)), fr.reg(p.b), fr.reg(p.c))
	case opField, opFieldAddr:
		a := p.aux.(fieldAux)
		var v interface{}
		var err error
		if p.op == opFieldAddr {
			if a.Cached && fr.reg(p.result) != nil && fr.reg(a.ReceiverCache) == fr.reg(p.a) {
				return
			}
			v, err = fieldAddrAt(fr.reg(p.a), a.Offset, a.Field)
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
	case opIndex, opIndexAddr:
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
		if p.op == opIndexAddr {
			fr.setReg(p.result, v.Index(idx.n).Addr().Interface())
		} else {
			fr.setReg(p.result, v.Index(idx.n).Interface())
		}
	case opLookup:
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
	case opSlice:
		a := p.aux.(sliceAux)
		v := slice(fr, sourceInfo, sliceOperands{low: a.Low, high: a.High, max: a.Max}, a.MakeSliceCheck, p.a, p.b, p.c, p.d)
		if a.Target.Kind() == reflect.Slice && a.Target != reflect.SliceOf(a.Target.Elem()) {
			v = v.Convert(a.Target)
		}
		fr.setReg(p.result, v.Interface())
	case opSliceToArrayPointer:
		a := p.aux.(conversionAux)
		rv := reflect.ValueOf(fr.reg(p.a))
		if rv.Len() < a.Target.Elem().Len() {
			panic(fr.runtimeError(sourceInfo, fmt.Sprintf(errSliceToArrayPointer, rv.Len(), a.Target.Elem().Len())))
		}
		fr.setReg(p.result, rv.Convert(a.Target).Interface())
	case opSend:
		if fr.pfn.Interp.gcEnabled {
			fr.gcFrames()
		}
		ch := reflect.ValueOf(fr.reg(p.a))
		if fr.reg(p.b) == nil {
			ch.Send(reflect.New(ch.Type().Elem()).Elem())
		} else {
			ch.Send(reflect.ValueOf(fr.reg(p.b)))
		}
	case opStore:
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

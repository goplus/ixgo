//go:build instruction

package ixgo

import (
	"bytes"
	"reflect"
	"testing"
)

func TestBytecodeCompactLayout(t *testing.T) {
	size := reflect.TypeFor[bytecodeInstruction]().Size()
	if size > 256 {
		t.Fatalf("instruction descriptor is %d bytes", size)
	}
	t.Logf("instruction descriptor: %d bytes", size)
}

func TestBytecodeCompactPreservesV2(t *testing.T) {
	var a bytecodeAux
	codecPopulate(reflect.ValueOf(&a).Elem(), 0, false)
	for _, kind := range []string{"", "binaryOpAux", "phiAux", "jumpAux", "callAux", "instructionDebugRefAux", "unknown"} {
		a.Kind = kind
		packed := packBytecodeAux(a)
		got := packed.expand()
		if !reflect.DeepEqual(a, got) {
			t.Fatalf("lost fields for %q", kind)
		}
		old := bytecodeDataEncoder{budget: bytecodeCodecBudget}
		codecbytecodeAuxEncode(&old, &a)
		current := bytecodeDataEncoder{budget: bytecodeCodecBudget}
		codecPackedAuxEncode(&current, packed)
		if old.err != nil || current.err != nil || !bytes.Equal(old.data, current.data) {
			t.Fatalf("v2 encoding changed for %q", kind)
		}
	}
}

func TestBytecodeCompactDirectDecode(t *testing.T) {
	kinds := []string{"binaryOpAux", "unaryOpAux", "phiAux", "jumpAux", "ifAux", "returnAux", "extractAux", "nextAux", "fieldAux", "lookupAux", "indexAux", "sliceAux", "rangeAux", "typeAssertAux", "conversionAux", "creationAux", "sendAux", "storeAux", "mapUpdateAux", "panicAux", "closureAux", "callSiteAux", "callAux", "directCallAux", "externalCallAux", "dynamicCallAux", "closureCallAux", "invokeCallAux", "builtinCallAux", "bodyCallAux", "selectAux", "instructionDebugRefAux"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			// Populate each classified record through the public wire fields, retaining
			// only fields selected by the classification. Then exercise the direct path.
			var full bytecodeAux
			codecPopulate(reflect.ValueOf(&full).Elem(), 0, false)
			full.Kind = kind
			p := packBytecodeAux(bytecodeAux{Kind: kind})
			dst := reflect.ValueOf(p.data).Elem()
			src := reflect.ValueOf(full)
			for j := range dst.NumField() {
				dst.Field(j).Set(src.FieldByName(dst.Type().Field(j).Name))
			}
			want := p.expand()
			e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
			codecbytecodeAuxEncode(&e, &want)
			if e.err != nil {
				t.Fatal(e.err)
			}
			d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
			var got bytecodePackedAux
			codecPackedAuxDecode(&d, &got)
			if d.err != nil || d.off != len(e.data) {
				t.Fatalf("decode %v offset=%d", d.err, d.off)
			}
			if !reflect.DeepEqual(got.expand(), want) {
				t.Fatal("direct decoder lost fields")
			}
		})
	}
}

func TestBytecodeCompactFallbackDepth(t *testing.T) {
	value := bytecodeValue{Kind: "zero"}
	for range 123 {
		value = bytecodeValue{Env: []bytecodeValue{value}}
	}
	aux := bytecodeAux{Kind: "jumpAux", Values: [2]bytecodeValue{value, {}}}
	p := bytecodeProgram{Functions: []bytecodeFunction{{Code: []bytecodeInstruction{{Aux: packBytecodeAux(aux)}}}}}
	codecRoundTrip(t, p)
}

func TestBytecodeCompactBudgetParity(t *testing.T) {
	aux := bytecodeAux{Kind: "jumpAux"}
	p := bytecodeProgram{Functions: []bytecodeFunction{{Code: []bytecodeInstruction{{Aux: packBytecodeAux(aux)}}}}}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	codecbytecodeProgramEncode(&e, &p)
	if e.err != nil {
		t.Fatal(e.err)
	}
	d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
	var got bytecodeProgram
	codecbytecodeProgramDecode(&d, &got)
	if d.err != nil {
		t.Fatal(d.err)
	}
	if d.budget != e.budget {
		t.Fatalf("encode budget %d decode budget %d", e.budget, d.budget)
	}
}

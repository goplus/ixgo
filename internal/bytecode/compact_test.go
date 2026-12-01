package bytecode

import (
	"bytes"
	"reflect"
	"testing"
)

func TestBytecodeCompactLayout(t *testing.T) {
	size := reflect.TypeFor[Instruction]().Size()
	if size > 256 {
		t.Fatalf("instruction descriptor is %d bytes", size)
	}
	t.Logf("instruction descriptor: %d bytes", size)
}

func TestBytecodeCompactPreservesV2(t *testing.T) {
	var a Aux
	codecPopulate(reflect.ValueOf(&a).Elem(), 0, false)
	for _, kind := range []string{"", "binaryOpAux", "phiAux", "jumpAux", "callAux", "instructionDebugRefAux", "unknown"} {
		a.Kind = kind
		packed := PackAux(a)
		got := packed.Expand()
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
			var full Aux
			codecPopulate(reflect.ValueOf(&full).Elem(), 0, false)
			full.Kind = kind
			p := PackAux(Aux{Kind: kind})
			dst := reflect.ValueOf(p.Data).Elem()
			src := reflect.ValueOf(full)
			for j := range dst.NumField() {
				dst.Field(j).Set(src.FieldByName(dst.Type().Field(j).Name))
			}
			want := p.Expand()
			e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
			codecbytecodeAuxEncode(&e, &want)
			if e.err != nil {
				t.Fatal(e.err)
			}
			d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
			var got PackedAux
			codecPackedAuxDecode(&d, &got)
			if d.err != nil || d.off != len(e.data) {
				t.Fatalf("decode %v offset=%d", d.err, d.off)
			}
			if !reflect.DeepEqual(got.Expand(), want) {
				t.Fatal("direct decoder lost fields")
			}
		})
	}
}

func TestBytecodeCompactFallbackDepth(t *testing.T) {
	value := Value{Kind: "zero"}
	for range 123 {
		value = Value{Env: []Value{value}}
	}
	aux := Aux{Kind: "jumpAux", Values: [2]Value{value, {}}}
	p := Program{Functions: []Function{{Code: []Instruction{{Aux: PackAux(aux)}}}}}
	codecRoundTrip(t, p)
}

func TestBytecodeCompactBudgetParity(t *testing.T) {
	aux := Aux{Kind: "jumpAux"}
	p := Program{Functions: []Function{{Code: []Instruction{{Aux: PackAux(aux)}}}}}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	codecbytecodeProgramEncode(&e, &p)
	if e.err != nil {
		t.Fatal(e.err)
	}
	d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
	var got Program
	codecbytecodeProgramDecode(&d, &got)
	if d.err != nil {
		t.Fatal(d.err)
	}
	if d.budget != e.budget {
		t.Fatalf("encode budget %d decode budget %d", e.budget, d.budget)
	}
}

func TestBytecodeCompactBlocksRetainRecords(t *testing.T) {
	p := Program{Functions: []Function{{Code: make([]Instruction, 129)}}}
	for n := range p.Functions[0].Code {
		p.Functions[0].Code[n].Aux = PackAux(Aux{Kind: "jumpAux", JumpTarget: int32(n)})
	}
	data, err := Encode(&p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for n, d := range got.Functions[0].Code {
		if d.Aux.Expand().JumpTarget != int32(n) {
			t.Fatalf("record %d overwritten", n)
		}
	}
}

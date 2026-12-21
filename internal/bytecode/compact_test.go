package bytecode

import (
	"bytes"
	"encoding/binary"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo/internal/obj"
)

func TestUnmarshalCompactErrors(t *testing.T) {
	base, err := MarshalCompact(&Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		data       []byte
		want       string
		nilProgram bool
	}{
		{"nil program", base, "invalid compact image", true},
		{"short image", base[:compactHeader-1], "invalid compact image", false},
		{"bad magic", append([]byte("NOPE"), base[4:]...), "invalid compact image", false},
		{"bad version", func() []byte {
			b := append([]byte(nil), base...)
			binary.LittleEndian.PutUint16(b[4:6], compactVersion+1)
			return b
		}(), "unsupported compact image version", false},
		{"bad size", func() []byte {
			b := append([]byte(nil), base...)
			binary.LittleEndian.PutUint32(b[6:10], HeaderSize-1)
			return b
		}(), "invalid compact uncompressed size", false},
		{"bad stream", append(append([]byte(nil), base[:compactHeader]...), []byte("bad")...), "invalid compact stream", false},
		{"size mismatch", func() []byte {
			b := append([]byte(nil), base...)
			binary.LittleEndian.PutUint32(b[6:10], binary.LittleEndian.Uint32(b[6:10])+1)
			return b
		}(), "compact size mismatch", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p Program
			if tc.nilProgram {
				if err := UnmarshalCompact(tc.data, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if err := UnmarshalCompact(tc.data, &p); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("UnmarshalCompact error = %v, want %q", err, tc.want)
			}
		})
	}
	var p Program
	if err := UnmarshalCompact(base, &p); err != nil || p.Main != "main" {
		t.Fatalf("valid UnmarshalCompact = %#v, %v", p, err)
	}
}

func TestReadArtifactCompactValidAndFallback(t *testing.T) {
	p := &Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}}
	compact, err := MarshalCompact(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadArtifact(bytes.NewReader(compact))
	if err != nil || got.Main != p.Main {
		t.Fatalf("compact ReadArtifact = %#v, %v", got, err)
	}
	standard, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err = ReadArtifact(bytes.NewReader(standard))
	if err != nil || got.Main != p.Main {
		t.Fatalf("standard ReadArtifact = %#v, %v", got, err)
	}
}

type compactZeroReader struct{}

func (compactZeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

func TestReadArtifactCompactHeaderErrors(t *testing.T) {
	base, err := MarshalCompact(&Program{Version: Version, Main: "main", Packages: []Package{{Path: "main", Name: "main"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"truncated header", base[:compactHeader-1], "compact header"},
		{"invalid size", func() []byte {
			b := append([]byte(nil), base...)
			binary.LittleEndian.PutUint32(b[6:10], HeaderSize-1)
			return b
		}(), "invalid compact uncompressed size"},
		{"oversize input", append(base, make([]byte, MaxSize+(1<<20)+1)...), "compact image exceeds limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ReadArtifact(bytes.NewReader(tc.data)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ReadArtifact error = %v, want %q", err, tc.want)
			}
		})
	}
	var header [compactHeader]byte
	copy(header[:], compactMagic)
	binary.LittleEndian.PutUint16(header[4:6], compactVersion)
	binary.LittleEndian.PutUint32(header[6:10], HeaderSize)
	input := io.MultiReader(bytes.NewReader(header[:]), compactZeroReader{})
	if _, err := ReadArtifact(input); err == nil || !strings.Contains(err.Error(), "compact image exceeds limit") {
		t.Fatalf("small want with tail error = %v", err)
	}
}

func TestBytecodeCompactLayout(t *testing.T) {
	size := reflect.TypeFor[Instruction]().Size()
	if size > 256 {
		t.Fatalf("instruction descriptor is %d bytes", size)
	}
	t.Logf("instruction descriptor: %d bytes", size)
}

func TestBytecodeCompactPreservesV1(t *testing.T) {
	var a Aux
	codecPopulate(reflect.ValueOf(&a).Elem(), 0, false)
	for _, kind := range []AuxKind{AuxNone, AuxBinaryOp, AuxPhi, AuxJump, AuxCall, AuxInstructionDebugRef, AuxKind(255)} {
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
			t.Fatalf("v1 encoding changed for %q", kind)
		}
	}
}

func TestBytecodeCompactDirectDecode(t *testing.T) {
	kinds := []AuxKind{AuxBinaryOp, AuxUnaryOp, AuxPhi, AuxJump, AuxIf, AuxReturn, AuxExtract, AuxNext, AuxField, AuxLookup, AuxIndex, AuxSlice, AuxRange, AuxTypeAssert, AuxConversion, AuxCreation, AuxSend, AuxStore, AuxMapUpdate, AuxPanic, AuxClosure, AuxCallSite, AuxCall, AuxDirectCall, AuxExternalCall, AuxDynamicCall, AuxClosureCall, AuxInvokeCall, AuxBuiltinCall, AuxBodyCall, AuxSelect, AuxInstructionDebugRef}
	for _, kind := range kinds {
		t.Run(kind.String(), func(t *testing.T) {
			// Populate each classified record through the public wire fields, retaining
			// only fields selected by the classification. Then exercise the direct path.
			var full Aux
			codecPopulate(reflect.ValueOf(&full).Elem(), 0, false)
			full.Kind = kind
			p := PackAux(Aux{Kind: kind})
			dst := reflect.ValueOf(p.Data).Elem()
			src := reflect.ValueOf(full)
			for j := range dst.NumField() {
				name := dst.Type().Field(j).Name
				value := src.FieldByName(name)
				if !value.IsValid() {
					value = src.MethodByName(name).Call(nil)[0]
				}
				dst.Field(j).Set(value)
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
	value := Value{Kind: ValueZero}
	for range 123 {
		value = Value{Env: []Value{value}}
	}
	aux := Aux{Kind: AuxJump, Values: [2]Value{value, {}}}
	p := Program{Functions: []Function{{Code: []Instruction{{Aux: PackAux(aux)}}}}}
	codecRoundTrip(t, p)
}

func TestBytecodeCompactBudgetParity(t *testing.T) {
	aux := Aux{Kind: AuxJump}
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
		p.Functions[0].Code[n].Aux = PackAux(Aux{Kind: AuxJump, JumpTarget: int32(n)})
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

func TestValidatePackedControl(t *testing.T) {
	f := Function{Blocks: []int{0, 1}}
	for _, tc := range []struct {
		op    obj.Opcode
		a     PackedAux
		valid bool
	}{
		{obj.OpJump, PackedAux{AuxJump, &PackedJump{1}}, true},
		{obj.OpIf, PackedAux{AuxIf, &PackedIf{Targets: [2]int32{1, 0}, Constant: [2]bool{true}, Condition: true}}, true},
		{obj.OpExtract, PackedAux{AuxExtract, &PackedExtract{0}}, true},
		{obj.OpJump, PackedAux{AuxJump, &PackedJump{2}}, false},
		{obj.OpIf, PackedAux{AuxIf, &PackedIf{Targets: [2]int32{1, -1}}}, false},
		{obj.OpExtract, PackedAux{AuxExtract, &PackedExtract{-1}}, false},
		{obj.OpJump, PackedAux{AuxJump, &PackedExtract{0}}, false},
		{obj.OpJump, PackedAux{AuxIf, &PackedJump{1}}, false},
		{obj.OpJump, PackedAux{AuxJump, (*PackedJump)(nil)}, false},
		{obj.OpJump, PackAux(Aux{Kind: AuxJump, Type: 1}), false},
	} {
		if err := validateBytecodeInstruction(&Program{}, &f, Instruction{Op: tc.op, Aux: tc.a}, 0); (err == nil) != tc.valid {
			t.Errorf("%s with %#v: err=%v, want valid=%v", tc.op, tc.a, err, tc.valid)
		}
	}
}

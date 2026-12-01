//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func codecRoundTrip(t *testing.T, p bytecodeProgram) []byte {
	t.Helper()
	data, err := encodeBytecodeProgram(&p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeBytecodeProgram(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Fatalf("codec round trip differs:\ngot %#v\nwant %#v", got, p)
	}
	again, err := encodeBytecodeProgram(&got)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatalf("non-deterministic encoding: %v", err)
	}
	return data
}

func TestBytecodeCodecRoundTrip(t *testing.T) {
	codecRoundTrip(t, bytecodeProgram{})
	codecRoundTrip(t, bytecodeProgram{
		Version:          bytecodeVersion,
		FileSet:          json.RawMessage{},
		RuntimeTypeNames: []bytecodeRuntimeName{},
		Externals:        []bytecodeExternal{},
		Members:          []bytecodeMember{},
		Packages:         []bytecodePackage{},
		Functions: []bytecodeFunction{{
			Stack:       []bytecodeValue{{Env: []bytecodeValue{}}},
			GCRegs:      [][]register{nil, {}, {0, -1, math.MaxInt, math.MinInt}},
			ClearRanges: [][2]register{{-1, 10}},
			Numeric:     &bytecodeNumericInput{Types: map[register]bytecodeTypeID{}},
			Memo:        &bytecodeMemoDescription{Receiver: &bytecodeMemoReceiver{Fields: [][]int{nil, {}, {1}}}},
		}},
		Types: bytecodeTypeTable{Types: []bytecodeTypeNode{{Receiver: &bytecodeTypeVar{}}}},
	})
	codecRoundTrip(t, bytecodeProgram{
		FileSet: json.RawMessage{0, 0x80, 0xff},
		Functions: []bytecodeFunction{{
			Numeric: &bytecodeNumericInput{Types: map[register]bytecodeTypeID{-1: math.MaxUint32, math.MinInt: 0, math.MaxInt: 1}},
			Stack:   []bytecodeValue{{Bits: math.MaxUint64, Imag: math.MaxUint64, Text: "\x00\xff中文"}},
		}},
	})
}

// Populate every reachable wire field, including arrays and nested containers.
// This also catches schema additions that have not been added to the codec.
func codecPopulate(v reflect.Value, depth int, empty bool) {
	if depth > 16 {
		return
	}
	if v.Type() == reflect.TypeFor[bytecodePackedAux]() {
		var a bytecodeAux
		codecPopulate(reflect.ValueOf(&a).Elem(), depth+1, empty)
		v.Set(reflect.ValueOf(packBytecodeAux(a)))
		return
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			codecPopulate(v.Field(i), depth+1, empty)
		}
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		codecPopulate(v.Elem(), depth+1, empty)
	case reflect.Slice:
		n := 2
		if empty {
			n = 0
		}
		v.Set(reflect.MakeSlice(v.Type(), n, n))
		for i := range n {
			codecPopulate(v.Index(i), depth+1, empty)
		}
	case reflect.Array:
		for i := range v.Len() {
			codecPopulate(v.Index(i), depth+1, empty)
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		if !empty {
			k := reflect.New(v.Type().Key()).Elem()
			x := reflect.New(v.Type().Elem()).Elem()
			codecPopulate(k, depth+1, empty)
			codecPopulate(x, depth+1, empty)
			v.SetMapIndex(k, x)
		}
	case reflect.String:
		v.SetString("codec\x00测试")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(-17)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(173)
	default:
		panic("unsupported wire type: " + v.Type().String())
	}
}

func TestBytecodeCodecAllFields(t *testing.T) {
	for _, empty := range []bool{false, true} {
		var p bytecodeProgram
		codecPopulate(reflect.ValueOf(&p).Elem(), 0, empty)
		codecRoundTrip(t, p)
	}
}

func TestBytecodeCodecExport(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("codec.go", executionDescriptionSource)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	data := codecRoundTrip(t, b.program)
	text, err := json.Marshal(b.program)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) >= len(text) {
		t.Fatalf("binary %d bytes is not smaller than JSON %d bytes", len(data), len(text))
	}
	t.Logf("binary %d bytes; JSON %d bytes", len(data), len(text))
}

func TestBytecodeCodecBadInput(t *testing.T) {
	if _, err := encodeBytecodeProgram(nil); err == nil {
		t.Fatal("accepted nil program")
	}
	var p bytecodeProgram
	codecPopulate(reflect.ValueOf(&p).Elem(), 0, false)
	data := codecRoundTrip(t, p)
	for n := range len(data) {
		if _, err := decodeBytecodeProgram(data[:n]); err == nil {
			t.Fatalf("accepted truncated payload at %d", n)
		}
	}
	unknown := binary.AppendUvarint(nil, uint64(1)<<63)
	for _, bad := range [][]byte{
		nil,
		{0x80},
		{0x80, 0},
		bytes.Repeat([]byte{0xff}, 11),
		unknown,
		append(append([]byte(nil), data...), 0),
		make([]byte, maxBytecodeSize+1),
		// Field zero is a slice; reject a huge length before allocation.
		append([]byte{1}, binary.AppendUvarint(nil, math.MaxUint64)...),
	} {
		if _, err := decodeBytecodeProgram(bad); err == nil {
			t.Fatalf("accepted bad payload (length %d)", len(bad))
		}
	}
	// Resource limits apply to encoding as well as hostile decoding.
	value := bytecodeValue{Kind: "leaf"}
	for range bytecodeCodecDepth + 1 {
		value = bytecodeValue{Env: []bytecodeValue{value}}
	}
	p = bytecodeProgram{Functions: []bytecodeFunction{{Stack: []bytecodeValue{value}}}}
	if _, err := encodeBytecodeProgram(&p); err == nil {
		t.Fatal("accepted excessive recursion")
	}
	rng := rand.New(rand.NewSource(1))
	for range 5000 {
		bad := make([]byte, rng.Intn(256))
		_, _ = rng.Read(bad)
		_, _ = decodeBytecodeProgram(bad)
	}
}

func TestBytecodeCodecBounds(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(*bytecodeDataDecoder)
		data []byte
	}{
		{"integer overflow", func(d *bytecodeDataDecoder) { var v uint16; codecuint16Decode(d, &v) }, binary.AppendUvarint(nil, 1<<16)},
		{"invalid bool", func(d *bytecodeDataDecoder) { var v bool; codecboolDecode(d, &v) }, []byte{2}},
		{"invalid pointer", func(d *bytecodeDataDecoder) { var v *bytecodeTypeVar; codec_bytecodeTypeVarDecode(d, &v) }, []byte{2}},
		{"duplicate key", func(d *bytecodeDataDecoder) {
			var v map[register]bytecodeTypeID
			codecmap_register_bytecodeTypeIDDecode(d, &v)
		}, []byte{3, 0, 1, 0, 2}},
		{"allocation budget", func(d *bytecodeDataDecoder) { var v []bytecodeFunction; codec__bytecodeFunctionDecode(d, &v) }, append([]byte{2}, make([]byte, 10)...)},
		{"recursion limit", func(d *bytecodeDataDecoder) { var v bytecodeValue; codecbytecodeValueDecode(d, &v) }, append(bytes.Repeat([]byte{64, 2}, bytecodeCodecDepth+1), 0)},
		{"node limit", func(d *bytecodeDataDecoder) {
			d.nodes = bytecodeCodecNodes
			var v bytecodeValue
			codecbytecodeValueDecode(d, &v)
		}, []byte{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := bytecodeDataDecoder{data: tc.data, budget: 1}
			if tc.name != "allocation budget" {
				d.budget = bytecodeCodecBudget
			}
			tc.run(&d)
			if d.err == nil {
				t.Fatal("accepted bad input")
			}
		})
	}
}

func FuzzBytecodeCodec(f *testing.F) {
	f.Add([]byte{0})
	p := bytecodeProgram{Version: bytecodeVersion, Functions: []bytecodeFunction{{Name: "test", GCRegs: [][]register{nil, {}, {1, -1}}}}}
	data, err := encodeBytecodeProgram(&p)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(data)
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := decodeBytecodeProgram(data)
		if err != nil {
			return
		}
		codecRoundTrip(t, p)
	})
}

func BenchmarkBytecodeCodec(b *testing.B) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("codec.go", executionDescriptionSource)
	if err != nil {
		b.Fatal(err)
	}
	defer i.UnsafeRelease()
	program, err := i.ExportBytecode()
	if err != nil {
		b.Fatal(err)
	}
	p := &program.program
	data, err := encodeBytecodeProgram(p)
	if err != nil {
		b.Fatal(err)
	}
	text, err := json.Marshal(p)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("binary/encode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := encodeBytecodeProgram(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("json/encode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := json.Marshal(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("binary/decode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := decodeBytecodeProgram(data); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("json/decode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			var dst bytecodeProgram
			if err := json.Unmarshal(text, &dst); err != nil {
				b.Fatal(err)
			}
		}
	})
}

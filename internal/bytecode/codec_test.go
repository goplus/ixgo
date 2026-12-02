package bytecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func codecRoundTrip(t *testing.T, p Program) []byte {
	t.Helper()
	data, err := Encode(&p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Fatalf("codec round trip differs:\ngot %#v\nwant %#v", got, p)
	}
	again, err := Encode(&got)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatalf("non-deterministic encoding: %v", err)
	}
	return data
}

func TestBytecodeCodecRoundTrip(t *testing.T) {
	codecRoundTrip(t, Program{})
	codecRoundTrip(t, Program{
		Version:          Version,
		FileSet:          json.RawMessage{},
		RuntimeTypeNames: []RuntimeName{},
		Externals:        []External{},
		Members:          []Member{},
		Packages:         []Package{},
		Functions: []Function{{
			Stack:       []Value{{Env: []Value{}}},
			GCRegs:      [][]obj.Register{nil, {}, {0, -1, math.MaxInt, math.MinInt}},
			ClearRanges: [][2]obj.Register{{-1, 10}},
			Numeric:     &NumericInput{Types: map[obj.Register]TypeID{}},
			Memo:        &MemoDescription{Receiver: &MemoReceiver{Fields: [][]int{nil, {}, {1}}}},
		}},
		Types: TypeTable{Types: []TypeNode{{Receiver: &TypeVar{}}}},
	})
	codecRoundTrip(t, Program{
		FileSet: json.RawMessage{0, 0x80, 0xff},
		Functions: []Function{{
			Numeric: &NumericInput{Types: map[obj.Register]TypeID{-1: math.MaxUint32, math.MinInt: 0, math.MaxInt: 1}},
			Stack:   []Value{{Bits: math.MaxUint64, Imag: math.MaxUint64, Text: "\x00\xff中文"}},
		}},
	})
}

// Populate every reachable wire field, including arrays and nested containers.
// This also catches schema additions that have not been added to the codec.
func codecPopulate(v reflect.Value, depth int, empty bool) {
	if depth > 16 {
		return
	}
	if v.Type() == reflect.TypeFor[PackedAux]() {
		var a Aux
		codecPopulate(reflect.ValueOf(&a).Elem(), depth+1, empty)
		v.Set(reflect.ValueOf(PackAux(a)))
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
		var p Program
		codecPopulate(reflect.ValueOf(&p).Elem(), 0, empty)
		codecRoundTrip(t, p)
	}
}

func TestBytecodeCodecBadInput(t *testing.T) {
	if _, err := Encode(nil); err == nil {
		t.Fatal("accepted nil program")
	}
	var p Program
	codecPopulate(reflect.ValueOf(&p).Elem(), 0, false)
	data := codecRoundTrip(t, p)
	for n := range len(data) {
		if _, err := Decode(data[:n]); err == nil {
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
		make([]byte, MaxSize+1),
		// Field zero is a slice; reject a huge length before allocation.
		append([]byte{1}, binary.AppendUvarint(nil, math.MaxUint64)...),
	} {
		if _, err := Decode(bad); err == nil {
			t.Fatalf("accepted bad payload (length %d)", len(bad))
		}
	}
	// Resource limits apply to encoding as well as hostile decoding.
	value := Value{Kind: ValueKind(255)}
	for range bytecodeCodecDepth + 1 {
		value = Value{Env: []Value{value}}
	}
	p = Program{Functions: []Function{{Stack: []Value{value}}}}
	if _, err := Encode(&p); err == nil {
		t.Fatal("accepted excessive recursion")
	}
	rng := rand.New(rand.NewSource(1))
	for range 5000 {
		bad := make([]byte, rng.Intn(256))
		_, _ = rng.Read(bad)
		_, _ = Decode(bad)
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
		{"invalid pointer", func(d *bytecodeDataDecoder) { var v *TypeVar; codec_bytecodeTypeVarDecode(d, &v) }, []byte{2}},
		{"duplicate key", func(d *bytecodeDataDecoder) {
			var v map[obj.Register]TypeID
			codecmap_register_bytecodeTypeIDDecode(d, &v)
		}, []byte{3, 0, 1, 0, 2}},
		{"allocation budget", func(d *bytecodeDataDecoder) { var v []Function; codec__bytecodeFunctionDecode(d, &v) }, append([]byte{2}, make([]byte, 10)...)},
		{"recursion limit", func(d *bytecodeDataDecoder) { var v Value; codecbytecodeValueDecode(d, &v) }, append(bytes.Repeat([]byte{64, 2}, bytecodeCodecDepth+1), 0)},
		{"node limit", func(d *bytecodeDataDecoder) {
			d.nodes = bytecodeCodecNodes
			var v Value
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
	p := Program{Version: Version, Functions: []Function{{Name: "test", GCRegs: [][]obj.Register{nil, {}, {1, -1}}}}}
	data, err := Encode(&p)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(data)
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := Decode(data)
		if err != nil {
			return
		}
		codecRoundTrip(t, p)
	})
}

// These hashes pin the v1 payload layout, including integer type kinds.
func TestBytecodeV1Golden(t *testing.T) {
	for _, tc := range []struct {
		empty  bool
		length int
		hash   string
	}{
		{false, 12560, "1a6d891542754d77734e5773e548855e334c81a6e6b9e8fcc21f58cdc81b0dfd"},
		{true, 82, "4c5b344ae977e484e93836747cfa779dea5aeea349d4f842b8deeb6ffe8c8f0e"},
	} {
		var p Program
		codecPopulate(reflect.ValueOf(&p).Elem(), 0, tc.empty)
		data, err := Encode(&p)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != tc.length || fmt.Sprintf("%x", sha256.Sum256(data)) != tc.hash {
			t.Fatalf("v1 encoding changed: empty=%v length=%d hash=%x", tc.empty, len(data), sha256.Sum256(data))
		}
	}
}

func TestKindIntegerEncoding(t *testing.T) {
	tests := []struct {
		name      string
		last      uint8
		fieldBit  byte
		makeValue func(uint8) any
		encode    func(*bytecodeDataEncoder, any)
		decode    func(*bytecodeDataDecoder) any
	}{
		{"aux", uint8(AuxInstructionDebugRef), 1, func(k uint8) any { return Aux{Kind: AuxKind(k)} }, func(e *bytecodeDataEncoder, v any) { a := v.(Aux); codecbytecodeAuxEncode(e, &a) }, func(d *bytecodeDataDecoder) any { var a Aux; codecbytecodeAuxDecode(d, &a); return a }},
		{"value", uint8(ValueExternal), 1, func(k uint8) any { return Value{Kind: ValueKind(k)} }, func(e *bytecodeDataEncoder, v any) { a := v.(Value); codecbytecodeValueEncode(e, &a) }, func(d *bytecodeDataDecoder) any { var a Value; codecbytecodeValueDecode(d, &a); return a }},
		{"member", uint8(MemberType), 4, func(k uint8) any { return Member{Kind: MemberKind(k)} }, func(e *bytecodeDataEncoder, v any) { a := v.(Member); codecbytecodeMemberEncode(e, &a) }, func(d *bytecodeDataDecoder) any { var a Member; codecbytecodeMemberDecode(d, &a); return a }},
		{"debug", uint8(DebugObjectConst), 1, func(k uint8) any { return DebugObject{Kind: DebugObjectKind(k)} }, func(e *bytecodeDataEncoder, v any) { a := v.(DebugObject); codecbytecodeDebugObjectEncode(e, &a) }, func(d *bytecodeDataDecoder) any { var a DebugObject; codecbytecodeDebugObjectDecode(d, &a); return a }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k := uint8(0); k <= tc.last; k++ {
				v := tc.makeValue(k)
				e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
				tc.encode(&e, v)
				want := []byte{tc.fieldBit, k}
				if k == 0 {
					want = []byte{0}
				}
				if e.err != nil || !bytes.Equal(e.data, want) {
					t.Fatalf("kind %d: %x, %v", k, e.data, e.err)
				}
				d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
				got := tc.decode(&d)
				if d.err != nil || !reflect.DeepEqual(got, v) {
					t.Fatalf("kind %d: %#v, %v", k, got, d.err)
				}
				kind := reflect.ValueOf(v).FieldByName("Kind").Interface().(fmt.Stringer)
				if kind.String() == "unknown" {
					t.Fatalf("missing kind name %d", k)
				}
			}
			if reflect.ValueOf(tc.makeValue(255)).FieldByName("Kind").Interface().(fmt.Stringer).String() != "unknown" {
				t.Fatal("unknown kind diagnostic")
			}
			d := bytecodeDataDecoder{data: []byte{tc.fieldBit, 0x80, 2}, budget: bytecodeCodecBudget}
			tc.decode(&d)
			if d.err == nil {
				t.Fatal("accepted overflowing kind")
			}
		})
	}
}

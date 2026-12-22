package bytecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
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
		FileSet:          []byte{},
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
		Types: TypeTable{Types: []TypeNode{{Receiver: 1}}},
	})
	codecRoundTrip(t, Program{
		FileSet: []byte{0, 0x80, 0xff},
		Functions: []Function{{
			Numeric: &NumericInput{Types: map[obj.Register]TypeID{-1: math.MaxUint32, math.MinInt: 0, math.MaxInt: 1}},
			Stack:   []Value{{Bits: math.MaxUint64, Imag: math.MaxUint64, Text: "\x00\xff中文"}},
		}},
	})
}

// Populate every reachable wire field, including arrays and nested containers.
// This also catches schema additions that have not been added to the codec.
func codecPopulate(v reflect.Value, depth int, empty bool) {
	if v.Type() == reflect.TypeFor[AuxFlags]() {
		v.SetUint(uint64(173 & auxKnownFlags))
		return
	}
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

// These hashes pin the current v1 payload layout, including integer type kinds
// and split method receiver/signature fields.
func TestBytecodeV1Golden(t *testing.T) {
	for _, tc := range []struct {
		empty  bool
		length int
		hash   string
	}{
		{false, 12478, "88fb81965697971c9ca92c1f73b92f54109c4923a6667b8ef09d82122fe55c11"},
		{true, 82, "4c5b344ae977e484e93836747cfa779dea5aeea349d4f842b8deeb6ffe8c8f0e"},
	} {
		var p Program
		codecPopulate(reflect.ValueOf(&p).Elem(), 0, tc.empty)
		// Keep the original layout pinned when newer optional fields are absent.
		for i := range p.Functions {
			p.Functions[i].CallRoots = nil
			p.Functions[i].GCPlan = nil
			p.Functions[i].EntryPos = token.NoPos
			p.Functions[i].Trace = nil
		}
		for i := range p.Globals {
			p.Globals[i].Host = false
			p.Globals[i].Binding = ""
		}
		for i := range p.Externals {
			p.Externals[i].Link = false
		}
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
		{"debug", uint8(DebugObjectBuiltin), 1, func(k uint8) any { return DebugObject{Kind: DebugObjectKind(k)} }, func(e *bytecodeDataEncoder, v any) { a := v.(DebugObject); codecbytecodeDebugObjectEncode(e, &a) }, func(d *bytecodeDataDecoder) any { var a DebugObject; codecbytecodeDebugObjectDecode(d, &a); return a }},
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

func TestCodecPrimitiveAndRecordBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		value  any
		encode func(*bytecodeDataEncoder, any)
		decode func(*bytecodeDataDecoder, any)
	}{
		{"codecbytecodeProgram", new(Program), func(e *bytecodeDataEncoder, v any) { codecbytecodeProgramEncode(e, v.(*Program)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeProgramDecode(d, v.(*Program)) }},
		{"codec__bytecodeRuntimeName", new([]RuntimeName), func(e *bytecodeDataEncoder, v any) { codec__bytecodeRuntimeNameEncode(e, v.(*[]RuntimeName)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeRuntimeNameDecode(d, v.(*[]RuntimeName)) }},
		{"codecbytecodeRuntimeName", new(RuntimeName), func(e *bytecodeDataEncoder, v any) { codecbytecodeRuntimeNameEncode(e, v.(*RuntimeName)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeRuntimeNameDecode(d, v.(*RuntimeName)) }},
		{"codecbytecodeTypeID", new(TypeID), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypeIDEncode(e, v.(*TypeID)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypeIDDecode(d, v.(*TypeID)) }},
		{"codecstring", new(string), func(e *bytecodeDataEncoder, v any) { codecstringEncode(e, v.(*string)) }, func(d *bytecodeDataDecoder, v any) { codecstringDecode(d, v.(*string)) }},
		{"codecBytes", new([]byte), func(e *bytecodeDataEncoder, v any) { codecBytesEncode(e, v.(*[]byte)) }, func(d *bytecodeDataDecoder, v any) { codecBytesDecode(d, v.(*[]byte)) }},
		{"codecbyte", new(byte), func(e *bytecodeDataEncoder, v any) { codecbyteEncode(e, v.(*byte)) }, func(d *bytecodeDataDecoder, v any) { codecbyteDecode(d, v.(*byte)) }},
		{"codec__bytecodeExternal", new([]External), func(e *bytecodeDataEncoder, v any) { codec__bytecodeExternalEncode(e, v.(*[]External)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeExternalDecode(d, v.(*[]External)) }},
		{"codecbytecodeExternal", new(External), func(e *bytecodeDataEncoder, v any) { codecbytecodeExternalEncode(e, v.(*External)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeExternalDecode(d, v.(*External)) }},
		{"codec__bytecodeMember", new([]Member), func(e *bytecodeDataEncoder, v any) { codec__bytecodeMemberEncode(e, v.(*[]Member)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeMemberDecode(d, v.(*[]Member)) }},
		{"codecbytecodeMember", new(Member), func(e *bytecodeDataEncoder, v any) { codecbytecodeMemberEncode(e, v.(*Member)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeMemberDecode(d, v.(*Member)) }},
		{"codecint", new(int), func(e *bytecodeDataEncoder, v any) { codecintEncode(e, v.(*int)) }, func(d *bytecodeDataDecoder, v any) { codecintDecode(d, v.(*int)) }},
		{"codecMode", new(Mode), func(e *bytecodeDataEncoder, v any) { codecModeEncode(e, v.(*Mode)) }, func(d *bytecodeDataDecoder, v any) { codecModeDecode(d, v.(*Mode)) }},
		{"codec__bytecodePackage", new([]Package), func(e *bytecodeDataEncoder, v any) { codec__bytecodePackageEncode(e, v.(*[]Package)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodePackageDecode(d, v.(*[]Package)) }},
		{"codecbytecodePackage", new(Package), func(e *bytecodeDataEncoder, v any) { codecbytecodePackageEncode(e, v.(*Package)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodePackageDecode(d, v.(*Package)) }},
		{"codecbool", new(bool), func(e *bytecodeDataEncoder, v any) { codecboolEncode(e, v.(*bool)) }, func(d *bytecodeDataDecoder, v any) { codecboolDecode(d, v.(*bool)) }},
		{"codecbytecodeTypeTable", new(TypeTable), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypeTableEncode(e, v.(*TypeTable)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypeTableDecode(d, v.(*TypeTable)) }},
		{"codec__bytecodeTypeNode", new([]TypeNode), func(e *bytecodeDataEncoder, v any) { codec__bytecodeTypeNodeEncode(e, v.(*[]TypeNode)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeTypeNodeDecode(d, v.(*[]TypeNode)) }},
		{"codecbytecodeTypeNode", new(TypeNode), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypeNodeEncode(e, v.(*TypeNode)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypeNodeDecode(d, v.(*TypeNode)) }},
		{"codecint64", new(int64), func(e *bytecodeDataEncoder, v any) { codecint64Encode(e, v.(*int64)) }, func(d *bytecodeDataDecoder, v any) { codecint64Decode(d, v.(*int64)) }},
		{"codec__bytecodeTypeVar", new([]TypeVar), func(e *bytecodeDataEncoder, v any) { codec__bytecodeTypeVarEncode(e, v.(*[]TypeVar)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeTypeVarDecode(d, v.(*[]TypeVar)) }},
		{"codecbytecodeTypeVar", new(TypeVar), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypeVarEncode(e, v.(*TypeVar)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypeVarDecode(d, v.(*TypeVar)) }},
		{"codec_bytecodeTypeVar", new(*TypeVar), func(e *bytecodeDataEncoder, v any) { codec_bytecodeTypeVarEncode(e, v.(**TypeVar)) }, func(d *bytecodeDataDecoder, v any) { codec_bytecodeTypeVarDecode(d, v.(**TypeVar)) }},
		{"codec__bytecodeTypeMethod", new([]TypeMethod), func(e *bytecodeDataEncoder, v any) { codec__bytecodeTypeMethodEncode(e, v.(*[]TypeMethod)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeTypeMethodDecode(d, v.(*[]TypeMethod)) }},
		{"codecbytecodeTypeMethod", new(TypeMethod), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypeMethodEncode(e, v.(*TypeMethod)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypeMethodDecode(d, v.(*TypeMethod)) }},
		{"codec__bytecodeTypeID", new([]TypeID), func(e *bytecodeDataEncoder, v any) { codec__bytecodeTypeIDEncode(e, v.(*[]TypeID)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeTypeIDDecode(d, v.(*[]TypeID)) }},
		{"codec__bytecodeTypePackage", new([]TypePackage), func(e *bytecodeDataEncoder, v any) { codec__bytecodeTypePackageEncode(e, v.(*[]TypePackage)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeTypePackageDecode(d, v.(*[]TypePackage)) }},
		{"codecbytecodeTypePackage", new(TypePackage), func(e *bytecodeDataEncoder, v any) { codecbytecodeTypePackageEncode(e, v.(*TypePackage)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeTypePackageDecode(d, v.(*TypePackage)) }},
		{"codec__bytecodeFunction", new([]Function), func(e *bytecodeDataEncoder, v any) { codec__bytecodeFunctionEncode(e, v.(*[]Function)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeFunctionDecode(d, v.(*[]Function)) }},
		{"codecbytecodeFunction", new(Function), func(e *bytecodeDataEncoder, v any) { codecbytecodeFunctionEncode(e, v.(*Function)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeFunctionDecode(d, v.(*Function)) }},
		{"codec_bytecodeMemoDescription", new(*MemoDescription), func(e *bytecodeDataEncoder, v any) { codec_bytecodeMemoDescriptionEncode(e, v.(**MemoDescription)) }, func(d *bytecodeDataDecoder, v any) { codec_bytecodeMemoDescriptionDecode(d, v.(**MemoDescription)) }},
		{"codecbytecodeMemoDescription", new(MemoDescription), func(e *bytecodeDataEncoder, v any) { codecbytecodeMemoDescriptionEncode(e, v.(*MemoDescription)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeMemoDescriptionDecode(d, v.(*MemoDescription)) }},
		{"codecuint8", new(uint8), func(e *bytecodeDataEncoder, v any) { codecuint8Encode(e, v.(*uint8)) }, func(d *bytecodeDataDecoder, v any) { codecuint8Decode(d, v.(*uint8)) }},
		{"codec__int", new([]int), func(e *bytecodeDataEncoder, v any) { codec__intEncode(e, v.(*[]int)) }, func(d *bytecodeDataDecoder, v any) { codec__intDecode(d, v.(*[]int)) }},
		{"codec_bytecodeMemoReceiver", new(*MemoReceiver), func(e *bytecodeDataEncoder, v any) { codec_bytecodeMemoReceiverEncode(e, v.(**MemoReceiver)) }, func(d *bytecodeDataDecoder, v any) { codec_bytecodeMemoReceiverDecode(d, v.(**MemoReceiver)) }},
		{"codecbytecodeMemoReceiver", new(MemoReceiver), func(e *bytecodeDataEncoder, v any) { codecbytecodeMemoReceiverEncode(e, v.(*MemoReceiver)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeMemoReceiverDecode(d, v.(*MemoReceiver)) }},
		{"codec____int", new([][]int), func(e *bytecodeDataEncoder, v any) { codec____intEncode(e, v.(*[][]int)) }, func(d *bytecodeDataDecoder, v any) { codec____intDecode(d, v.(*[][]int)) }},
		{"codec__bool", new([]bool), func(e *bytecodeDataEncoder, v any) { codec__boolEncode(e, v.(*[]bool)) }, func(d *bytecodeDataDecoder, v any) { codec__boolDecode(d, v.(*[]bool)) }},
		{"codec__uint32", new([]uint32), func(e *bytecodeDataEncoder, v any) { codec__uint32Encode(e, v.(*[]uint32)) }, func(d *bytecodeDataDecoder, v any) { codec__uint32Decode(d, v.(*[]uint32)) }},
		{"codecuint32", new(uint32), func(e *bytecodeDataEncoder, v any) { codecuint32Encode(e, v.(*uint32)) }, func(d *bytecodeDataDecoder, v any) { codecuint32Decode(d, v.(*uint32)) }},
		{"codec__bytecodeMemoReceiverUpdate", new([]MemoReceiverUpdate), func(e *bytecodeDataEncoder, v any) {
			codec__bytecodeMemoReceiverUpdateEncode(e, v.(*[]MemoReceiverUpdate))
		}, func(d *bytecodeDataDecoder, v any) {
			codec__bytecodeMemoReceiverUpdateDecode(d, v.(*[]MemoReceiverUpdate))
		}},
		{"codecbytecodeMemoReceiverUpdate", new(MemoReceiverUpdate), func(e *bytecodeDataEncoder, v any) { codecbytecodeMemoReceiverUpdateEncode(e, v.(*MemoReceiverUpdate)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeMemoReceiverUpdateDecode(d, v.(*MemoReceiverUpdate)) }},
		{"codectoken_Token", new(token.Token), func(e *bytecodeDataEncoder, v any) { codectoken_TokenEncode(e, v.(*token.Token)) }, func(d *bytecodeDataDecoder, v any) { codectoken_TokenDecode(d, v.(*token.Token)) }},
		{"codec__register", new([]obj.Register), func(e *bytecodeDataEncoder, v any) { codec__registerEncode(e, v.(*[]obj.Register)) }, func(d *bytecodeDataDecoder, v any) { codec__registerDecode(d, v.(*[]obj.Register)) }},
		{"codecregister", new(obj.Register), func(e *bytecodeDataEncoder, v any) { codecregisterEncode(e, v.(*obj.Register)) }, func(d *bytecodeDataDecoder, v any) { codecregisterDecode(d, v.(*obj.Register)) }},
		{"codec__bytecodeValue", new([]Value), func(e *bytecodeDataEncoder, v any) { codec__bytecodeValueEncode(e, v.(*[]Value)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeValueDecode(d, v.(*[]Value)) }},
		{"codecbytecodeValue", new(Value), func(e *bytecodeDataEncoder, v any) { codecbytecodeValueEncode(e, v.(*Value)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeValueDecode(d, v.(*Value)) }},
		{"codecuint64", new(uint64), func(e *bytecodeDataEncoder, v any) { codecuint64Encode(e, v.(*uint64)) }, func(d *bytecodeDataDecoder, v any) { codecuint64Decode(d, v.(*uint64)) }},
		{"codec__bytecodeInstruction", new([]Instruction), func(e *bytecodeDataEncoder, v any) { codec__bytecodeInstructionEncode(e, v.(*[]Instruction)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeInstructionDecode(d, v.(*[]Instruction)) }},
		{"codecbytecodeInstruction", new(Instruction), func(e *bytecodeDataEncoder, v any) { codecbytecodeInstructionEncode(e, v.(*Instruction)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeInstructionDecode(d, v.(*Instruction)) }},
		{"codecbytecodeSource", new(obj.Source), func(e *bytecodeDataEncoder, v any) { codecbytecodeSourceEncode(e, v.(*obj.Source)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeSourceDecode(d, v.(*obj.Source)) }},
		{"codectoken_Pos", new(token.Pos), func(e *bytecodeDataEncoder, v any) { codectoken_PosEncode(e, v.(*token.Pos)) }, func(d *bytecodeDataDecoder, v any) { codectoken_PosDecode(d, v.(*token.Pos)) }},
		{"codecuint16", new(uint16), func(e *bytecodeDataEncoder, v any) { codecuint16Encode(e, v.(*uint16)) }, func(d *bytecodeDataDecoder, v any) { codecuint16Decode(d, v.(*uint16)) }},
		{"codecinstructionOpcode", new(obj.Opcode), func(e *bytecodeDataEncoder, v any) { codecinstructionOpcodeEncode(e, v.(*obj.Opcode)) }, func(d *bytecodeDataDecoder, v any) { codecinstructionOpcodeDecode(d, v.(*obj.Opcode)) }},
		{"codec__operandKind", new([]obj.OperandKind), func(e *bytecodeDataEncoder, v any) { codec__operandKindEncode(e, v.(*[]obj.OperandKind)) }, func(d *bytecodeDataDecoder, v any) { codec__operandKindDecode(d, v.(*[]obj.OperandKind)) }},
		{"codecoperandKind", new(obj.OperandKind), func(e *bytecodeDataEncoder, v any) { codecoperandKindEncode(e, v.(*obj.OperandKind)) }, func(d *bytecodeDataDecoder, v any) { codecoperandKindDecode(d, v.(*obj.OperandKind)) }},
		{"codecbytecodeAux", new(Aux), func(e *bytecodeDataEncoder, v any) { codecbytecodeAuxEncode(e, v.(*Aux)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeAuxDecode(d, v.(*Aux)) }},
		{"codec_2_bool", new([2]bool), func(e *bytecodeDataEncoder, v any) { codec_2_boolEncode(e, v.(*[2]bool)) }, func(d *bytecodeDataDecoder, v any) { codec_2_boolDecode(d, v.(*[2]bool)) }},
		{"codec_2_bytecodeValue", new([2]Value), func(e *bytecodeDataEncoder, v any) { codec_2_bytecodeValueEncode(e, v.(*[2]Value)) }, func(d *bytecodeDataDecoder, v any) { codec_2_bytecodeValueDecode(d, v.(*[2]Value)) }},
		{"codec__int32", new([]int32), func(e *bytecodeDataEncoder, v any) { codec__int32Encode(e, v.(*[]int32)) }, func(d *bytecodeDataDecoder, v any) { codec__int32Decode(d, v.(*[]int32)) }},
		{"codecint32", new(int32), func(e *bytecodeDataEncoder, v any) { codecint32Encode(e, v.(*int32)) }, func(d *bytecodeDataDecoder, v any) { codecint32Decode(d, v.(*int32)) }},
		{"codec_2_int32", new([2]int32), func(e *bytecodeDataEncoder, v any) { codec_2_int32Encode(e, v.(*[2]int32)) }, func(d *bytecodeDataDecoder, v any) { codec_2_int32Decode(d, v.(*[2]int32)) }},
		{"codec____register", new([][]obj.Register), func(e *bytecodeDataEncoder, v any) { codec____registerEncode(e, v.(*[][]obj.Register)) }, func(d *bytecodeDataDecoder, v any) { codec____registerDecode(d, v.(*[][]obj.Register)) }},
		{"codecuintptr", new(uintptr), func(e *bytecodeDataEncoder, v any) { codecuintptrEncode(e, v.(*uintptr)) }, func(d *bytecodeDataDecoder, v any) { codecuintptrDecode(d, v.(*uintptr)) }},
		{"codec__bytecodeSelectState", new([]SelectState), func(e *bytecodeDataEncoder, v any) { codec__bytecodeSelectStateEncode(e, v.(*[]SelectState)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeSelectStateDecode(d, v.(*[]SelectState)) }},
		{"codecbytecodeSelectState", new(SelectState), func(e *bytecodeDataEncoder, v any) { codecbytecodeSelectStateEncode(e, v.(*SelectState)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeSelectStateDecode(d, v.(*SelectState)) }},
		{"codecreflect_SelectDir", new(reflect.SelectDir), func(e *bytecodeDataEncoder, v any) { codecreflect_SelectDirEncode(e, v.(*reflect.SelectDir)) }, func(d *bytecodeDataDecoder, v any) { codecreflect_SelectDirDecode(d, v.(*reflect.SelectDir)) }},
		{"codecbytecodeCallAux", new(CallAux), func(e *bytecodeDataEncoder, v any) { codecbytecodeCallAuxEncode(e, v.(*CallAux)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeCallAuxDecode(d, v.(*CallAux)) }},
		{"codeccallKind", new(obj.CallKind), func(e *bytecodeDataEncoder, v any) { codeccallKindEncode(e, v.(*obj.CallKind)) }, func(d *bytecodeDataDecoder, v any) { codeccallKindDecode(d, v.(*obj.CallKind)) }},
		{"codeccallRuntimeRegisters", new(CallRegisters), func(e *bytecodeDataEncoder, v any) { codeccallRuntimeRegistersEncode(e, v.(*CallRegisters)) }, func(d *bytecodeDataDecoder, v any) { codeccallRuntimeRegistersDecode(d, v.(*CallRegisters)) }},
		{"codecbuiltinRuntimeRegisters", new(BuiltinRegisters), func(e *bytecodeDataEncoder, v any) { codecbuiltinRuntimeRegistersEncode(e, v.(*BuiltinRegisters)) }, func(d *bytecodeDataDecoder, v any) { codecbuiltinRuntimeRegistersDecode(d, v.(*BuiltinRegisters)) }},
		{"codecbytecodeDebugObject", new(DebugObject), func(e *bytecodeDataEncoder, v any) { codecbytecodeDebugObjectEncode(e, v.(*DebugObject)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeDebugObjectDecode(d, v.(*DebugObject)) }},
		{"codec___2_register", new([][2]obj.Register), func(e *bytecodeDataEncoder, v any) { codec___2_registerEncode(e, v.(*[][2]obj.Register)) }, func(d *bytecodeDataDecoder, v any) { codec___2_registerDecode(d, v.(*[][2]obj.Register)) }},
		{"codec_2_register", new([2]obj.Register), func(e *bytecodeDataEncoder, v any) { codec_2_registerEncode(e, v.(*[2]obj.Register)) }, func(d *bytecodeDataDecoder, v any) { codec_2_registerDecode(d, v.(*[2]obj.Register)) }},
		{"codectoken_Position", new(token.Position), func(e *bytecodeDataEncoder, v any) { codectoken_PositionEncode(e, v.(*token.Position)) }, func(d *bytecodeDataDecoder, v any) { codectoken_PositionDecode(d, v.(*token.Position)) }},
		{"codec__token_Pos", new([]token.Pos), func(e *bytecodeDataEncoder, v any) { codec__token_PosEncode(e, v.(*[]token.Pos)) }, func(d *bytecodeDataDecoder, v any) { codec__token_PosDecode(d, v.(*[]token.Pos)) }},
		{"codec_bytecodeNumericInput", new(*NumericInput), func(e *bytecodeDataEncoder, v any) { codec_bytecodeNumericInputEncode(e, v.(**NumericInput)) }, func(d *bytecodeDataDecoder, v any) { codec_bytecodeNumericInputDecode(d, v.(**NumericInput)) }},
		{"codecbytecodeNumericInput", new(NumericInput), func(e *bytecodeDataEncoder, v any) { codecbytecodeNumericInputEncode(e, v.(*NumericInput)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeNumericInputDecode(d, v.(*NumericInput)) }},
		{"codecmap_register_bytecodeTypeID", new(map[obj.Register]TypeID), func(e *bytecodeDataEncoder, v any) {
			codecmap_register_bytecodeTypeIDEncode(e, v.(*map[obj.Register]TypeID))
		}, func(d *bytecodeDataDecoder, v any) {
			codecmap_register_bytecodeTypeIDDecode(d, v.(*map[obj.Register]TypeID))
		}},
		{"codec__bytecodeBoundary", new([]Boundary), func(e *bytecodeDataEncoder, v any) { codec__bytecodeBoundaryEncode(e, v.(*[]Boundary)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeBoundaryDecode(d, v.(*[]Boundary)) }},
		{"codecbytecodeBoundary", new(Boundary), func(e *bytecodeDataEncoder, v any) { codecbytecodeBoundaryEncode(e, v.(*Boundary)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeBoundaryDecode(d, v.(*Boundary)) }},
		{"codec__bytecodeGlobal", new([]Global), func(e *bytecodeDataEncoder, v any) { codec__bytecodeGlobalEncode(e, v.(*[]Global)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeGlobalDecode(d, v.(*[]Global)) }},
		{"codecbytecodeGlobal", new(Global), func(e *bytecodeDataEncoder, v any) { codecbytecodeGlobalEncode(e, v.(*Global)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeGlobalDecode(d, v.(*Global)) }},
		{"codec__bytecodeMethod", new([]Method), func(e *bytecodeDataEncoder, v any) { codec__bytecodeMethodEncode(e, v.(*[]Method)) }, func(d *bytecodeDataDecoder, v any) { codec__bytecodeMethodDecode(d, v.(*[]Method)) }},
		{"codecbytecodeMethod", new(Method), func(e *bytecodeDataEncoder, v any) { codecbytecodeMethodEncode(e, v.(*Method)) }, func(d *bytecodeDataDecoder, v any) { codecbytecodeMethodDecode(d, v.(*Method)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, populated := range []bool{false, true} {
				value := reflect.New(reflect.TypeOf(tc.value).Elem())
				if populated {
					codecPopulate(value.Elem(), 0, false)
				}
				e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
				tc.encode(&e, value.Interface())
				if e.err != nil {
					t.Fatal(e.err)
				}
				got := reflect.New(value.Elem().Type())
				d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
				tc.decode(&d, got.Interface())
				if d.err != nil || !reflect.DeepEqual(value.Interface(), got.Interface()) {
					t.Fatalf("roundtrip: %v", d.err)
				}
				for n := 0; n < len(e.data); n++ {
					dst := reflect.New(value.Elem().Type())
					d := bytecodeDataDecoder{data: e.data[:n], budget: bytecodeCodecBudget}
					tc.decode(&d, dst.Interface())
					if d.err == nil {
						t.Fatalf("accepted truncated prefix %d/%d", n, len(e.data))
					}
				}
				failed := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
				failed.fail("prior failure")
				tc.decode(&failed, got.Interface())
				if failed.err == nil {
					t.Fatal("lost prior failure")
				}
				limited := bytecodeDataEncoder{budget: 0, depth: bytecodeCodecDepth}
				tc.encode(&limited, value.Interface())
			}
		})
	}
}

func TestCodecZeroPredicates(t *testing.T) {
	cases := []struct {
		name  string
		value any
		zero  func(any) bool
	}{
		{"codecbytecodeProgram", new(Program), func(v any) bool { return codecbytecodeProgramZero(v.(*Program)) }},
		{"codecbytecodeRuntimeName", new(RuntimeName), func(v any) bool { return codecbytecodeRuntimeNameZero(v.(*RuntimeName)) }},
		{"codecbytecodeExternal", new(External), func(v any) bool { return codecbytecodeExternalZero(v.(*External)) }},
		{"codecbytecodeMember", new(Member), func(v any) bool { return codecbytecodeMemberZero(v.(*Member)) }},
		{"codecbytecodePackage", new(Package), func(v any) bool { return codecbytecodePackageZero(v.(*Package)) }},
		{"codecbytecodeTypeTable", new(TypeTable), func(v any) bool { return codecbytecodeTypeTableZero(v.(*TypeTable)) }},
		{"codecbytecodeTypeNode", new(TypeNode), func(v any) bool { return codecbytecodeTypeNodeZero(v.(*TypeNode)) }},
		{"codecbytecodeTypeVar", new(TypeVar), func(v any) bool { return codecbytecodeTypeVarZero(v.(*TypeVar)) }},
		{"codecbytecodeTypeMethod", new(TypeMethod), func(v any) bool { return codecbytecodeTypeMethodZero(v.(*TypeMethod)) }},
		{"codecbytecodeTypePackage", new(TypePackage), func(v any) bool { return codecbytecodeTypePackageZero(v.(*TypePackage)) }},
		{"codecbytecodeFunction", new(Function), func(v any) bool { return codecbytecodeFunctionZero(v.(*Function)) }},
		{"codecbytecodeTracePoint", new(TracePoint), func(v any) bool { return codecbytecodeTracePointZero(v.(*TracePoint)) }},
		{"codecbytecodeMemoDescription", new(MemoDescription), func(v any) bool { return codecbytecodeMemoDescriptionZero(v.(*MemoDescription)) }},
		{"codecbytecodeMemoReceiver", new(MemoReceiver), func(v any) bool { return codecbytecodeMemoReceiverZero(v.(*MemoReceiver)) }},
		{"codecbytecodeMemoReceiverUpdate", new(MemoReceiverUpdate), func(v any) bool { return codecbytecodeMemoReceiverUpdateZero(v.(*MemoReceiverUpdate)) }},
		{"codecbytecodeValue", new(Value), func(v any) bool { return codecbytecodeValueZero(v.(*Value)) }},
		{"codecbytecodeInstruction", new(Instruction), func(v any) bool { return codecbytecodeInstructionZero(v.(*Instruction)) }},
		{"codecbytecodeSource", new(obj.Source), func(v any) bool { return codecbytecodeSourceZero(v.(*obj.Source)) }},
		{"codecbytecodeAux", new(Aux), func(v any) bool { return codecbytecodeAuxZero(v.(*Aux)) }},
		{"codecbytecodeSelectState", new(SelectState), func(v any) bool { return codecbytecodeSelectStateZero(v.(*SelectState)) }},
		{"codecbytecodeCallAux", new(CallAux), func(v any) bool { return codecbytecodeCallAuxZero(v.(*CallAux)) }},
		{"codeccallRuntimeRegisters", new(CallRegisters), func(v any) bool { return codeccallRuntimeRegistersZero(v.(*CallRegisters)) }},
		{"codecbuiltinRuntimeRegisters", new(BuiltinRegisters), func(v any) bool { return codecbuiltinRuntimeRegistersZero(v.(*BuiltinRegisters)) }},
		{"codecbytecodeDebugObject", new(DebugObject), func(v any) bool { return codecbytecodeDebugObjectZero(v.(*DebugObject)) }},
		{"codectoken_Position", new(token.Position), func(v any) bool { return codectoken_PositionZero(v.(*token.Position)) }},
		{"codecbytecodeNumericInput", new(NumericInput), func(v any) bool { return codecbytecodeNumericInputZero(v.(*NumericInput)) }},
		{"codecbytecodeBoundary", new(Boundary), func(v any) bool { return codecbytecodeBoundaryZero(v.(*Boundary)) }},
		{"codecbytecodeGlobal", new(Global), func(v any) bool { return codecbytecodeGlobalZero(v.(*Global)) }},
		{"codecbytecodeMethod", new(Method), func(v any) bool { return codecbytecodeMethodZero(v.(*Method)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.zero(tc.value) {
				t.Fatal("zero rejected")
			}
			typ := reflect.TypeOf(tc.value).Elem()
			for i := 0; i < typ.NumField(); i++ {
				v := reflect.New(typ)
				codecPopulate(v.Elem().Field(i), 0, false)
				if tc.zero(v.Interface()) {
					t.Fatalf("nonzero field %s ignored", typ.Field(i).Name)
				}
			}
		})
	}
}

func TestTracePointCodecBoundaries(t *testing.T) {
	var nilPoints []TracePoint
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	codec__bytecodeTracePointEncode(&e, &nilPoints)
	if e.err != nil || !bytes.Equal(e.data, []byte{0}) {
		t.Fatalf("nil trace slice encoding = %x, %v", e.data, e.err)
	}
	points := []TracePoint{{Text: "x"}}
	e = bytecodeDataEncoder{}
	codec__bytecodeTracePointEncode(&e, &points)
	if e.err == nil {
		t.Fatal("encoded trace slice without budget")
	}
	points = []TracePoint{{Text: "x"}, {Text: "y"}}
	e = bytecodeDataEncoder{budget: bytecodeCodecBudget, depth: bytecodeCodecDepth}
	codec__bytecodeTracePointEncode(&e, &points)
	if e.err == nil {
		t.Fatal("encoded trace slice beyond depth limit")
	}
	point := TracePoint{Text: "x"}
	e = bytecodeDataEncoder{budget: bytecodeCodecBudget, depth: bytecodeCodecDepth}
	codecbytecodeTracePointEncode(&e, &point)
	if e.err == nil {
		t.Fatal("encoded trace point beyond depth limit")
	}
	var decoded TracePoint
	d := bytecodeDataDecoder{data: []byte{0}, budget: bytecodeCodecBudget, depth: bytecodeCodecDepth}
	codecbytecodeTracePointDecode(&d, &decoded)
	if d.err == nil {
		t.Fatal("decoded trace point beyond depth limit")
	}
	d = bytecodeDataDecoder{data: []byte{32}, budget: bytecodeCodecBudget}
	codecbytecodeTracePointDecode(&d, &decoded)
	if d.err == nil {
		t.Fatal("decoded trace point with unknown field")
	}
}

func TestGCPlanCodecLimits(t *testing.T) {
	plan := &GCPlan{Blocks: []GCBlock{{Transfers: []GCTransfer{{Def: -1}}}}}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	encodeGCPlan(&e, plan)
	if e.err != nil {
		t.Fatal(e.err)
	}
	data := e.data
	for n := range data {
		d := bytecodeDataDecoder{data: data[:n], budget: bytecodeCodecBudget}
		decodeGCPlan(&d)
		if d.err == nil {
			t.Fatalf("accepted GC plan truncated at byte %d", n)
		}
	}
	invalid := bytes.Clone(data)
	// The final bytes are the recovery flag and the two absent slices.
	invalid[len(invalid)-3] = 2
	d := bytecodeDataDecoder{data: invalid, budget: bytecodeCodecBudget}
	decodeGCPlan(&d)
	if d.err == nil {
		t.Fatal("accepted invalid GC recovery flag")
	}
	d = bytecodeDataDecoder{data: data}
	if decodeGCPlan(&d) != nil || d.err == nil {
		t.Fatal("decoded GC plan without an allocation budget")
	}
	e = bytecodeDataEncoder{}
	encodeGCPlan(&e, plan)
	if e.err == nil {
		t.Fatal("encoded GC plan without an allocation budget")
	}
}

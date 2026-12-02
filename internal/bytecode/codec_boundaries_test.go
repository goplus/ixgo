package bytecode

import (
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"reflect"
	"testing"
)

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

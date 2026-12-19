package bytecode

// AuxKind is a stable wire tag. New kinds append to this list.
type AuxKind uint8

const (
	AuxNone AuxKind = iota
	AuxBinaryOp
	AuxUnaryOp
	AuxPhi
	AuxJump
	AuxIf
	AuxReturn
	AuxExtract
	AuxNext
	AuxField
	AuxLookup
	AuxIndex
	AuxSlice
	AuxRange
	AuxTypeAssert
	AuxConversion
	AuxCreation
	AuxSend
	AuxStore
	AuxMapUpdate
	AuxPanic
	AuxClosure
	AuxCallSite
	AuxCall
	AuxDirectCall
	AuxExternalCall
	AuxDynamicCall
	AuxClosureCall
	AuxInvokeCall
	AuxBuiltinCall
	AuxBodyCall
	AuxSelect
	AuxInstructionDebugRef
)

func (k AuxKind) String() string {
	switch k {
	case AuxNone:
		return "none"
	case AuxBinaryOp:
		return "binaryOpAux"
	case AuxUnaryOp:
		return "unaryOpAux"
	case AuxPhi:
		return "phiAux"
	case AuxJump:
		return "jumpAux"
	case AuxIf:
		return "ifAux"
	case AuxReturn:
		return "returnAux"
	case AuxExtract:
		return "extractAux"
	case AuxNext:
		return "nextAux"
	case AuxField:
		return "fieldAux"
	case AuxLookup:
		return "lookupAux"
	case AuxIndex:
		return "indexAux"
	case AuxSlice:
		return "sliceAux"
	case AuxRange:
		return "rangeAux"
	case AuxTypeAssert:
		return "typeAssertAux"
	case AuxConversion:
		return "conversionAux"
	case AuxCreation:
		return "creationAux"
	case AuxSend:
		return "sendAux"
	case AuxStore:
		return "storeAux"
	case AuxMapUpdate:
		return "mapUpdateAux"
	case AuxPanic:
		return "panicAux"
	case AuxClosure:
		return "closureAux"
	case AuxCallSite:
		return "callSiteAux"
	case AuxCall:
		return "callAux"
	case AuxDirectCall:
		return "directCallAux"
	case AuxExternalCall:
		return "externalCallAux"
	case AuxDynamicCall:
		return "dynamicCallAux"
	case AuxClosureCall:
		return "closureCallAux"
	case AuxInvokeCall:
		return "invokeCallAux"
	case AuxBuiltinCall:
		return "builtinCallAux"
	case AuxBodyCall:
		return "bodyCallAux"
	case AuxSelect:
		return "selectAux"
	case AuxInstructionDebugRef:
		return "instructionDebugRefAux"
	default:
		return "unknown"
	}
}

// ValueKind is a stable wire tag. New kinds append to this list.
type ValueKind uint8

const (
	ValueInvalid ValueKind = iota
	ValueNil
	ValueInvalidReflect
	ValueReflect
	ValueZero
	ValueBool
	ValueInt
	ValueUint
	ValueFloat32
	ValueFloat64
	ValueComplex64
	ValueComplex128
	ValueString
	ValueGlobal
	ValueFunction
	ValueExternal
)

func (k ValueKind) String() string {
	switch k {
	case ValueInvalid:
		return "invalid"
	case ValueNil:
		return "nil"
	case ValueInvalidReflect:
		return "invalid-reflect"
	case ValueReflect:
		return "reflect"
	case ValueZero:
		return "zero"
	case ValueBool:
		return "bool"
	case ValueInt:
		return "int"
	case ValueUint:
		return "uint"
	case ValueFloat32:
		return "float32"
	case ValueFloat64:
		return "float64"
	case ValueComplex64:
		return "complex64"
	case ValueComplex128:
		return "complex128"
	case ValueString:
		return "string"
	case ValueGlobal:
		return "global"
	case ValueFunction:
		return "function"
	case ValueExternal:
		return "external"
	default:
		return "unknown"
	}
}

// MemberKind is a stable wire tag. New kinds append to this list.
type MemberKind uint8

const (
	MemberInvalid MemberKind = iota
	MemberGlobal
	MemberConstant
	MemberType
)

func (k MemberKind) String() string {
	switch k {
	case MemberInvalid:
		return "invalid"
	case MemberGlobal:
		return "global"
	case MemberConstant:
		return "constant"
	case MemberType:
		return "type"
	default:
		return "unknown"
	}
}

// DebugObjectKind is a stable wire tag. New kinds append to this list.
type DebugObjectKind uint8

const (
	DebugObjectNone DebugObjectKind = iota
	DebugObjectVar
	DebugObjectConst
	DebugObjectFunc
	DebugObjectBuiltin
)

func (k DebugObjectKind) String() string {
	switch k {
	case DebugObjectNone:
		return "none"
	case DebugObjectVar:
		return "var"
	case DebugObjectConst:
		return "const"
	case DebugObjectFunc:
		return "func"
	case DebugObjectBuiltin:
		return "builtin"
	default:
		return "unknown"
	}
}

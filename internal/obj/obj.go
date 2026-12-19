// Package obj defines ixgo's shared low-level instruction and register protocol.
package obj

import "go/token"

// PC is an instruction index within a function. Zero is the entry index.
type PC int32

// InvalidPC indicates that the frame has finished executing.
const InvalidPC PC = -1

type Register int
type OperandKind uint8
type CallKind uint8
type Opcode uint16

const (
	OpInvalid Opcode = iota
	OpAlloc
	OpPhi
	OpCall
	OpBinOp
	OpUnOp
	OpChangeInterface
	OpChangeType
	OpConvert
	OpMakeInterface
	OpMakeClosure
	OpMakeChan
	OpMakeMap
	OpMakeSlice
	OpSlice
	OpFieldAddr
	OpField
	OpIndexAddr
	OpIndex
	OpLookup
	OpSelect
	OpSliceToArrayPointer
	OpRange
	OpNext
	OpTypeAssert
	OpExtract
	OpJump
	OpIf
	OpReturn
	OpRunDefers
	OpPanic
	OpGo
	OpDefer
	OpSend
	OpStore
	OpMapUpdate
	OpDebugRef
)

type Source struct {
	Position token.Pos
	Text     string
	Function string
	Opcode   uint16
}

func (s Source) Pos() token.Pos { return s.Position }
func (s Source) String() string {
	if s.Text != "" {
		return s.Text
	}
	return "bytecode " + opcodeName(s.Opcode)
}
func (s Source) FunctionName() string { return s.Function }

var opcodeNames = [...]string{
	"invalid", "alloc", "phi", "call", "binop", "unop",
	"changeinterface", "changetype", "convert", "makeinterface",
	"makeclosure", "makechan", "makemap", "makeslice", "slice",
	"fieldaddr", "field", "indexaddr", "index", "lookup", "select",
	"slicetoarraypointer", "range", "next", "typeassert", "extract",
	"jump", "if", "return", "rundefers", "panic", "go", "defer",
	"send", "store", "mapupdate", "debugref",
}

// opcodeName is shared by diagnostics in tagged and default builds.
func opcodeName(op uint16) string {
	if int(op) >= len(opcodeNames) {
		return "unknown"
	}
	return opcodeNames[op]
}

func (op Opcode) String() string { return opcodeName(uint16(op)) }

// Operand kinds describe the origin of an instruction input. Absent and
// unallocated operands use register -1.
const (
	OperandAbsent OperandKind = iota
	OperandRegister
	OperandFunction
	OperandBuiltin
	OperandUnallocated
)

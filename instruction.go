//go:build instruction

package ixgo

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

const instructionSupported = true

// instructionOpcode identifies an execution instruction independently of its
// SSA representation. The closure backend remains the executor while this
// description is introduced as the migration boundary toward bytecode.
type instructionOpcode uint16

const (
	opInvalid instructionOpcode = iota
	opAlloc
	opPhi
	opCall
	opBinOp
	opUnOp
	opChangeInterface
	opChangeType
	opConvert
	opMakeInterface
	opMakeClosure
	opMakeChan
	opMakeMap
	opMakeSlice
	opSlice
	opFieldAddr
	opField
	opIndexAddr
	opIndex
	opLookup
	opSelect
	opSliceToArrayPointer
	opRange
	opNext
	opTypeAssert
	opExtract
	opJump
	opIf
	opReturn
	opRunDefers
	opPanic
	opGo
	opDefer
	opSend
	opStore
	opMapUpdate
	opDebugRef
)

// String returns the stable diagnostic name of an opcode.
func (op instructionOpcode) String() string { return bytecodeOpcodeName(uint16(op)) }

// instructionAux stores metadata whose shape depends on the opcode. Keeping
// it typed makes each instruction's execution inputs explicit before encoding.
type instructionAux interface {
	instructionAux()
}

// binaryOpAux records the operator, operand type and constant specialization.
type binaryOpAux struct {
	Op        token.Token
	Type      reflect.Type
	RightType reflect.Type
	Constant  [2]bool
	Values    [2]value
}

func (binaryOpAux) instructionAux() {}

// unaryOpAux records the unary operator; CommaOk requests the receive-ok result.
type unaryOpAux struct {
	Op       token.Token
	CommaOk  bool
	Type     reflect.Type
	Constant bool
	Global   bool
	Value    value
}

func (unaryOpAux) instructionAux() {}

// phiAux describes the parallel assignment performed by one grouped closure.
// Edges[i][j] supplies Results[i] when control arrives from Preds[j].
type phiAux struct {
	Preds          []int32
	Results        []register
	Edges          [][]register
	RuntimeResults []register
	RuntimeEdges   [][]register
}

func (phiAux) instructionAux() {}

// jumpAux records the successor block ID.
type jumpAux struct{ Target int32 }

func (jumpAux) instructionAux() {}

// ifAux records true/false successor block IDs and condition specialization.
type ifAux struct {
	Targets   [2]int32
	Constant  bool
	Condition bool
	BasicBool bool
}

func (ifAux) instructionAux() {}

// returnAux records the number of returned values, whose registers are in Args.
type returnAux struct {
	Results        int
	RuntimeResults []register
}

func (returnAux) instructionAux() {}

// extractAux selects a zero-based element from a tuple operand.
type extractAux struct{ Index int }

func (extractAux) instructionAux() {}

// nextAux distinguishes string iteration from map iteration.
type nextAux struct{ IsString bool }

func (nextAux) instructionAux() {}

// fieldAux.Source is the operand type, a pointer for FieldAddr. Field and
// Offset describe the field within the struct, after dereferencing Source;
// Offset is relative to the start of that struct.
type fieldAux struct {
	Cached        bool
	ReceiverCache register
	Index         int
	Source        reflect.Type
	Field         reflect.Type
	Offset        uintptr
	RuntimeSource register
}

func (fieldAux) instructionAux() {}

// lookupAux records map key/element types. For a string Source, Key is the
// index operand type and Element is byte.
type lookupAux struct {
	Source        reflect.Type
	Key           reflect.Type
	Element       reflect.Type
	CommaOk       bool
	RuntimeSource register
	RuntimeKey    register
}

func (lookupAux) instructionAux() {}

// indexAux.Source retains fixed array lengths; slice/string lengths and index
// bounds are checked against the runtime value. Target is the produced type.
type indexAux struct {
	Source        reflect.Type
	Target        reflect.Type
	RuntimeSource register
	RuntimeIndex  register
}

func (indexAux) instructionAux() {}

// sliceAux records source/target types and whether each boundary is present.
// Metadata-only Args preserve source/low/high/max slots, using -1 for
// omitted bounds. Execution planning compacts omitted bounds; Low/High/Max
// identify the present operands in order. Runtime fields name explicit slots.
// MakeSliceCheck preserves the checks used when slicing an allocation.
type sliceAux struct {
	Source         reflect.Type
	Target         reflect.Type
	Low, High, Max bool
	MakeSliceCheck bool
	RuntimeSource  register
	RuntimeLow     register
	RuntimeHigh    register
	RuntimeMax     register
}

func (sliceAux) instructionAux() {}

// rangeAux records map iterator types. For a string Source, Key and Element
// are int and rune, respectively.
type rangeAux struct {
	Source  reflect.Type
	Key     reflect.Type
	Element reflect.Type
}

func (rangeAux) instructionAux() {}

// typeAssertAux records source/target types and the comma-ok result shape.
// AssertedType preserves the type-checker type needed for shared assertion
// diagnostics; the other fields are the runtime representation.
type typeAssertAux struct {
	AssertedType  types.Type
	Source        reflect.Type
	Target        reflect.Type
	CommaOk       bool
	RuntimeSource register
}

func (typeAssertAux) instructionAux() {}

// conversionAux records in-memory types, independently of the SSA values.
// Conversion behavior is selected by the instruction opcode and these types.
type conversionAux struct {
	Source        reflect.Type
	Target        reflect.Type
	RuntimeSource register
}

func (conversionAux) instructionAux() {}

// creationAux.Target is the produced type (a pointer for Alloc). Heap is only
// meaningful for Alloc; sizes and capacities retain their SSA order in Args.
type creationAux struct {
	Target reflect.Type
	Heap   bool
}

func (creationAux) instructionAux() {}

// selectStateAux describes one channel operation in a Select instruction.
type selectStateAux struct {
	Chan reflect.Type
	Send reflect.Type
	Dir  reflect.SelectDir
}

// selectAux preserves case order; Blocking is false when a default arm exists.
type selectAux struct {
	States   []selectStateAux
	Blocking bool
}

func (selectAux) instructionAux() {}

// sendAux records the channel and sent value types for Send.
type sendAux struct {
	Chan         reflect.Type
	Value        reflect.Type
	RuntimeChan  register
	RuntimeValue register
}

func (sendAux) instructionAux() {}

// storeAux records the destination pointer and stored value types for Store.
type storeAux struct {
	Address        reflect.Type
	Value          reflect.Type
	RuntimeAddress register
	RuntimeValue   register
}

func (storeAux) instructionAux() {}

// mapUpdateAux records the map, key and stored value types for MapUpdate.
type mapUpdateAux struct {
	Map   reflect.Type
	Key   reflect.Type
	Value reflect.Type
}

func (mapUpdateAux) instructionAux() {}

// panicAux records the type of the interface operand passed to Panic.
type panicAux struct {
	Value        reflect.Type
	RuntimeValue register
}

func (panicAux) instructionAux() {}

// closureAux records the runtime body, signature and capture order without SSA.
// A binding of -1 means that no register was allocated for that input.
type closureAux struct {
	Body      *function
	Signature reflect.Type
	Bindings  []register
}

func (closureAux) instructionAux() {}

// operandKind classifies the source of an input independently from its register.
// operandFunction and operandBuiltin may still have a valid Args register; only
// operandAbsent and operandUnallocated imply Args == -1.
type operandKind uint8

const (
	operandAbsent operandKind = iota
	operandRegister
	operandFunction
	operandBuiltin
	operandUnallocated
)

// callKind distinguishes dynamic, static, builtin and interface invocation targets.
type callKind uint8

const (
	callDynamic callKind = iota
	callStatic
	callBuiltin
	callInvoke
)

// callSiteAux records common call metadata. Target is
// the function-value register or invoke receiver register, or -1 if absent.
// Arguments exclude the invoke receiver; static method arguments and Signature
// both include the receiver as their first input.
// Builtins have no Signature because they have no representable Go function
// signature.
type callSiteAux struct {
	// DeferStack is the enclosing defer-stack register, or -1 for the current
	// frame or an unavailable token. Execution rejects unavailable tokens.
	DeferStack register
	Kind       callKind
	Signature  reflect.Type
	Target     register
	Arguments  []register
	// Name is the builtin name for callBuiltin or the method ID for callInvoke.
	// Method IDs include package identity for unexported names; execution method
	// sets currently dispatch on the plain method name. Empty for other kinds.
	Name string
}

func (callSiteAux) instructionAux() {}

// callAux adds result placement to common call metadata. A nil ExtractResults
// uses the ordinary result register; a -1 entry denotes an unused result.
// Unresolved targets and missing defer-stack or closure-binding registers retain
// this base auxiliary data for diagnostics; instruction execution rejects it.
// Dynamic calls with a target register use dynamicCallAux.
type callAux struct {
	callSiteAux
	ExtractResults []register
	runtime        callRuntimeRegisters
}

// callRuntimeRegisters maps logical call registers to the frame slots used by
// the current runtime. It is filled when runtime metadata is bound.
type callRuntimeRegisters struct {
	DeferStack     register
	Target         register
	Arguments      []register
	ExtractResults []register
}

// directCallAux records the independently resolved, type-compatible adapter.
type directCallAux struct {
	callAux
	Adapter DirectCallAdapter
}

func (directCallAux) instructionAux() {}

// externalCallAux records the resolved external callee value.
type externalCallAux struct {
	callAux
	External reflect.Value
}

func (externalCallAux) instructionAux() {}

// dynamicCallAux reads a function value from the target register at execution.
type dynamicCallAux struct {
	callAux
}

// closureCallAux directly identifies a closure body and its captured registers.
type closureCallAux struct {
	callAux
	Body     *function
	Bindings []register
}

func (closureCallAux) instructionAux() {}

// invokeCallAux records the runtime method name separately from its method ID.
type invokeCallAux struct {
	callAux
	Method string
}

func (invokeCallAux) instructionAux() {}

// builtinRuntimeRegisters preserves builtin-specific argument positions.
type builtinRuntimeRegisters struct {
	Arguments []register
	Result    register
	Bound     bool
}

// builtinCallAux records interface argument layout and a stable builtin name.
// Constant and Error apply only to unsafe layout builtins.
type builtinCallAux struct {
	callAux
	InterfaceArgs []bool
	Constant      uintptr
	Error         string
	Runtime       builtinRuntimeRegisters
}

func (builtinCallAux) instructionAux() {}

func (dynamicCallAux) instructionAux() {}

// bodyCallAux records the resolved interpreted body.
type bodyCallAux struct {
	callAux
	Body *function
}

func (bodyCallAux) instructionAux() {}

// typedInstruction records metadata for diagnostic stack compilation or the
// independently selected instruction backend. Each entry has one executor; Phi auxiliary data
// covers the entire group; the common Result and Args fields still refer to
// the first Phi entry. Args preserve SSA operand order; ArgKinds distinguishes
// the source class independently from whether Args has a valid register.
// Execution compilation rejects descriptions without an executor.
type typedInstruction struct {
	Source   bytecodeSource
	Op       instructionOpcode
	Result   register
	Args     []register
	ArgKinds []operandKind
	Aux      instructionAux

	// RuntimeResult is the frame slot used by the selected executor. Result
	// remains the logical bytecode register.
	RuntimeResult register
	RuntimeArgs   []register
	RuntimeBound  bool
}

// instructionDebugRefAux stores the source metadata needed by debug callbacks.
type instructionDebugRefAux struct {
	Pos    token.Pos
	Object types.Object
	Expr   ast.Expr
	IsAddr bool
}

func (instructionDebugRefAux) instructionAux() {}

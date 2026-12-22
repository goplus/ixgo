package bytecode

import (
	"go/token"
	"reflect"

	"github.com/goplus/ixgo/internal/obj"
)

type Program struct {
	RuntimeTypeNames                  []RuntimeName
	FileSet                           []byte
	Externals                         []External
	Members                           []Member
	Version                           int
	GoVersion, GOOS, GOARCH, Compiler string
	Mode                              Mode
	Main                              string
	Packages                          []Package
	Types                             TypeTable
	Functions                         []Function
	Globals                           []Global
	Methods                           []Method
	GC                                bool
}
type RuntimeName struct {
	Type          TypeID
	Name, Package string
}
type External struct {
	Symbol, Package, Name string
	Receiver, Signature   TypeID
	Link                  bool // package/name describe the go:linkname target
}
type Member struct {
	Kind          MemberKind
	Package, Name string
	Type          TypeID
	Value         string
}

type Package struct {
	Path, Name string
	Host       bool
}
type Function struct {
	Memo                  *MemoDescription
	InjectReturns         []int
	NamedResults          []obj.Register
	Name, Package, Member string
	Signature             TypeID
	Args, Results, Env    int
	Stack                 []Value
	Blocks                []int
	Code                  []Instruction
	Recover               bool
	RecoverPC             int32
	CacheRegs             []obj.Register
	ClearRanges           [][2]obj.Register
	LocalRefs             []obj.Register
	ChildFrame            obj.Register
	HasGC                 bool
	GCRegs                [][]obj.Register
	NameMetadata          string
	Entry                 token.Position
	EntryPos              token.Pos // Optional declaration position in FileSet.
	Positions             []token.Pos
	InterfaceThunk        bool
	Numeric               *NumericInput
	GCPlan                *GCPlan                // Large functions materialize GCRegs on demand.
	CallRoots             map[int][]obj.Register // Pointer roots to capture at a call, go or defer instruction PC.
	Trace                 []TracePoint           // Optional v1 extension for per-instruction trace data; older v1 readers reject it as an unknown field.
}

// TracePoint describes the trace output for one function instruction PC.
type TracePoint struct {
	Text        string
	Instruction string
	Comment     string
	Block       int32 // SSA block index, or -1 when not a block entry.
	Returns     bool
}

// GCPlan describes SSA-free liveness transfers and their mapping to execution PCs.
type GCPlan struct {
	Registers, Uses, Recover []obj.Register
	Blocks                   []GCBlock
	Points                   []GCPoint
	Captures                 []GCCapture
}
type GCBlock struct {
	LiveOut   []obj.Register
	Transfers []GCTransfer
	IsRecover bool
}
type GCTransfer struct {
	Def              obj.Register
	UseStart, UseEnd int
}
type GCPoint struct {
	Block, Instr int // Block -1 denotes an unmapped PC.
}
type GCCapture struct {
	Result int
	Binds  []int
}
type NumericInput struct {
	Types      map[obj.Register]TypeID
	Results    []TypeID
	Boundaries []Boundary
}
type Boundary struct{ Reads, Writes []obj.Register }
type Instruction struct {
	Source        obj.Source
	Op            obj.Opcode
	Result        obj.Register
	Args          []obj.Register
	ArgKinds      []obj.OperandKind
	Aux           PackedAux
	RuntimeResult obj.Register
	RuntimeArgs   []obj.Register
	RuntimeBound  bool
}
type Global struct {
	Name     string
	Type     TypeID
	Alias    string
	External bool
	Host     bool   // resolve registered package storage
	Binding  string // external go:linkname target
}
type Method struct {
	Type     TypeID
	Name     string
	Function uint32
}

// Aux contains only data; Kind selects the fields used by an instruction.
// Slices deliberately have no omitempty tags: nil and empty are distinct.
type Aux struct {
	Kind            AuxKind
	Op              token.Token
	Type            TypeID
	RightType       TypeID
	Source          TypeID
	Target          TypeID
	Key             TypeID
	Element         TypeID
	Field           TypeID
	Chan            TypeID
	Address         TypeID
	Map             TypeID
	Signature       TypeID
	GoType          TypeID
	Flags           AuxFlags
	Values          [2]Value
	Preds           []int32
	Results         int
	Index           int
	Targets         [2]int32
	JumpTarget      int32
	Registers       []obj.Register
	RuntimeResults  []obj.Register
	Edges           [][]obj.Register
	RuntimeEdges    [][]obj.Register
	ReceiverCache   obj.Register
	RuntimeSource   obj.Register
	RuntimeKey      obj.Register
	RuntimeIndex    obj.Register
	RuntimeLow      obj.Register
	RuntimeHigh     obj.Register
	RuntimeMax      obj.Register
	RuntimeChan     obj.Register
	RuntimeValue    obj.Register
	RuntimeAddress  obj.Register
	Offset          uintptr
	States          []SelectState
	Body            uint32
	Call            CallAux
	Symbol          string
	Method          string
	Error           string
	InterfaceArgs   []bool
	BuiltinConstant uintptr
	BuiltinRuntime  BuiltinRegisters
	Pos             token.Pos
	Object          DebugObject
	Expr            string
}

type SelectState struct {
	Chan, Send TypeID
	Dir        reflect.SelectDir
}

type CallAux struct {
	DeferStack     obj.Register
	Kind           obj.CallKind
	Signature      TypeID
	Target         obj.Register
	Arguments      []obj.Register
	Name           string
	ExtractResults []obj.Register
	Runtime        CallRegisters
}

// DebugObject preserves the basic declaration identity used by callbacks.
type DebugObject struct {
	Kind                                     DebugObjectKind
	Name, PackagePath, PackageName, Constant string
	Pos                                      token.Pos
	Type                                     TypeID
}

// Value contains only wire data, never interpreter objects or addresses.
type Value struct {
	Kind ValueKind
	Type TypeID
	Bits uint64
	Imag uint64
	Text string
	Body uint32
	Env  []Value
}

// MemoDescription contains installation data, never live cache entries.
// Function IDs are supplied by the containing artifact's function table.
type MemoDescription struct {
	Kind     uint8
	Returns  []int
	Output   int
	State    bool
	Receiver *MemoReceiver
	Updates  []MemoReceiverUpdate
}

type MemoReceiver struct {
	Fields    [][]int
	Additive  []bool
	Affine    []bool
	Bitwise   []bool
	Functions []uint32
}

type MemoReceiverUpdate struct {
	PC         int
	Field      int
	Op         token.Token
	Operand    int
	HasOperand bool
}

// TypeKind is the stable wire tag for a type node. New kinds append to this list.
type TypeKind uint8

const (
	TypeInvalid TypeKind = iota
	TypeBasic
	TypeError
	TypePointer
	TypeSlice
	TypeArray
	TypeMap
	TypeChan
	TypeStruct
	TypeTuple
	TypeSignature
	TypeNamed
	TypeInterface
)

func (k TypeKind) String() string {
	switch k {
	case TypeInvalid:
		return "invalid"
	case TypeBasic:
		return "basic"
	case TypeError:
		return "error"
	case TypePointer:
		return "pointer"
	case TypeSlice:
		return "slice"
	case TypeArray:
		return "array"
	case TypeMap:
		return "map"
	case TypeChan:
		return "chan"
	case TypeStruct:
		return "struct"
	case TypeTuple:
		return "tuple"
	case TypeSignature:
		return "signature"
	case TypeNamed:
		return "named"
	case TypeInterface:
		return "interface"
	default:
		return "unknown"
	}
}

type TypeID uint32

// IDs are one-based indices into Types. The wire graph contains no Go objects.
type TypeTable struct {
	Types    []TypeNode
	Packages []TypePackage
}

type TypePackage struct{ Path, Name string }
type TypeVar struct {
	Name, Package string
	Type          TypeID
	Embedded      bool
	Tag           string
}
type TypeMethod struct {
	Name, Package string
	Receiver      TypeID
	Signature     TypeID
}
type TypeNode struct {
	Kind          TypeKind
	Name, Package string
	// Scope is a per-object identity for local names; zero means package scope.
	Scope                 TypeID
	Basic                 int
	Len                   int64
	Dir                   int
	Elem, Key, Underlying TypeID
	Fields                []TypeVar
	Params, Results       []TypeVar
	Receiver              TypeID
	Variadic              bool
	Methods               []TypeMethod
	Embeddeds             []TypeID
	Implicit              bool
}

// PackedAux retains only fields used by an auxiliary kind. The codec
// expands one temporary descriptor at a time, preserving the on-disk schema.
type PackedAux struct {
	Kind AuxKind
	Data any
}
type PackedBinary struct {
	Op        token.Token
	Type      TypeID
	RightType TypeID
	Constant  [2]bool
	Values    [2]Value
}
type PackedUnary struct {
	Op       token.Token
	Type     TypeID
	CommaOk  bool
	Global   bool
	Constant [2]bool
	Values   [2]Value
}
type PackedPhi struct {
	Preds          []int32
	Registers      []obj.Register
	RuntimeResults []obj.Register
	Edges          [][]obj.Register
	RuntimeEdges   [][]obj.Register
}
type PackedJump struct {
	JumpTarget int32
}
type PackedIf struct {
	Targets   [2]int32
	Condition bool
	BasicBool bool
	Constant  [2]bool
}
type PackedReturn struct {
	Results        int
	RuntimeResults []obj.Register
}
type PackedExtract struct {
	Index int
}
type PackedNext struct {
	IsString bool
}
type PackedField struct {
	Source        TypeID
	Field         TypeID
	Cached        bool
	ReceiverCache obj.Register
	Index         int
	Offset        uintptr
	RuntimeSource obj.Register
}
type PackedLookup struct {
	Source        TypeID
	Key           TypeID
	Element       TypeID
	CommaOk       bool
	RuntimeSource obj.Register
	RuntimeKey    obj.Register
}
type PackedIndex struct {
	Source        TypeID
	Target        TypeID
	RuntimeSource obj.Register
	RuntimeIndex  obj.Register
}
type PackedSlice struct {
	Source         TypeID
	Target         TypeID
	MakeSliceCheck bool
	RuntimeSource  obj.Register
	RuntimeLow     obj.Register
	RuntimeHigh    obj.Register
	RuntimeMax     obj.Register
}
type PackedRange struct {
	Source  TypeID
	Key     TypeID
	Element TypeID
}
type PackedAssert struct {
	Source        TypeID
	Target        TypeID
	CommaOk       bool
	RuntimeSource obj.Register
	GoType        TypeID
}
type PackedConversion struct {
	Source        TypeID
	Target        TypeID
	RuntimeSource obj.Register
}
type PackedCreation struct {
	Target TypeID
	Heap   bool
}
type PackedSend struct {
	Chan         TypeID
	Type         TypeID
	RuntimeChan  obj.Register
	RuntimeValue obj.Register
}
type PackedStore struct {
	Address        TypeID
	Type           TypeID
	RuntimeAddress obj.Register
	RuntimeValue   obj.Register
}
type PackedMap struct {
	Map  TypeID
	Key  TypeID
	Type TypeID
}
type PackedPanic struct {
	Type         TypeID
	RuntimeValue obj.Register
}
type PackedClosure struct {
	Signature TypeID
	Body      uint32
	Registers []obj.Register
}
type PackedCall struct {
	Call            CallAux
	Symbol          string
	Body            uint32
	Registers       []obj.Register
	Method          string
	InterfaceArgs   []bool
	BuiltinConstant uintptr
	Error           string
	BuiltinRuntime  BuiltinRegisters
}
type PackedSelect struct {
	Blocking bool
	States   []SelectState
}
type PackedDebug struct {
	Pos    token.Pos
	IsAddr bool
	Expr   string
	Object DebugObject
}

func PackAux(a Aux) PackedAux {
	rest := a
	rest.Kind = AuxNone
	var data any
	switch a.Kind {
	case AuxNone:
	case AuxBinaryOp:
		v := PackedBinary{Op: a.Op, Type: a.Type, RightType: a.RightType, Constant: a.Constant(), Values: a.Values}
		var zeroOp token.Token
		rest.Op = zeroOp
		var zeroType TypeID
		rest.Type = zeroType
		var zeroRightType TypeID
		rest.RightType = zeroRightType
		rest.Flags &^= AuxConstant0 | AuxConstant1
		var zeroValues [2]Value
		rest.Values = zeroValues
		data = &v
	case AuxUnaryOp:
		v := PackedUnary{Op: a.Op, Type: a.Type, CommaOk: a.CommaOk(), Global: a.Global(), Constant: a.Constant(), Values: a.Values}
		var zeroOp token.Token
		rest.Op = zeroOp
		var zeroType TypeID
		rest.Type = zeroType
		rest.Flags &^= AuxCommaOk
		rest.Flags &^= AuxGlobal
		rest.Flags &^= AuxConstant0 | AuxConstant1
		var zeroValues [2]Value
		rest.Values = zeroValues
		data = &v
	case AuxPhi:
		v := PackedPhi{Preds: a.Preds, Registers: a.Registers, RuntimeResults: a.RuntimeResults, Edges: a.Edges, RuntimeEdges: a.RuntimeEdges}
		var zeroPreds []int32
		rest.Preds = zeroPreds
		var zeroRegisters []obj.Register
		rest.Registers = zeroRegisters
		var zeroRuntimeResults []obj.Register
		rest.RuntimeResults = zeroRuntimeResults
		var zeroEdges [][]obj.Register
		rest.Edges = zeroEdges
		var zeroRuntimeEdges [][]obj.Register
		rest.RuntimeEdges = zeroRuntimeEdges
		data = &v
	case AuxJump:
		v := PackedJump{JumpTarget: a.JumpTarget}
		var zeroJumpTarget int32
		rest.JumpTarget = zeroJumpTarget
		data = &v
	case AuxIf:
		v := PackedIf{Targets: a.Targets, Condition: a.Condition(), BasicBool: a.BasicBool(), Constant: a.Constant()}
		var zeroTargets [2]int32
		rest.Targets = zeroTargets
		rest.Flags &^= AuxCondition
		rest.Flags &^= AuxBasicBool
		rest.Flags &^= AuxConstant0 | AuxConstant1
		data = &v
	case AuxReturn:
		v := PackedReturn{Results: a.Results, RuntimeResults: a.RuntimeResults}
		var zeroResults int
		rest.Results = zeroResults
		var zeroRuntimeResults []obj.Register
		rest.RuntimeResults = zeroRuntimeResults
		data = &v
	case AuxExtract:
		v := PackedExtract{Index: a.Index}
		var zeroIndex int
		rest.Index = zeroIndex
		data = &v
	case AuxNext:
		v := PackedNext{IsString: a.IsString()}
		rest.Flags &^= AuxIsString
		data = &v
	case AuxField:
		v := PackedField{Source: a.Source, Field: a.Field, Cached: a.Cached(), ReceiverCache: a.ReceiverCache, Index: a.Index, Offset: a.Offset, RuntimeSource: a.RuntimeSource}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroField TypeID
		rest.Field = zeroField
		rest.Flags &^= AuxCached
		var zeroReceiverCache obj.Register
		rest.ReceiverCache = zeroReceiverCache
		var zeroIndex int
		rest.Index = zeroIndex
		var zeroOffset uintptr
		rest.Offset = zeroOffset
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		data = &v
	case AuxLookup:
		v := PackedLookup{Source: a.Source, Key: a.Key, Element: a.Element, CommaOk: a.CommaOk(), RuntimeSource: a.RuntimeSource, RuntimeKey: a.RuntimeKey}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroKey TypeID
		rest.Key = zeroKey
		var zeroElement TypeID
		rest.Element = zeroElement
		rest.Flags &^= AuxCommaOk
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeKey obj.Register
		rest.RuntimeKey = zeroRuntimeKey
		data = &v
	case AuxIndex:
		v := PackedIndex{Source: a.Source, Target: a.Target, RuntimeSource: a.RuntimeSource, RuntimeIndex: a.RuntimeIndex}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroTarget TypeID
		rest.Target = zeroTarget
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeIndex obj.Register
		rest.RuntimeIndex = zeroRuntimeIndex
		data = &v
	case AuxSlice:
		v := PackedSlice{Source: a.Source, Target: a.Target, MakeSliceCheck: a.MakeSliceCheck(), RuntimeSource: a.RuntimeSource, RuntimeLow: a.RuntimeLow, RuntimeHigh: a.RuntimeHigh, RuntimeMax: a.RuntimeMax}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroTarget TypeID
		rest.Target = zeroTarget
		rest.Flags &^= AuxMakeSliceCheck
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroRuntimeLow obj.Register
		rest.RuntimeLow = zeroRuntimeLow
		var zeroRuntimeHigh obj.Register
		rest.RuntimeHigh = zeroRuntimeHigh
		var zeroRuntimeMax obj.Register
		rest.RuntimeMax = zeroRuntimeMax
		data = &v
	case AuxRange:
		v := PackedRange{Source: a.Source, Key: a.Key, Element: a.Element}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroKey TypeID
		rest.Key = zeroKey
		var zeroElement TypeID
		rest.Element = zeroElement
		data = &v
	case AuxTypeAssert:
		v := PackedAssert{Source: a.Source, Target: a.Target, CommaOk: a.CommaOk(), RuntimeSource: a.RuntimeSource, GoType: a.GoType}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroTarget TypeID
		rest.Target = zeroTarget
		rest.Flags &^= AuxCommaOk
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		var zeroGoType TypeID
		rest.GoType = zeroGoType
		data = &v
	case AuxConversion:
		v := PackedConversion{Source: a.Source, Target: a.Target, RuntimeSource: a.RuntimeSource}
		var zeroSource TypeID
		rest.Source = zeroSource
		var zeroTarget TypeID
		rest.Target = zeroTarget
		var zeroRuntimeSource obj.Register
		rest.RuntimeSource = zeroRuntimeSource
		data = &v
	case AuxCreation:
		v := PackedCreation{Target: a.Target, Heap: a.Heap()}
		var zeroTarget TypeID
		rest.Target = zeroTarget
		rest.Flags &^= AuxHeap
		data = &v
	case AuxSend:
		v := PackedSend{Chan: a.Chan, Type: a.Type, RuntimeChan: a.RuntimeChan, RuntimeValue: a.RuntimeValue}
		var zeroChan TypeID
		rest.Chan = zeroChan
		var zeroType TypeID
		rest.Type = zeroType
		var zeroRuntimeChan obj.Register
		rest.RuntimeChan = zeroRuntimeChan
		var zeroRuntimeValue obj.Register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case AuxStore:
		v := PackedStore{Address: a.Address, Type: a.Type, RuntimeAddress: a.RuntimeAddress, RuntimeValue: a.RuntimeValue}
		var zeroAddress TypeID
		rest.Address = zeroAddress
		var zeroType TypeID
		rest.Type = zeroType
		var zeroRuntimeAddress obj.Register
		rest.RuntimeAddress = zeroRuntimeAddress
		var zeroRuntimeValue obj.Register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case AuxMapUpdate:
		v := PackedMap{Map: a.Map, Key: a.Key, Type: a.Type}
		var zeroMap TypeID
		rest.Map = zeroMap
		var zeroKey TypeID
		rest.Key = zeroKey
		var zeroType TypeID
		rest.Type = zeroType
		data = &v
	case AuxPanic:
		v := PackedPanic{Type: a.Type, RuntimeValue: a.RuntimeValue}
		var zeroType TypeID
		rest.Type = zeroType
		var zeroRuntimeValue obj.Register
		rest.RuntimeValue = zeroRuntimeValue
		data = &v
	case AuxClosure:
		v := PackedClosure{Signature: a.Signature, Body: a.Body, Registers: a.Registers}
		var zeroSignature TypeID
		rest.Signature = zeroSignature
		var zeroBody uint32
		rest.Body = zeroBody
		var zeroRegisters []obj.Register
		rest.Registers = zeroRegisters
		data = &v
	case AuxCallSite, AuxCall, AuxDirectCall, AuxExternalCall, AuxDynamicCall, AuxClosureCall, AuxInvokeCall, AuxBuiltinCall, AuxBodyCall:
		v := PackedCall{Call: a.Call, Symbol: a.Symbol, Body: a.Body, Registers: a.Registers, Method: a.Method, InterfaceArgs: a.InterfaceArgs, BuiltinConstant: a.BuiltinConstant, Error: a.Error, BuiltinRuntime: a.BuiltinRuntime}
		var zeroCall CallAux
		rest.Call = zeroCall
		var zeroSymbol string
		rest.Symbol = zeroSymbol
		var zeroBody uint32
		rest.Body = zeroBody
		var zeroRegisters []obj.Register
		rest.Registers = zeroRegisters
		var zeroMethod string
		rest.Method = zeroMethod
		var zeroInterfaceArgs []bool
		rest.InterfaceArgs = zeroInterfaceArgs
		var zeroBuiltinConstant uintptr
		rest.BuiltinConstant = zeroBuiltinConstant
		var zeroError string
		rest.Error = zeroError
		var zeroBuiltinRuntime BuiltinRegisters
		rest.BuiltinRuntime = zeroBuiltinRuntime
		data = &v
	case AuxSelect:
		v := PackedSelect{Blocking: a.Blocking(), States: a.States}
		rest.Flags &^= AuxBlocking
		var zeroStates []SelectState
		rest.States = zeroStates
		data = &v
	case AuxInstructionDebugRef:
		v := PackedDebug{Pos: a.Pos, IsAddr: a.IsAddr(), Expr: a.Expr, Object: a.Object}
		var zeroPos token.Pos
		rest.Pos = zeroPos
		rest.Flags &^= AuxIsAddr
		var zeroExpr string
		rest.Expr = zeroExpr
		var zeroObject DebugObject
		rest.Object = zeroObject
		data = &v
	default:
		return packBytecodeAuxFallback(a)
	}
	if !codecbytecodeAuxZero(&rest) {
		return packBytecodeAuxFallback(a)
	}
	return PackedAux{a.Kind, data}
}
func (p PackedAux) Expand() Aux {
	a := Aux{Kind: p.Kind}
	switch v := p.Data.(type) {
	case nil:
	case *PackedBinary:
		a.Op = v.Op
		a.Type = v.Type
		a.RightType = v.RightType
		a.SetConstant(v.Constant)
		a.Values = v.Values
	case *PackedUnary:
		a.Op = v.Op
		a.Type = v.Type
		a.SetCommaOk(v.CommaOk)
		a.SetGlobal(v.Global)
		a.SetConstant(v.Constant)
		a.Values = v.Values
	case *PackedPhi:
		a.Preds = v.Preds
		a.Registers = v.Registers
		a.RuntimeResults = v.RuntimeResults
		a.Edges = v.Edges
		a.RuntimeEdges = v.RuntimeEdges
	case *PackedJump:
		a.JumpTarget = v.JumpTarget
	case *PackedIf:
		a.Targets = v.Targets
		a.SetCondition(v.Condition)
		a.SetBasicBool(v.BasicBool)
		a.SetConstant(v.Constant)
	case *PackedReturn:
		a.Results = v.Results
		a.RuntimeResults = v.RuntimeResults
	case *PackedExtract:
		a.Index = v.Index
	case *PackedNext:
		a.SetIsString(v.IsString)
	case *PackedField:
		a.Source = v.Source
		a.Field = v.Field
		a.SetCached(v.Cached)
		a.ReceiverCache = v.ReceiverCache
		a.Index = v.Index
		a.Offset = v.Offset
		a.RuntimeSource = v.RuntimeSource
	case *PackedLookup:
		a.Source = v.Source
		a.Key = v.Key
		a.Element = v.Element
		a.SetCommaOk(v.CommaOk)
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeKey = v.RuntimeKey
	case *PackedIndex:
		a.Source = v.Source
		a.Target = v.Target
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeIndex = v.RuntimeIndex
	case *PackedSlice:
		a.Source = v.Source
		a.Target = v.Target
		a.SetMakeSliceCheck(v.MakeSliceCheck)
		a.RuntimeSource = v.RuntimeSource
		a.RuntimeLow = v.RuntimeLow
		a.RuntimeHigh = v.RuntimeHigh
		a.RuntimeMax = v.RuntimeMax
	case *PackedRange:
		a.Source = v.Source
		a.Key = v.Key
		a.Element = v.Element
	case *PackedAssert:
		a.Source = v.Source
		a.Target = v.Target
		a.SetCommaOk(v.CommaOk)
		a.RuntimeSource = v.RuntimeSource
		a.GoType = v.GoType
	case *PackedConversion:
		a.Source = v.Source
		a.Target = v.Target
		a.RuntimeSource = v.RuntimeSource
	case *PackedCreation:
		a.Target = v.Target
		a.SetHeap(v.Heap)
	case *PackedSend:
		a.Chan = v.Chan
		a.Type = v.Type
		a.RuntimeChan = v.RuntimeChan
		a.RuntimeValue = v.RuntimeValue
	case *PackedStore:
		a.Address = v.Address
		a.Type = v.Type
		a.RuntimeAddress = v.RuntimeAddress
		a.RuntimeValue = v.RuntimeValue
	case *PackedMap:
		a.Map = v.Map
		a.Key = v.Key
		a.Type = v.Type
	case *PackedPanic:
		a.Type = v.Type
		a.RuntimeValue = v.RuntimeValue
	case *PackedClosure:
		a.Signature = v.Signature
		a.Body = v.Body
		a.Registers = v.Registers
	case *PackedCall:
		a.Call = v.Call
		a.Symbol = v.Symbol
		a.Body = v.Body
		a.Registers = v.Registers
		a.Method = v.Method
		a.InterfaceArgs = v.InterfaceArgs
		a.BuiltinConstant = v.BuiltinConstant
		a.Error = v.Error
		a.BuiltinRuntime = v.BuiltinRuntime
	case *PackedSelect:
		a.SetBlocking(v.Blocking)
		a.States = v.States
	case *PackedDebug:
		a.Pos = v.Pos
		a.SetIsAddr(v.IsAddr)
		a.Expr = v.Expr
		a.Object = v.Object
	case *Aux:
		return *v
	}
	return a
}

func packBytecodeAuxFallback(a Aux) PackedAux {
	full := new(Aux)
	*full = a
	return PackedAux{a.Kind, full}
}

type Mode uint

// ModeDisableRecover records the recover semantics of the compiled body.
const ModeDisableRecover Mode = 1 << 0

type CallRegisters struct {
	DeferStack     obj.Register
	Target         obj.Register
	Arguments      []obj.Register
	ExtractResults []obj.Register
}
type BuiltinRegisters struct {
	Arguments []obj.Register
	Result    obj.Register
	Bound     bool
}

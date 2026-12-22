package bytecode

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/goplus/ixgo/internal/obj"
)

// bytecodeInstructionTags describes the wire auxiliary shape required by each opcode.
var bytecodeInstructionTags = map[obj.Opcode]map[AuxKind]bool{
	obj.OpAlloc: {AuxCreation: true}, obj.OpPhi: {AuxPhi: true},
	obj.OpCall:  {AuxCallSite: true, AuxCall: true, AuxDirectCall: true, AuxExternalCall: true, AuxDynamicCall: true, AuxInvokeCall: true, AuxBuiltinCall: true, AuxBodyCall: true, AuxClosureCall: true},
	obj.OpBinOp: {AuxBinaryOp: true}, obj.OpUnOp: {AuxUnaryOp: true},
	obj.OpChangeInterface: {AuxConversion: true}, obj.OpChangeType: {AuxConversion: true}, obj.OpConvert: {AuxConversion: true}, obj.OpMakeInterface: {AuxConversion: true},
	obj.OpMakeClosure: {AuxClosure: true}, obj.OpMakeChan: {AuxCreation: true}, obj.OpMakeMap: {AuxCreation: true}, obj.OpMakeSlice: {AuxCreation: true},
	obj.OpSlice: {AuxSlice: true}, obj.OpFieldAddr: {AuxField: true}, obj.OpField: {AuxField: true}, obj.OpIndexAddr: {AuxIndex: true}, obj.OpIndex: {AuxIndex: true}, obj.OpLookup: {AuxLookup: true},
	obj.OpSelect: {AuxSelect: true}, obj.OpSliceToArrayPointer: {AuxConversion: true}, obj.OpRange: {AuxRange: true}, obj.OpNext: {AuxNext: true}, obj.OpTypeAssert: {AuxTypeAssert: true},
	obj.OpExtract: {AuxExtract: true}, obj.OpJump: {AuxJump: true}, obj.OpIf: {AuxIf: true}, obj.OpReturn: {AuxReturn: true}, obj.OpRunDefers: {}, obj.OpPanic: {AuxPanic: true},
	obj.OpGo:    {AuxCallSite: true, AuxCall: true, AuxDirectCall: true, AuxExternalCall: true, AuxDynamicCall: true, AuxInvokeCall: true, AuxBuiltinCall: true, AuxBodyCall: true, AuxClosureCall: true},
	obj.OpDefer: {AuxCallSite: true, AuxCall: true, AuxDirectCall: true, AuxExternalCall: true, AuxDynamicCall: true, AuxInvokeCall: true, AuxBuiltinCall: true, AuxBodyCall: true, AuxClosureCall: true},
	obj.OpSend:  {AuxSend: true}, obj.OpStore: {AuxStore: true}, obj.OpMapUpdate: {AuxMapUpdate: true}, obj.OpDebugRef: {AuxInstructionDebugRef: true},
}

// Type construction validates the graph separately and supplies it to the loader.
func Validate(p *Program) error {
	if p == nil {
		return fmt.Errorf("ixgo bytecode: nil program")
	}
	if p.Version != Version {
		return fmt.Errorf("ixgo bytecode: unsupported version %d", p.Version)
	}
	if p.Main == "" {
		return fmt.Errorf("ixgo bytecode: missing main package")
	}
	seenNames := make(map[TypeID]bool, len(p.RuntimeTypeNames))
	for _, n := range p.RuntimeTypeNames {
		if n.Type == 0 || int(n.Type) > len(p.Types.Types) || seenNames[n.Type] {
			return fmt.Errorf("ixgo bytecode: invalid runtime type name reference")
		}
		t := p.Types.Types[n.Type-1]
		if t.Kind != TypeNamed || n.Name == "" || n.Package != t.Package ||
			(n.Name != t.Name && (t.Scope == 0 || !strings.HasPrefix(n.Name, t.Name+"[") || !strings.HasSuffix(n.Name, "]"))) {
			return fmt.Errorf("ixgo bytecode: inconsistent runtime type name %s.%s for %s.%s", n.Package, n.Name, t.Package, t.Name)
		}
		seenNames[n.Type] = true
	}
	packages := make(map[string]bool, len(p.Packages))
	for _, x := range p.Packages {
		if x.Path == "" || x.Name == "" || packages[x.Path] {
			return fmt.Errorf("ixgo bytecode: invalid or duplicate package %q", x.Path)
		}
		packages[x.Path] = true
	}
	if !packages[p.Main] {
		return fmt.Errorf("ixgo bytecode: missing main package")
	}
	for _, e := range p.Externals {
		if e.Symbol == "" || e.Name == "" || (!e.Link && e.Package == "") {
			return fmt.Errorf("ixgo bytecode: invalid external %q", e.Symbol)
		}
		if err := validTypeID(p.Types, e.Signature); err != nil {
			return err
		}
		if err := validTypeID(p.Types, e.Receiver); err != nil {
			return err
		}
	}
	globals := make(map[string]bool, len(p.Globals))
	for _, g := range p.Globals {
		if g.Name == "" || globals[g.Name] {
			return fmt.Errorf("ixgo bytecode: duplicate global %q", g.Name)
		}
		globals[g.Name] = true
		if err := validTypeID(p.Types, g.Type); err != nil {
			return err
		}
		if (g.Host || g.Binding != "") && (!g.External || g.Alias != "" || (g.Host && g.Binding != "")) {
			return fmt.Errorf("ixgo bytecode: invalid global binding")
		}
		if g.Alias != "" && g.Alias == g.Name {
			return fmt.Errorf("ixgo bytecode: invalid global alias")
		}
	}
	for _, m := range p.Members {
		if !packages[m.Package] || m.Name == "" {
			return fmt.Errorf("ixgo bytecode: invalid member")
		}
		if err := validTypeID(p.Types, m.Type); err != nil {
			return err
		}
	}
	for _, m := range p.Methods {
		if err := validTypeID(p.Types, m.Type); err != nil {
			return err
		}
		if m.Function == 0 || int(m.Function) > len(p.Functions) {
			return fmt.Errorf("ixgo bytecode: invalid method reference")
		}
	}
	for fi := range p.Functions {
		if err := validateBytecodeWireFunction(p, fi); err != nil {
			return err
		}
	}
	return nil
}

func validTypeID(t TypeTable, id TypeID) error {
	if id != 0 && int(id) > len(t.Types) {
		return fmt.Errorf("ixgo bytecode: invalid type reference %d", id)
	}
	return nil
}
func validReg(r obj.Register, n int) bool { return r == -1 || (r >= 0 && int(r) < n) }
func validRegs(rs []obj.Register, n int) bool {
	for _, r := range rs {
		if !validReg(r, n) {
			return false
		}
	}
	return true
}

func validateBytecodeWireFunction(p *Program, fi int) error {
	f := &p.Functions[fi]
	prefix := fmt.Sprintf("ixgo bytecode: function %q: ", f.Name)
	if f.Name == "" || f.Args < 0 || f.Results < 0 || f.Env < 0 || f.Args > len(f.Stack) || f.Results > len(f.Stack)-f.Args || f.Env > len(f.Stack)-f.Args-f.Results || len(f.Code) == 0 || !validReg(f.ChildFrame, len(f.Stack)) {
		return fmt.Errorf("%sinvalid function layout", prefix)
	}
	if err := validTypeID(p.Types, f.Signature); err != nil {
		return err
	}
	for _, r := range f.CacheRegs {
		if r < 0 || r >= obj.Register(len(f.Stack)) {
			return fmt.Errorf("%sinvalid cache Register", prefix)
		}
	}
	for _, r := range f.LocalRefs {
		if !validReg(r, len(f.Stack)) {
			return fmt.Errorf("%sinvalid local reference", prefix)
		}
	}
	for _, r := range f.NamedResults {
		if !validReg(r, len(f.Stack)) {
			return fmt.Errorf("%sinvalid named result", prefix)
		}
	}
	for _, r := range f.Blocks {
		if r < 0 || r >= len(f.Code) {
			return fmt.Errorf("%sinvalid block entry", prefix)
		}
	}
	if len(f.Trace) != 0 && len(f.Trace) != len(f.Code) {
		return fmt.Errorf("%sinvalid trace metadata", prefix)
	}
	if len(f.Blocks) == 0 || (f.Recover && (f.RecoverPC < 0 || int(f.RecoverPC) >= len(f.Code))) {
		return fmt.Errorf("%sinvalid blocks or recovery entry", prefix)
	}
	for _, r := range f.ClearRanges {
		if r[0] < 0 || r[1] > obj.Register(len(f.Stack)) || r[1] < r[0] {
			return fmt.Errorf("%sinvalid cleanup range", prefix)
		}
	}
	if err := f.ValidateGC(p.GC); err != nil {
		return err
	}
	for pc, d := range f.Code {
		if !d.RuntimeBound {
			return fmt.Errorf("%sunbound instruction %d", prefix, pc)
		}
		if d.Op <= obj.OpInvalid || d.Op > obj.OpDebugRef || !validReg(d.Result, len(f.Stack)) || !validReg(d.RuntimeResult, len(f.Stack)) || !validRegs(d.Args, len(f.Stack)) || !validRegs(d.RuntimeArgs, len(f.Stack)) || len(d.Args) != len(d.ArgKinds) {
			return fmt.Errorf("%sinvalid instruction %d", prefix, pc)
		}
		for _, kind := range d.ArgKinds {
			if kind > obj.OperandUnallocated {
				return fmt.Errorf("%sinvalid operand kind", prefix)
			}
		}
		if err := validateBytecodeInstruction(p, f, d, pc); err != nil {
			return err
		}
	}
	for _, pc := range f.InjectReturns {
		if pc < 0 || pc >= len(f.Code) || f.Code[pc].Op != obj.OpReturn {
			return fmt.Errorf("%sinvalid injected return", prefix)
		}
	}
	if f.Numeric != nil {
		for r, t := range f.Numeric.Types {
			if !validReg(r, len(f.Stack)) {
				return fmt.Errorf("%sinvalid numeric Register", prefix)
			}
			if err := validTypeID(p.Types, t); err != nil {
				return err
			}
		}
		for _, t := range f.Numeric.Results {
			if err := validTypeID(p.Types, t); err != nil {
				return err
			}
		}
		for _, b := range f.Numeric.Boundaries {
			if !validRegs(b.Reads, len(f.Stack)) || !validRegs(b.Writes, len(f.Stack)) {
				return fmt.Errorf("%sinvalid numeric boundary", prefix)
			}
		}
	}
	return nil
}

// ValidateGC also protects the lazy runtime binder when other checks are disabled.
func (f *Function) ValidateGC(gc bool) error {
	enabled := gc && f.HasGC
	valid := func(r obj.Register) bool { return r >= 0 && int(r) < len(f.Stack) }
	validList := func(regs []obj.Register) bool {
		for _, r := range regs {
			if !valid(r) {
				return false
			}
		}
		return true
	}
	invalid := func(part string) error {
		return fmt.Errorf("ixgo bytecode: function %q: invalid GC %s", f.Name, part)
	}
	for pc, rs := range f.CallRoots {
		if !enabled || pc < 0 || pc >= len(f.Code) {
			return invalid("call roots PC")
		}
		switch f.Code[pc].Op {
		case obj.OpCall, obj.OpDefer, obj.OpGo:
		default:
			return invalid("call roots opcode")
		}
		if len(rs) == 0 || !validList(rs) {
			return invalid("call roots registers")
		}
	}
	p := f.GCPlan
	if p == nil {
		if enabled && len(f.GCRegs) != len(f.Code) {
			return invalid("metadata")
		}
		for _, rs := range f.GCRegs {
			if !validList(rs) {
				return invalid("register")
			}
		}
		return nil
	}
	if !enabled || f.GCRegs != nil || len(p.Points) != len(f.Code) || len(p.Blocks) != len(f.Blocks) {
		return invalid("plan layout")
	}
	if !validList(p.Registers) || !validList(p.Uses) || !validList(p.Recover) {
		return invalid("plan register")
	}
	for _, b := range p.Blocks {
		if !validList(b.LiveOut) {
			return invalid("live-out register")
		}
		for _, tr := range b.Transfers {
			if (tr.Def != -1 && !valid(tr.Def)) || tr.UseStart < 0 || tr.UseEnd < tr.UseStart || tr.UseEnd > len(p.Uses) {
				return invalid("transfer")
			}
		}
	}
	for _, pt := range p.Points {
		if pt.Block == -1 {
			continue
		}
		if pt.Block < 0 || pt.Block >= len(p.Blocks) || pt.Instr < 0 || pt.Instr >= len(p.Blocks[pt.Block].Transfers) {
			return invalid("point")
		}
	}
	for _, c := range p.Captures {
		if !valid(obj.Register(c.Result)) {
			return invalid("capture result")
		}
		for _, r := range c.Binds {
			if !valid(obj.Register(r)) {
				return invalid("capture binding")
			}
		}
	}
	return nil
}

func validateBytecodeInstruction(p *Program, f *Function, d Instruction, pc int) error {
	// Packed control operands contain no auxiliary type or register references.
	// Full Aux payloads (including extension fields) still need all checks below.
	if d.Op == obj.OpJump || d.Op == obj.OpIf || d.Op == obj.OpExtract {
		bad := func() error {
			return fmt.Errorf("ixgo bytecode: function %q: instruction %d has invalid control operands", f.Name, pc)
		}
		switch v := d.Aux.Data.(type) {
		case *PackedJump:
			if d.Op != obj.OpJump || d.Aux.Kind != AuxJump || v == nil {
				return bad()
			}
			if v.JumpTarget < 0 || int(v.JumpTarget) >= len(f.Blocks) {
				return fmt.Errorf("ixgo bytecode: invalid jump")
			}
			return nil
		case *PackedIf:
			if d.Op != obj.OpIf || d.Aux.Kind != AuxIf || v == nil {
				return bad()
			}
			for _, target := range v.Targets {
				if target < 0 || int(target) >= len(f.Blocks) {
					return fmt.Errorf("ixgo bytecode: invalid branch")
				}
			}
			return nil
		case *PackedExtract:
			if d.Op != obj.OpExtract || d.Aux.Kind != AuxExtract || v == nil || v.Index < 0 {
				return bad()
			}
			return nil
		case *Aux:
			if v == nil || v.Kind != d.Aux.Kind {
				return bad()
			}
		case nil: // Omitted payload denotes zero operands.
		default:
			return bad()
		}
	}
	a := d.Aux.Expand()
	k := a.Kind
	if a.Call.Kind > 3 {
		return fmt.Errorf("ixgo bytecode: invalid call kind %d", a.Call.Kind)
	}
	if a.Flags&^auxKnownFlags != 0 {
		return fmt.Errorf("ixgo bytecode: unknown auxiliary flags")
	}

	allowed := bytecodeInstructionTags[d.Op]
	if d.Op != obj.OpRunDefers && !allowed[k] {
		return fmt.Errorf("ixgo bytecode: function %q: instruction %d has auxiliary kind %q", f.Name, pc, k)
	}
	valid := func(r obj.Register) bool { return r == 0 || validReg(r, len(f.Stack)) }
	regs := func(rs []obj.Register) bool { return validRegs(rs, len(f.Stack)) }
	checkTypes := func(ids ...TypeID) error {
		for _, id := range ids {
			if err := validTypeID(p.Types, id); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkTypes(a.Type, a.RightType, a.Source, a.Target, a.Key, a.Element, a.Field, a.Chan, a.Address, a.Map, a.Signature, a.GoType, a.Call.Signature, a.Object.Type); err != nil {
		return err
	}
	for _, state := range a.States {
		if state.Dir != reflect.SelectSend && state.Dir != reflect.SelectRecv && state.Dir != reflect.SelectDefault {
			return fmt.Errorf("ixgo bytecode: invalid select direction %d", state.Dir)
		}
		if err := checkTypes(state.Chan, state.Send); err != nil {
			return err
		}
	}
	for _, r := range []obj.Register{a.RuntimeSource, a.RuntimeKey, a.RuntimeIndex, a.RuntimeLow, a.RuntimeHigh, a.RuntimeMax, a.RuntimeChan, a.RuntimeValue, a.RuntimeAddress, a.ReceiverCache, a.Call.DeferStack, a.Call.Target, a.Call.Runtime.DeferStack, a.Call.Runtime.Target, a.BuiltinRuntime.Result} {
		if !valid(r) {
			return fmt.Errorf("ixgo bytecode: invalid auxiliary Register")
		}
	}
	for _, rs := range [][]obj.Register{a.Registers, a.RuntimeResults, a.Call.Arguments, a.Call.ExtractResults, a.Call.Runtime.Arguments, a.Call.Runtime.ExtractResults, a.BuiltinRuntime.Arguments} {
		if !regs(rs) {
			return fmt.Errorf("ixgo bytecode: invalid auxiliary Register")
		}
	}
	for _, e := range a.Edges {
		if !regs(e) {
			return fmt.Errorf("ixgo bytecode: invalid phi edge")
		}
	}
	for _, e := range a.RuntimeEdges {
		if !regs(e) {
			return fmt.Errorf("ixgo bytecode: invalid phi runtime edge")
		}
	}
	if a.Kind == AuxPhi {
		for _, edge := range a.Edges {
			if len(edge) != len(a.Preds) {
				return fmt.Errorf("ixgo bytecode: invalid phi shape")
			}
		}
		for _, edge := range a.RuntimeEdges {
			if len(edge) != len(a.Preds) {
				return fmt.Errorf("ixgo bytecode: invalid phi runtime shape")
			}
		}
	}
	if a.Kind == AuxJump && (a.JumpTarget < 0 || int(a.JumpTarget) >= len(f.Blocks)) {
		return fmt.Errorf("ixgo bytecode: invalid jump")
	}
	if a.Kind == AuxIf {
		for _, x := range a.Targets {
			if x < 0 || int(x) >= len(f.Blocks) {
				return fmt.Errorf("ixgo bytecode: invalid branch")
			}
		}
	}
	if a.Kind == AuxClosure || a.Kind == AuxClosureCall || a.Kind == AuxBodyCall {
		if a.Body == 0 || int(a.Body) > len(p.Functions) || !regs(a.Registers) {
			return fmt.Errorf("ixgo bytecode: invalid closure reference")
		}
	}
	return nil
}

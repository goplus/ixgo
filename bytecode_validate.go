//go:build instruction

package ixgo

import (
	"fmt"
	"strings"
)

// bytecodeInstructionTags describes the wire auxiliary shape required by each opcode.
var bytecodeInstructionTags = map[instructionOpcode]map[string]bool{
	opAlloc: {"creationAux": true}, opPhi: {"phiAux": true},
	opCall:  {"callSiteAux": true, "callAux": true, "directCallAux": true, "externalCallAux": true, "dynamicCallAux": true, "invokeCallAux": true, "builtinCallAux": true, "bodyCallAux": true, "closureCallAux": true},
	opBinOp: {"binaryOpAux": true}, opUnOp: {"unaryOpAux": true},
	opChangeInterface: {"conversionAux": true}, opChangeType: {"conversionAux": true}, opConvert: {"conversionAux": true}, opMakeInterface: {"conversionAux": true},
	opMakeClosure: {"closureAux": true}, opMakeChan: {"creationAux": true}, opMakeMap: {"creationAux": true}, opMakeSlice: {"creationAux": true},
	opSlice: {"sliceAux": true}, opFieldAddr: {"fieldAux": true}, opField: {"fieldAux": true}, opIndexAddr: {"indexAux": true}, opIndex: {"indexAux": true}, opLookup: {"lookupAux": true},
	opSelect: {"selectAux": true}, opSliceToArrayPointer: {"conversionAux": true}, opRange: {"rangeAux": true}, opNext: {"nextAux": true}, opTypeAssert: {"typeAssertAux": true},
	opExtract: {"extractAux": true}, opJump: {"jumpAux": true}, opIf: {"ifAux": true}, opReturn: {"returnAux": true}, opRunDefers: {}, opPanic: {"panicAux": true},
	opGo:    {"callSiteAux": true, "callAux": true, "directCallAux": true, "externalCallAux": true, "dynamicCallAux": true, "invokeCallAux": true, "builtinCallAux": true, "bodyCallAux": true, "closureCallAux": true},
	opDefer: {"callSiteAux": true, "callAux": true, "directCallAux": true, "externalCallAux": true, "dynamicCallAux": true, "invokeCallAux": true, "builtinCallAux": true, "bodyCallAux": true, "closureCallAux": true},
	opSend:  {"sendAux": true}, opStore: {"storeAux": true}, opMapUpdate: {"mapUpdateAux": true}, opDebugRef: {"instructionDebugRefAux": true},
}

func validateBytecodeProgram(p *bytecodeProgram) error {
	if p == nil {
		return fmt.Errorf("ixgo bytecode: nil program")
	}
	if err := validateBytecodeProgramData(p); err != nil {
		return err
	}
	_, err := newBytecodeTypeDecoder(p.Types)
	return err
}

// Type construction validates the graph separately and supplies it to the loader.
func validateBytecodeProgramData(p *bytecodeProgram) error {
	if p == nil {
		return fmt.Errorf("ixgo bytecode: nil program")
	}
	if p.Version != bytecodeVersion {
		return fmt.Errorf("ixgo bytecode: unsupported version %d", p.Version)
	}
	if p.Main == "" {
		return fmt.Errorf("ixgo bytecode: missing main package")
	}
	seenNames := make(map[bytecodeTypeID]bool, len(p.RuntimeTypeNames))
	for _, n := range p.RuntimeTypeNames {
		if n.Type == 0 || int(n.Type) > len(p.Types.Types) || seenNames[n.Type] {
			return fmt.Errorf("ixgo bytecode: invalid runtime type name reference")
		}
		t := p.Types.Types[n.Type-1]
		if t.Kind != "named" || n.Name == "" || n.Package != t.Package ||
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
	globals := make(map[string]bool, len(p.Globals))
	for _, g := range p.Globals {
		if g.Name == "" || globals[g.Name] {
			return fmt.Errorf("ixgo bytecode: duplicate global %q", g.Name)
		}
		globals[g.Name] = true
		if err := validTypeID(p.Types, g.Type); err != nil {
			return err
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

func validTypeID(t bytecodeTypeTable, id bytecodeTypeID) error {
	if id != 0 && int(id) > len(t.Types) {
		return fmt.Errorf("ixgo bytecode: invalid type reference %d", id)
	}
	return nil
}
func validReg(r register, n int) bool { return r == -1 || (r >= 0 && int(r) < n) }
func validRegs(rs []register, n int) bool {
	for _, r := range rs {
		if !validReg(r, n) {
			return false
		}
	}
	return true
}

func validateBytecodeWireFunction(p *bytecodeProgram, fi int) error {
	f := &p.Functions[fi]
	prefix := fmt.Sprintf("ixgo bytecode: function %q: ", f.Name)
	if f.Name == "" || f.Args < 0 || f.Results < 0 || f.Env < 0 || f.Args+f.Results+f.Env > len(f.Stack) || len(f.Code) == 0 || !validReg(f.ChildFrame, len(f.Stack)) {
		return fmt.Errorf("%sinvalid function layout", prefix)
	}
	if err := validTypeID(p.Types, f.Signature); err != nil {
		return err
	}
	for _, r := range f.CacheRegs {
		if !validReg(r, len(f.Stack)) {
			return fmt.Errorf("%sinvalid cache register", prefix)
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
	if len(f.Blocks) == 0 || (f.Recover && (f.RecoverPC < 0 || int(f.RecoverPC) >= len(f.Code))) {
		return fmt.Errorf("%sinvalid blocks or recovery entry", prefix)
	}
	for _, r := range f.ClearRanges {
		if r[0] < 0 || r[1] > register(len(f.Stack)) || r[1] < r[0] {
			return fmt.Errorf("%sinvalid cleanup range", prefix)
		}
	}
	if f.HasGC && p.GC && len(f.GCRegs) != len(f.Code) {
		return fmt.Errorf("%sinvalid GC metadata", prefix)
	}
	for _, rs := range f.GCRegs {
		if !validRegs(rs, len(f.Stack)) {
			return fmt.Errorf("%sinvalid GC register", prefix)
		}
	}
	for pc, d := range f.Code {
		if d.Op <= opInvalid || d.Op > opDebugRef || !validReg(d.Result, len(f.Stack)) || !validReg(d.RuntimeResult, len(f.Stack)) || !validRegs(d.Args, len(f.Stack)) || !validRegs(d.RuntimeArgs, len(f.Stack)) || len(d.Args) != len(d.ArgKinds) {
			return fmt.Errorf("%sinvalid instruction %d", prefix, pc)
		}
		if err := validateBytecodeInstruction(p, f, d, pc); err != nil {
			return err
		}
	}
	for _, pc := range f.InjectReturns {
		if pc < 0 || pc >= len(f.Code) || f.Code[pc].Op != opReturn {
			return fmt.Errorf("%sinvalid injected return", prefix)
		}
	}
	if f.Numeric != nil {
		for r, t := range f.Numeric.Types {
			if !validReg(r, len(f.Stack)) {
				return fmt.Errorf("%sinvalid numeric register", prefix)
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

func validateBytecodeInstruction(p *bytecodeProgram, f *bytecodeFunction, d bytecodeInstruction, pc int) error {
	k := d.Aux.Kind
	allowed := bytecodeInstructionTags[d.Op]
	if d.Op != opRunDefers && !allowed[k] {
		return fmt.Errorf("ixgo bytecode: function %q: instruction %d has auxiliary kind %q", f.Name, pc, k)
	}
	valid := func(r register) bool { return r == 0 || validReg(r, len(f.Stack)) }
	regs := func(rs []register) bool { return validRegs(rs, len(f.Stack)) }
	checkTypes := func(ids ...bytecodeTypeID) error {
		for _, id := range ids {
			if err := validTypeID(p.Types, id); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkTypes(d.Aux.Type, d.Aux.RightType, d.Aux.Source, d.Aux.Target, d.Aux.Key, d.Aux.Element, d.Aux.Field, d.Aux.Chan, d.Aux.Address, d.Aux.Map, d.Aux.Signature, d.Aux.GoType, d.Aux.Call.Signature); err != nil {
		return err
	}
	for _, r := range []register{d.Aux.RuntimeSource, d.Aux.RuntimeKey, d.Aux.RuntimeIndex, d.Aux.RuntimeLow, d.Aux.RuntimeHigh, d.Aux.RuntimeMax, d.Aux.RuntimeChan, d.Aux.RuntimeValue, d.Aux.RuntimeAddress, d.Aux.ReceiverCache, d.Aux.Call.DeferStack, d.Aux.Call.Target, d.Aux.Call.Runtime.DeferStack, d.Aux.Call.Runtime.Target, d.Aux.BuiltinRuntime.Result} {
		if !valid(r) {
			return fmt.Errorf("ixgo bytecode: invalid auxiliary register")
		}
	}
	for _, rs := range [][]register{d.Aux.Registers, d.Aux.RuntimeResults, d.Aux.Call.Arguments, d.Aux.Call.ExtractResults, d.Aux.Call.Runtime.Arguments, d.Aux.Call.Runtime.ExtractResults, d.Aux.BuiltinRuntime.Arguments} {
		if !regs(rs) {
			return fmt.Errorf("ixgo bytecode: invalid auxiliary register")
		}
	}
	for _, e := range d.Aux.Edges {
		if !regs(e) {
			return fmt.Errorf("ixgo bytecode: invalid phi edge")
		}
	}
	for _, e := range d.Aux.RuntimeEdges {
		if !regs(e) {
			return fmt.Errorf("ixgo bytecode: invalid phi runtime edge")
		}
	}
	if d.Aux.Kind == "phiAux" {
		for _, edge := range d.Aux.Edges {
			if len(edge) != len(d.Aux.Preds) {
				return fmt.Errorf("ixgo bytecode: invalid phi shape")
			}
		}
		for _, edge := range d.Aux.RuntimeEdges {
			if len(edge) != len(d.Aux.Preds) {
				return fmt.Errorf("ixgo bytecode: invalid phi runtime shape")
			}
		}
	}
	if d.Aux.Kind == "jumpAux" && (d.Aux.JumpTarget < 0 || int(d.Aux.JumpTarget) >= len(f.Blocks)) {
		return fmt.Errorf("ixgo bytecode: invalid jump")
	}
	if d.Aux.Kind == "ifAux" {
		for _, x := range d.Aux.Targets {
			if x < 0 || int(x) >= len(f.Blocks) {
				return fmt.Errorf("ixgo bytecode: invalid branch")
			}
		}
	}
	if d.Aux.Kind == "closureAux" || d.Aux.Kind == "closureCallAux" {
		if d.Aux.Body == 0 || int(d.Aux.Body) > len(p.Functions) || !regs(d.Aux.Registers) {
			return fmt.Errorf("ixgo bytecode: invalid closure reference")
		}
	}
	return nil
}

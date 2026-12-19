/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package bytecodebind links cached bytecode to the interpreter's runtime objects.
package bytecodebind

import (
	"fmt"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// Options resolves process-local values and host symbols. ResolveValue can
// supply values that depend on the runtime type table or global storage.
type Options struct {
	Config       interp.Config
	ResolveValue func(bc.Value) (interp.Value, error)
	ResolveHost  func(string) (reflect.Value, bool)
	ResolveType  func(types.Type) (reflect.Type, bool)
	Debug        func(bytecodeexec.DebugRef)
}

// Bind validates and links a program before publishing its main-package entries.
func Bind(p *bc.Program, opts Options) (*interp.Interp, error) {
	decoder, err := bc.ValidateTypes(p)
	if err != nil {
		return nil, err
	}
	return BindValidated(p, decoder, opts)
}

// BindValidated links a program using the decoder returned by ValidateTypes for p.
// The program and its type table must remain unchanged after validation.
func BindValidated(p *bc.Program, decoder *bc.TypeDecoder, opts Options) (*interp.Interp, error) {
	var err error
	if p.GC {
		opts = gcHost(opts)
	}
	var fset *token.FileSet
	if len(p.FileSet) != 0 {
		fset, err = bc.DecodeFileSet(p.FileSet)
		if err != nil {
			return nil, err
		}
	}
	i := interp.New(opts.Config)
	funcs := make([]*interp.Function, len(p.Functions))
	for j, f := range p.Functions {
		funcs[j] = i.ReserveFunction(f.Results, f.Args, f.Env, len(f.Stack))
	}
	methods, err := prepareMethods(p, decoder, funcs)
	if err != nil {
		return nil, err
	}
	rt := runtimeTypes(decoder, hostTypes{resolve: opts.ResolveType, resolveHost: opts.ResolveHost, methods: methods})
	for _, m := range p.Methods {
		t, err := rt(m.Type)
		if err != nil {
			return nil, err
		}
		if !i.BindMethod(t, m.Name, funcs[m.Function-1]) {
			return nil, fmt.Errorf("bytecodebind: duplicate method %v.%s", t, m.Name)
		}
	}
	resolveValue := opts.ResolveValue
	globals := make(map[string]interp.Value)
	for _, g := range p.Globals {
		if g.External || g.Alias != "" {
			continue
		}
		typ, err := rt(g.Type)
		if err != nil {
			return nil, fmt.Errorf("bytecodebind: global %s: %w", g.Name, err)
		}
		globals[g.Name] = reflect.New(typ).Interface()
	}
	opts.ResolveValue = func(v bc.Value) (interp.Value, error) {
		if v.Kind == bc.ValueGlobal && globals[v.Text] != nil {
			return globals[v.Text], nil
		}
		if resolveValue != nil {
			return resolveValue(v)
		}
		return nil, fmt.Errorf("unsupported value %s (type %d)", v.Kind, v.Type)
	}
	entries := make(map[string]*interp.Function)
	for j, f := range p.Functions {
		if len(f.Code) > math.MaxInt32 || f.Memo != nil || len(f.InjectReturns) != 0 {
			return nil, fmt.Errorf("bytecodebind: unsupported function layout for %s", f.Name)
		}
		target := funcs[j]
		target.Metadata = interp.Metadata{Signature: target.Metadata.Signature, InterfaceThunk: f.InterfaceThunk, Name: f.NameMetadata, FileSet: fset, ShortName: f.Member, Entry: f.EntryPos, SourcePositions: slices.Clone(f.Positions)}
		if target.Metadata.Name == "" {
			target.Metadata.Name = f.Name
		}

		for r, v := range f.Stack {
			value, err := bindValue(v, rt, opts, funcs, 0)
			if err != nil {
				return nil, fmt.Errorf("bytecodebind: %s register %d: %w", f.Name, r, err)
			}
			target.Stack[r] = value
		}
		for block, pc := range f.Blocks {
			target.Blocks = append(target.Blocks, obj.PC(pc))
			if f.Recover && pc == int(f.RecoverPC) {
				target.SetRecoverBlock(block)
			}
		}
		if f.Blocks[0] != 0 || (f.Recover && !slices.Contains(f.Blocks, int(f.RecoverPC))) {
			return nil, fmt.Errorf("bytecodebind: invalid entry block for %s", f.Name)
		}
		code := make(bytecodeexec.Code, len(f.Code))
		var childCache bool
		for pc, raw := range f.Code {
			d, err := bindInstruction(raw, f, funcs, decoder, rt, opts, target)
			if err != nil {
				return nil, fmt.Errorf("bytecodebind: %s pc %d (%s): %w", f.Name, pc, raw.Op, err)
			}
			if pc == len(code)-1 && d.Op != obj.OpReturn && d.Op != obj.OpPanic && d.Op != obj.OpJump && d.Op != obj.OpIf {
				return nil, fmt.Errorf("bytecodebind: %s falls off the instruction stream", f.Name)
			}
			childCache = childCache || (d.Op == obj.OpCall && d.Body != nil && d.Body.Results > 1)
			d.GC = p.GC
			code[pc] = d
		}
		if p.GC {
			bindGC(f, target)
		}
		if childCache {
			// Reserve a private slot after the artifact and bound constants.
			target.ChildFrame = obj.Register(len(target.Stack))
			target.CacheRegs = append(target.CacheRegs, target.ChildFrame)
			target.Stack = append(target.Stack, nil)
		}
		target.Dispatch = code
		target.AssignPCs(len(code))
		if f.Package == p.Main && f.Member != "" {
			if entries[f.Member] != nil {
				return nil, fmt.Errorf("bytecodebind: duplicate entry %s", f.Member)
			}
			entries[f.Member] = target
		}
	}
	if !p.GC && opts.Config.ExecutionTracker == nil {
		bindNumeric(p, funcs, decoder)
	}
	for name, f := range entries {
		i.BindEntry(name, f)
	}
	return i, nil
}

func bindValue(v bc.Value, rt runtimeType, opts Options, funcs []*interp.Function, depth int) (interp.Value, error) {
	if depth > 64 {
		return nil, fmt.Errorf("value nesting exceeds limit")
	}
	switch v.Kind {
	case bc.ValueFunction:
		if v.Body == 0 || uint64(v.Body) > uint64(len(funcs)) {
			return nil, fmt.Errorf("invalid function value")
		}
		fn := funcs[v.Body-1]
		if len(v.Env) == 0 && fn.Env != 0 {
			// The compiler retains the unbound function identity used by MakeClosure.
			return fn, nil
		}
		if len(v.Env) != fn.Env {
			return nil, fmt.Errorf("invalid function environment")
		}
		env := make([]interp.Value, len(v.Env))
		for j, item := range v.Env {
			x, err := bindValue(item, rt, opts, funcs, depth+1)
			if err != nil {
				return nil, err
			}
			env[j] = x
		}
		if v.Type == 0 {
			return &interp.Closure{Function: fn, Env: env}, nil
		}
		t, err := rt(v.Type)
		if err != nil {
			return nil, err
		}
		if sig := fn.Metadata.Signature; t.Kind() == reflect.Func && sig != nil && sig.Recv() != nil && t.NumIn()+1 == fn.Args && t.NumOut() == fn.Results {
			// A wire signature with a receiver resolves to its receiver-free reflection type.
			return fn, nil
		}
		if t.Kind() != reflect.Func || t.NumIn() != fn.Args || t.NumOut() != fn.Results {
			return nil, fmt.Errorf("invalid function value signature %v for %s (%d args, %d results; %v)", t, fn.Metadata.Name, fn.Args, fn.Results, fn.Metadata.Signature)
		}
		return fn.MakeFunction(t, env).Interface(), nil
	case bc.ValueExternal:
		return resolveHost(opts, v.Text)
	case bc.ValueNil:
		return nil, nil
	case bc.ValueInvalidReflect:
		return reflect.Value{}, nil
	}
	if v.Type != 0 && v.Kind != bc.ValueGlobal {
		t, err := rt(v.Type)
		if err != nil {
			return nil, err
		}
		switch v.Kind {
		case bc.ValueReflect:
			if len(v.Env) == 1 {
				x, err := bindValue(v.Env[0], rt, opts, funcs, depth+1)
				if err != nil {
					return nil, err
				}
				if x == nil {
					return reflect.Zero(t), nil
				}
				r := reflect.ValueOf(x)
				if r.Type() == t {
					return r, nil
				}
				if r.Type().AssignableTo(t) {
					out := reflect.New(t).Elem()
					out.Set(r)
					return out, nil
				}
			}
		case bc.ValueZero:
			return reflect.Zero(t).Interface(), nil
		case bc.ValueString:
			if t.Kind() == reflect.String {
				return reflect.ValueOf(v.Text).Convert(t).Interface(), nil
			}
		default:
			base := scalarBase(t.Kind())
			if base != nil {
				if val, ok := scalarValue(v, base); ok {
					return reflect.ValueOf(val).Convert(t).Interface(), nil
				}
			}
		}
	}
	if opts.ResolveValue != nil {
		return opts.ResolveValue(v)
	}
	return nil, fmt.Errorf("unsupported value %s (type %d)", v.Kind, v.Type)
}

func bindInstruction(raw bc.Instruction, f bc.Function, funcs []*interp.Function, dec *bc.TypeDecoder, rt runtimeType, opts Options, target *interp.Function) (bytecodeexec.Instruction, error) {
	a := raw.Aux.Expand()
	d := bytecodeexec.Instruction{Op: raw.Op, Source: raw.Source, Result: raw.RuntimeResult, Args: slices.Clone(raw.RuntimeArgs)}
	valid := func(r obj.Register) bool { return r >= 0 && int(r) < len(f.Stack) }
	check := func(rs []obj.Register) bool {
		for _, r := range rs {
			if !valid(r) {
				return false
			}
		}
		return true
	}
	invalid := func() (bytecodeexec.Instruction, error) { return d, fmt.Errorf("invalid operands") }
	switch d.Op {
	case obj.OpJump:
		d.Targets[0] = a.JumpTarget
	case obj.OpIf:
		d.Targets = a.Targets
		if a.Constant()[0] {
			d.Op = obj.OpJump
			if !a.Condition() {
				d.Targets[0] = a.Targets[1]
			}
			break
		}
		if len(d.Args) != 1 || !check(d.Args) {
			return invalid()
		}
	case obj.OpPhi:
		dests, edges := a.RuntimeResults, a.RuntimeEdges
		if dests == nil {
			dests, edges = a.Registers, a.Edges
		}
		if !check(dests) || len(dests) != len(edges) {
			return invalid()
		}
		for _, edge := range edges {
			if !check(edge) {
				return invalid()
			}
		}
		d.Dests = slices.Clone(dests)
		d.Preds = slices.Clone(a.Preds)
		for _, edge := range edges {
			d.Edges = append(d.Edges, slices.Clone(edge))
		}
	case obj.OpReturn:
		if a.RuntimeResults != nil {
			d.Args = slices.Clone(a.RuntimeResults)
		}
		if a.Results != f.Results || len(d.Args) != f.Results || !check(d.Args) {
			return invalid()
		}
	case obj.OpBinOp, obj.OpUnOp:
		unary := d.Op == obj.OpUnOp
		n := 2
		if unary {
			n = 1
		}
		if len(d.Args) != n || !valid(d.Result) {
			return invalid()
		}
		if unary && a.Op == token.ARROW {
			d.Token = a.Op
			err := bindCollection(&d, a, rt, valid)
			return d, err
		}
		if unary && a.Op == token.MUL {
			if !check(d.Args) {
				return invalid()
			}
			break
		}
		ids := [2]bc.TypeID{a.Type, a.RightType}
		for j := 0; j < n; j++ {
			id := ids[j]
			if id == 0 && j == 1 {
				id = ids[0]
			}
			t, err := rt(id)
			if err != nil {
				return d, err
			}
			d.ScalarTypes[j] = t
			if a.Constant()[j] {
				val, err := bindValue(a.Values[j], rt, opts, funcs, 0)
				if err != nil {
					return d, err
				}
				if val != nil && reflect.TypeOf(val) != d.ScalarTypes[j] && !reflect.TypeOf(val).AssignableTo(d.ScalarTypes[j]) {
					return invalid()
				}
				d.Args[j] = obj.Register(len(target.Stack))
				target.Stack = append(target.Stack, val)
			} else if !valid(d.Args[j]) {
				return invalid()
			}
		}
		rhs := reflect.Invalid
		if !unary {
			rhs = d.ScalarTypes[1].Kind()
			if a.Op != token.SHL && a.Op != token.SHR && d.ScalarTypes[0] != d.ScalarTypes[1] && d.ScalarTypes[0].Kind() != reflect.Interface && d.ScalarTypes[1].Kind() != reflect.Interface {
				return invalid()
			}
		}
		d.Token = a.Op
		d.Scalar = bytecodeexec.BindScalar(a.Op, d.ScalarTypes[0].Kind(), rhs, unary)
		if d.Scalar == nil && !bytecodeexec.SupportsBoxedBinary(a.Op, d.ScalarTypes[0], d.ScalarTypes[1]) {
			return d, fmt.Errorf("unsupported scalar operator %s", a.Op)
		}
		d.ScalarResult = d.ScalarTypes[0]
		switch a.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			d.ScalarResult = reflect.TypeFor[bool]()
		}
	case obj.OpStore:
		d.Args = []obj.Register{a.RuntimeAddress, a.RuntimeValue}
		if !check(d.Args) {
			return invalid()
		}
	case obj.OpChangeInterface, obj.OpMakeInterface:
		d.Args = []obj.Register{a.RuntimeSource}
		if len(d.Args) != 1 || !check(d.Args) || !valid(d.Result) {
			return invalid()
		}
	case obj.OpExtract:
		if len(d.Args) != 1 || !check(d.Args) || a.Index < 0 || !valid(d.Result) {
			return invalid()
		}
		d.Index = a.Index
	case obj.OpMakeChan, obj.OpMakeMap, obj.OpMakeSlice, obj.OpLookup, obj.OpRange,
		obj.OpNext, obj.OpSelect, obj.OpSend, obj.OpMapUpdate:
		err := bindCollection(&d, a, rt, valid)
		return d, err
	case obj.OpAlloc, obj.OpChangeType, obj.OpConvert, obj.OpSlice, obj.OpFieldAddr,
		obj.OpField, obj.OpIndexAddr, obj.OpIndex, obj.OpSliceToArrayPointer, obj.OpTypeAssert,
		obj.OpMakeClosure, obj.OpDebugRef:
		err := bindObject(&d, a, rt, dec, funcs, opts, target, valid)
		return d, err
	case obj.OpCall, obj.OpDefer, obj.OpGo:
		if a.Kind == bc.AuxClosureCall || a.Kind == bc.AuxInvokeCall || a.Kind == bc.AuxBuiltinCall {
			err := bindSpecialCall(&d, a, f, funcs, rt, valid)
			return d, err
		}
		d.Target, d.DeferStack = -1, -1
		d.Args = slices.Clone(a.Call.Runtime.Arguments)
		d.Dests = slices.Clone(a.Call.Runtime.ExtractResults)
		var args, results int
		switch a.Kind {
		case bc.AuxBodyCall:
			d.Body = funcs[a.Body-1]
			args, results = d.Body.Args, d.Body.Results
			if d.Body.Env != 0 {
				return invalid()
			}
		case bc.AuxDynamicCall:
			d.Target = a.Call.Runtime.Target
			if !valid(d.Target) {
				return invalid()
			}
			args, results = len(d.Args), len(d.Dests)
		case bc.AuxExternalCall, bc.AuxDirectCall:
			var err error
			d.Host, err = resolveHost(opts, a.Symbol)
			if err != nil {
				return d, err
			}
			args, results = d.Host.Type().NumIn(), d.Host.Type().NumOut()
			if interp.HasFrameParameter(d.Host.Type()) {
				args--
			}
		default:
			return d, fmt.Errorf("unsupported call kind %s", a.Kind)
		}
		if d.Op == obj.OpDefer {
			d.DeferStack = a.Call.Runtime.DeferStack
			if d.DeferStack != -1 && !valid(d.DeferStack) {
				return invalid()
			}
			if !f.Recover && d.DeferStack == -1 {
				return invalid()
			}
		}
		if d.Op == obj.OpCall && d.Result != -1 && !valid(d.Result) {
			return invalid()
		}
		for _, dst := range d.Dests {
			if dst != -1 && !valid(dst) {
				return invalid()
			}
		}
		if len(d.Args) != args || !check(d.Args) || (d.Dests != nil && (len(d.Dests) != results || d.Op != obj.OpCall)) {
			return invalid()
		}
	case obj.OpPanic:
		if !valid(a.RuntimeValue) {
			return invalid()
		}
		d.Args = []obj.Register{a.RuntimeValue}
	case obj.OpRunDefers:
	default:
		return d, fmt.Errorf("unsupported opcode")
	}
	return d, nil
}

func resolveHost(opts Options, symbol string) (reflect.Value, error) {
	if opts.ResolveHost != nil && symbol != "" {
		if v, ok := opts.ResolveHost(symbol); ok && v.Kind() == reflect.Func && !v.IsNil() {
			return v, nil
		}
	}
	return reflect.Value{}, fmt.Errorf("unresolved host symbol %q", symbol)
}

func scalarValue(v bc.Value, t reflect.Type) (any, bool) {
	bits := [2]uint64{v.Bits, v.Imag}
	k := t.Kind()
	switch v.Kind {
	case bc.ValueZero:
		bits = [2]uint64{}
	case bc.ValueBool:
		if k != reflect.Bool || v.Bits > 1 {
			return nil, false
		}
	case bc.ValueInt:
		if k < reflect.Int || k > reflect.Int64 || reflect.Zero(t).OverflowInt(int64(v.Bits)) {
			return nil, false
		}
	case bc.ValueUint:
		if k < reflect.Uint || k > reflect.Uintptr || reflect.Zero(t).OverflowUint(v.Bits) {
			return nil, false
		}
	case bc.ValueFloat32:
		if k != reflect.Float32 || v.Bits > math.MaxUint32 {
			return nil, false
		}
	case bc.ValueFloat64:
		if k != reflect.Float64 {
			return nil, false
		}
	case bc.ValueComplex64:
		if k != reflect.Complex64 || v.Bits > math.MaxUint32 || v.Imag > math.MaxUint32 {
			return nil, false
		}
		bits[0] |= v.Imag << 32
	case bc.ValueComplex128:
		if k != reflect.Complex128 {
			return nil, false
		}
	default:
		return nil, false
	}
	return bytecodeexec.NumericValue(t, bits[:]), true
}

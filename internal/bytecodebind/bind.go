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
	"unsafe"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/ixgo/reg"
	"github.com/goplus/reflectx"
)

// Options resolves process-local values and host symbols. ResolveValue can
// supply values that depend on the runtime type table or global storage.
type Options struct {
	MethodChecker func(reflect.Type, reflectx.Method) bool
	// SourceMemo analyzes the original SSA body at a function index. It is not used when loading artifacts.
	SourceMemo func(int, MemoInstaller)
	// SourceDebug supplies original source metadata when available.
	SourceDebug func(function, pc int) (interp.DebugRef, bool)
	// FuncHook binds process-local source hooks to a compiled body.
	FuncHook func(function int) (enter, leave interp.Instruction)

	BoundGlobals   func(map[string]interp.Value)
	ReuseNamedType func(*types.Named) reflect.Type
	BoundNamedType func(*types.Named, reflect.Type)
	ForceNamedType func(bc.TypeID) bool
	// BoundCode may attach revision-local hooks before code is published.
	BoundCode func(int, *interp.Function, bytecodeexec.Code, func(bc.TypeID) (reflect.Type, error)) error

	LinkHost       func(load.Linkname) reflect.Value
	ResolveDirect  func(string, *types.Signature) (reg.DirectCallAdapter, bool)
	ExternalMethod func(reflect.Type, string) (reflect.Value, bool)
	DirectMethod   func(reflect.Type, string) (reg.DirectCallAdapter, bool)
	// MethodVersion tracks changes to external method and adapter lookups.
	MethodVersion func() uint64

	Config          interp.Config
	ResolveValue    func(bc.Value) (interp.Value, error)
	ResolveOverride func(string) (reflect.Value, bool)
	ResolveHost     func(string) (reflect.Value, bool)
	ResolveGlobal   func(string) (reflect.Value, bool)
	ResolveType     func(types.Type) (reflect.Type, bool)
	Debug           func(bytecodeexec.DebugRef)
	// SourceFileSet is used for in-process source compilation. Artifacts keep
	// using the encoded FileSet below.
	SourceFileSet *token.FileSet
}

// Bind validates and links a program before publishing its main-package entries.
func Bind(p *bc.Program, opts Options) (*interp.Interp, error) {
	decoder, err := bc.ValidateTypes(p)
	if err != nil {
		return nil, err
	}
	return BindValidated(p, &decoder.TypeIndex, opts)
}

// BindValidated links a structurally validated program with its matching type index.
// The program and its type table must remain unchanged after validation.
func BindValidated(p *bc.Program, decoder *bc.TypeIndex, opts Options) (*interp.Interp, error) {
	var err error
	if p.GC {
		opts = gcHost(opts)
	}
	fset := opts.SourceFileSet
	if fset == nil && len(p.FileSet) != 0 {
		fset, err = bc.DecodeFileSet(p.FileSet)
		if err != nil {
			return nil, err
		}
	}
	var sourceType func(reflect.Type) (types.Type, bool)
	if lookup := opts.ExternalMethod; lookup != nil {
		opts.Config.LookupExternalMethod = func(t reflect.Type, name string) (reflect.Value, bool) {
			return hostbind.LookupMethod(t, name, lookup, sourceType)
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
	rt, record := runtimeTypes(decoder, hostTypes{resolve: opts.ResolveType, resolveHost: opts.ResolveHost, methods: methods})
	bound := false
	defer func() {
		if !bound {
			record.ResetContext()
		}
	}()
	record.SetMethodChecker(opts.MethodChecker)

	sourceType = record.LookupLocalTypes
	if opts.ReuseNamedType != nil {
		for id := range p.Types.Types {
			t, err := decoder.Type(bc.TypeID(id + 1))
			if err != nil {
				return nil, err
			}
			if n, ok := t.(*types.Named); ok {
				if rt := opts.ReuseNamedType(n); rt != nil {
					record.BindType(n, rt)
				}
			}
		}
	}
	for _, m := range p.Methods {
		t, err := rt(m.Type)
		if err != nil {
			return nil, err
		}
		if !i.BindMethod(t, m.Name, funcs[m.Function-1]) {
			return nil, fmt.Errorf("bytecodebind: duplicate method %v.%s", t, m.Name)
		}
	}
	if opts.ResolveOverride != nil && opts.ResolveHost != nil {
		original := opts.ResolveHost
		externals := make(map[string]bc.External, len(p.Externals))
		for _, e := range p.Externals {
			externals[e.Symbol] = e
		}
		adapted := make(map[string]reflect.Value)
		resolveOverride := opts.ResolveOverride
		opts.ResolveHost = func(name string) (reflect.Value, bool) {
			if v, ok := adapted[name]; ok {
				return v, true
			}
			if e, ok := externals[name]; ok && !e.Link {
				if host, ok := resolveOverride(name); ok && host.Kind() == reflect.Func && !host.IsNil() {
					if typ, err := rt(e.Signature); err == nil {
						if e.Receiver != 0 {
							recv, err := rt(e.Receiver)
							if err != nil {
								return original(name)
							}
							typ = hostbind.WithReceiver(typ, recv)
						}
						if v, err := hostbind.AdaptExternalCall(host, typ, name); err == nil {
							adapted[name] = v
							return v, true
						}
					}
				}
			}
			return original(name)
		}
	}
	resolveValue := opts.ResolveValue
	opts, err = bindLinks(p, funcs, decoder, rt, opts)
	if err != nil {
		return nil, err
	}
	globals, err := bindGlobals(i, p, rt, opts)
	if err != nil {
		return nil, err
	}
	if opts.BoundGlobals != nil {
		opts.BoundGlobals(globals)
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
	optimizeCode := opts.Config.ExecutionTracker == nil && !opts.Config.EnableTracing &&
		opts.BoundCode == nil && opts.FuncHook == nil && opts.Debug == nil
	for j, f := range p.Functions {
		if len(f.Code) > math.MaxInt32 || f.Memo != nil || len(f.InjectReturns) != 0 {
			return nil, fmt.Errorf("bytecodebind: unsupported function layout for %s", f.Name)
		}
		target := funcs[j]
		target.Metadata = interp.Metadata{Signature: target.Metadata.Signature, InterfaceThunk: f.InterfaceThunk, Name: f.Name, RuntimeName: f.NameMetadata, FileSet: fset, ShortName: f.Member, Entry: f.EntryPos, SourcePositions: slices.Clone(f.Positions)}
		if target.Metadata.Name == "" {
			target.Metadata.Name = f.Name
		}

		if opts.ResolveOverride != nil && f.Env == 0 {
			if host, ok := opts.ResolveOverride(f.Name); ok {
				typ, err := rt(f.Signature)
				if err != nil {
					return nil, err
				}
				if sig := target.Metadata.Signature; sig != nil && sig.Recv() != nil {
					recv, err := runtimeReceiver(decoder, rt, f.Signature)
					if err != nil {
						return nil, err
					}
					typ = hostbind.WithReceiver(typ, recv)
				}
				if err := bindHostEntry(target, typ, host); err != nil {
					return nil, err
				}
				continue
			}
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
		var childCache, hasNext, hasLookup bool
		for pc, raw := range f.Code {
			d, err := bindInstruction(raw, f, funcs, decoder, rt, opts, target)
			if err != nil {
				return nil, fmt.Errorf("bytecodebind: %s pc %d (%s): %w", f.Name, pc, raw.Op, err)
			}
			if d.Debug != nil && d.Debug.Hook != nil && opts.SourceDebug != nil {
				if ref, ok := opts.SourceDebug(j, pc); ok {
					d.Debug.Event = ref
				}
			}
			if pc == len(code)-1 && d.Op != obj.OpReturn && d.Op != obj.OpPanic && d.Op != obj.OpJump && d.Op != obj.OpIf {
				return nil, fmt.Errorf("bytecodebind: %s falls off the instruction stream", f.Name)
			}
			childCache = childCache || (d.Op == obj.OpCall && d.Body != nil && d.Body.Results > 1)
			if roots := f.CallRoots[pc]; len(roots) != 0 {
				if d.Call == nil {
					d.Call = new(bytecodeexec.CallPlan)
				}
				d.Call.Roots = slices.Clone(roots)
			}
			d.GC = p.GC
			code[pc] = d
			switch d.Op {
			case obj.OpNext:
				hasNext = true
			case obj.OpLookup:
				hasLookup = hasLookup || d.Flags&bytecodeexec.CollectionCommaOK != 0
			}
		}
		if optimizeCode {
			fuseCompareDeref(code, f.Blocks)
			switch {
			case !p.GC && hasNext && hasLookup:
				fuseMixedExtracts(code, f.Blocks, len(f.Stack), f.Results)
			case hasNext:
				fuseNextExtract(code)
			case !p.GC && hasLookup:
				fuseLookupExtract(code, f.Blocks, len(f.Stack), f.Results)
			}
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
		if opts.Config.EnableTracing {
			// Metadata.Trace gates tracing in bytecodeexec.Code.Run, so it is
			// installed together with the per-PC trace points.
			points, traceInstructions := bindTrace(&f, fset)
			target.Metadata.Trace = traceInstructions
			for pc := range code {
				code[pc].Trace = &points[pc]
			}
		}
		if opts.BoundCode != nil {
			if err := opts.BoundCode(j, target, code, rt); err != nil {
				return nil, err
			}
		}
		target.Dispatch = code
		if opts.FuncHook != nil {
			enter, leave := opts.FuncHook(j)
			if enter != nil || leave != nil {
				bytecodeexec.BindFuncHooks(target, code, enter, leave, f.Recover, obj.PC(f.RecoverPC))
			}
		}
		target.AssignPCs(len(code))
	}
	if !p.GC && opts.Config.ExecutionTracker == nil && !opts.Config.EnableTracing && opts.BoundCode == nil && opts.FuncHook == nil && opts.Debug == nil {
		bindNumeric(p, funcs, decoder, rt)
	}
	if opts.SourceMemo != nil && opts.Config.ExecutionTracker == nil && !opts.Config.EnableTracing && opts.Config.Hooks == nil && opts.BoundCode == nil && opts.FuncHook == nil && opts.Debug == nil {
		bindMemo(funcs, opts.SourceMemo)
	}
	for _, fn := range funcs {
		if plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode); ok {
			plan.BindCallFrames()
		}
	}
	if err := bindMainSymbols(p, i, funcs, decoder, rt, opts); err != nil {
		return nil, err
	}
	if opts.BoundNamedType != nil {
		for id := range p.Types.Types {
			t, err := decoder.Type(bc.TypeID(id + 1))
			if err != nil {
				return nil, err
			}
			n, ok := t.(*types.Named)
			if !ok {
				continue
			}
			if t, ok, _ := record.LookupCache(n); ok {
				opts.BoundNamedType(n, t)
				continue
			}
			if opts.ForceNamedType == nil || !opts.ForceNamedType(bc.TypeID(id+1)) {
				continue
			}
			if _, err := rt(bc.TypeID(id + 1)); err != nil {
				return nil, err
			}
			if t, ok, _ := record.LookupCache(n); ok {
				opts.BoundNamedType(n, t)
			}
		}
	}
	// A REPL revision may share runtime types with other revisions.
	if opts.ReuseNamedType == nil && opts.BoundNamedType == nil {
		i.SetIcallContext(record)
	}
	bound = true
	return i, nil
}

func bindTrace(f *bc.Function, fset *token.FileSet) ([]interp.TracePoint, []string) {
	points := make([]interp.TracePoint, len(f.Code))
	instructions := make([]string, len(f.Code))
	if len(f.Trace) == len(f.Code) {
		for pc, point := range f.Trace {
			points[pc] = interp.TracePoint{Text: point.Text, Instruction: point.Instruction, Comment: point.Comment, Block: point.Block, Returns: point.Returns}
			instructions[pc] = point.Instruction
		}
		return points, instructions
	}
	blocks := make(map[int]int32, len(f.Blocks))
	for index, pc := range f.Blocks {
		blocks[pc] = int32(index)
	}
	for pc, raw := range f.Code {
		instruction := raw.Source.String()
		point := interp.TracePoint{Block: -1, Instruction: instruction, Returns: raw.Op == obj.OpReturn}
		if block, ok := blocks[pc]; ok {
			point.Block = block
		}
		pos := ""
		if fset != nil && pc < len(f.Positions) && f.Positions[pc] != token.NoPos {
			pos = fset.Position(f.Positions[pc]).String()
		}
		point.Text = fmt.Sprintf("\t%-20s %-40v\t%s\n", "bytecode."+raw.Op.String(), instruction, pos)
		points[pc] = point
		instructions[pc] = instruction
	}
	return points, instructions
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
		host, err := resolveHost(opts, v.Text)
		if err != nil {
			return nil, err
		}
		return host.Interface(), nil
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
				if t.Kind() == reflect.UnsafePointer && r.IsValid() && r.Kind() == reflect.Uintptr {
					return reflect.ValueOf(unsafe.Pointer(uintptr(r.Uint()))).Interface(), nil
				}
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

func bindInstruction(raw bc.Instruction, f bc.Function, funcs []*interp.Function, dec *bc.TypeIndex, rt runtimeType, opts Options, target *interp.Function) (bytecodeexec.Instruction, error) {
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
		if v, ok := raw.Aux.Data.(*bc.PackedJump); ok {
			d.Targets[0] = v.JumpTarget
		} else {
			d.Targets[0] = raw.Aux.Expand().JumpTarget
		}
		return d, nil
	case obj.OpIf:
		var branch bc.PackedIf
		if v, ok := raw.Aux.Data.(*bc.PackedIf); ok {
			branch = *v
		} else {
			a := raw.Aux.Expand()
			branch = bc.PackedIf{Targets: a.Targets, Constant: a.Constant(), Condition: a.Condition()}
		}
		d.Targets = branch.Targets
		if branch.Constant[0] {
			d.Op = obj.OpJump
			if !branch.Condition {
				d.Targets[0] = branch.Targets[1]
			}
		} else if len(d.Args) != 1 || !check(d.Args) {
			return invalid()
		}
		return d, nil
	case obj.OpExtract:
		var index int
		if v, ok := raw.Aux.Data.(*bc.PackedExtract); ok {
			index = v.Index
		} else {
			index = raw.Aux.Expand().Index
		}
		if len(d.Args) != 1 || !check(d.Args) || index < 0 || !valid(d.Result) {
			return invalid()
		}
		d.Index = index
		return d, nil
	}
	a := raw.Aux.Expand()
	switch d.Op {
	case obj.OpPhi:
		dests, edges := a.RuntimeResults, a.RuntimeEdges
		if dests == nil {
			dests, edges = a.Registers, a.Edges
		}
		if !check(dests) || len(dests) != len(edges) {
			return invalid()
		}
		for _, edge := range edges {
			if len(edge) != len(a.Preds) || !check(edge) {
				return invalid()
			}
		}
		d.Dests = slices.Clone(dests)
		d.Phi = &bytecodeexec.PhiInputs{Preds: slices.Clone(a.Preds), Sources: make([]obj.Register, len(a.Preds)*len(dests))}
		for i := range a.Preds {
			row := d.Phi.Row(i, len(dests))
			for j := range dests {
				row[j] = edges[j][i]
			}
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
			if a.Type != 0 {
				t, err := rt(a.Type)
				if err != nil {
					return d, err
				}
				if t.Kind() == reflect.Pointer && bytecodeexec.NumericType(t.Elem()) {
					d.Type = t.Elem()
					d.OperandType = t
				}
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
				if !(d.ScalarTypes[0].Comparable() && d.ScalarTypes[1].Comparable() && (a.Op == token.EQL || a.Op == token.NEQ)) {
					return invalid()
				}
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
		if d.Scalar == nil && !unary && (a.Op == token.EQL || a.Op == token.NEQ) &&
			d.ScalarTypes[0] == d.ScalarTypes[1] && d.ScalarTypes[0].Comparable() {
			switch d.ScalarTypes[0].Kind() {
			case reflect.Struct, reflect.Array:
				d.Compare = bytecodeexec.BindComparer(d.ScalarTypes[0])
			}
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
			if err == nil && a.Kind == bc.AuxInvokeCall && d.Op == obj.OpCall {
				version := opts.MethodVersion
				if opts.Config.Hooks != nil {
					version = nil // Hook method lookups have no invalidation contract.
				}
				d.Call.BindInvoke(opts.DirectMethod, version)
			}
			return d, err
		}
		d.Target, d.DeferStack = -1, -1
		d.Args = slices.Clone(a.Call.Runtime.Arguments)
		d.Dests = slices.Clone(a.Call.Runtime.ExtractResults)
		var args, results int
		switch a.Kind {
		case bc.AuxBodyCall:
			d.Body = funcs[a.Body-1]
			if d.Body.Env != 0 {
				return invalid()
			}
			args, results = d.Body.Args, d.Body.Results
		case bc.AuxDynamicCall:
			d.Target = a.Call.Runtime.Target
			if !valid(d.Target) {
				return invalid()
			}
			args, results = len(d.Args), len(d.Dests)
		case bc.AuxExternalCall, bc.AuxDirectCall:
			var sig *types.Signature
			if a.Call.Signature != 0 {
				t, err := dec.Type(a.Call.Signature)
				if err != nil {
					return d, err
				}
				sig, _ = t.(*types.Signature)
			}
			if d.Op == obj.OpCall && opts.ResolveDirect != nil && sig != nil {
				if adapter, ok := opts.ResolveDirect(a.Symbol, sig); ok {
					d.Direct = adapter
					args, results = sig.Params().Len(), sig.Results().Len()
					if sig.Recv() != nil {
						args++
					}
					break
				}
			}
			var err error
			d.Host, err = resolveHost(opts, a.Symbol)
			if err != nil {
				return d, err
			}
			hostType := d.Host.Type()
			args, results = hostType.NumIn(), hostType.NumOut()
			if interp.HasFrameParameter(hostType) {
				args--
			}
			if sig != nil {
				wantArgs := sig.Params().Len()
				if sig.Recv() != nil {
					wantArgs++
				}
				if args != wantArgs || results != sig.Results().Len() {
					return d, fmt.Errorf("bytecodebind: host symbol %q has signature %v, want %d arguments and %d results", a.Symbol, hostType, wantArgs, sig.Results().Len())
				}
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
		if k == reflect.UnsafePointer {
			return reflect.ValueOf(unsafe.Pointer(uintptr(v.Bits))).Interface(), true
		}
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

//go:build ixgo_legacy_stack

/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

package ixgo

import (
	"fmt"
	"go/types"
	"runtime"
	"strings"

	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

type replBackend struct {
	compiler   *Compiler
	fsMain     *replContinuation
	globalMap  map[string]interface{}
	importPkgs map[string]*types.Package
	evalInterp *Interp
}

func toResultEval(interp *Interp, vs []interface{}, rs *types.Tuple) (eval []*Eval) {
	for i, v := range vs {
		eval = append(eval, &Eval{v, interp.toType(rs.At(i).Type())})
	}
	return
}

func (r *Repl) initBackend() {
	ctx := r.ctx
	r.globalMap = make(map[string]interface{})
	r.importPkgs = make(map[string]*types.Package)
	ctx.RegisterExternal("main."+replEval, func(v ...interface{}) {
		if r.collectingResults() {
			r.lastEval = toEval(v)
		}
	})
	// reset runtime.GC to default
	ctx.RegisterExternal("runtime.GC", runtime.GC)
	ctx.evalCallFn = func(arg interface{}, res ...interface{}) {
		call, ok := arg.(*ssa.Call)
		if !ok || call == nil {
			return
		}
		for _, ref := range *call.Referrers() {
			// Debug metadata does not consume a result in the user's code.
			if _, debug := ref.(*ssa.DebugRef); !debug {
				return
			}
		}
		if !r.collectingResults() || r.evalInterp == nil {
			return
		}
		v := call.Call.Value
		if un, ok := v.(*ssa.UnOp); ok {
			v = un.X
		}
		if strings.Contains(v.Name(), "__ixgo_repl_") {
			return
		}
		r.lastEval = toResultEval(r.evalInterp, res, call.Call.Signature().Results())
	}
}

// Compiler returns the current revision’s compiler.
func (r *Repl) Compiler() *Compiler {
	return r.compiler
}

// InspectSymbol returns a member and its runtime value.
// For a global variable the value is its address. A source member can be
// returned with ok == false when its runtime value is unavailable.
func (r *Repl) InspectSymbol(key string) (ssa.Member, interface{}, bool) {
	c, i := r.compiler, r.interp
	if c == nil || i == nil {
		return nil, nil, false
	}
	m, ok := c.GetSymbol(key)
	if !ok {
		return nil, nil, false
	}
	if m.Package() == c.MainPkg() {
		v, ok := i.GetSymbol(m.Name())
		return m, v, ok
	}
	var v interface{}
	switch p := m.(type) {
	case *ssa.NamedConst:
		v = p.Value.Value
	case *ssa.Global:
		v, ok = globalToValue(i, c.ctx.Loader, p)
	case *ssa.Type:
		if uninstantiatedType(p.Type()) {
			return m, nil, false
		}
		v = i.toType(p.Type())
	case *ssa.Function:
		if p.Signature.TypeParams().Len() != 0 {
			return m, nil, false
		}
		if fn := c.replFunctions[p]; fn != nil {
			v = fn.replFunctionValue(p.Type())
		} else if ext, found := findExternFunc(i, &c.ctx.override, c.ctx.Loader, p); found {
			v = ext.Interface()
		} else {
			ok = false
		}
	default:
		ok = false
	}
	return m, v, ok
}

func (r *Repl) executeRevision(pkg *ssa.Package, evalImport, evalConst bool) error {
	compiler := NewCompiler(r.ctx, pkg)
	i, err := compiler.newInterp(r.globalMap)
	if err != nil {
		return err
	}
	r.evalInterp = i
	defer func() { r.evalInterp = nil }()
	if err := r.runInit(compiler, pkg); err != nil {
		return err
	}
	rmain, err := runReplFunction(compiler, pkg, "main", r.fsMain, nil)
	if err != nil {
		return err
	}
	if evalImport {
		for _, im := range pkg.Pkg.Imports() {
			if _, ok := r.importPkgs[im.Path()]; !ok {
				// Direct-call adapters execute against the already initialized host
				// package. Re-running its source init mixes host and interpreter values.
				if reg.HasDirectCalls(im.Path()) || r.ctx.SourcePackage(im.Path()) == nil {
					r.importPkgs[im.Path()] = im
					continue
				}
				if sp := pkg.Prog.ImportedPackage(im.Path()); sp != nil {
					if _, err := runReplFunction(compiler, sp, "init", nil, nil); err != nil {
						return err
					}
				}
				r.importPkgs[im.Path()] = im
			}
		}
	}
	if evalConst {
		m := pkg.Members["__ixgo_repl_const__"]
		c, _ := m.(*ssa.NamedConst)
		r.lastEval = []*Eval{&Eval{c.Value.Value, i.toType(c.Type())}}
		return nil
	}
	r.compiler = compiler
	r.interp = i
	r.fsMain = rmain
	i.saveReplGlobals(r.globalMap)
	return nil
}

func describeReplInit(f *compileFunction) (*replInitLayout, error) {
	layout := new(replInitLayout)
	if f != nil {
		for pc, instr := range f.ssaInstrs {
			call, ok := instr.(*ssa.Call)
			if !ok {
				continue
			}
			callee := call.Call.StaticCallee()
			if callee == nil || callee.Pkg != f.Fn.Pkg {
				continue
			}
			switch name := callee.Name(); {
			case name == replInitMarker:
				if layout.start != 0 {
					return nil, fmt.Errorf("multiple REPL initialization boundaries")
				}
				layout.start, layout.block = pc+1, instr.Block().Index
			case strings.HasPrefix(name, "init#"):
				layout.calls = append(layout.calls, pc)
			}
		}
	}
	if layout.start == 0 {
		return nil, fmt.Errorf("missing REPL initialization boundary")
	}
	return layout, nil
}

func (r *Repl) runInit(c *Compiler, pkg *ssa.Package) error {
	if c.replInit == nil || (r.compiler != nil && r.compiler.replInit == nil) {
		return fmt.Errorf("missing REPL initialization layout")
	}
	var resume *replInitLayout
	if r.compiler != nil {
		layout := *c.replInit
		// The session only appends declarations. Explicit init calls from the
		// last successful revision form the prefix of the current call list.
		n := len(r.compiler.replInit.calls)
		if n > len(layout.calls) || (n > 0 && layout.calls[0] < layout.start) {
			return fmt.Errorf("invalid REPL initializer layout")
		}
		layout.calls = layout.calls[:n]
		resume = &layout
	}
	_, err := runReplFunction(c, pkg, "init", nil, resume)
	return err
}

func runReplFunction(c *Compiler, pkg *ssa.Package, fnname string, previous *replContinuation, init *replInitLayout) (*replContinuation, error) {
	fn := pkg.Func(fnname)
	if fn == nil {
		return nil, fmt.Errorf("no function %v", fnname)
	}
	pfn := c.replFunctions[fn]
	if pfn == nil {
		return nil, fmt.Errorf("no executable function %v", fnname)
	}
	return pfn.resumeRepl(previous, init)
}

const markReplMain = false

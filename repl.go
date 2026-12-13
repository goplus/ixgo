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
	"go/ast"
	"go/constant"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	pathpkg "path"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"

	xconst "github.com/goplus/ixgo/internal/constant"
	"golang.org/x/tools/go/ssa"
)

/*
package main

import "fmt"

const/var/type/func

func main(){}
*/

const (
	replInitMarker = "__ixgo_repl_init_boundary__"
	replUsed       = "__ixgo_repl_used__"
	replEval       = "__ixgo_repl_eval__"
)

type Repl struct {
	ctx        *Context  // interp context
	builtin    *ast.File // builtin func
	compiler   *Compiler
	interp     *Interp                   // last interp
	fsMain     *fnState                  // func main
	globalMap  map[string]interface{}    // keep repl global map
	importPkgs map[string]*types.Package // checked imports
	fileName   string                    // file.go or file.gop
	source     string                    // all source
	imports    []string                  // import lines
	globals    []string                  // global var/func/type
	infuncs    []string                  // in main func
	evaluating atomic.Bool
	evalOwner  atomic.Uint64
	evalInterp *Interp // current revision, accessed only by the evaluation owner
	lastEval   []*Eval // last __ixgo_repl_eval__
}

type Eval struct {
	Value interface{} // constant.Value or interface{}
	Type  reflect.Type
}

func (e *Eval) String() string {
	if c, ok := e.Value.(constant.Value); ok {
		s, _ := xconst.ExactConstantEx(c, true)
		if c.Kind() == constant.Float {
			es := c.ExactString()
			return fmt.Sprintf("%v untyped %v\n(%v)", s, e.Type, es)
		} else {
			return fmt.Sprintf("%v untyped %v", s, e.Type)
		}
	}
	return fmt.Sprintf("%v %v", e.Value, e.Type)
}

func toEval(i []interface{}) (eval []*Eval) {
	for _, v := range i {
		eval = append(eval, &Eval{v, reflect.TypeOf(v)})
	}
	return
}

func toResultEval(interp *Interp, vs []interface{}, rs *types.Tuple) (eval []*Eval) {
	for i, v := range vs {
		eval = append(eval, &Eval{v, interp.toType(rs.At(i).Type())})
	}
	return
}

// NewRepl creates a REPL.
func NewRepl(ctx *Context) *Repl {
	r := &Repl{
		ctx:        ctx,
		globalMap:  make(map[string]interface{}),
		importPkgs: make(map[string]*types.Package),
	}
	ctx.SetEvalMode(true)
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
	if f, err := ParseBuiltin(r.ctx.FileSet, "main"); err == nil {
		r.builtin = f
	}
	return r
}

func (r *Repl) SetFileName(filename string) {
	r.fileName = filename
}

func (r *Repl) collectingResults() bool {
	owner := r.evalOwner.Load()
	return owner != 0 && owner == GoroutineID()
}

func (r *Repl) beginEval(owner uint64) error {
	if owner == 0 {
		return fmt.Errorf("REPL cannot identify the foreground goroutine")
	}
	if !r.evaluating.CompareAndSwap(false, true) {
		return fmt.Errorf("REPL evaluation already in progress")
	}
	r.evalOwner.Store(owner)
	return nil
}

// Eval evaluates one input and collects results from its foreground goroutine.
// The context must stay in eval mode during evaluation.
func (r *Repl) Eval(expr string) (tok token.Token, dump []*Eval, err error) {
	if err := r.beginEval(GoroutineID()); err != nil {
		return token.ILLEGAL, nil, err
	}
	defer func() {
		r.evalOwner.Store(0)
		r.evaluating.Store(false)
	}()
	if !r.ctx.IsEvalMode() {
		return token.ILLEGAL, nil, fmt.Errorf("REPL requires eval mode")
	}
	r.lastEval = nil
	tok, err = r.scanInput(expr)
	if err != nil {
		return tok, nil, err
	}
	err = r.eval(tok, expr)
	return tok, r.lastEval, err
}

// Compiler returns the compiler for the current REPL interpreter, or nil
// before the session has an interpreter.
func (r *Repl) Compiler() *Compiler {
	return r.compiler
}

func (r *Repl) Interp() *Interp {
	return r.interp
}

// InspectSymbol returns a member and its value in the current REPL session.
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
			v = fn.makeFunction(i.toType(p.Type()), nil).Interface()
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

func (r *Repl) Source() string {
	return r.source
}

func (r *Repl) buildSource(expr string, tok token.Token) string {
	v0 := strings.Join(r.imports, "\n")
	v1 := strings.Join(r.globals, "\n") + "\nvar _ = " + replInitMarker + "()\n"
	v2 := strings.Join(r.infuncs, "\n")
	switch tok {
	case token.IMPORT:
		v0 += "\n" + expr
	case token.CONST, token.VAR, token.TYPE, token.FUNC:
		v1 += "\n" + expr
	default:
		v2 += "\n" + expr
	}
	return fmt.Sprintf(`package main
%v
%v
func %s() int { return 0 }
func %s(interface{}) {}
func %s(...interface{})
func main() {
	%v
}
`, v0, v1, replInitMarker, replUsed, replEval, v2)
}

func (r *Repl) eval(tok token.Token, expr string) (err error) {
	var src string
	var inMain bool
	var evalConst bool
	var evalImport bool
	var newImports []string
	var lastErrors []error
	switch tok {
	case token.PACKAGE:
		// skip package
		return nil
	case token.IMPORT:
		pkgs, err := parseImport(expr)
		if err != nil {
			return err
		}
		seen := make(map[string]bool, len(r.imports))
		for _, imp := range r.imports {
			seen[imp] = true
		}
		newImports = make([]string, 0, len(pkgs))
		for _, pkg := range pkgs {
			var imp string
			if pkg.name == "" || pkg.name == pkg.pkg {
				imp = `import "` + pkg.pkg + `"`
			} else {
				imp = `import ` + pkg.name + ` "` + pkg.pkg + `"`
			}
			if !seen[imp] {
				seen[imp] = true
				newImports = append(newImports, imp)
			}
			blank := `import _ "` + pkg.pkg + `"`
			if !seen[blank] {
				seen[blank] = true
				newImports = append(newImports, blank)
			}
		}
		if len(newImports) == 0 {
			return nil
		}
		evalImport = true
		src = r.buildSource(strings.Join(newImports, "\n"), tok)
	case token.FUNC:
		src = r.buildSource(expr, tok)
		errors, err := r.check(r.fileName, src)
		if err != nil {
			// check funlit
			msg := err.Error()
			if strings.Contains(msg, errMaybeGoFunLit) || strings.Contains(msg, errMaybeGopFunLit) {
				inMain = true
				src = r.buildSource(expr, token.ILLEGAL)
				errors, err = r.check(r.fileName, src)
			}
			if err != nil {
				return err
			}
		}
		if errors != nil {
			return errors[0]
		}
	case token.CONST, token.TYPE, token.VAR:
		src = r.buildSource(expr, tok)
		errors, err := r.check(r.fileName, src)
		if err != nil {
			return err
		}
		if errors != nil {
			return errors[0]
		}
	default:
		orgExpr := expr
		switch tok {
		case token.FOR, token.IF, token.SWITCH, token.SELECT:
			expr = "func(){\n" + expr + "\n}()"
		case token.INT, token.FLOAT, token.IMAG, token.CHAR, token.STRING,
			token.ADD, token.SUB, token.NOT, token.XOR,
			token.LPAREN, token.LBRACK, token.LBRACE:
			expr = replEval + "(" + expr + ")"
		}
		inMain = true
		src = r.buildSource(expr, tok)
		errors, err := r.check(r.fileName, src)
		if err != nil {
			return err
		}
		var fixed []string
		for _, err := range errors {
			e, ok := err.(types.Error)
			if !ok {
				return e
			}
			if v, ok := isTypesDeclaredNotUsed(e.Msg); ok {
				fixed = append(fixed, replUsed+"(&"+v+")")
				// fixed = append(fixed, "__ixgo_repl_eval__("+v+")")
			} else if strings.HasSuffix(e.Msg, errIsNotUsed) {
				if _, ok := extractConstant([]byte(e.Msg[:len(e.Msg)-len(errIsNotUsed)])); ok {
					expr = "const __ixgo_repl_const__ = " + orgExpr
					tok = token.CONST
					evalConst = true
				} else {
					expr = replEval + "(" + orgExpr + ")"
				}
			} else if strings.HasSuffix(e.Msg, errDumpOverflows) {
				if _, ok := extractConstant([]byte(e.Msg[:len(e.Msg)-len(errDumpOverflows)])); ok {
					expr = "const __ixgo_repl_const__ = " + orgExpr
					tok = token.CONST
					evalConst = true
				} else {
					return e
				}
			} else {
				return e
			}
		}
		lastErrors = errors
		if len(fixed) != 0 {
			expr += "\n" + strings.Join(fixed, "\n")
		}
		src = r.buildSource(expr, tok)
	}
	pkg, err := r.ctx.LoadFile(r.fileName, src)
	if err != nil {
		if lastErrors != nil {
			return lastErrors[0]
		}
		return err
	}
	compiler := NewCompiler(r.ctx, pkg, nil)
	i, err := compiler.newInterp(r.globalMap)
	if err != nil {
		return err
	}
	r.evalInterp = i
	defer func() { r.evalInterp = nil }()
	if err := r.runInit(compiler, i, pkg); err != nil {
		return err
	}
	rmain, err := r.runFuncEx(compiler, i, pkg, "main", r.fsMain, nil)
	if err != nil {
		return err
	}
	if evalImport {
		for _, im := range pkg.Pkg.Imports() {
			if _, ok := r.importPkgs[im.Path()]; !ok {
				// Direct-call adapters execute against the already initialized host
				// package. Re-running its source init mixes host and interpreter values.
				if hasDirectCalls(im.Path()) || r.ctx.SourcePackage(im.Path()) == nil {
					r.importPkgs[im.Path()] = im
					continue
				}
				if sp := pkg.Prog.ImportedPackage(im.Path()); sp != nil {
					if _, err := r.runFuncEx(compiler, i, sp, "init", nil, nil); err != nil {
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
	for k, v := range i.globals {
		r.globalMap[k] = v
	}
	if evalImport {
		r.imports = append(r.imports, newImports...)
		return nil
	}
	if inMain {
		r.infuncs = append(r.infuncs, expr)
	} else {
		r.globals = append(r.globals, expr)
	}
	r.source = src
	return nil
}

// parseImport returns imports not yet loaded by their package name.
func parseImport(expr string) ([]struct{ name, pkg string }, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "import.go", "package main\n"+expr, parser.AllErrors)
	if err != nil {
		return nil, err
	}
	if len(file.Decls) != 1 {
		return nil, fmt.Errorf("invalid import declaration")
	}
	decl, ok := file.Decls[0].(*ast.GenDecl)
	if !ok || decl.Tok != token.IMPORT {
		return nil, fmt.Errorf("invalid import declaration")
	}
	imports := make([]struct{ name, pkg string }, 0, len(decl.Specs))
	for _, raw := range decl.Specs {
		spec, ok := raw.(*ast.ImportSpec)
		if !ok || spec.Path == nil {
			return nil, fmt.Errorf("invalid import declaration")
		}
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		name := pathpkg.Base(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports = append(imports, struct{ name, pkg string }{name, path})
	}
	return imports, nil
}

const (
	errIsNotUsed      = "is not used"
	errDumpOverflows  = "to " + replEval + " (overflows)"
	errMaybeGoFunLit  = `expected 'IDENT', found '{'`
	errMaybeGopFunLit = `expected '(',`
)

func (r *Repl) check(filename string, src interface{}) (errors []error, err error) {
	file, err := r.ctx.ParseFile(filename, src)
	if err != nil {
		return nil, err
	}
	tc := &types.Config{
		Importer:                 NewImporter(r.ctx),
		DisableUnusedImportCheck: true,
	}
	tc.Error = func(err error) {
		errors = append(errors, err)
	}
	pkg := types.NewPackage(file.Name.Name, "")
	var files []*ast.File
	if r.builtin != nil {
		files = []*ast.File{r.builtin, file}
	} else {
		files = []*ast.File{file}
	}
	types.NewChecker(tc, r.ctx.FileSet, pkg, &types.Info{}).Files(files)
	return errors, nil
}

func (r *Repl) scanInput(src string) (token.Token, error) {
	var s scanner.Scanner
	file := r.ctx.FileSet.AddFile("", -1, len(src))
	s.Init(file, []byte(src), nil, 0)
	_, first, ident := s.Scan()
	for tok := first; tok != token.EOF; _, tok, ident = s.Scan() {
		if tok == token.IDENT {
			switch ident {
			case replInitMarker, replUsed, replEval:
				return first, fmt.Errorf("%s is reserved by the REPL", ident)
			}
		}
	}
	return first, nil
}

// replInitLayout records the boundary after saved global initializers and the
// positions of explicit init calls, which SSA emits after variable initialization.
type replInitLayout struct {
	start, block int
	calls        []int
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

func (r *Repl) runInit(c *Compiler, i *Interp, pkg *ssa.Package) error {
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
	_, err := r.runFuncEx(c, i, pkg, "init", nil, resume)
	return err
}

type fnState struct {
	fr *frame
	pc int
}

func (r *Repl) runFuncEx(c *Compiler, i *Interp, pkg *ssa.Package, fnname string, fs *fnState, init *replInitLayout) (rfs *fnState, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case exitPanic:
			err = ExitError(int(p))
		default:
			err = fmt.Errorf("%v", p)
		}
	}()
	fn := pkg.Func(fnname)
	if fn == nil {
		return nil, fmt.Errorf("no function %v", fnname)
	}
	pfn := c.replFunctions[fn]
	if pfn == nil {
		return nil, fmt.Errorf("no executable function %v", fnname)
	}
	fr := pfn.allocFrame(rootFrame())
	if init != nil {
		fr.ipc, fr.block = int32(init.start), int32(init.block)
	} else if fs != nil {
		// main has no call slots; skip its leading tracking state.
		dst, src := fr.stack, fs.fr.stack
		if i.execution != nil {
			dst = dst[int(fr.pfn.executionReg())+1:]
		}
		if fs.fr.pfn.Interp.execution != nil {
			src = src[int(fs.fr.pfn.executionReg())+1:]
		}
		copy(dst, src)
		fr.ipc = int32(fs.pc)
	}
	if tracker := i.execution; tracker != nil {
		tracker.enter(fr)
		defer tracker.leave(fr)
	}
	var pc, skipped int
	for fr.ipc != -1 {
		if init != nil && skipped < len(init.calls) && int(fr.ipc) == init.calls[skipped] {
			skipped++
			fr.ipc++
			continue
		}
		fn := fr.pfn.Instrs[fr.ipc]
		pc = int(fr.ipc)
		fr.ipc++
		fn(fr)
	}
	if init != nil && skipped != len(init.calls) {
		return nil, fmt.Errorf("REPL skipped %d of %d previous init calls", skipped, len(init.calls))
	}
	return &fnState{fr: fr, pc: pc}, nil
}

type tokenLit struct {
	Lit string
	Pos token.Pos
	Tok token.Token
}

// extractConstant extract constant int and overflows float/complex
func extractConstant(src []byte) (constant *tokenLit, ok bool) {
	var s scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	s.Init(file, src, nil, 0)
	pos, tok, lit := s.Scan()
	if tok == token.EOF {
		return
	}
	first := &tokenLit{lit, pos, tok}
	var check int
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		switch tok {
		case token.LPAREN:
			check++
		case token.RPAREN:
			check--
		case token.IDENT:
			if check == 1 && lit == "constant" {
				var nodes []*tokenLit
			loop:
				for {
					pos, tok, lit := s.Scan()
					if tok == token.EOF {
						break
					}
					switch tok {
					case token.LPAREN:
						check++
					case token.RPAREN:
						check--
						if check == 0 {
							break loop
						}
					default:
						nodes = append(nodes, &tokenLit{lit, pos, tok})
					}
				}
				switch len(nodes) {
				case 0:
					return first, true
				case 1:
					switch nodes[0].Tok {
					case token.INT:
						return nodes[0], true
					case token.FLOAT:
						return nodes[0], true
						// extract if not parse float64
						// if _, err := strconv.ParseFloat(nodes[0].Lit, 128); err != nil {
						// 	return nodes[0], true
						// }
					}
				default:
					last := nodes[len(nodes)-1]
					return &tokenLit{string(src[int(nodes[0].Pos)-1 : int(last.Pos)+len(last.Lit)]), nodes[0].Pos, token.IMAG}, true
				}
			}
		}
	}
	return
}

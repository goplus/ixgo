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

// Package session implements incremental Go and XGo evaluation.
// The identifier __ixgo_repl_init_boundary__ is reserved.
package session

import (
	"errors"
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

	"github.com/goplus/ixgo"
	xconst "github.com/goplus/ixgo/internal/constant"
	"golang.org/x/tools/go/ssa"
)

/*
package main

import "fmt"

const/var/type/func

func main(){}
*/

const initBoundary = "__ixgo_repl_init_boundary__"

// ErrEvalInProgress reports that another goroutine is evaluating an input.
var ErrEvalInProgress = errors.New("REPL evaluation already in progress")

// ErrEvalReentrant reports that a callback tried to evaluate another input in
// the same session on the goroutine already evaluating it.
var ErrEvalReentrant = errors.New("REPL evaluation cannot reenter the same session")

// Repl holds the declarations and runtime state of an evaluation session.
// Callers must serialize access to the session.
type Repl struct {
	ctx        *ixgo.Context // interp context
	builtin    *ast.File     // builtin func
	compiler   *ixgo.EvalCompiler
	interp     *ixgo.Interp              // last interp
	fsMain     *ixgo.FunctionState       // func main
	importPkgs map[string]*types.Package // checked imports
	fileName   string                    // file.go or file.gop
	source     string                    // all source
	imports    []string                  // import lines
	globals    []string                  // global var/func/type
	infuncs    []string                  // in main func
	evalOwner  atomic.Uint64             // goroutine collecting this evaluation’s results
	lastEval   []*Eval                   // accessed only by evalOwner
}

// Eval is one result produced by a session input.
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

func toResultEval(interp *ixgo.Interp, vs []interface{}, rs *types.Tuple) (eval []*Eval) {
	for i, v := range vs {
		eval = append(eval, &Eval{v, interp.ReflectType(rs.At(i).Type())})
	}
	return
}

func init() {
	ixgo.RegisterCustomBuiltin("__ixgo_repl_used__", func(interface{}) {})
	ixgo.RegisterCustomBuiltin("__ixgo_repl_eval__", func(...interface{}) {})
}

// New creates an evaluation session. Use a dedicated context for each session.
func New(ctx *ixgo.Context) *Repl {
	r := &Repl{
		ctx:        ctx,
		importPkgs: make(map[string]*types.Package),
	}
	ctx.SetEvalMode(true)
	ctx.RegisterExternalBuiltin("__ixgo_repl_eval__", func(v ...interface{}) {
		if r.collectingResults() {
			r.lastEval = toEval(v)
		}
	})
	// Reset runtime.GC to default.
	ctx.RegisterExternal("runtime.GC", runtime.GC)
	ctx.SetEvalCallHook(func(interp *ixgo.Interp, info *ixgo.EvalCallInfo, res ...interface{}) {
		if strings.Contains(info.Name, "__ixgo_repl_") || !r.collectingResults() {
			return
		}
		r.lastEval = toResultEval(interp, res, info.Results)
	})
	if f, err := ixgo.ParseBuiltin(r.ctx.FileSet, "main"); err == nil {
		r.builtin = f
	}
	return r
}

func (r *Repl) collectingResults() bool {
	owner := r.evalOwner.Load()
	return owner != 0 && owner == ixgo.GoroutineID()
}

// SetFileName sets the source filename used for parsing and diagnostics.
func (r *Repl) SetFileName(filename string) {
	r.fileName = filename
}

// Eval evaluates one input and returns results from its foreground goroutine.
// A callback must not call Eval on the same session while it is evaluating.
// Eval rejects reentrant and concurrent calls with ErrEvalReentrant and
// ErrEvalInProgress, respectively. Side effects before an error are retained.
func (r *Repl) Eval(expr string) (tok token.Token, dump []*Eval, err error) {
	gid := ixgo.GoroutineID()
	if !r.evalOwner.CompareAndSwap(0, gid) {
		if r.evalOwner.Load() == gid {
			return token.ILLEGAL, nil, ErrEvalReentrant
		}
		return token.ILLEGAL, nil, ErrEvalInProgress
	}
	defer r.evalOwner.Store(0)
	tok, err = r.scanInput(expr)
	if err != nil {
		return tok, nil, err
	}
	r.lastEval = nil
	err = r.eval(tok, expr)
	return tok, r.lastEval, err
}

// Compiler returns the compiler for the current REPL interpreter, or nil
// before the session has an interpreter.
func (r *Repl) Compiler() *ixgo.EvalCompiler {
	return r.compiler
}

func (r *Repl) Interp() *ixgo.Interp {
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
	local := m.Package() == c.MainPkg()
	var v interface{}
	switch p := m.(type) {
	case *ssa.NamedConst:
		if local {
			v, ok = i.GetConst(p.Name())
		} else {
			v = p.Value.Value
		}
	case *ssa.Global:
		if local {
			v, ok = i.GetVarAddr(p.Name())
		} else if p.Pkg != nil && p.Pkg.Pkg != nil {
			v, ok = i.LookupGlobal(p.Pkg.Pkg.Path(), p.Name())
		} else {
			ok = false
		}
	case *ssa.Type:
		if uninstantiatedType(p.Type()) {
			return m, nil, false
		}
		if local {
			v, ok = i.GetType(p.Name())
		} else {
			v = i.ReflectType(p.Type())
		}
	case *ssa.Function:
		if p.Signature.TypeParams().Len() != 0 {
			return m, nil, false
		}
		if local {
			v, ok = i.GetFunc(p.Name())
		} else {
			v, ok = c.CompiledFunc(i, p)
		}
	default:
		ok = false
	}
	return m, v, ok
}

// Source returns the generated source from the last retained non-import input.
func (r *Repl) Source() string {
	return r.source
}

func (r *Repl) buildSource(expr string, tok token.Token) string {
	v0 := strings.Join(r.imports, "\n")
	// Package initialization evaluates this marker after the saved variable
	// initializers and before those in the new declaration.
	v1 := strings.Join(r.globals, "\n") + "\nvar _ = " + initBoundary + "()"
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
func main() {
	%v
}
`, v0, v1, initBoundary, v2)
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
			expr = "__ixgo_repl_eval__(" + expr + ")"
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
				fixed = append(fixed, "__ixgo_repl_used__(&"+v+")")
			} else if strings.HasSuffix(e.Msg, errIsNotUsed) {
				if _, ok := extractConstant([]byte(e.Msg[:len(e.Msg)-len(errIsNotUsed)])); ok {
					expr = "const __ixgo_repl_const__ = " + orgExpr
					tok = token.CONST
					evalConst = true
				} else {
					expr = "__ixgo_repl_eval__(" + orgExpr + ")"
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
	compiler := r.ctx.NewEvalCompiler(pkg, initBoundary)
	i, err := compiler.NewInterpWithPrevious(r.interp)
	if err != nil {
		return err
	}
	if err := compiler.RunIncrementalInit(r.compiler); err != nil {
		return err
	}
	rmain, err := compiler.RunIncremental(pkg, "main", r.fsMain, 0)
	if err != nil {
		return err
	}
	if evalImport {
		for _, im := range pkg.Pkg.Imports() {
			if _, ok := r.importPkgs[im.Path()]; !ok {
				// Direct-call adapters execute against the already initialized host
				// package. Re-running its source init mixes host and interpreter values.
				if ixgo.HasDirectCalls(im.Path()) || r.ctx.SourcePackage(im.Path()) == nil {
					r.importPkgs[im.Path()] = im
					continue
				}
				if sp := pkg.Prog.ImportedPackage(im.Path()); sp != nil {
					if _, err := compiler.RunIncremental(sp, "init", nil, 0); err != nil {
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
		r.lastEval = []*Eval{&Eval{c.Value.Value, i.ReflectType(c.Type())}}
		return nil
	}
	r.compiler = compiler
	r.interp = i
	r.fsMain = rmain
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
	errDumpOverflows  = "to __ixgo_repl_eval__ (overflows)"
	errMaybeGoFunLit  = `expected 'IDENT', found '{'`
	errMaybeGopFunLit = `expected '(',`
)

func (r *Repl) check(filename string, src interface{}) (errors []error, err error) {
	file, err := r.ctx.ParseFile(filename, src)
	if err != nil {
		return nil, err
	}
	tc := &types.Config{
		Importer:                 ixgo.NewImporter(r.ctx),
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
		if tok == token.IDENT && ident == initBoundary {
			return first, fmt.Errorf("%s is reserved by the REPL", ident)
		}
	}
	return first, nil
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

func uninstantiatedType(t types.Type) bool {
	generic, ok := t.(interface {
		TypeParams() *types.TypeParamList
		TypeArgs() *types.TypeList
	})
	return ok && generic.TypeParams().Len() > generic.TypeArgs().Len()
}

const errDeclaredNotUsed = "declared and not used"

func isTypesDeclaredNotUsed(msg string) (string, bool) {
	if strings.HasPrefix(msg, errDeclaredNotUsed+":") {
		return msg[len(errDeclaredNotUsed)+2:], true
	}
	return "", false
}

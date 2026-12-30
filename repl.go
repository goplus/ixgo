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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	xconst "github.com/goplus/ixgo/internal/constant"
	"github.com/visualfc/gid"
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

type replBackend struct {
	compiler     Compiler
	session      REPLSession
	packageState sync.Map
}

type Repl struct {
	ctx     *Context  // interp context
	builtin *ast.File // builtin func
	replBackend
	interp     *Interp  // last interp
	fileName   string   // file.go or file.gop
	source     string   // all source
	imports    []string // import lines
	globals    []string // global var/func/type
	infuncs    []string // in main func
	evaluating atomic.Bool
	evalOwner  atomic.Uint64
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

// NewRepl creates a REPL.
func NewRepl(ctx *Context) *Repl {
	r := &Repl{ctx: ctx}
	ctx.SetEvalMode(true)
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
	return owner != 0 && owner == gid.Get()
}

// captureCall keeps declared result types, including a nil interface result.
func (r *Repl) captureCall(ts []reflect.Type, vs []any) {
	if !r.collectingResults() {
		return
	}
	out := make([]*Eval, len(vs))
	for i, v := range vs {
		out[i] = &Eval{v, ts[i]}
	}
	r.lastEval = out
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
	if err := r.beginEval(gid.Get()); err != nil {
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

// Run evaluates one complete input without returning expression results.
func (r *Repl) Run(input string) error {
	_, _, err := r.Eval(input)
	return err
}

func (r *Repl) Interp() *Interp {
	return r.interp
}

func (r *Repl) Source() string {
	return r.source
}

func (r *Repl) Compiler() Compiler { return r.compiler }

// InspectSymbol returns the source member even when its runtime value is unavailable.
func (r *Repl) InspectSymbol(key string) (ssa.Member, any, bool) {
	if r.compiler == nil {
		return nil, nil, false
	}
	// A REPL import alias lives in the input file scope. Resolve it before
	// falling back to the compiler's package-name and import-path lookup.
	if alias, name, qualified := strings.Cut(key, "."); qualified && alias != "_" && !strings.Contains(name, ".") {
		scope := r.compiler.MainPkg().Pkg.Scope()
		for j := 0; j < scope.NumChildren(); j++ {
			if imported, ok := scope.Child(j).Lookup(alias).(*types.PkgName); ok {
				key = imported.Imported().Path() + "." + name
				break
			}
		}
	}
	m, ok := r.compiler.GetSymbol(key)
	if !ok {
		return nil, nil, false
	}
	if m.Package() == r.compiler.MainPkg() {
		v, ok := r.interp.GetSymbol(m.Name())
		return m, v, ok
	}
	if r.session != nil {
		v, ok := r.session.LookupSymbol(m)
		return m, v, ok
	}
	return m, nil, false
}

func (r *Repl) executeRevision(pkg *ssa.Package, _, evalConst bool) error {
	if evalConst {
		// An exact constant needs no runtime revision and must not become a declaration.
		c := pkg.Members["__ixgo_repl_const__"].(*ssa.NamedConst)
		record := NewTypesRecord(nil, nil, r.ctx.Loader, nil, nil, false)
		rt, _ := record.ToType(c.Type().Underlying())
		r.lastEval = []*Eval{{c.Value.Value, rt}}
		return nil
	}
	c, i, err := r.runRevision(pkg)
	if err != nil {
		return err
	}
	r.compiler, r.interp = c, i
	return nil
}

func (r *Repl) runRevision(pkg *ssa.Package) (Compiler, *Interp, error) {
	if r.session == nil {
		name, backend, err := registeredBackends.selectBackend(r.ctx.Backend)
		if err != nil {
			return nil, nil, err
		}
		repl, ok := backend.(REPLBackend)
		if !ok {
			return nil, nil, fmt.Errorf("ixgo: compiler backend %q does not support incremental REPL", name)
		}
		session, err := repl.NewREPLSession(r.ctx)
		if err != nil {
			return nil, nil, err
		}
		r.session = session
	}
	capture := reflect.ValueOf(func(values ...any) {
		if r.collectingResults() {
			r.lastEval = toEval(values)
		}
	})
	resolve := func(name string) (reflect.Value, bool) {
		if name == "main."+replEval {
			return capture, true
		}
		return r.ctx.LookupExternal(name)
	}
	config := r.ctx.interpConfig()
	config.PackageState = &r.packageState
	i, err := r.session.RunRevision(pkg, REPLOptions{
		CompileOptions: r.ctx.compileOptions(config, resolve),
		Capture:        r.captureCall,
	})
	if err != nil {
		return nil, nil, err
	}
	if i.Exited() {
		return nil, nil, ExitError(i.ExitCode())
	}
	return NewCompiler(r.ctx, pkg), i, nil
}

func (r *Repl) buildSource(expr string, tok token.Token) string {
	v0 := strings.Join(r.imports, "\n")
	v1 := strings.Join(r.globals, "\n") + "\nvar _ = " + replInitMarker + "()\n"
	v2 := strings.Join(r.infuncs, "\n") + "\n" + replInitMarker + "()\n"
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
		errors, err := r.check(src)
		if err != nil {
			// check funlit
			msg := err.Error()
			if strings.Contains(msg, errMaybeGoFunLit) || strings.Contains(msg, errMaybeGopFunLit) {
				inMain = true
				src = r.buildSource(expr, token.ILLEGAL)
				errors, err = r.check(src)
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
		errors, err := r.check(src)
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
		errors, err := r.check(src)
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
	if err := r.executeRevision(pkg, evalImport, evalConst); err != nil {
		r.lastEval = nil
		return err
	}
	if evalConst {
		return nil
	}
	r.source = src
	if evalImport {
		r.imports = append(r.imports, newImports...)
		return nil
	}
	if inMain {
		r.infuncs = append(r.infuncs, expr)
	} else {
		r.globals = append(r.globals, expr)
	}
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

func (r *Repl) check(src string) (errors []error, err error) {
	file, err := r.ctx.ParseFile(r.fileName, src)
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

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

package xgobuild

import (
	"bytes"
	"fmt"
	goast "go/ast"
	"go/types"
	"maps"
	"os"
	"slices"

	"github.com/goplus/gogen"
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/typesutil"
	"github.com/goplus/mod/modfile"
	"github.com/goplus/xgo/ast"
	"github.com/goplus/xgo/ast/mod"
	"github.com/goplus/xgo/cl"
	"github.com/goplus/xgo/parser"
	"github.com/goplus/xgo/token"
)

type Class = modfile.Class
type Project = modfile.Project
type Import = modfile.Import

const (
	// StaticLoad is a mode flag that disables dynamic Importer creation.
	// When StaticLoad is set, the Context will use only the base Loader
	// for package imports instead of creating a dynamic ixgo.Importer.
	// This mode is useful for scenarios where all packages are pre-loaded
	// or when dynamic importing is not needed.
	StaticLoad = ixgo.LastMode << 1
	// NormalizeExport is a mode flag that normalizes package patch exports.
	// When NormalizeExport is set, objects from package patches are re-exported
	// with the base package as their owner, rather than the patch package.
	// This allows patch symbols to appear as if they belong to the original package
	// (e.g., gsh.Point instead of gsh@patch.Point), providing a cleaner API.
	NormalizeExport = ixgo.LastMode << 2
)

var (
	projects = make(map[string]*modfile.Project)
)

func RegisterClassFileType(ext string, class string, works []*modfile.Class, pkgPaths ...string) *modfile.Project {
	proj := &modfile.Project{
		Ext:      ext,
		Class:    class,
		Works:    works,
		PkgPaths: pkgPaths,
	}
	if ext != "" {
		projects[ext] = proj
	}
	for _, w := range works {
		projects[w.Ext] = proj
	}
	return proj
}

func RegisterProject(proj *modfile.Project) {
	if proj.Ext != "" {
		projects[proj.Ext] = proj
	}
	for _, w := range proj.Works {
		projects[w.Ext] = proj
	}
}

func init() {
	cl.SetDebug(cl.FlagNoMarkAutogen)
	ixgo.RegisterFileProcess(".xgo", BuildFile)
	ixgo.RegisterFileProcess(".gop", BuildFile)
	ixgo.RegisterFileProcess(".gox", BuildFile)
	ixgo.RegisterFileProcess(".gsh", BuildFile)
	RegisterClassFileType(".gmx", "Game", []*Class{{Ext: ".spx", Class: "Sprite"}}, "github.com/goplus/spx", "math")
	RegisterClassFileType(".gsh", "App", nil, "github.com/qiniu/x/gsh", "math")
	RegisterClassFileType("_test.gox", "App", []*Class{{Ext: "_test.gox", Class: "Case"}}, "github.com/goplus/xgo/test")
}

func BuildFile(ctx *ixgo.Context, filename string, src interface{}) (data []byte, err error) {
	defer func() {
		r := recover()
		if r != nil {
			err = fmt.Errorf("compile %v failed. %v", filename, r)
		}
	}()
	c := NewContext(ctx)
	pkg, err := c.ParseFile(filename, src)
	if err != nil {
		return nil, err
	}
	return pkg.ToSource()
}

// BuildFSDir compiles the XGo package in dir using the registered classfiles.
func BuildFSDir(ctx *ixgo.Context, fs parser.FileSystem, dir string) (data []byte, err error) {
	defer recoverCompilePanic(dir, &err)
	return NewContext(ctx).buildFSDir(fs, dir)
}

func BuildDir(ctx *ixgo.Context, dir string) (data []byte, err error) {
	defer func() {
		r := recover()
		if r != nil {
			err = fmt.Errorf("compile %v failed. %v", dir, r)
		}
	}()
	c := NewContext(ctx)
	pkg, err := c.ParseDir(dir)
	if err != nil {
		return nil, err
	}
	return pkg.ToSource()
}

// recoverCompilePanic reports a compiler panic as an error from a build entry point.
func recoverCompilePanic(name string, err *error) {
	if value := recover(); value != nil {
		*err = fmt.Errorf("compile %v failed. %v", name, value)
	}
}

type Package struct {
	Fset *token.FileSet
	Pkgs []*gogen.Package
}

func (p *Package) MainPkg() *gogen.Package {
	if len(p.Pkgs) == 0 {
		return nil
	}
	for _, pkg := range p.Pkgs {
		if pkg.Types.Name() == "main" {
			return pkg
		}
	}
	return p.Pkgs[0]
}

func (p *Package) ToSource() ([]byte, error) {
	pkg := p.MainPkg()
	if pkg == nil {
		return nil, os.ErrNotExist
	}
	var buf bytes.Buffer
	if err := pkg.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (p *Package) ToAst() (*goast.File, error) {
	pkg := p.MainPkg()
	if pkg == nil {
		return nil, os.ErrNotExist
	}
	return pkg.ASTFile(), nil
}

func (p *Package) ForEachFile(fn func(pkg *gogen.Package, fname string)) {
	for _, pkg := range p.Pkgs {
		pkg.ForEachFile(func(fname string, file *gogen.File) {
			fn(pkg, fname)
		})
	}
}

// Context parses and compiles XGo packages for an interpreter.
type Context struct {
	Context  *ixgo.Context
	FileSet  *token.FileSet
	Importer types.Importer
	Loader   ixgo.Loader

	// LookupClass resolves a classfile extension to its project for parsing
	// and compilation. Its results must stay consistent throughout a build.
	//
	// A non-nil lookup supplies all classfile definitions for the context.
	// Returning false leaves the extension unregistered.
	// A nil lookup uses the registrations from [RegisterProject] and
	// [RegisterClassFileType].
	LookupClass func(ext string) (*Project, bool)

	pkgs       map[string]*types.Package // explicit imports
	exportPkgs map[string]*types.Package // shared by export readers, including incomplete packages
	resetPkgs  []func()

	lookupPaths map[string]bool // nil for standalone Import calls
}

// ClassInfo describes a file according to the package-level class registrations.
func ClassInfo(fname string) (autoLambdas map[string]int, isProj, ok bool) {
	return classInfo(fname, lookupRegisteredClass)
}

func ClassKind(fname string) (isProj, ok bool) {
	_, isProj, ok = ClassInfo(fname)
	return
}

func NewContext(ctx *ixgo.Context) *Context {
	if ctx.IsEvalMode() {
		ctx = ixgo.NewContext(0)
	}
	ctx.Mode |= ixgo.CheckGopOverloadFunc
	if ctx.Mode&StaticLoad != 0 {
		ctx.LoadAllAutoPatches()
	}
	c := &Context{Context: ctx, FileSet: token.NewFileSet(), Loader: ctx.Loader,
		pkgs: make(map[string]*types.Package)}
	if ctx.Mode&StaticLoad == 0 {
		c.Importer = ixgo.NewImporter(ctx)
	}
	return c
}

// lookupRegisteredClass returns the registered project for ext.
func lookupRegisteredClass(ext string) (*Project, bool) {
	project, ok := projects[ext]
	return project, ok
}

// classInfo describes a file using the project registered for its extension.
func classInfo(fname string, lookup func(string) (*Project, bool)) (map[string]int, bool, bool) {
	ext := modfile.ClassExt(fname)
	if project, ok := lookup(ext); ok {
		return project.AutoLambdas, project.IsProj(ext, fname), true
	}
	return nil, false, false
}

// lookupClass finds the project for ext using the context's class lookup.
func (c *Context) lookupClass(ext string) (*Project, bool) {
	if c.LookupClass != nil {
		return c.LookupClass(ext)
	}
	return lookupRegisteredClass(ext)
}

// classInfo supplies the context's class information to the parser.
func (c *Context) classInfo(fname string) (map[string]int, bool, bool) {
	return classInfo(fname, c.lookupClass)
}

// rewindPkgs cleans up package patches by removing temporarily added scope objects
// to restore them to their original state. It's idempotent.
func (p *Context) rewindPkgs() {
	fns := p.resetPkgs
	p.resetPkgs = nil
	for _, fn := range fns {
		fn()
	}
}

func RegisterPackagePatch(ctx *ixgo.Context, path string, src interface{}) error {
	return ctx.RegisterPatch(path, src)
}

func (c *Context) isOwnedPackage(path string) bool {
	if (c.Context.Mode&NormalizeExport != 0) && c.Context.SourcePackage(path+"@patch") != nil {
		return true
	}
	if pkg, ok := ixgo.LookupPackage(path); ok {
		if _, ok := pkg.UntypedConsts["GopPackage"]; ok {
			return true
		}
		if _, ok := pkg.UntypedConsts["XGoPackage"]; ok {
			return true
		}
	}
	return false
}

func (c *Context) importPath(path string) (pkg *types.Package, err error) {
	if c.Importer == nil || c.isOwnedPackage(path) {
		pkg, err = c.Loader.Import(path)
	} else {
		pkg, err = c.Importer.Import(path)
	}
	return
}

// seedExport reports whether the export reader has a shared package for path.
func (c *Context) seedExport(path string) bool {
	if c.exportPkgs[path] != nil {
		return true
	}
	dep, err := c.resolveExportDependency(path)
	if err != nil || dep == nil || !dep.Complete() {
		return false
	}
	c.exportPkgs[path] = dep
	return true
}

// resolveExportDependency chooses how to load a dependency referenced by export data.
// A nil package and nil error defer resolution to the export reader, which can create a stub.
func (c *Context) resolveExportDependency(path string) (*types.Package, error) {
	dep, registered := ixgo.LookupPackage(path)
	hasExport := registered && dep.Import != nil
	if c.lookupPaths != nil && !c.lookupPaths[path] {
		if hasExport {
			return nil, nil
		}
		return c.Loader.Import(path)
	}
	if hasExport {
		// The registered reader can fail or return an incomplete package.
		// Use Import so signatures bind to the actual package, including a fallback.
		return c.Import(path)
	}
	return c.importPath(path)
}

func (c *Context) importTypes(p *ixgo.Package) (*types.Package, error) {
	if c.exportPkgs == nil {
		c.exportPkgs = make(map[string]*types.Package)
	}
	maps.Copy(c.exportPkgs, c.pkgs)

	// Use the export data to discover dependencies. Loading all of p.Deps
	// could trigger source lookups for imports used only in function bodies.
	imports := make(map[string]*types.Package, len(c.exportPkgs))
	for path, pkg := range c.exportPkgs {
		if pkg.Complete() {
			imports[path] = pkg
		}
	}
	pkg, err := p.Import(c.FileSet, imports)
	if err != nil || pkg == nil || !pkg.Complete() {
		return pkg, err
	}
	// Replacing a package after decoding cannot rebind named types in
	// signatures. Decode again to reuse an existing stub or a dependency
	// resolved after the first read.
	retry := c.exportPkgs[p.Path] != nil
	for _, dep := range pkg.Imports() {
		if !dep.Complete() && c.seedExport(dep.Path()) {
			retry = true
		}
	}
	if retry {
		return p.Import(c.FileSet, c.exportPkgs)
	}
	maps.Copy(c.exportPkgs, imports)
	return pkg, nil
}

// Import returns a complete package for path. Partial dependencies from
// export data do not satisfy an explicit import or bypass its patches.
func (c *Context) Import(path string) (*types.Package, error) {
	if pkg := c.pkgs[path]; pkg != nil && pkg.Complete() {
		return pkg, nil
	}
	// import types and skip patch
	if p, ok := ixgo.LookupPackage(path); ok && p.Import != nil {
		if pkg, err := c.importTypes(p); err == nil && pkg != nil && pkg.Complete() {
			c.pkgs[path] = pkg
			return pkg, nil
		}
	}
	pkg, err := c.importPath(path)
	if err != nil {
		return pkg, err
	}
	if pkg == nil || !pkg.Complete() {
		return nil, fmt.Errorf("incomplete import of %q", path)
	}
	c.reopenExports(path)
	c.pkgs[path] = pkg
	if sp := c.Context.SourcePackage(path + "@patch"); sp != nil {
		sp.Importer = c
		err := sp.Load()
		if err != nil {
			return nil, err
		}
		scope := sp.Package.Scope()
		names := scope.Names()
		rscope := pkg.Scope()
		if c.Context.Mode&NormalizeExport == 0 {
			for _, name := range names {
				obj := scope.Lookup(name)
				rscope.Insert(obj)
			}
		} else {
			rnames := make([]string, 0, len(names))
			ralts := make([]types.Object, 0, len(names))
			for _, name := range names {
				obj := scope.Lookup(name)
				switch v := obj.(type) {
				case *types.Const:
					obj = types.NewConst(obj.Pos(), pkg, obj.Name(), obj.Type(), v.Val())
				case *types.Var:
					obj = types.NewVar(obj.Pos(), pkg, obj.Name(), obj.Type())
				case *types.Func:
					obj = types.NewFunc(obj.Pos(), pkg, obj.Name(), obj.Type().(*types.Signature))
				case *types.TypeName:
					switch typ := obj.Type().(type) {
					case *types.Alias:
						obj = types.NewTypeName(obj.Pos(), pkg, obj.Name(), nil)
						types.NewAlias(obj.(*types.TypeName), typ.Rhs())
					case *types.Named:
						var methods []*types.Func
						if n := typ.NumMethods(); n > 0 {
							methods = make([]*types.Func, n)
							for i := 0; i < n; i++ {
								methods[i] = typ.Method(i)
							}
						}
						obj = types.NewTypeName(obj.Pos(), pkg, obj.Name(), nil)
						types.NewNamed(obj.(*types.TypeName), typ.Underlying(), methods)
					}
				default:
					continue
				}
				alt := rscope.Insert(obj)
				if alt == nil {
					rnames = append(rnames, name)
				} else if alt.Pkg() == sp.Package {
					typesutil.ScopeDelete(rscope, name)
					rscope.Insert(obj)
					rnames = append(rnames, name)
					ralts = append(ralts, alt)
				}
			}
			c.resetPkgs = append(c.resetPkgs, func() {
				for _, name := range rnames {
					typesutil.ScopeDelete(rscope, name)
				}
				for _, alt := range ralts {
					rscope.Insert(alt)
				}
				delete(c.pkgs, path)
			})
		}
	}
	return pkg, nil
}

func (c *Context) ParseDir(dir string) (*Package, error) {
	pkgs, err := parser.ParseDirEx(c.FileSet, dir, parser.Config{
		ClassInfo: c.classInfo,
	})
	if err != nil {
		return nil, err
	}
	return c.LoadPackages(pkgs)
}

// BuildFSDir generates Go source for the XGo package in dir using the context's
// class lookup. Compilation panics are returned as errors.
func (c *Context) BuildFSDir(fs parser.FileSystem, dir string) (data []byte, err error) {
	defer recoverCompilePanic(dir, &err)
	return c.buildFSDir(fs, dir)
}

// buildFSDir parses and generates Go source for the package in dir.
func (c *Context) buildFSDir(fs parser.FileSystem, dir string) ([]byte, error) {
	pkg, err := c.ParseFSDir(fs, dir)
	if err != nil {
		return nil, err
	}
	return pkg.ToSource()
}

func (c *Context) ParseFSDir(fs parser.FileSystem, dir string) (*Package, error) {
	pkgs, err := parser.ParseFSDir(c.FileSet, fs, dir, parser.Config{
		ClassInfo: c.classInfo,
	})
	if err != nil {
		return nil, err
	}
	return c.LoadPackages(pkgs)
}

func (c *Context) ParseFile(fname string, src interface{}) (*Package, error) {
	f, err := parser.ParseEntry(c.FileSet, fname, src, parser.Config{
		ClassInfo: c.classInfo,
	})
	if err != nil {
		return nil, err
	}
	name := f.Name.Name
	pkgs := map[string]*ast.Package{
		name: &ast.Package{
			Name: name,
			Files: map[string]*ast.File{
				fname: f,
			},
		},
	}
	return c.LoadPackages(pkgs)
}

func (c *Context) ParseFiles(files []string) (*Package, error) {
	pkgs, err := parser.ParseEntries(c.FileSet, files, parser.Config{
		ClassInfo: c.classInfo,
	})
	if err != nil {
		return nil, err
	}
	return c.LoadPackages(pkgs)
}

// loadContext stages cache updates and records the build's explicit imports.
// Resolution uses this set to avoid speculative host lookups that could report errors.
func (c *Context) loadContext(apkgs map[string]*ast.Package) Context {
	local := *c
	local.lookupPaths = make(map[string]bool)
	deps := mod.Deps{HandlePkg: func(path string) { local.lookupPaths[path] = true }}
	for _, pkg := range apkgs {
		deps.Load(pkg, true)
	}
	local.pkgs = maps.Clone(c.pkgs)
	local.exportPkgs = maps.Clone(c.exportPkgs)
	local.resetPkgs = nil
	return local
}

func (c *Context) LoadPackages(apkgs map[string]*ast.Package) (*Package, error) {
	local := c.loadContext(apkgs)
	defer c.rewindPkgs() // patches installed by standalone imports
	defer local.rewindPkgs()

	// Resolve previously shared stubs before handing out any cached package
	// that refers to them. This also applies when only the static loader is used.
	for path := range local.lookupPaths {
		if stub := local.exportPkgs[path]; stub != nil && !stub.Complete() {
			if _, err := local.Import(path); err != nil {
				return nil, fmt.Errorf("import %q: %w", path, err)
			}
		}
	}

	var pkgs []*gogen.Package
	for _, apkg := range apkgs {
		pkg, err := local.loadPackage(apkg)
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, pkg)
	}
	c.pkgs, c.exportPkgs = local.pkgs, local.exportPkgs
	return &Package{c.FileSet, pkgs}, nil
}

// A registered export reader may have already bound signatures to an
// incomplete dependency. Before using its source, reopen just those exports.
// The reader fills in missing declarations and reuses predeclared types.
func (c *Context) reopenExports(path string) {
	stub := c.exportPkgs[path]
	if stub == nil || stub.Complete() {
		return
	}
	delete(c.exportPkgs, path)
	for owner, pkg := range c.exportPkgs {
		// Only the root of a decoded export gets an Imports list. Intermediate
		// stubs may already contain declarations that refer to the old package.
		affected := slices.Contains(pkg.Imports(), stub)
		if pkg.Complete() && !affected {
			continue
		}
		partial := types.NewPackage(pkg.Path(), pkg.Name())
		for _, id := range pkg.Scope().Names() {
			obj, ok := pkg.Scope().Lookup(id).(*types.TypeName)
			if !ok {
				continue
			}
			if usesPackage(obj.Type(), path, make(map[types.Type]bool)) {
				affected = true
			} else if !obj.IsAlias() {
				partial.Scope().Insert(obj)
			}
		}
		if affected {
			delete(c.pkgs, owner)
			c.exportPkgs[owner] = partial
		}
	}
}

// A named type can reference a stub through its fields, methods or constraints.
func usesPackage(t types.Type, path string, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	uses := func(t types.Type) bool { return usesPackage(t, path, seen) }
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		if p := t.Obj().Pkg(); p != nil && p.Path() == path {
			return true
		}
		for arg := range t.TypeArgs().Types() {
			if uses(arg) {
				return true
			}
		}
		if t != t.Origin() {
			return uses(t.Origin())
		}
		for param := range t.TypeParams().TypeParams() {
			if uses(param) {
				return true
			}
		}
		for method := range t.Methods() {
			if uses(method.Type()) {
				return true
			}
		}
		return uses(t.Underlying())
	case *types.TypeParam:
		return uses(t.Constraint())
	case *types.Map:
		return uses(t.Key()) || uses(t.Elem())
	case interface{ Elem() types.Type }:
		return uses(t.Elem())
	case *types.Struct:
		for field := range t.Fields() {
			if uses(field.Type()) {
				return true
			}
		}
	case *types.Signature:
		return uses(t.Params()) || uses(t.Results())
	case *types.Tuple:
		for v := range t.Variables() {
			if uses(v.Type()) {
				return true
			}
		}
	case *types.Interface:
		for m := range t.ExplicitMethods() {
			if uses(m.Type()) {
				return true
			}
		}
		for e := range t.EmbeddedTypes() {
			if uses(e) {
				return true
			}
		}
	case *types.Union:
		for term := range t.Terms() {
			if uses(term.Type()) {
				return true
			}
		}
	}
	return false
}

func (c *Context) loadPackage(apkg *ast.Package) (*gogen.Package, error) {
	if c.Context.Mode&ixgo.DisableCustomBuiltin == 0 {
		if f, err := ixgo.ParseBuiltin(c.FileSet, apkg.Name); err == nil {
			apkg.GoFiles = map[string]*goast.File{"_ixgo_builtin.go": f}
		}
	}
	conf := &cl.Config{Fset: c.FileSet}
	conf.Importer = c
	conf.LookupClass = c.lookupClass
	if c.Context.IsEvalMode() {
		conf.NoSkipConstant = true
	}
	return cl.NewPackage("", apkg, conf)
}

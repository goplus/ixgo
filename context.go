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
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/unsaferewrite"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/ixgo/load/list"
	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

// Mode is a bitmask of options affecting the interpreter.
type Mode uint

// bytecodeStructuralMode contains options that change bytecode layout or
// recovery protocol and therefore must match between compilation and loading.
const bytecodeStructuralMode Mode = DisableRecover | EnableCachedReg | ExperimentalSupportGC

const (
	DisableRecover                 Mode = 1 << iota // Disable recover() in target programs; show interpreter crash instead.
	DisableCustomBuiltin                            // Disable load custom builtin func
	EnableDumpImports                               // print import packages
	EnableDumpInstr                                 // Print packages & SSA instruction code
	EnableTracing                                   // Print a trace of all instructions as they are interpreted (written through the standard log package, stderr by default).
	EnablePrintAny                                  // Enable builtin print for any type ( struct/array )
	EnableNoStrict                                  // Enable no strict mode
	ExperimentalSupportGC                           // experimental support runtime.GC
	SupportMultipleInterp                           // Support multiple interp, must manual release interp reflectx icall.
	CheckGopOverloadFunc                            // Check and skip gop overload func
	DisableAutoLoadPatchs                           // Disable automatic loading of package patches.
	DisableDynamicFuncCallAnalysis                  // Disable dynamic func call analysis and optimization.
	OptionLoadRutimeImethod                         // Option load runtime imethod for less imethod and memory space.
	OptionLoadAllImethod                            // Option load all imethod.
	EnableCachedReg                                 // Enable per-frame cache registers.
	DisableMemo                                     // Disable the optional memo optimizer.
	OptionLoadDefaultImethod       = 0              // Option load default imethod.

	// LastMode is the highest bit used by ixgo. Extensions allocate bits above it.
	LastMode = DisableMemo
)

// Loader types loader interface
type Loader interface {
	Import(path string) (*types.Package, error)
	Installed(path string) (*Package, bool)
	Packages() []*types.Package
	LookupReflect(typ types.Type) (reflect.Type, bool)
	LookupTypes(typ reflect.Type) (types.Type, bool)
	SetImport(path string, pkg *types.Package, load func() error) error
	Iterate(f func(typ types.Type, value interface{}))
}

// Context ssa context
type Context struct {
	output        io.Writer
	debugFunc     func(*DebugInfo)
	panicFunc     func(*PanicInfo)
	entryFunc     func(*FuncInfo)
	leaveFunc     func(*FuncInfo)
	evalCallFn    func(interface{}, ...interface{})
	Loader        Loader                                           // types loader
	BuildContext  build.Context                                    // build context, default build.Default
	RunContext    context.Context                                  // run context, default unset
	Importer      types.Importer                                   // importer
	FileSet       *token.FileSet                                   // file set
	sizes         types.Sizes                                      // types unsafe sizes
	Lookup        func(root, path string) (dir string, found bool) // lookup external import
	execution     *ExecutionTracker                                // optional execution tracking session
	pkgsMu        sync.RWMutex
	pkgs          map[string]*SourcePackage // imports
	override      sync.Map                  // map[string]reflect.Value, override function
	overrideVer   atomic.Uint64             // bumped on every override store/delete; invalidates invoke caches
	nestedMap     map[*types.Named]int      // nested named index
	rootp         atomic.Pointer[string]    // project root
	callForPool   int                       // least call count for enable function pool
	Mode          Mode                      // mode
	Backend       string                    // compiler backend name; empty selects the sole registered backend
	BuilderMode   ssa.BuilderMode           // ssa builder mode
	Builder       *SSABuilder               // ssa builder
	evalMode      bool                      // eval mode
	loadPkgMu     sync.Mutex                // load pkg mutex
	autoPatches   map[string][]interface{}  // unparsed process-wide source patches
	autoLoaded    map[string]bool           // patches loaded into source packages
	autoPatchMu   sync.Mutex                // protects autoPatches
	MethodChecker MethodChecker             // method checker
}

func (ctx *Context) setRoot(root string) {
	ctx.rootp.Store(&root)
}

func (ctx *Context) root() (root string) {
	if p := ctx.rootp.Load(); p != nil {
		root = *p
	}
	return
}

func (ctx *Context) lookupPath(path string) (dir string, found bool) {
	root := ctx.root()
	if ctx.Lookup != nil {
		dir, found = ctx.Lookup(root, path)
	}
	if !found {
		bp, err := ctx.BuildContext.Import(path, root, build.FindOnly)
		if err == nil && bp.ImportPath == path {
			return bp.Dir, true
		}
	}
	return
}

type SourcePackage struct {
	Context  *Context
	Package  *types.Package
	Info     *types.Info
	Importer types.Importer
	Files    []*ast.File
	Links    []*load.LinkSym
	Dir      string
	Register bool // register package
	NoCache  bool // skip caching in importer
}

func (sp *SourcePackage) Loaded() bool {
	return sp.Info != nil
}

func (sp *SourcePackage) Load() (err error) {
	if sp.Info == nil {
		ctx := sp.Context
		sp.Info = newTypesInfo()
		conf := &types.Config{
			Sizes:    ctx.sizes,
			Importer: sp.Importer,
		}
		if conf.Importer == nil {
			conf.Importer = ctx.Importer
		}
		if ctx.evalMode {
			conf.DisableUnusedImportCheck = true
		}
		if ctx.Mode&EnableNoStrict != 0 {
			conf.Error = func(e error) {
				if te, ok := e.(types.Error); ok {
					if hasTypesNotUsedError(te.Msg) {
						println(fmt.Sprintf("ixgo warning: %v", e))
						return
					}
				}
				if err == nil {
					err = e
				}
			}
		} else {
			conf.Error = func(e error) {
				if err == nil {
					err = e
				}
			}
		}
		types.NewChecker(conf, ctx.FileSet, sp.Package, sp.Info).Files(sp.Files)
		if err == nil {
			sp.Links, err = load.ParseLinkname(ctx.FileSet, sp.Package.Path(), sp.Files)
			ctx.checkNested(sp.Package, sp.Info)
		}
	}
	return
}

// NewContext create a new Context
func NewContext(mode Mode) *Context {
	ctx := &Context{
		FileSet:      token.NewFileSet(),
		Mode:         mode,
		BuilderMode:  0, //ssa.SanityCheckFunctions,
		BuildContext: build.Default,
		pkgs:         make(map[string]*SourcePackage),
		nestedMap:    make(map[*types.Named]int),
		callForPool:  64,
	}
	ctx.Loader = NewTypesLoader(ctx, mode)
	if mode&EnableDumpInstr != 0 {
		ctx.BuilderMode |= ssa.PrintFunctions
	}
	ctx.sizes = types.SizesFor("gc", runtime.GOARCH)
	ctx.Lookup = new(list.ListDriver).Lookup
	ctx.Importer = NewImporter(ctx)
	ctx.Builder = NewSSABuilder(ctx)

	if mode&DisableAutoLoadPatchs == 0 {
		ctx.autoPatches = make(map[string][]interface{})
		ctx.autoLoaded = make(map[string]bool)
		reg.RangePatches(func(path string, srcs []interface{}) {
			ctx.autoPatches[path] = srcs
		})
		// Patches are parsed when their package is imported. Consumers that
		// need eager loading, such as xgobuild, load them through Import.
		// Imported packages trigger parsing on demand.
	}
	if mode&OptionLoadRutimeImethod != 0 {
		ctx.MethodChecker = runtimeChecker
	} else if mode&OptionLoadAllImethod == 0 {
		ctx.MethodChecker = defaultChecker
	}

	return ctx
}

// func (ctx *Context) UnsafeRelease() {
// 	ctx.pkgs = nil
// 	ctx.Loader = nil
// 	ctx.override.Clear()
// }

func (ctx *Context) IsEvalMode() bool {
	return ctx.evalMode
}

func (ctx *Context) SetEvalMode(b bool) {
	ctx.evalMode = b
}

// SetUnsafeSizes set the sizing functions for package unsafe.
func (ctx *Context) SetUnsafeSizes(sizes types.Sizes) {
	ctx.sizes = sizes
}

// SetLeastCallForEnablePool set least call count for enable function pool, default 64
func (ctx *Context) SetLeastCallForEnablePool(count int) {
	ctx.callForPool = count
}

// SetPrintOutput sets where subsequently created interpreters write print output.
func (ctx *Context) SetPrintOutput(output *bytes.Buffer) {
	if output == nil {
		ctx.output = nil
	} else {
		ctx.output = output
	}
}

func (ctx *Context) LoadDir(dir string, test bool) (pkg *ssa.Package, err error) {
	return ctx.LoadDirEx(dir, test, func(pkgName string, dir string) (string, bool) {
		path, err := list.GetImportPath(pkgName, dir)
		if err != nil {
			log.Println("GetImportPath error:", err)
			return "", false
		}
		return path, true
	})
}

func (ctx *Context) LoadDirEx(dir string, test bool, getImportPath func(pkgName string, dir string) (string, bool)) (pkg *ssa.Package, err error) {
	bp, err := ctx.BuildContext.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	importPath := bp.Name
	if getImportPath != nil {
		if path, ok := getImportPath(bp.Name, dir); ok {
			importPath = path
		}
	}
	bp.ImportPath = importPath
	var sp *SourcePackage
	if test {
		sp, err = ctx.loadTestPackage(bp, importPath, dir)
	} else {
		sp, err = ctx.loadPackage(bp, importPath, dir)
	}
	if err != nil {
		return nil, err
	}
	if ctx.Mode&DisableCustomBuiltin == 0 {
		if f, err := ParseBuiltin(ctx.FileSet, sp.Package.Name()); err == nil {
			sp.Files = append([]*ast.File{f}, sp.Files...)
		}
	}
	ctx.setRoot(dir)
	if dir != "." {
		if wd, err := os.Getwd(); err == nil {
			os.Chdir(dir)
			defer os.Chdir(wd)
		}
	}
	err = sp.Load()
	if err != nil {
		return nil, err
	}
	return ctx.buildMain(sp)
}

func RegisterFileProcess(ext string, fn SourceProcessFunc) {
	sourceProcessor[ext] = fn
}

type SourceProcessFunc func(ctx *Context, filename string, src interface{}) ([]byte, error)

var (
	sourceProcessor = make(map[string]SourceProcessFunc)
)

// EmbedProcessor handles processing of embed directives and returns an embed data AST file.
type EmbedProcessor = reg.EmbedProcessor

// RegisterEmbedProcessor registers a global EmbedProcessor for embed handling.
func RegisterEmbedProcessor(processor EmbedProcessor) {
	reg.RegisterEmbedProcessor(processor)
}

// TestProcessor handles loading of test main data.
type TestProcessor = reg.TestProcessor

// RegisterTestProcessor registers a global TestProcessor for test handling.
func RegisterTestProcessor(processor TestProcessor) {
	reg.RegisterTestProcessor(processor)
}

func (ctx *Context) AddImportFile(path string, filename string, src interface{}) (err error) {
	_, err = ctx.addImportFile(path, filename, src)
	return
}

func (ctx *Context) AddImport(path string, dir string) (err error) {
	_, err = ctx.addImport(path, dir)
	return
}

func (ctx *Context) SourcePackage(path string) *SourcePackage {
	ctx.pkgsMu.RLock()
	defer ctx.pkgsMu.RUnlock()
	return ctx.pkgs[path]
}

func (ctx *Context) setSourcePackage(path string, pkg *SourcePackage) {
	ctx.pkgsMu.Lock()
	ctx.pkgs[path] = pkg
	ctx.pkgsMu.Unlock()
}

// NestedMap returns the stable indices assigned to function-local named types.
func (ctx *Context) NestedMap() map[*types.Named]int {
	return ctx.nestedMap
}

func (ctx *Context) RegisterPatch(pkg string, src interface{}) error {
	return ctx.registerPatch(pkg, src)
}

// LoadAllAutoPatches eagerly parses all registered source patches.
// It is used by static loaders that cannot import packages dynamically.
func (ctx *Context) LoadAllAutoPatches() {
	for pkg := range ctx.autoPatches {
		ctx.loadAutoPatch(pkg)
	}
}

func (ctx *Context) loadAutoPatch(pkg string) {
	ctx.autoPatchMu.Lock()
	if ctx.autoLoaded[pkg] {
		ctx.autoPatchMu.Unlock()
		return
	}
	srcs := ctx.autoPatches[pkg]
	ctx.autoLoaded[pkg] = true
	ctx.autoPatchMu.Unlock()
	for _, src := range srcs {
		if err := ctx.registerPatch(pkg, src); err != nil {
			log.Printf("import patch %v failed: %v\n", pkg, err)
		}
	}
}

func (ctx *Context) registerPatch(pkg string, src interface{}) error {
	// Patch files are type-checked by go/types without building a separate
	// object graph when a context is created.
	file, err := ctx.parseFile(pkg+"_patch.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	path := pkg + "@patch"
	if sp := ctx.SourcePackage(path); sp != nil {
		sp.Files = append(sp.Files, file)
	} else {
		sp := ctx.addSourceFile(path, file)
		ctx.Loader.SetImport(path, sp.Package, sp.Load)
	}
	return nil
}

func (ctx *Context) addImportFile(path string, filename string, src interface{}) (*SourcePackage, error) {
	tp, err := ctx.loadPackageFile(path, filename, src)
	if err != nil {
		return nil, err
	}
	ctx.Loader.SetImport(path, tp.Package, tp.Load)
	return tp, nil
}

func (ctx *Context) addImport(path string, dir string) (*SourcePackage, error) {
	bp, err := ctx.BuildContext.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	bp.ImportPath = path
	tp, err := ctx.loadPackage(bp, path, dir)
	if err != nil {
		return nil, err
	}
	ctx.Loader.SetImport(path, tp.Package, tp.Load)
	return tp, nil
}

func (ctx *Context) loadPackageFile(path string, filename string, src interface{}) (*SourcePackage, error) {
	file, err := ctx.ParseFile(filename, src)
	if err != nil {
		return nil, err
	}
	return ctx.addSourceFile(path, file), nil
}

func (ctx *Context) addSourceFile(path string, file *ast.File) *SourcePackage {
	pkg := types.NewPackage(path, file.Name.Name)
	tp := &SourcePackage{
		Context: ctx,
		Package: pkg,
		Files:   []*ast.File{file},
	}
	ctx.setSourcePackage(path, tp)
	return tp
}

func (ctx *Context) loadPackage(bp *build.Package, path string, dir string) (*SourcePackage, error) {
	files, err := ctx.parseGoFiles(dir, append(bp.GoFiles, bp.CgoFiles...))
	if err != nil {
		return nil, err
	}
	if embedProcessor := reg.LookupEmbedProcessor(); embedProcessor != nil {
		embed, err := embedProcessor.LoadPkg(bp, ctx.FileSet, files, false, false)
		if err != nil {
			return nil, err
		}
		if embed != nil {
			files = append(files, embed)
		}
	}
	if bp.Name == "main" {
		path = "main"
	}
	tp := &SourcePackage{
		Package: types.NewPackage(path, bp.Name),
		Files:   files,
		Dir:     dir,
		Context: ctx,
	}
	ctx.setSourcePackage(path, tp)
	return tp, nil
}

func (ctx *Context) loadTestPackage(bp *build.Package, path string, dir string) (*SourcePackage, error) {
	if len(bp.TestGoFiles) == 0 && len(bp.XTestGoFiles) == 0 {
		return nil, ErrNoTestFiles
	}
	testProcessor := reg.LookupTestProcessor()
	if testProcessor == nil {
		return nil, ErrNoTestProcessor
	}
	files, err := ctx.parseGoFiles(dir, append(append(bp.GoFiles, bp.CgoFiles...), bp.TestGoFiles...))
	if err != nil {
		return nil, err
	}
	embedProcessor := reg.LookupEmbedProcessor()
	if embedProcessor != nil {
		embed, err := embedProcessor.LoadPkg(bp, ctx.FileSet, files, true, false)
		if err != nil {
			return nil, err
		}
		if embed != nil {
			files = append(files, embed)
		}
	}
	// fix pkg name
	name := bp.Name
	if name == "main" {
		name = "main@test"
		for _, f := range files {
			f.Name.Name = name
		}
	}
	tp := &SourcePackage{
		Package: types.NewPackage(path, name),
		Files:   files,
		Dir:     dir,
		Context: ctx,
		NoCache: true,
	}
	ctx.setSourcePackage(path, tp)
	if len(bp.XTestGoFiles) > 0 {
		files, err := ctx.parseGoFiles(dir, bp.XTestGoFiles)
		if err != nil {
			return nil, err
		}
		if embedProcessor != nil {
			embed, err := embedProcessor.LoadPkg(bp, ctx.FileSet, files, false, true)
			if err != nil {
				return nil, err
			}
			if embed != nil {
				files = append(files, embed)
			}
		}
		tp := &SourcePackage{
			Package: types.NewPackage(path+"_test", bp.Name+"_test"),
			Files:   files,
			Dir:     dir,
			Context: ctx,
			NoCache: true,
		}
		ctx.setSourcePackage(path+"_test", tp)
	}
	data, err := testProcessor.LoadMain(&ctx.BuildContext, bp)
	if err != nil {
		return nil, err
	}
	f, err := parser.ParseFile(ctx.FileSet, "_testmain.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	return &SourcePackage{
		Package: types.NewPackage(path+".test", "main"),
		Files:   []*ast.File{f},
		Dir:     dir,
		Context: ctx,
	}, nil
}

func (ctx *Context) openFile(path string) (io.ReadCloser, error) {
	if fn := ctx.BuildContext.OpenFile; fn != nil {
		return fn(path)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err // nil interface
	}
	return f, nil
}

func (ctx *Context) joinPath(elem ...string) string {
	if fn := ctx.BuildContext.JoinPath; fn != nil {
		return fn(elem...)
	}
	return filepath.Join(elem...)
}

func (ctx *Context) parseGoFiles(dir string, filenames []string) ([]*ast.File, error) {
	files := make([]*ast.File, len(filenames))
	errors := make([]error, len(filenames))

	var wg sync.WaitGroup
	wg.Add(len(filenames))
	for i, filename := range filenames {
		go func(i int, filepath string) {
			defer wg.Done()
			r, err := ctx.openFile(filepath)
			if err != nil {
				errors[i] = err
			} else {
				files[i], errors[i] = parser.ParseFile(ctx.FileSet, filepath, r, parser.ParseComments)
				r.Close()
			}
		}(i, ctx.joinPath(dir, filename))
	}
	wg.Wait()

	for _, err := range errors {
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

func (ctx *Context) LoadInterp(filename string, src interface{}) (*Interp, error) {
	pkg, err := ctx.LoadFile(filename, src)
	if err != nil {
		return nil, err
	}
	return ctx.NewInterp(pkg)
}

func (ctx *Context) LoadFile(filename string, src interface{}) (*ssa.Package, error) {
	file, err := ctx.ParseFile(filename, src)
	if err != nil {
		return nil, err
	}
	root, _ := filepath.Split(filename)
	ctx.setRoot(root)
	return ctx.loadAstFile(file.Name.Name, file)
}

func (ctx *Context) ParseFile(filename string, src interface{}) (*ast.File, error) {
	return ctx.parseFile(filename, src, parser.ParseComments)
}

func (ctx *Context) parseFile(filename string, src interface{}, mode parser.Mode) (*ast.File, error) {
	if ext := filepath.Ext(filename); ext != "" {
		if fn, ok := sourceProcessor[ext]; ok {
			data, err := fn(ctx, filename, src)
			if err != nil {
				return nil, err
			}
			src = data
		}
	}
	return parser.ParseFile(ctx.FileSet, filename, src, mode)
}

func (ctx *Context) LoadAstFile(path string, file *ast.File) (*ssa.Package, error) {
	return ctx.loadAstFile(path, unsaferewrite.Isolate(file))
}

func (ctx *Context) loadAstFile(path string, file *ast.File) (*ssa.Package, error) {
	files := []*ast.File{file}
	if ctx.Mode&DisableCustomBuiltin == 0 {
		if f, err := ParseBuiltin(ctx.FileSet, file.Name.Name); err == nil {
			files = []*ast.File{f, file}
		}
	}
	dir, _ := filepath.Split(ctx.FileSet.Position(file.Package).Filename)
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if embedProcessor := reg.LookupEmbedProcessor(); embedProcessor != nil {
		embed, err := embedProcessor.LoadFiles(file.Name.Name, filepath.Clean(dir), ctx.FileSet, files)
		if err != nil {
			return nil, err
		}
		if embed != nil {
			files = append(files, embed)
		}
	}
	sp := &SourcePackage{
		Context: ctx,
		Package: types.NewPackage(path, file.Name.Name),
		Files:   files,
	}
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	if err := sp.Load(); err != nil {
		return nil, err
	}
	ctx.setSourcePackage(path, sp)
	return ctx.buildMain(sp)
}

func (ctx *Context) LoadAstPackage(path string, apkg *ast.Package) (*ssa.Package, error) {
	var files []*ast.File
	for _, f := range apkg.Files {
		files = append(files, unsaferewrite.Isolate(f))
	}
	if ctx.Mode&DisableCustomBuiltin == 0 {
		if f, err := ParseBuiltin(ctx.FileSet, apkg.Name); err == nil {
			files = append([]*ast.File{f}, files...)
		}
	}
	sp := &SourcePackage{
		Context: ctx,
		Package: types.NewPackage(path, apkg.Name),
		Files:   files,
	}
	ctx.loadPkgMu.Lock()
	defer ctx.loadPkgMu.Unlock()
	err := sp.Load()
	if err != nil {
		return nil, err
	}
	return ctx.buildMain(sp)
}

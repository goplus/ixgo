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
	"flag"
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
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goplus/ixgo/internal/unsaferewrite"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/ixgo/load/list"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/ssa"
)

// Mode is a bitmask of options affecting the interpreter.
type Mode uint

// bytecodeStructuralMode contains options that change bytecode layout or
// recovery protocol and therefore must match between compilation and loading.
const bytecodeStructuralMode Mode = DisableRecover | EnableCachedReg | ExperimentalSupportGC

const (
	DisableRecover                 Mode                     = 1 << iota // Disable recover() in target programs; show interpreter crash instead.
	DisableCustomBuiltin                                                // Disable load custom builtin func
	EnableDumpImports                                                   // print import packages
	EnableDumpInstr                                                     // Print packages & SSA instruction code
	EnableTracing                                                       // Print a trace of all instructions as they are interpreted.
	EnablePrintAny                                                      // Enable builtin print for any type ( struct/array )
	EnableNoStrict                                                      // Enable no strict mode
	ExperimentalSupportGC                                               // experimental support runtime.GC
	SupportMultipleInterp                                               // Support multiple interp, must manual release interp reflectx icall.
	CheckGopOverloadFunc                                                // Check and skip gop overload func
	DisableAutoLoadPatchs                                               // Disable automatic loading of package patches.
	DisableDynamicFuncCallAnalysis                                      // Disable dynamic func call analysis and optimization.
	OptionLoadRutimeImethod                                             // Option load runtime imethod for less imethod and memory space.
	OptionLoadAllImethod                                                // Option load all imethod.
	EnableCachedReg                                                     // Enable per-frame cache registers.
	DisableMemo                                                         // Disable the optional memo optimizer.
	EnableGCExecutionPlan                                               // Retained for compatibility; GC liveness plans are always lowered at compile time.
	EnableInstructionDescriptions                                       // Build typed instruction metadata at load time; requires the instruction build tag; independent of GC plans.
	EnableInstructionExecution                                          // Select the instruction backend; requires the instruction build tag; generates descriptions, disables memo optimization unless EnableBytecodeDispatch is set, and rejects unsupported instructions (panics with DisableRecover).
	EnableBytecodeDispatch                                              // Select direct bytecode dispatch with bound executors for complex operations; requires the instruction build tag; takes precedence over EnableInstructionExecution; supports optional memo plugins.
	OptionLoadDefaultImethod       = 0                                  // Option load default imethod.
	LastMode                       = EnableBytecodeDispatch             // Last Mode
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

// MethodChecker returns a validator that reports whether method is valid for typ.
type MethodChecker func(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool

// EvalCallInfo describes a discarded source call observed by an eval hook.
type EvalCallInfo struct {
	// Name is the compiler operand name. Indirect calls may have a temporary name.
	Name string
	// Results is the result tuple from the callee signature.
	Results *types.Tuple
}

// Context ssa context
type Context struct {
	Loader        Loader                                           // types loader
	BuildContext  build.Context                                    // build context, default build.Default
	RunContext    context.Context                                  // run context, default unset
	Importer      types.Importer                                   // importer
	output        io.Writer                                        // capture print/println output
	FileSet       *token.FileSet                                   // file set
	sizes         types.Sizes                                      // types unsafe sizes
	Lookup        func(root, path string) (dir string, found bool) // lookup external import
	evalCallFn    func(*Interp, *EvalCallInfo, ...interface{})     // discarded-call observer
	debugFunc     func(*DebugInfo)                                 // debug func
	entryFunc     func(*FuncInfo)                                  // hook func entry
	leaveFunc     func(*FuncInfo)                                  // hook func leave
	execution     *ExecutionTracker                                // optional execution tracking session
	panicFunc     func(*PanicInfo)                                 // panic func
	pkgs          map[string]*SourcePackage                        // imports
	override      sync.Map                                         // map[string]reflect.Value, override function
	evalInit      map[string]bool                                  // completed eval init calls
	nestedMap     map[*types.Named]int                             // nested named index
	rootp         atomic.Pointer[string]                           // project root
	callForPool   int                                              // least call count for enable function pool
	Mode          Mode                                             // mode
	BuilderMode   ssa.BuilderMode                                  // ssa builder mode
	Builder       *SSABuilder                                      // ssa builder
	evalMode      bool                                             // eval mode
	loadPkgMu     sync.Mutex                                       // load pkg mutex
	MethodChecker MethodChecker                                    // method checker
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
	if mode&ExperimentalSupportGC != 0 {
		ctx.RegisterExternal("runtime.GC", runtimeGC)
	}
	ctx.sizes = types.SizesFor("gc", runtime.GOARCH)
	ctx.Lookup = new(list.ListDriver).Lookup
	ctx.Importer = NewImporter(ctx)
	ctx.Builder = NewSSABuilder(ctx)

	if mode&DisableAutoLoadPatchs == 0 {
		for path, srcs := range registerPatchs {
			for _, src := range srcs {
				err := ctx.RegisterPatch(path, src)
				if err != nil {
					log.Printf("import patch %v failed: %v\n", path, err)
				}
			}
		}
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

// SetEvalCallHook sets the observer for calls whose results are unused in source.
// Set it before compilation; compiled calls keep their original hook.
func (ctx *Context) SetEvalCallHook(hook func(*Interp, *EvalCallInfo, ...interface{})) {
	ctx.evalCallFn = hook
}

// SetUnsafeSizes set the sizing functions for package unsafe.
func (ctx *Context) SetUnsafeSizes(sizes types.Sizes) {
	ctx.sizes = sizes
}

// SetLeastCallForEnablePool set least call count for enable function pool, default 64
func (ctx *Context) SetLeastCallForEnablePool(count int) {
	ctx.callForPool = count
}

// SetDebug enables debug metadata and sets its callback. For compiled code with
// metadata, the callback can be replaced or cleared without recompilation.
func (ctx *Context) SetDebug(fn func(*DebugInfo)) {
	ctx.debugFunc = fn
	ctx.enableDebug()
}

// SetExecutionTracker binds a tracker to subsequently compiled interpreters.
// Set it before loading code, never concurrently with compilation. Nil disables
// tracking but leaves existing debug metadata enabled. SetDebug and SetFuncHook
// remain independent.
func (ctx *Context) SetExecutionTracker(tracker *ExecutionTracker) {
	ctx.execution = tracker
	if tracker != nil {
		ctx.enableDebug()
	}
}

func (ctx *Context) enableDebug() {
	ctx.BuilderMode |= ssa.GlobalDebug
	if ctx.Builder != nil {
		ctx.Builder.Reset()
	}
}

// FuncInfo describes an interpreted function invocation. Its embedded Frame is
// valid only during the hook callback and must not be retained.
type FuncInfo struct {
	*ssa.Function
	*Frame
	fset *token.FileSet
}

// Position returns the function declaration position, not the call or exit site.
func (i *FuncInfo) Position() token.Position {
	return i.fset.Position(i.Pos())
}

// SetFuncHook sets callbacks invoked when an interpreted function is entered
// and when it exits. Either callback may be nil. The leave callback runs after
// user defers, including when the function unwinds due to panic, runtime.Goexit,
// or os.Exit. These are interpreter exit notifications; they do not imply that
// real Go executes defers on os.Exit.
//
// Hooks are captured when functions are compiled by NewInterp. Set them before
// compilation; later changes do not affect already compiled functions. Do not
// call SetFuncHook concurrently with compilation. Callbacks may run concurrently
// from interpreted goroutines and must synchronize any shared state. FuncInfo
// and its embedded Frame must not be retained after the callback returns.
//
// A non-nil leave callback adds an internal defer and enables panic unwinding
// for each interpreted function, adding execution overhead. Functions compiled
// without hooks retain their usual execution paths.
func (ctx *Context) SetFuncHook(entry func(*FuncInfo), leave func(*FuncInfo)) {
	ctx.entryFunc = entry
	ctx.leaveFunc = leave
}

func (ctx *Context) SetPanic(fn func(*PanicInfo)) {
	ctx.panicFunc = fn
}

type Frame = frame

type PanicInfo struct {
	funcInstr
	*Frame
	fset  *token.FileSet
	Error error // PanicError / FatalError / PlainError / RuntimeError
}

// FileSet returns the source file set for this diagnostic. Use it to resolve
// Pos and Parent().Pos(). A loaded bytecode program has its own file set.
// The returned file set should be treated as read-only. FileSet returns nil
// if no file set is available.
func (i *PanicInfo) FileSet() *token.FileSet {
	if i == nil {
		return nil
	}
	return i.fset
}

func (i *PanicInfo) Position() token.Position {
	return i.fset.Position(i.Pos())
}

// FunctionInfo describes a function for diagnostics.
type FunctionInfo interface {
	Name() string
	String() string
	Type() types.Type
	// Pos returns the function declaration position, or token.NoPos if it is
	// unavailable. For functions returned by PanicInfo.Parent, use PanicInfo.FileSet
	// to resolve the position.
	Pos() token.Pos
}

// functionInfo describes the executable without consulting SSA.
type functionInfo struct{ fn *function }

func (f functionInfo) Name() string     { return f.fn.metadata.shortName }
func (f functionInfo) String() string   { return f.fn.metadata.name }
func (f functionInfo) Type() types.Type { return f.fn.metadata.signature }
func (f functionInfo) Pos() token.Pos   { return f.fn.metadata.entryPos }

// Parent returns the function associated with the diagnostic, or nil if unknown.
func (i *PanicInfo) Parent() FunctionInfo {
	if i == nil {
		return nil
	}
	if fn, ok := i.funcInstr.(functionInfo); ok {
		return fn
	}
	if fn, ok := i.funcInstr.(*ssa.Function); ok && fn != nil {
		return fn
	}
	if source, ok := i.funcInstr.(interface{ Parent() *ssa.Function }); ok {
		if fn := source.Parent(); fn != nil {
			return fn
		}
	}
	if i.Frame != nil && i.Frame.pfn != nil {
		return functionInfo{i.Frame.pfn}
	}
	return nil
}

// FunctionName identifies the executing function without exposing compiler objects.
func (i *PanicInfo) FunctionName() string {
	if i == nil {
		return ""
	}
	if source, ok := i.funcInstr.(interface{ FunctionName() string }); ok {
		if name := source.FunctionName(); name != "" {
			return name
		}
	}
	if fn := i.Parent(); fn != nil {
		return fn.String()
	}
	return ""
}

type funcInstr interface {
	Pos() token.Pos
	String() string
}

func (ctx *Context) handlePanic(fr *frame, fn funcInstr, err error) error {
	fset := ctx.FileSet
	if fr != nil && fr.pfn != nil && fr.pfn.metadata.fileSet != nil {
		fset = fr.pfn.metadata.fileSet
	} else if bf, ok := fn.(functionInfo); ok {
		fset = bf.fn.metadata.fileSet
	} else if sf, ok := fn.(*ssa.Function); ok && sf != nil && sf.Prog != nil {
		fset = sf.Prog.Fset
	}
	info := &PanicInfo{funcInstr: fn, Frame: fr, fset: fset, Error: err}
	ctx.panicFunc(info)
	if info.Error != nil {
		return info.Error
	}
	return err
}

// RegisterExternal register external value must variable address or func.
func (ctx *Context) RegisterExternal(key string, i interface{}) {
	if i == nil {
		ctx.override.Delete(key)
		return
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Func, reflect.Ptr:
		ctx.override.Store(key, v)
	default:
		log.Printf("register external must variable address or func. not %v\n", v.Kind())
	}
}

// SetPrintOutput is captured builtin print/println output
func (ctx *Context) SetPrintOutput(output *bytes.Buffer) {
	ctx.output = output
}

func (ctx *Context) writeOutput(data []byte) (n int, err error) {
	if ctx.output != nil {
		return ctx.output.Write(data)
	}
	return os.Stdout.Write(data)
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

// EmbedProcessor handles processing of embed directives and returns a embed data AST file.
type EmbedProcessor interface {
	LoadPkg(bp *build.Package, fset *token.FileSet, files []*ast.File, test bool, xtest bool) (*ast.File, error)
	LoadFiles(pkgName string, dir string, fset *token.FileSet, files []*ast.File) (*ast.File, error)
}

var embedProcessor EmbedProcessor

// RegisterEmbedProcessor registers a global EmbedProcessor for embed handling.
func RegisterEmbedProcessor(processor EmbedProcessor) {
	embedProcessor = processor
}

// TestProcessor handles loading of test main data.
type TestProcessor interface {
	LoadMain(ctx *build.Context, bp *build.Package) ([]byte, error)
}

var testProcessor TestProcessor

// RegisterTestProcessor registers a global TestProcessor for test handling.
func RegisterTestProcessor(processor TestProcessor) {
	testProcessor = processor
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
	return ctx.pkgs[path]
}

func (ctx *Context) RegisterPatch(pkg string, src interface{}) error {
	// Patch files are type-checked by go/types. Avoid building a duplicate
	// legacy object graph for every patch when a context is created.
	file, err := ctx.parseFile(pkg+"_patch.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	path := pkg + "@patch"
	if sp := ctx.pkgs[path]; sp != nil {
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
	ctx.pkgs[path] = tp
	return tp
}

func (ctx *Context) loadPackage(bp *build.Package, path string, dir string) (*SourcePackage, error) {
	files, err := ctx.parseGoFiles(dir, append(bp.GoFiles, bp.CgoFiles...))
	if err != nil {
		return nil, err
	}
	if embedProcessor != nil {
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
	ctx.pkgs[path] = tp
	return tp, nil
}

func (ctx *Context) loadTestPackage(bp *build.Package, path string, dir string) (*SourcePackage, error) {
	if len(bp.TestGoFiles) == 0 && len(bp.XTestGoFiles) == 0 {
		return nil, ErrNoTestFiles
	}
	if testProcessor == nil {
		return nil, ErrNoTestProcessor
	}
	files, err := ctx.parseGoFiles(dir, append(append(bp.GoFiles, bp.CgoFiles...), bp.TestGoFiles...))
	if err != nil {
		return nil, err
	}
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
	ctx.pkgs[path] = tp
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
		ctx.pkgs[path+"_test"] = tp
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
		}(i, filepath.Join(dir, filename))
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
	if embedProcessor != nil {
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
	ctx.pkgs[path] = sp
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

func (ctx *Context) RunPkg(mainPkg *ssa.Package, input string, args []string) (exitCode int, err error) {
	interp, err := ctx.NewInterp(mainPkg)
	if err != nil {
		return 2, err
	}
	defer interp.UnsafeRelease()
	return ctx.RunInterp(interp, input, args)
}

func (ctx *Context) RunInterp(interp *Interp, input string, args []string) (exitCode int, err error) {
	if ctx.RunContext != nil {
		return ctx.runInterpWithContext(interp, input, args, ctx.RunContext)
	}
	return ctx.runInterp(interp, input, args)
}

func (p *Context) runInterpWithContext(interp *Interp, input string, args []string, ctx context.Context) (int, error) {
	var exitCode int
	var err error
	ch := make(chan error, 1)
	interp.cherror = make(chan PanicError)
	go func() {
		exitCode, err = p.runInterp(interp, input, args)
		ch <- err
	}()
	select {
	case <-ctx.Done():
		interp.Abort()
		select {
		case <-time.After(1e9):
			exitCode = 2
			err = fmt.Errorf("interrupt timeout: all goroutines are asleep - deadlock!")
		case <-ch:
			err = ctx.Err()
		}
	case err = <-ch:
	case e := <-interp.cherror:
		switch v := e.Value.(type) {
		case exitPanic:
			exitCode = int(v)
		default:
			err = e
			interp.Abort()
			exitCode = 2
		}
	}
	return exitCode, err
}

var (
	commandMu sync.Mutex // command args mutex
)

func (ctx *Context) runInterp(interp *Interp, input string, args []string) (exitCode int, err error) {
	// reset os args and flag
	commandMu.Lock()
	oldArgs := os.Args
	oldFlagCommandLine := flag.CommandLine
	os.Args = []string{input}
	if args != nil {
		os.Args = append(os.Args, args...)
	}
	if !flag.Parsed() {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}
	commandMu.Unlock()
	defer func() {
		commandMu.Lock()
		os.Args = oldArgs
		flag.CommandLine = oldFlagCommandLine
		commandMu.Unlock()
	}()
	if err = interp.RunInit(); err != nil {
		return 2, err
	}
	return interp.RunMain()
}

func (ctx *Context) RunFunc(mainPkg *ssa.Package, fnname string, args ...Value) (ret Value, err error) {
	interp, err := ctx.NewInterp(mainPkg)
	if err != nil {
		return nil, err
	}
	return interp.RunFunc(fnname, args...)
}

func (ctx *Context) NewInterp(mainPkg *ssa.Package) (*Interp, error) {
	return NewInterp(ctx, mainPkg)
}

var (
	testInit bool // fix testing second loading error "flag provided but not defined"
)

func (ctx *Context) TestPkg(pkg *ssa.Package, input string, args []string) error {
	var failed bool
	start := time.Now()
	defer func() {
		sec := time.Since(start).Seconds()
		if failed {
			fmt.Fprintf(os.Stdout, "FAIL\t%s %0.3fs\n", pkg.Pkg.Path(), sec)
		} else {
			fmt.Fprintf(os.Stdout, "ok\t%s %0.3fs\n", pkg.Pkg.Path(), sec)
		}
	}()
	commandMu.Lock()
	oldArgs := os.Args
	oldFlagCommandLine := flag.CommandLine
	os.Args = []string{input}
	if args != nil && !testInit {
		os.Args = append(os.Args, args...)
	}
	testInit = true
	if !flag.Parsed() {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}
	commandMu.Unlock()
	defer func() {
		commandMu.Lock()
		os.Args = oldArgs
		flag.CommandLine = oldFlagCommandLine
		commandMu.Unlock()
	}()
	interp, err := NewInterp(ctx, pkg)
	if err != nil {
		failed = true
		fmt.Printf("create interp failed: %v\n", err)
	}
	defer interp.UnsafeRelease()
	if err = interp.RunInit(); err != nil {
		failed = true
		fmt.Printf("init error: %v\n", err)
	}
	exitCode, _ := interp.RunMain()
	if exitCode != 0 {
		failed = true
	}
	if failed {
		return ErrTestFailed
	}
	return nil
}

func (ctx *Context) RunFile(filename string, src interface{}, args []string) (exitCode int, err error) {
	pkg, err := ctx.LoadFile(filename, src)
	if err != nil {
		return 2, err
	}
	return ctx.RunPkg(pkg, filename, args)
}

func (ctx *Context) Run(path string, args []string) (exitCode int, err error) {
	if strings.HasSuffix(path, ".go") {
		return ctx.RunFile(path, nil, args)
	}
	pkg, err := ctx.LoadDir(path, false)
	if err != nil {
		return 2, err
	}
	if !isMainPkg(pkg) {
		return 2, ErrNotFoundMain
	}
	return ctx.RunPkg(pkg, path, args)
}

func isMainPkg(pkg *ssa.Package) bool {
	return pkg.Pkg.Name() == "main" && pkg.Func("main") != nil
}

func (ctx *Context) RunTest(dir string, args []string) error {
	pkg, err := ctx.LoadDir(dir, true)
	if err != nil {
		if err == ErrNoTestFiles {
			fmt.Println("?", err)
			return nil
		}
		return err
	}
	if filepath.IsAbs(dir) {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		if err := os.Chdir(dir); err != nil {
			return err
		}
		defer os.Chdir(wd)
	}
	return ctx.TestPkg(pkg, dir, args)
}

// SSABuilder builds SSA (Static Single Assignment) form packages incrementally.
// It maintains a program and tracks which packages have already been created
// to avoid duplicate builds.
type SSABuilder struct {
	ctx     *Context
	prog    *ssa.Program
	created map[*types.Package]bool
}

func NewSSABuilder(ctx *Context) *SSABuilder {
	return &SSABuilder{
		ctx:     ctx,
		prog:    ssa.NewProgram(ctx.FileSet, ctx.BuilderMode|ssa.InstantiateGenerics),
		created: make(map[*types.Package]bool),
	}
}

func (b *SSABuilder) Reset() {
	ctx := b.ctx
	b.prog = ssa.NewProgram(ctx.FileSet, ctx.BuilderMode|ssa.InstantiateGenerics)
	b.created = make(map[*types.Package]bool)
}

func (b *SSABuilder) PrebuildSSA(packages ...string) error {
	ctx := b.ctx
	var pkgs []*types.Package
	for _, path := range packages {
		pkg, err := ctx.Importer.Import(path)
		if err != nil {
			return err
		}
		pkgs = append(pkgs, pkg)
	}
	b.BuildPackages(pkgs)
	return nil
}

func (b *SSABuilder) BuildImports(pkg *types.Package, src bool) {
	if src {
		b.applyImportPatches(pkg)
	}
	b.BuildPackages(pkg.Imports())
}

func (b *SSABuilder) applyImportPatches(p *types.Package) {
	ctx := b.ctx
	var addin []*types.Package
	seen := make(map[*types.Package]bool)
	for _, im := range p.Imports() {
		if strings.HasSuffix(im.Path(), "@patch") {
			seen[im] = true
		}
		patch := im.Path() + "@patch"
		if p.Path() == patch {
			// skip p.path is pkg@patch
			continue
		}
		if pkg, ok := ctx.pkgs[patch]; ok && pkg.Loaded() {
			addin = append(addin, pkg.Package)
		}
	}
	if len(addin) > 0 {
		var newAddin []*types.Package
		for _, patch := range addin {
			if !seen[patch] {
				newAddin = append(newAddin, patch)
			}
		}
		if len(newAddin) > 0 {
			p.SetImports(append(p.Imports(), newAddin...))
		}
	}
}

func (b *SSABuilder) BuildPackages(pkgs []*types.Package) {
	ctx := b.ctx
	for _, p := range pkgs {
		if !b.created[p] {
			b.created[p] = true
			if pkg, ok := ctx.pkgs[p.Path()]; ok {
				if !pkg.Loaded() {
					continue
				}
				b.created[pkg.Package] = true
				b.BuildImports(pkg.Package, true)
				if ctx.Mode&EnableDumpImports != 0 {
					if pkg.Dir != "" {
						fmt.Println("# source", p.Path(), "<"+pkg.Dir+">")
					} else if pkg.Register {
						fmt.Println("# package", p.Path(), "<source>")
					} else if strings.HasSuffix(p.Path(), "@patch") {
						fmt.Println("# package", p.Path(), "<source>")
					} else {
						fmt.Println("# source", p.Path(), "<memory>")
					}
				}
				unsaferewrite.Rewrite(pkg.Files, pkg.Info)
				b.prog.CreatePackage(pkg.Package, pkg.Files, pkg.Info, true).Build()
			} else {
				b.BuildImports(p, false)
				var indirect bool
				if !p.Complete() {
					indirect = true
					p.MarkComplete()
				}
				if ctx.Mode&EnableDumpImports != 0 {
					if indirect {
						fmt.Println("# virtual", p.Path())
					} else {
						fmt.Println("# package", p.Path())
					}
				}
				b.prog.CreatePackage(p, nil, nil, true).Build()
			}
		}
	}
}

// BuildMain builds SSA for sp and its imports. It rewrites sp.Files and sp.Info
// in place for generic unsafe layout operations. Callers supplying a SourcePackage
// must give the builder exclusive ownership of its syntax and type information;
// generic instances may continue to use them after this method returns.
func (b *SSABuilder) BuildMain(sp *SourcePackage) (pkg *ssa.Package, err error) {
	b.BuildImports(sp.Package, true)
	ctx := b.ctx
	if ctx.Mode&EnableDumpImports != 0 {
		if sp.Dir != "" {
			fmt.Println("# package", sp.Package.Path(), sp.Dir)
		} else {
			fmt.Println("# package", sp.Package.Path(), "<source>")
		}
	}
	// Create and build the primary package.
	unsaferewrite.Rewrite(sp.Files, sp.Info)
	pkg = b.prog.CreatePackage(sp.Package, sp.Files, sp.Info, false)
	pkg.Build()
	return
}

func (b *SSABuilder) Program() *ssa.Program {
	return b.prog
}

func (ctx *Context) PrebuildSSA(pkgs ...string) (err error) {
	if ctx.Mode&DisableRecover == 0 {
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("prebuild SSA error: %v", e)
			}
		}()
	}
	return ctx.Builder.PrebuildSSA(pkgs...)
}

func (ctx *Context) buildMain(sp *SourcePackage) (pkg *ssa.Package, err error) {
	if ctx.Mode&DisableRecover == 0 {
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("build SSA package error: %v", e)
			}
		}()
	}
	defer ctx.Builder.Reset()
	return ctx.Builder.BuildMain(sp)
}

func (ctx *Context) checkNested(pkg *types.Package, info *types.Info) {
	var nestedList []*types.Named
	for k, v := range info.Scopes {
		switch k.(type) {
		case *ast.BlockStmt, *ast.FuncType:
			for _, name := range v.Names() {
				tn, ok := v.Lookup(name).(*types.TypeName)
				if !ok {
					continue
				}
				named, ok := tn.Type().(*types.Named)
				// Skip package-scope TypeNames. Lookup used to take any object's
				// type, so a function-local var of a package-level named type
				// (var v _Nil[int, N]) was recorded and leaked ·N onto that type.
				if !ok || named.Obj().Pkg() != pkg || tn.Parent() == pkg.Scope() {
					continue
				}
				nestedList = append(nestedList, named)
			}
		}
	}
	if len(nestedList) == 0 {
		return
	}
	sort.Slice(nestedList, func(i, j int) bool {
		return nestedList[i].Obj().Pos() < nestedList[j].Obj().Pos()
	})
	for i, named := range nestedList {
		ctx.nestedMap[named] = i + 1
	}
}

func RunFile(filename string, src interface{}, args []string, mode Mode) (exitCode int, err error) {
	ctx := NewContext(mode)
	return ctx.RunFile(filename, src, args)
}

func Run(path string, args []string, mode Mode) (exitCode int, err error) {
	ctx := NewContext(mode)
	return ctx.Run(path, args)
}

func RunTest(path string, args []string, mode Mode) error {
	ctx := NewContext(mode)
	return ctx.RunTest(path, args)
}

var (
	builtinPkg = &Package{
		Name:          "builtin",
		Path:          "github.com/goplus/ixgo/builtin",
		Deps:          make(map[string]string),
		Interfaces:    map[string]reflect.Type{},
		NamedTypes:    map[string]reflect.Type{},
		AliasTypes:    map[string]reflect.Type{},
		Vars:          map[string]reflect.Value{},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]TypedConst{},
		UntypedConsts: map[string]UntypedConst{},
	}
	builtinPrefix = "Builtin_"
)

func init() {
	RegisterPackage(builtinPkg)
}

// RegisterExternalBuiltin binds a registered custom builtin in this context.
// Pass nil to remove the binding.
func (ctx *Context) RegisterExternalBuiltin(name string, fn interface{}) {
	ctx.RegisterExternal(builtinPkg.Path+"."+customBuiltinName(name), fn)
}

func customBuiltinName(name string) string {
	if !strings.HasPrefix(name, builtinPrefix) {
		return builtinPrefix + name
	}
	return name
}

func RegisterCustomBuiltin(key string, fn interface{}) error {
	v := reflect.ValueOf(fn)
	switch v.Kind() {
	case reflect.Func:
		key = customBuiltinName(key)
		builtinPkg.Funcs[key] = v
		typ := v.Type()
		for i := 0; i < typ.NumIn(); i++ {
			checkBuiltinDeps(typ.In(i))
		}
		for i := 0; i < typ.NumOut(); i++ {
			checkBuiltinDeps(typ.Out(i))
		}
		return nil
	}
	return ErrNoFunction
}

func checkBuiltinDeps(typ reflect.Type) {
	if path := typ.PkgPath(); path != "" {
		v := strings.Split(path, "/")
		builtinPkg.Deps[path] = v[len(v)-1]
	}
}

func builtinFuncList() []string {
	var list []string
	for k, v := range builtinPkg.Funcs {
		if strings.HasPrefix(k, builtinPrefix) {
			name := k[len(builtinPrefix):]
			typ := v.Type()
			var ins []string
			var outs []string
			var call []string
			numIn := typ.NumIn()
			numOut := typ.NumOut()
			if typ.IsVariadic() {
				for i := 0; i < numIn-1; i++ {
					ins = append(ins, fmt.Sprintf("p%v %v", i, typ.In(i).String()))
					call = append(call, fmt.Sprintf("p%v", i))
				}
				ins = append(ins, fmt.Sprintf("p%v ...%v", numIn-1, typ.In(numIn-1).Elem().String()))
				call = append(call, fmt.Sprintf("p%v...", numIn-1))
			} else {
				for i := 0; i < numIn; i++ {
					ins = append(ins, fmt.Sprintf("p%v %v", i, typ.In(i).String()))
					call = append(call, fmt.Sprintf("p%v", i))
				}
			}
			for i := 0; i < numOut; i++ {
				outs = append(outs, typ.Out(i).String())
			}
			var str string
			if numOut > 0 {
				str = fmt.Sprintf("func %v(%v)(%v) { return builtin.%v(%v) }",
					name, strings.Join(ins, ","), strings.Join(outs, ","), k, strings.Join(call, ","))
			} else {
				str = fmt.Sprintf("func %v(%v) { builtin.%v(%v) }",
					name, strings.Join(ins, ","), k, strings.Join(call, ","))
			}
			list = append(list, str)
		}
	}
	return list
}

func ParseBuiltin(fset *token.FileSet, pkg string) (*ast.File, error) {
	list := builtinFuncList()
	if len(list) == 0 {
		return nil, os.ErrInvalid
	}
	var deps []string
	for k := range builtinPkg.Deps {
		deps = append(deps, strconv.Quote(k))
	}
	sort.Strings(deps)
	src := fmt.Sprintf(`package %v
import (
	"github.com/goplus/ixgo/builtin"
	%v
)
%v
`, pkg, strings.Join(deps, "\n"), strings.Join(list, "\n"))
	return parser.ParseFile(fset, "gossa_builtin.go", src, 0)
}

func defaultChecker(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool {
	return func(typ reflect.Type, method reflectx.Method) bool {
		if ast.IsExported(method.Name) {
			return true
		}
		if typ.PkgPath() != method.PkgPath {
			return true
		}
		return false
	}
}

func runtimeChecker(ctx *Context, prog *ssa.Program) func(typ reflect.Type, method reflectx.Method) bool {
	rtyps := make(map[string]struct{})
	imthd := make(map[string]struct{})
	addIface := func(iface *types.Interface) {
		for i := 0; i < iface.NumMethods(); i++ {
			imthd[iface.Method(i).Name()] = struct{}{}
		}
	}
	ctx.Loader.Iterate(func(typ types.Type, value interface{}) {
		if iface, ok := typ.Underlying().(*types.Interface); ok {
			addIface(iface)
		}
	})
	for _, typ := range prog.RuntimeTypes() {
	retry:
		switch t := typ.(type) {
		case *types.Named:
			obj := t.Obj()
			if pkg := obj.Pkg(); pkg != nil {
				rtyps[pkg.Path()+"."+obj.Name()] = struct{}{}
			}
		case *types.Alias:
			typ = types.Unalias(t)
			goto retry
		}
	}
	return func(typ reflect.Type, method reflectx.Method) bool {
		if _, ok := rtyps[typ.PkgPath()+"."+typ.Name()]; ok {
			if ast.IsExported(method.Name) {
				return true
			}
			if typ.PkgPath() != method.PkgPath {
				if _, ok := imthd[method.Name]; ok {
					return true
				}
			}
		}
		return false
	}
}

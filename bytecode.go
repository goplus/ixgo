//go:build instruction

package ixgo

import (
	"fmt"
	"go/types"
	"go/version"
	"io"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unsafe"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/load"
	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
)

// Bytecode is a compiled program with process-independent references. Its file
// format is versioned and requires the same Go release series, GOOS, GOARCH,
// compiler and compatible execution mode flags.
// It stores executable code, not a snapshot of an interpreter's mutable state.
// Load files only from trusted sources: their code has the privileges of the host.
type Bytecode struct {
	program           bc.Program
	skipRuntimeChecks bool
	validation        sync.Once
	validationErr     error
}

// The description is private and immutable after export or decoding. Only the
// host-independent structural result is shared across interpreter instances.
func (b *Bytecode) validate() error {
	b.validation.Do(func() { b.validationErr = bc.Validate(&b.program) })
	return b.validationErr
}

type bytecodeGlobalKey struct {
	pointer uintptr
	typ     reflect.Type
}

func bytecodeGlobalStorage(v reflect.Value) bytecodeGlobalKey {
	return bytecodeGlobalKey{v.Pointer(), v.Type()}
}

type bytecodeFunctionKey struct {
	pointer unsafe.Pointer
	env     unsafe.Pointer // LLGo closure environment
	typ     reflect.Type
}

type bytecodeEncoder struct {
	specialTypes   map[reflect.Type]bc.TypeID
	runtimeNames   map[bc.TypeID]bc.RuntimeName
	hostGlobals    map[string]reflect.Type
	links          map[string]*load.LinkSym
	usedGlobals    map[string]bool
	externals      map[string]bc.External
	externalValues map[string]reflect.Value
	externalIndex  map[bytecodeFunctionKey]string
	interp         *Interp
	types          *bc.TypeEncoder
	functions      map[*function]uint32
	globals        map[bytecodeGlobalKey]string
	err            error
}
type bytecodeDecoder struct {
	registers         []register
	skipRuntimeChecks bool
	externals         map[string]bc.External
	interp            *Interp
	types             *bc.TypeDecoder
	functions         []*function
	externalsCache    map[string]reflect.Value
	err               error
}

// MarshalBinary encodes a compiled program with a bounded payload and checksum.
func (b *Bytecode) MarshalBinary() ([]byte, error) {
	if b == nil {
		return nil, fmt.Errorf("ixgo bytecode: nil program")
	}
	return bc.Marshal(&b.program)
}

// ReadBytecode decodes a compiled program. When validate is true, checksum,
// structural and execution-time checks are enabled. When false, these checks
// are skipped; use this only for trusted artifacts. Runtime compatibility is
// always checked on Load. Format decoding and resource limits always apply.
// The choice is retained by
// the returned Bytecode and used by subsequent Load calls.
func ReadBytecode(r io.Reader, validate bool) (*Bytecode, error) {
	p, err := bc.Read(r, validate)
	if err != nil {
		return nil, err
	}
	return &Bytecode{program: p, skipRuntimeChecks: !validate}, nil
}

// WriteTo writes a program without changing interpreter state.
func (b *Bytecode) WriteTo(w io.Writer) (int64, error) {
	data, err := b.MarshalBinary()
	if err != nil {
		return 0, err
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	return int64(n), err
}

func (e *bytecodeEncoder) reflectType(rt reflect.Type) bc.TypeID {
	if rt == nil {
		return 0
	}
	if id := e.specialTypes[rt]; id != 0 {
		return id
	}
	var special types.Type
	switch rt {
	case reflect.TypeFor[*frame]():
		special = types.NewPointer(types.NewNamed(types.NewTypeName(0, types.NewPackage("ixgo.bytecode.internal", "internal"), "Frame", nil), types.NewStruct(nil, nil), nil))
	case reflect.TypeFor[*_defer]():
		special = types.NewPointer(types.Typ[types.Invalid])
	case reflect.TypeFor[**_defer]():
		special = types.NewPointer(types.NewPointer(types.Typ[types.Invalid]))
	case reflect.TypeFor[_tuple]():
		special = types.NewTuple()
	}
	if special != nil {
		if e.specialTypes == nil {
			e.specialTypes = make(map[reflect.Type]bc.TypeID)
		}
		id := e.types.Add(special)
		e.specialTypes[rt] = id
		return id
	}

	if t, ok := e.interp.record.LookupLocalTypes(rt); ok {
		// Constraints can share an erased runtime interface with ordinary values.
		if rt.Kind() == reflect.Interface && types.IsInterface(t) && !t.Underlying().(*types.Interface).IsMethodSet() {
			return e.types.Add(e.runtimeType(rt))
		}
		id := e.types.Add(t)
		if _, ok := t.(*types.Named); ok && rt.Name() != "" && rt.PkgPath() != "" {
			if e.runtimeNames == nil {
				e.runtimeNames = make(map[bc.TypeID]bc.RuntimeName)
			}
			e.runtimeNames[id] = bc.RuntimeName{id, rt.Name(), rt.PkgPath()}
		}
		return id
	}
	if t, ok := e.interp.ctx.Loader.LookupTypes(rt); ok {
		return e.types.Add(t)
	}
	if rt.Name() != "" && rt.PkgPath() != "" {
		for _, pkg := range e.interp.ctx.Loader.Packages() {
			if pkg.Path() == rt.PkgPath() {
				if obj := pkg.Scope().Lookup(rt.Name()); obj != nil {
					if t, ok := obj.(*types.TypeName); ok {
						return e.types.Add(t.Type())
					}
				}
			}
		}
		e.err = fmt.Errorf("ixgo bytecode: unregistered named runtime type %s", rt)
		return 0
	}
	// Composite runtime-only types (for example field element and converted
	// function signatures) need not have appeared in the compiler type cache.
	var t types.Type
	switch rt.Kind() {
	case reflect.Bool:
		t = types.Typ[types.Bool]
	case reflect.Int:
		t = types.Typ[types.Int]
	case reflect.Int8:
		t = types.Typ[types.Int8]
	case reflect.Int16:
		t = types.Typ[types.Int16]
	case reflect.Int32:
		t = types.Typ[types.Int32]
	case reflect.Int64:
		t = types.Typ[types.Int64]
	case reflect.Uint:
		t = types.Typ[types.Uint]
	case reflect.Uint8:
		t = types.Typ[types.Uint8]
	case reflect.Uint16:
		t = types.Typ[types.Uint16]
	case reflect.Uint32:
		t = types.Typ[types.Uint32]
	case reflect.Uint64:
		t = types.Typ[types.Uint64]
	case reflect.Uintptr:
		t = types.Typ[types.Uintptr]
	case reflect.Float32:
		t = types.Typ[types.Float32]
	case reflect.Float64:
		t = types.Typ[types.Float64]
	case reflect.Complex64:
		t = types.Typ[types.Complex64]
	case reflect.Complex128:
		t = types.Typ[types.Complex128]
	case reflect.String:
		t = types.Typ[types.String]
	case reflect.UnsafePointer:
		t = types.Typ[types.UnsafePointer]
	default:
		// Ask the runtime reverse mapper used by registered host packages.
		t = e.runtimeType(rt)
	}
	if t == nil {
		e.err = fmt.Errorf("ixgo bytecode: cannot encode runtime type %s", rt)
		return 0
	}
	return e.types.Add(t)
}
func (e *bytecodeEncoder) goType(rt reflect.Type) types.Type {
	id := e.reflectType(rt)
	// The encoder records source types as well as descriptors.
	return e.runtimeSourceType(id)
}
func (e *bytecodeEncoder) runtimeType(rt reflect.Type) types.Type {
	switch rt.Kind() {
	case reflect.Ptr:
		return types.NewPointer(e.goType(rt.Elem()))
	case reflect.Slice:
		return types.NewSlice(e.goType(rt.Elem()))
	case reflect.Array:
		return types.NewArray(e.goType(rt.Elem()), int64(rt.Len()))
	case reflect.Map:
		return types.NewMap(e.goType(rt.Key()), e.goType(rt.Elem()))
	case reflect.Chan:
		dir := types.SendRecv
		if rt.ChanDir() == reflect.SendDir {
			dir = types.SendOnly
		}
		if rt.ChanDir() == reflect.RecvDir {
			dir = types.RecvOnly
		}
		return types.NewChan(dir, e.goType(rt.Elem()))
	case reflect.Func:
		in, out := make([]*types.Var, rt.NumIn()), make([]*types.Var, rt.NumOut())
		for j := range in {
			in[j] = types.NewVar(0, nil, "", e.goType(rt.In(j)))
		}
		for j := range out {
			out[j] = types.NewVar(0, nil, "", e.goType(rt.Out(j)))
		}
		return types.NewSignatureType(nil, nil, nil, types.NewTuple(in...), types.NewTuple(out...), rt.IsVariadic())
	case reflect.Interface:
		methods := make([]*types.Func, rt.NumMethod())
		for j := range methods {
			m := rt.Method(j)
			methods[j] = types.NewFunc(0, nil, m.Name, e.goType(m.Type).(*types.Signature))
		}
		return types.NewInterfaceType(methods, nil).Complete()
	case reflect.Struct:
		fields := make([]*types.Var, rt.NumField())
		tags := make([]string, len(fields))
		for j := range fields {
			f := rt.Field(j)
			var pkg *types.Package
			if f.PkgPath != "" {
				pkg = types.NewPackage(f.PkgPath, "_")
			}
			fields[j] = types.NewField(0, pkg, f.Name, e.goType(f.Type), f.Anonymous)
			tags[j] = string(f.Tag)
		}
		return types.NewStruct(fields, tags)
	}
	return nil
}

func (d *bytecodeDecoder) reflectType(id bc.TypeID) reflect.Type {
	if id == 0 {
		return nil
	}
	t, err := d.types.Type(id)
	if err != nil {
		d.err = err
		return nil
	}
	if ptr, ok := t.(*types.Pointer); ok {
		if named, ok := ptr.Elem().(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "ixgo.bytecode.internal" && named.Obj().Name() == "Frame" {
			return reflect.TypeFor[*frame]()
		}
		if ptr.Elem() == types.Typ[types.Invalid] {
			return reflect.TypeFor[*_defer]()
		}
		if p, ok := ptr.Elem().(*types.Pointer); ok && p.Elem() == types.Typ[types.Invalid] {
			return reflect.TypeFor[**_defer]()
		}
	}
	return d.interp.preToType(t)
}
func (d *bytecodeDecoder) function(id uint32) *function {
	if id == 0 {
		return nil
	}
	if int(id) > len(d.functions) {
		d.err = fmt.Errorf("ixgo bytecode: invalid function reference %d", id)
		return nil
	}
	return d.functions[id-1]
}

func (e *bytecodeEncoder) externalFunction(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}
	key, ok := bytecodeFuncKey(v)
	if !ok {
		e.err = fmt.Errorf("ixgo bytecode: cannot inspect external function %v", v.Type())
		return ""
	}
	if name, ok := e.externalIndex[key]; ok {
		return name
	}
	var names []string
	test := func(name string, x reflect.Value) {
		if candidate, ok := bytecodeFuncKey(x); ok && candidate == key {
			names = append(names, name)
		}
	}
	for name, x := range e.externalValues {
		test(name, x)
	}
	e.interp.ctx.override.Range(func(k, v any) bool {
		if x, ok := v.(reflect.Value); ok {
			test(k.(string), x)
		}
		return true
	})
	externValues.Range(func(k, v any) bool {
		if x, ok := v.(reflect.Value); ok {
			test(k.(string), x)
		}
		return true
	})
	for _, pkg := range e.interp.ctx.Loader.Packages() {
		if p, ok := e.interp.installed(pkg.Path()); ok {
			for name, x := range p.Funcs {
				test(pkg.Path()+"."+name, x)
			}
		}
	}
	if len(names) == 0 {
		e.err = fmt.Errorf("ixgo bytecode: external function %v has no registered symbol", v.Type())
		return ""
	}
	sort.Strings(names)
	e.externalIndex[key] = names[0]
	return names[0]
}

// Use process-local function identity for fallback lookups without SSA provenance.
func bytecodeFuncKey(v reflect.Value) (bytecodeFunctionKey, bool) {
	if v.Kind() != reflect.Func || !v.CanInterface() {
		return bytecodeFunctionKey{}, false
	}
	pointer, env, ok := bytecodeFuncIdentity(v.Interface())
	return bytecodeFunctionKey{pointer: pointer, env: env, typ: v.Type()}, ok
}

func (e *bytecodeEncoder) directAdapter(a DirectCallAdapter) string {
	key, _ := bytecodeFuncKey(reflect.ValueOf(a)) // a is a boxed function value
	var names []string
	directCallBindings.Range(func(k, v any) bool {
		if candidate, ok := bytecodeFuncKey(reflect.ValueOf(v)); ok && candidate == key {
			names = append(names, k.(string))
		}
		return true
	})
	if len(names) == 0 {
		e.err = fmt.Errorf("ixgo bytecode: unregistered direct adapter")
		return ""
	}
	sort.Strings(names)
	return names[0]
}
func (d *bytecodeDecoder) externalFunction(name string) reflect.Value {
	if name == "" {
		return reflect.Value{}
	}
	if v, ok := d.externalsCache[name]; ok {
		return v
	}
	var resolved reflect.Value
	if v, ok := findExternValue(d.interp, name); ok {
		resolved = v
	}
	symbol, described := d.externals[name]
	if !resolved.IsValid() && described {
		if symbol.Link {
			link := load.Linkname{PkgPath: symbol.Package, Name: symbol.Name}
			if recv, method, ok := strings.Cut(symbol.Name, "."); ok {
				link.Recv, link.Method = strings.TrimSuffix(strings.TrimPrefix(recv, "("), ")"), method
			}
			resolved, _ = findExternLinkFunc(d.interp, &link)
		} else if symbol.Receiver != 0 {
			rt := d.reflectType(symbol.Receiver)
			if rt != nil {
				if m, ok := reflectx.MethodByName(rt, symbol.Name); ok {
					resolved = m.Func
				}
			}
		} else if pkg, ok := d.interp.installed(symbol.Package); ok {
			resolved = pkg.Funcs[symbol.Name]
		}
	}
	if !resolved.IsValid() {
		if j := strings.LastIndexByte(name, '.'); j > 0 {
			if p, ok := d.interp.installed(name[:j]); ok {
				resolved = p.Funcs[name[j+1:]]
			}
		}
	}
	if resolved.IsValid() {
		if described {
			target := d.reflectType(symbol.Signature)
			if resolved.Type() != target {
				if resolved.Kind() != reflect.Func || !checkFuncCompatible(target, resolved.Type()) {
					d.err = fmt.Errorf("ixgo bytecode: incompatible external function %q", name)
					return reflect.Value{}
				}
				resolved = xtype.ConvertFuncValue(xtype.TypeOfType(target), resolved)
			}
		}
		d.externalsCache[name] = resolved
		return resolved
	}
	d.err = fmt.Errorf("ixgo bytecode: unresolved external function %q", name)
	return reflect.Value{}
}
func (d *bytecodeDecoder) directAdapter(name string) DirectCallAdapter {
	if a, ok := lookupDirectCallBinding(d.interp, name); ok {
		return a
	}
	d.err = fmt.Errorf("ixgo bytecode: unresolved direct adapter %q", name)
	return nil
}

// Stable releases share a cache within a major.minor series. Development and
// prerelease toolchains retain exact matching because their internals can move.
func bytecodeGoVersionCompatible(file, current string) bool {
	if file == current {
		return true
	}
	stable := func(v string) bool {
		if !version.IsValid(v) {
			return false
		}
		for _, c := range strings.TrimPrefix(v, "go") {
			if (c < '0' || c > '9') && c != '.' {
				return false
			}
		}
		return true
	}
	return stable(file) && stable(current) && version.Lang(file) == version.Lang(current)
}

func bytecodeCompatibility(p *bc.Program) error {
	if p.Version != bc.Version || !bytecodeGoVersionCompatible(p.GoVersion, runtime.Version()) || p.GOOS != runtime.GOOS || p.GOARCH != runtime.GOARCH || p.Compiler != runtime.Compiler {
		return fmt.Errorf("ixgo bytecode: incompatible format or runtime (file %s/%s %s %s)", p.GOOS, p.GOARCH, p.Compiler, p.GoVersion)
	}
	return nil
}

// Loaded programs retain their immutable description for faithful re-export.
// Execution state and initialized globals are deliberately excluded.
type bytecodeOrigin struct {
	loadedBytecode   *Bytecode
	loadedMethods    map[string]*function // shared with the bytecode method finder; immutable after linking
	exportMainPath   string
	exportPackages   []bc.Package
	exportMembers    []bytecodeExportMember
	exportCompiling  bool
	dispatchCompiled bool
	compiledMode     Mode
}

func (o *bytecodeOrigin) beginSourceBytecodeCompile() {
	o.loadedBytecode = nil
	o.loadedMethods = nil
	o.exportMainPath = ""
	o.exportPackages = nil
	o.exportMembers = nil
	o.dispatchCompiled = false
	o.compiledMode = 0
	o.exportCompiling = true
}

func (o *bytecodeOrigin) finishSourceBytecodeCompile(path string, dispatch bool, mode Mode) {
	o.exportMainPath = path
	o.dispatchCompiled = dispatch
	o.compiledMode = mode
	o.exportCompiling = false
}

func (o *bytecodeOrigin) hasLoadedBytecode() bool { return o.loadedBytecode != nil }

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

package typesrecord

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/goplus/ixgo/internal/typesutil"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/types/typeutil"
)

var (
	tyEmptyStruct    = reflect.TypeOf((*struct{})(nil)).Elem()
	tyEmptyPtr       = reflect.TypeOf((*struct{})(nil))
	tyEmptyMap       = reflect.TypeOf((*map[struct{}]struct{})(nil)).Elem()
	tyEmptySlice     = reflect.TypeOf((*[]struct{})(nil)).Elem()
	tyEmptyArray     = reflect.TypeOf((*[0]struct{})(nil)).Elem()
	tyEmptyChan      = reflect.TypeOf((*chan struct{})(nil)).Elem()
	tyEmptyFunc      = reflect.TypeOf((*func())(nil)).Elem()
	tyEmptyInterface = reflect.TypeFor[any]()
	tyErrorInterface = reflect.TypeFor[error]()
)

/*
	Array
	Chan
	Func
	Interface
	Map
	Ptr
	Slice
	String
	Struct
	UnsafePointer
*/

func emptyType(kind reflect.Kind) reflect.Type {
	switch kind {
	case reflect.Array:
		return tyEmptyArray
	case reflect.Chan:
		return tyEmptyChan
	case reflect.Func:
		return tyEmptyFunc
	case reflect.Interface:
		return tyEmptyInterface
	case reflect.Map:
		return tyEmptyMap
	case reflect.Ptr:
		return tyEmptyPtr
	case reflect.Slice:
		return tyEmptySlice
	case reflect.Struct:
		return tyEmptyStruct
	default:
		return xtypeTypes[kind]
	}
}

func toMockType(typ types.Type) reflect.Type {
	switch t := typ.(type) {
	case *types.Basic:
		kind := t.Kind()
		if kind > types.Invalid && kind < types.UntypedNil {
			return xtypeTypes[kind]
		}
		panic(fmt.Errorf("toMockType: invalid type %v", typ))
	case *types.Pointer:
		return tyEmptyPtr
	case *types.Slice:
		return tyEmptySlice
	case *types.Array:
		e := toMockType(t.Elem())
		return reflect.ArrayOf(int(t.Len()), e)
	case *types.Map:
		return tyEmptyMap
	case *types.Chan:
		return tyEmptyChan
	case *types.Struct:
		n := t.NumFields()
		fs := make([]reflect.StructField, n)
		for i := 0; i < n; i++ {
			ft := t.Field(i)
			fs[i].Name = "F" + strconv.Itoa(i)
			fs[i].Type = toMockType(ft.Type())
			fs[i].Anonymous = ft.Embedded()
		}
		return reflect.StructOf(fs)
	case *types.Named:
		return toMockType(typ.Underlying())
	case *types.Interface:
		return tyEmptyInterface
	case *types.Signature:
		in := t.Params().Len()
		out := t.Results().Len()
		if in+out == 0 {
			return tyEmptyFunc
		}
		ins := make([]reflect.Type, in)
		outs := make([]reflect.Type, out)
		variadic := t.Variadic()
		if variadic {
			for i := 0; i < in-1; i++ {
				ins[i] = tyEmptyStruct
			}
			ins[in-1] = tyEmptySlice
		} else {
			for i := 0; i < in; i++ {
				ins[i] = tyEmptyStruct
			}
		}
		for i := 0; i < out; i++ {
			outs[i] = tyEmptyStruct
		}
		return reflect.FuncOf(ins, outs, variadic)
	case *types.Alias:
		return toMockType(types.Unalias(t))
	default:
		panic(fmt.Errorf("toEmptyType: unreachable %T", typ))
	}
}

var xtypeTypes = [...]reflect.Type{
	types.Bool:           reflect.TypeOf(false),
	types.Int:            reflect.TypeOf(0),
	types.Int8:           reflect.TypeOf(int8(0)),
	types.Int16:          reflect.TypeOf(int16(0)),
	types.Int32:          reflect.TypeOf(int32(0)),
	types.Int64:          reflect.TypeOf(int64(0)),
	types.Uint:           reflect.TypeOf(uint(0)),
	types.Uint8:          reflect.TypeOf(uint8(0)),
	types.Uint16:         reflect.TypeOf(uint16(0)),
	types.Uint32:         reflect.TypeOf(uint32(0)),
	types.Uint64:         reflect.TypeOf(uint64(0)),
	types.Uintptr:        reflect.TypeOf(uintptr(0)),
	types.Float32:        reflect.TypeOf(float32(0)),
	types.Float64:        reflect.TypeOf(float64(0)),
	types.Complex64:      reflect.TypeOf(complex64(0)),
	types.Complex128:     reflect.TypeOf(complex128(0)),
	types.String:         reflect.TypeOf(""),
	types.UnsafePointer:  reflect.TypeOf(unsafe.Pointer(nil)),
	types.UntypedBool:    reflect.TypeOf(false),
	types.UntypedInt:     reflect.TypeOf(0),
	types.UntypedRune:    reflect.TypeOf('a'),
	types.UntypedFloat:   reflect.TypeOf(0.1),
	types.UntypedComplex: reflect.TypeOf(0 + 1i),
	types.UntypedString:  reflect.TypeOf(""),
}

// TypeLookup maps between Go types and registered host types.
type TypeLookup interface {
	LookupReflect(types.Type) (reflect.Type, bool)
	LookupTypes(reflect.Type) (types.Type, bool)
}

type FindMethod interface {
	FindMethod(mtyp reflect.Type, fn *types.Func) func([]reflect.Value) []reflect.Value
}

// TypesRecord converts go/types types to runtime types and records their identity.
type TypesRecord struct {
	Context       *reflectx.Context
	MethodSets    *typeutil.MethodSetCache
	Lookup        TypeLookup
	Finder        FindMethod
	rcache        map[reflect.Type]types.Type
	tcache        *typeutil.Map
	ncache        *typeutil.Map //nested cache
	fntargs       string        //reflect type arguments used to instantiate the current func
	nested        map[*types.Named]int
	nestedPos     map[token.Pos]int    // defining Pos -> nested index
	localWrappers map[mfnKey]*mfnValue // Interpreted promoted methods share wrappers and FuncIds within this interpreter.
	nstack        nestedStack
	ninst         int // nested instance counter
	CheckXGo      bool
}

type mfnKey struct {
	typ      reflect.Type
	name     string
	indexs   string
	pointer  bool
	indirect bool
	onePtr   bool
}

type mfnValue struct {
	fn func([]reflect.Value) []reflect.Value
	id int
}

// indexsToString encodes field indices, offsets and pointer steps, e.g. ".1@8*.5".
// Size is omitted so compatible trailing fields share method tables; onePtr
// in mfnKey separately distinguishes interface receiver representations.
func indexsToString(typ reflect.Type, index []int) string {
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	var sb strings.Builder
	last := len(index) - 1
	for i, v := range index {
		sb.WriteByte('.')
		sb.WriteString(strconv.Itoa(v))
		if i == last {
			break
		}
		for typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		f := typ.Field(v)
		sb.WriteByte('@')
		sb.WriteString(strconv.FormatUint(uint64(f.Offset), 10))
		typ = f.Type
		if typ.Kind() == reflect.Ptr {
			sb.WriteByte('*')
		}
	}
	return sb.String()
}

const maxMethodPathPrefixes = 8

type methodPathPrefix struct {
	index  []int
	prefix string
}

// A cache belongs to one setMethods call so field offsets are always for the
// same receiver type. Bound the cache to keep uncommon wide method sets cheap.
type methodPathPrefixes struct {
	typ     reflect.Type
	entries []methodPathPrefix
}

func (cache *methodPathPrefixes) encode(index []int) string {
	fields := index[:len(index)-1]
	for _, entry := range cache.entries {
		if slices.Equal(fields, entry.index) {
			return entry.prefix + strconv.Itoa(index[len(index)-1])
		}
	}
	encoded := indexsToString(cache.typ, index)
	if len(cache.entries) < maxMethodPathPrefixes {
		prefix := encoded[:strings.LastIndexByte(encoded, '.')+1]
		cache.entries = append(cache.entries, methodPathPrefix{
			index:  append([]int(nil), fields...),
			prefix: prefix,
		})
	}
	return encoded
}

func (r *TypesRecord) Release() {
	r.Lookup = nil
	r.rcache = nil
	r.tcache = nil
	r.ncache = nil
	r.Finder = nil
	r.nested = nil
	r.nestedPos = nil
}

// New creates a type record using the supplied reflection context and method-set cache.
func New(rctx *reflectx.Context, methodSets *typeutil.MethodSetCache, lookup TypeLookup, finder FindMethod, nested map[*types.Named]int, checkXGo bool) *TypesRecord {
	nestedPos := make(map[token.Pos]int, len(nested))
	for named, n := range nested {
		if named == nil || named.Obj() == nil {
			continue
		}
		// Each type spec has a distinct Pos; last write wins if they collide.
		nestedPos[named.Obj().Pos()] = n
	}
	return &TypesRecord{
		Context:    rctx,
		MethodSets: methodSets,
		Lookup:     lookup,
		Finder:     finder,
		rcache:     make(map[reflect.Type]types.Type),
		tcache:     &typeutil.Map{},
		nested:     nested,
		nestedPos:  nestedPos,
		CheckXGo:   checkXGo,
	}
}

func (r *TypesRecord) LookupLocalTypes(rt reflect.Type) (typ types.Type, ok bool) {
	typ, ok = r.rcache[rt]
	return
}

func (r *TypesRecord) LookupTypes(rt reflect.Type) (typ types.Type, ok bool) {
	typ, ok = r.Lookup.LookupTypes(rt)
	if !ok {
		typ, ok = r.rcache[rt]
	}
	return
}

func (r *TypesRecord) saveType(typ types.Type, rt reflect.Type, nested bool) {
	r.rcache[rt] = typ
	if nested {
		r.ncache.Set(typ, rt)
		return
	}
	r.tcache.Set(typ, rt)
	return
}

func (r *TypesRecord) ToType(typ types.Type) (reflect.Type, bool) {
	if rt, ok, nested := r.LookupCache(typ); ok {
		return rt, nested
	}
	var nested bool
	var rt reflect.Type
	switch t := typ.(type) {
	case *types.Basic:
		kind := t.Kind()
		if kind > types.Invalid && kind < types.UntypedNil {
			rt = xtypeTypes[kind]
		}
	case *types.Pointer:
		var elem reflect.Type
		elem, nested = r.ToType(t.Elem())
		rt = reflect.PtrTo(elem)
	case *types.Slice:
		var elem reflect.Type
		elem, nested = r.ToType(t.Elem())
		rt = reflect.SliceOf(elem)
	case *types.Array:
		var elem reflect.Type
		elem, nested = r.ToType(t.Elem())
		rt = reflect.ArrayOf(int(t.Len()), elem)
	case *types.Map:
		key, n1 := r.ToType(t.Key())
		elem, n2 := r.ToType(t.Elem())
		nested = n1 || n2
		rt = reflect.MapOf(key, elem)
	case *types.Chan:
		var elem reflect.Type
		elem, nested = r.ToType(t.Elem())
		rt = reflect.ChanOf(toReflectChanDir(t.Dir()), elem)
	case *types.Struct:
		rt, nested = r.toStructType(t, true)
	case *types.Named:
		rt, nested = r.toNamedType(t)
	case *types.Interface:
		rt, nested = r.toInterfaceType(t)
	case *types.Signature:
		in, n1 := r.ToTypeList(t.Params())
		out, n2 := r.ToTypeList(t.Results())
		nested = n1 || n2
		b := t.Variadic()
		if b && len(in) > 0 {
			last := in[len(in)-1]
			if last.Kind() == reflect.String {
				in[len(in)-1] = reflect.TypeOf([]byte{})
			}
		}
		rt = reflect.FuncOf(in, out, b)
	case *types.Tuple:
		_, nested = r.ToTypeList(t)
		rt = TupleType()
	case *types.Alias:
		return r.ToType(types.Unalias(t))
	default:
		panic(fmt.Errorf("ToType: not handled %T", typ))
	}
	r.saveType(typ, rt, nested)
	return rt, nested
}

type _tuple struct{}

// TupleType returns the runtime placeholder for a go/types tuple.
func TupleType() reflect.Type { return reflect.TypeFor[_tuple]() }

func (r *TypesRecord) toInterfaceType(t *types.Interface) (reflect.Type, bool) {
	n := t.NumMethods()
	if n == 0 {
		return tyEmptyInterface, false
	}
	var nested bool
	ms := make([]reflect.Method, n)
	for i := 0; i < n; i++ {
		fn := t.Method(i)
		mtyp, n := r.ToType(fn.Type())
		if n {
			nested = true
		}
		ms[i] = reflect.Method{
			Name: fn.Name(),
			Type: mtyp,
		}
		if pkg := fn.Pkg(); pkg != nil {
			ms[i].PkgPath = pkg.Path()
		}
	}
	rctxInterfaceOfMu.Lock()
	defer rctxInterfaceOfMu.Unlock()
	return r.Context.InterfaceOf(nil, ms), nested
}

func (r *TypesRecord) toNamedType(t *types.Named) (reflect.Type, bool) {
	if rt, ok := r.Lookup.LookupReflect(t); ok {
		return rt, false
	}
	ut := t.Underlying()
	pkgpath, name, typeargs, nested := r.extractNamed(t, false)
	if pkgpath == "" {
		if name == "error" {
			return tyErrorInterface, false
		}
		return r.ToType(ut)
	}
	etyp := toMockType(ut)
	typ := reflectx.NamedTypeOf(pkgpath, name, etyp)
	var hasMethod bool
	var methods []*types.Selection
	if _, ok := ut.(*types.Interface); !ok {
		var pcount, mcount int
		methods, pcount, mcount = ExtractMethodSet(r, t)
		if hasMethod = pcount > 0; hasMethod {
			typ = r.Context.NewMethodSet(typ, mcount, pcount)
		}
	}
	r.saveType(t, typ, nested)
	var utype reflect.Type
	if st, ok := ut.(*types.Struct); ok {
		utype, _ = r.toStructType(st, false)
	} else {
		utype, _ = r.ToType(ut)
	}
	reflectx.SetUnderlying(typ, utype)
	if typeargs {
		pkgpath, name, _, _ = r.extractNamed(t, true)
		reflectx.SetTypeName(typ, pkgpath, name)
	}
	if hasMethod {
		r.setMethods(typ, methods)
	}
	return typ, nested
}

// ExtractMethodSet builds the combined method list for T. For each method in
// the pointer-receiver set, it prefers the value-receiver selection when one
// exists at an equal or shallower embedding depth (shorter Index), since that
// selection is the canonical one for non-pointer dispatch.
// Methods are matched by Object.Id so unexported methods from different
// packages remain distinct (Go issue24693 / ixgo#515).
func ExtractMethodSet(r *TypesRecord, T types.Type) (methods []*types.Selection, pcount int, mcount int) {
	pmset := r.MethodSets.MethodSet(types.NewPointer(T))
	pcount = pmset.Len()
	if pcount == 0 {
		return
	}
	mset := r.MethodSets.MethodSet(T)
	mcount = mset.Len()
	if !typesutil.SupportsGenericMethods {
		methods = make([]*types.Selection, pcount)
		if mcount == 0 {
			for i := 0; i < pcount; i++ {
				methods[i] = pmset.At(i)
			}
		} else {
			mcache := make(map[string]*types.Selection, mcount)
			for i := 0; i < mcount; i++ {
				meth := mset.At(i)
				mcache[meth.Obj().Id()] = meth
			}
			for i := 0; i < pcount; i++ {
				meth := pmset.At(i)
				// Prefer the value-receiver selection (m) only when its embedding depth
				// is no greater than the pointer-receiver entry (meth). A deeper m would
				// mean meth is the more direct promotion and should not be replaced.
				if m, ok := mcache[meth.Obj().Id()]; ok && len(meth.Index()) >= len(m.Index()) {
					meth = m
				}
				methods[i] = meth
			}
		}
	} else {
		methods = make([]*types.Selection, pcount)
		if mcount == 0 {
			for i, index, n := 0, 0, pcount; i < n; i++ {
				meth := pmset.At(i)
				if IsGenericMethod(meth) {
					pcount--
					continue
				}
				methods[index] = meth
				index++
			}
			methods = methods[:pcount]
		} else {
			mcache := make(map[string]*types.Selection, mcount)
			for i, n := 0, mcount; i < n; i++ {
				meth := mset.At(i)
				if IsGenericMethod(meth) {
					mcount--
					continue
				}
				mcache[meth.Obj().Id()] = meth
			}
			for i, index, n := 0, 0, pcount; i < n; i++ {
				meth := pmset.At(i)
				if IsGenericMethod(meth) {
					pcount--
					continue
				}
				// Prefer the value-receiver selection (m) only when its embedding depth
				// is no greater than the pointer-receiver entry (meth). A deeper m would
				// mean meth is the more direct promotion and should not be replaced.
				if m, ok := mcache[meth.Obj().Id()]; ok && len(meth.Index()) >= len(m.Index()) {
					meth = m
				}
				methods[index] = meth
				index++
			}
			methods = methods[:pcount]
		}
	}
	return
}

func (r *TypesRecord) toStructType(t *types.Struct, mset bool) (reflect.Type, bool) {
	n := t.NumFields()
	if n == 0 {
		return tyEmptyStruct, false
	}
	var nested bool
	flds := make([]reflect.StructField, n)
	for i := 0; i < n; i++ {
		f := t.Field(i)
		typ, n := r.ToType(f.Type())
		if n {
			nested = true
		}
		flds[i] = r.toStructField(f, typ, t.Tag(i))
	}
	typ := r.toStruct(flds)
	if mset {
		methods, pcount, mcount := ExtractMethodSet(r, t)
		if pcount > 0 {
			typ = r.Context.NewMethodSet(typ, mcount, pcount)
			r.setMethods(typ, methods)
		}
	}
	return typ, nested
}

func (r *TypesRecord) toStruct(flds []reflect.StructField) reflect.Type {
	rctxStructOfMu.Lock()
	defer rctxStructOfMu.Unlock()
	return r.Context.StructOf(flds)
}

func (r *TypesRecord) toStructField(v *types.Var, typ reflect.Type, tag string) reflect.StructField {
	name := v.Name()
	fld := reflect.StructField{
		Name:      name,
		Type:      typ,
		Tag:       reflect.StructTag(tag),
		Anonymous: v.Anonymous(),
	}
	if !token.IsExported(name) {
		if pkg := v.Pkg(); pkg != nil {
			fld.PkgPath = pkg.Path()
		} else {
			// fix golang.org/x/tools@v0.29 or higher invalid prog.RuntimeTypes struct{in string; out string}
			fld.PkgPath = "_"
		}
	}
	return fld
}

func (r *TypesRecord) ToTypeList(tuple *types.Tuple) ([]reflect.Type, bool) {
	n := tuple.Len()
	if n == 0 {
		return nil, false
	}
	var nested bool
	var ne bool
	list := make([]reflect.Type, n)
	for i := 0; i < n; i++ {
		list[i], ne = r.ToType(tuple.At(i).Type())
		if ne {
			nested = true
		}
	}
	return list, nested
}

func isPointer(typ types.Type) bool {
	_, ok := typ.Underlying().(*types.Pointer)
	return ok
}

func embedFunc(typ reflect.Type, name string, idx []int, pointer bool, indirect bool, variadic bool) func([]reflect.Value) []reflect.Value {
	switch kind := typ.Kind(); kind {
	case reflect.Interface:
		if variadic {
			return func(args []reflect.Value) []reflect.Value {
				v := reflectx.FieldByIndexX(args[0], idx[:len(idx)-1])
				return v.MethodByName(name).CallSlice(args[1:])
			}
		}
		return func(args []reflect.Value) []reflect.Value {
			v := reflectx.FieldByIndexX(args[0], idx[:len(idx)-1])
			return v.MethodByName(name).Call(args[1:])
		}
	case reflect.Ptr:
		if pointer {
			m, _ := reflectx.MethodByName(typ, name)
			if variadic {
				return func(args []reflect.Value) []reflect.Value {
					args[0] = reflectx.FieldByIndexX(args[0].Elem(), idx[:len(idx)-1]).Addr()
					return m.Func.CallSlice(args)
				}
			}
			return func(args []reflect.Value) []reflect.Value {
				args[0] = reflectx.FieldByIndexX(args[0].Elem(), idx[:len(idx)-1]).Addr()
				return m.Func.Call(args)
			}
		}
		fallthrough
	default:
		if indirect && kind != reflect.Ptr {
			typ = reflect.PointerTo(typ)
		}
		m, _ := reflectx.MethodByName(typ, name)
		if variadic {
			return func(args []reflect.Value) []reflect.Value {
				args[0] = reflectx.FieldByIndexX(args[0], idx[:len(idx)-1])
				return m.Func.CallSlice(args)
			}
		}
		return func(args []reflect.Value) []reflect.Value {
			args[0] = reflectx.FieldByIndexX(args[0], idx[:len(idx)-1])
			return m.Func.Call(args)
		}
	}
}

// mfnMap and mfnId are process-global for native receiver types: they cache
// embed-func closures and FuncIds across all Context instances. Entries are
// never evicted. Closures stored here must not capture per-Context state.
// Interpreted receiver types use TypesRecord.localWrappers instead; their IDs
// are registered only in that interpreter's reflectx Context.
var (
	mfnId  int64
	mfnMap sync.Map
)

var (
	rctxMethodMu      sync.Mutex // reflectx set method mutex
	rctxInterfaceOfMu sync.Mutex // reflectx interfaceof mutex
	rctxStructOfMu    sync.Mutex // reflectx structof mutex
)

func (r *TypesRecord) isNativeMethodReceiver(declared types.Type, receiver reflect.Type) bool {
	declared = types.Unalias(declared)
	if ptr, ok := declared.(*types.Pointer); ok {
		declared = types.Unalias(ptr.Elem())
		receiver = receiver.Elem()
	}
	if receiver == tyErrorInterface {
		// error has no package path, so it cannot match a loader reflect type.
		return true
	}
	// Consult the host mapping to exclude interpreter-created types.
	native, ok := r.Lookup.LookupReflect(declared)
	return ok && native == receiver
}

func (r *TypesRecord) setMethods(typ reflect.Type, methods []*types.Selection) {
	pathPrefixes := methodPathPrefixes{typ: typ}
	numMethods := len(methods)
	ms := make([]reflectx.Method, numMethods)
	var binds []reflectx.MethodBind
	// Only the struct case of reflectx.setupMethodTables applies to promoted
	// methods: a struct containing just one pointer needs a distinct wrapper.
	onePtr := typ.Kind() == reflect.Struct && typ.NumField() == 1 && typ.Field(0).Type.Kind() == reflect.Ptr
	for i := 0; i < numMethods; i++ {
		fn := methods[i].Obj().(*types.Func)
		// Previously:
		// sig := methods[i].Type().(*types.Signature)
		// pointer := isPointer(sig.Recv().Type())
		// ToType uses only parameters, results, and variadic status. Reuse the
		// declaration signature to avoid copying the signature and receiver;
		// Selection.Recv preserves the selected receiver's pointer semantics.
		sig := fn.Type().(*types.Signature)
		pointer := isPointer(methods[i].Recv())
		mtyp, _ := r.ToType(sig)
		var mfn func(args []reflect.Value) []reflect.Value
		idx := methods[i].Index()
		var mid int
		local := false
		if r.CheckXGo && IsXGoOverloadFunc(sig) {
			mid = -1
		} else if len(idx) > 1 {
			indirect := methods[i].Indirect()
			rtyp := sig.Recv().Type()
			rt, _ := r.ToType(rtyp)
			key := mfnKey{
				typ:      rt,
				name:     fn.Name(),
				indexs:   pathPrefixes.encode(idx),
				pointer:  pointer,
				indirect: indirect,
				onePtr:   onePtr,
			}
			if r.isNativeMethodReceiver(rtyp, rt) {
				if reflectx.SupportMethodBind && rt.Kind() != reflect.Interface {
					if binds == nil {
						binds = make([]reflectx.MethodBind, numMethods)
					}
					// The last selection index identifies the method, not a field.
					binds[i] = reflectx.MethodBind{Receiver: rt, Index: idx[:len(idx)-1], Indirect: indirect}
				}
				actual, ok := mfnMap.Load(key)
				if !ok {
					v := &mfnValue{
						fn: embedFunc(rt, fn.Name(), idx, pointer, indirect, mtyp.IsVariadic()),
						id: int(atomic.AddInt64(&mfnId, 1)),
					}
					actual, _ = mfnMap.LoadOrStore(key, v)
				}
				v := actual.(*mfnValue)
				mfn = v.fn
				mid = v.id
			} else {
				// Interpreted wrappers belong to this interpreter and use its local cache.
				if r.localWrappers == nil {
					r.localWrappers = make(map[mfnKey]*mfnValue)
				}
				v := r.localWrappers[key]
				if v == nil {
					v = &mfnValue{
						fn: embedFunc(rt, fn.Name(), idx, pointer, indirect, mtyp.IsVariadic()),
						id: int(atomic.AddInt64(&mfnId, 1)),
					}
					r.localWrappers[key] = v
				}
				mfn, mid, local = v.fn, v.id, true
			}
		} else {
			mfn = r.Finder.FindMethod(mtyp, fn)
		}
		var pkgpath string
		if pkg := fn.Pkg(); pkg != nil {
			pkgpath = pkg.Path()
		}
		ms[i] = reflectx.MakeMethod(fn.Name(), pkgpath, pointer, mtyp, mfn)
		ms[i].FuncId = mid
		ms[i].Local = local
	}
	rctxMethodMu.Lock()
	var err error
	if reflectx.SupportMethodBind && binds != nil {
		err = r.Context.SetRawMethodsEx(typ, ms, binds)
	} else {
		err = r.Context.SetRawMethods(typ, ms)
	}
	rctxMethodMu.Unlock()
	if err != nil {
		log.Fatalf("SetRawMethods %v err, %v\n", typ, err)
	}
}

func toReflectChanDir(d types.ChanDir) reflect.ChanDir {
	switch d {
	case types.SendRecv:
		return reflect.BothDir
	case types.SendOnly:
		return reflect.SendDir
	case types.RecvOnly:
		return reflect.RecvDir
	}
	return 0
}

const (
	overloadArgs = "__xgo_overload_args__"
)

func IsXGoOverloadFunc(sig *types.Signature) bool {
	if sig.Params().Len() == 1 {
		if param := sig.Params().At(0); param.Name() == overloadArgs {
			if typ, ok := param.Type().(*types.Interface); ok && typ.NumExplicitMethods() == 1 {
				if sig, ok := typ.ExplicitMethod(0).Type().(*types.Signature); ok {
					if recv := sig.Recv(); recv != nil {
						return true
					}
				}
			}
		}
	}
	return false
}

// BindType records a runtime type resolved by the bytecode linker.
func (r *TypesRecord) BindType(typ types.Type, rt reflect.Type) { r.saveType(typ, rt, false) }

// ResetContext resets the reflection context under the method installation lock.
func (r *TypesRecord) ResetContext() {
	rctxMethodMu.Lock()
	r.Context.Reset()
	rctxMethodMu.Unlock()
}

// IcallAlloc reports the slots owned by the record's reflection context.
func (r *TypesRecord) IcallAlloc() int {
	rctxMethodMu.Lock()
	defer rctxMethodMu.Unlock()
	return r.Context.IcallAlloc()
}

// SetMethodChecker configures interface slot allocation before binding types.
func (r *TypesRecord) SetMethodChecker(check func(reflect.Type, reflectx.Method) bool) {
	if check != nil {
		r.Context.SetHasImethod(func(t reflect.Type, m reflectx.Method) bool { return m.FuncId != -1 && check(t, m) })
	}
}

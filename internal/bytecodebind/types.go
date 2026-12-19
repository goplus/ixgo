package bytecodebind

import (
	"fmt"
	"go/types"
	"reflect"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/typesrecord"
	"github.com/goplus/reflectx"
	"golang.org/x/tools/go/types/typeutil"
)

type runtimeType = func(bc.TypeID) (reflect.Type, error)

type hostTypes struct {
	resolve     func(types.Type) (reflect.Type, bool)
	resolveHost func(string) (reflect.Value, bool)
	methods     methodIndex
}

func (h hostTypes) LookupReflect(t types.Type) (reflect.Type, bool) {
	if h.resolve != nil {
		return h.resolve(t)
	}
	return nil, false
}

func (hostTypes) LookupTypes(reflect.Type) (types.Type, bool) { return nil, false }

func (h hostTypes) FindMethod(mt reflect.Type, fn *types.Func) func([]reflect.Value) []reflect.Value {
	if recv := fn.Signature().Recv(); recv != nil {
		if body := h.methods.lookup(recv.Type(), fn.Name()); body != nil {
			return func(args []reflect.Value) []reflect.Value { return body.CallReflect(mt, args, nil) }
		}
		if t, ok := h.LookupReflect(recv.Type()); ok {
			if m, ok := reflectx.MethodByName(t, fn.Name()); ok {
				return reflectCall(m.Func)
			}
		}
	}
	if v, err := resolveHost(Options{ResolveHost: h.resolveHost}, fn.FullName()); err == nil {
		return reflectCall(v)
	}
	panic(fmt.Errorf("unlinked method %s", fn.FullName()))
}

func reflectCall(v reflect.Value) func([]reflect.Value) []reflect.Value {
	if v.Type().IsVariadic() {
		return v.CallSlice
	}
	return v.Call
}

func runtimeTypes(dec *bc.TypeDecoder, host hostTypes) (runtimeType, *typesrecord.TypesRecord) {
	record := typesrecord.New(reflectx.NewContext(), new(typeutil.MethodSetCache), host, host, nil, false)
	cache := make(map[bc.TypeID]reflect.Type)
	return func(id bc.TypeID) (rt reflect.Type, err error) {
		if rt = cache[id]; rt != nil {
			return rt, nil
		}

		t, err := dec.Type(id)
		if err != nil {
			return nil, err
		}
		defer func() {
			if cause := recover(); cause != nil {
				rt, err = nil, fmt.Errorf("runtime type %v: %v", t, cause)
			}
		}()
		rt, _ = record.ToType(t)
		if rt == nil {
			return nil, fmt.Errorf("unsupported runtime type %v", t)
		}
		cache[id] = rt
		return rt, nil
	}, record
}

func scalarBase(kind reflect.Kind) reflect.Type {
	var basics = [...]types.BasicKind{
		reflect.Bool: types.Bool,
		reflect.Int:  types.Int, reflect.Int8: types.Int8, reflect.Int16: types.Int16,
		reflect.Int32: types.Int32, reflect.Int64: types.Int64, reflect.Uint: types.Uint,
		reflect.Uint8: types.Uint8, reflect.Uint16: types.Uint16, reflect.Uint32: types.Uint32,
		reflect.Uint64: types.Uint64, reflect.Uintptr: types.Uintptr,
		reflect.Float32: types.Float32, reflect.Float64: types.Float64,
		reflect.Complex64: types.Complex64, reflect.Complex128: types.Complex128,
	}
	if int(kind) < len(basics) && basics[kind] != types.Invalid {
		return numericType(types.Typ[basics[kind]])
	}
	return nil
}

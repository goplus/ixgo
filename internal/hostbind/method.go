package hostbind

import (
	"go/types"
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/reflectx"
)

func LookupMethod(typ reflect.Type, name string, lookup func(reflect.Type, string) (reflect.Value, bool), sourceType func(reflect.Type) (types.Type, bool)) (reflect.Value, bool) {
	if ext, ok := lookup(typ, name); ok {
		return ext, true
	}
	// Use the Go method set to identify the selected field path, including
	// shadowing and ambiguity. The type record is read-only during execution.
	base := typ
	if typ.Kind() == reflect.Pointer {
		base = typ.Elem()
	}
	if base.Kind() != reflect.Struct || base.NumField() == 0 {
		return reflect.Value{}, false
	}
	gt, ok := sourceType(base)
	if !ok {
		return reflect.Value{}, false
	}
	if typ != base {
		gt = types.NewPointer(gt)
	}
	sel := types.NewMethodSet(gt).Lookup(nil, name)
	if sel == nil || len(sel.Index()) < 2 {
		return reflect.Value{}, false
	}
	path := sel.Index()[:len(sel.Index())-1]
	field := base.FieldByIndex(path).Type
	// A pointer receiver promoted through an embedded value needs its address.
	_, ptrRecv := types.Unalias(sel.Obj().Type().(*types.Signature).Recv().Type()).(*types.Pointer)
	address := ptrRecv && field.Kind() != reflect.Pointer
	if address {
		field = reflect.PointerTo(field)
	}
	ext, ok := lookup(field, name)
	if !ok {
		return reflect.Value{}, false
	}
	return interp.AdaptExternalMethodReceiver(ext, typ, func(v reflect.Value) reflect.Value {
		for _, index := range path {
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					panic(interp.RuntimeError("invalid memory address or nil pointer dereference"))
				}
				v = v.Elem()
			}
			v = reflectx.FieldX(v, index)
		}
		if address {
			v = v.Addr()
		}
		return v
	}), true
}

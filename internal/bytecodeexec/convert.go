package bytecodeexec

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/visualfc/xtype"
)

func isIntKind(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Uintptr
}

func isSignedIntKind(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Int64
}

func isFloatKind(k reflect.Kind) bool {
	return k == reflect.Float32 || k == reflect.Float64
}

func isComplexKind(k reflect.Kind) bool {
	return k == reflect.Complex64 || k == reflect.Complex128
}

func readIntValue(k reflect.Kind, x interp.Value) int64 {
	switch k {
	case reflect.Int:
		return int64(xtype.Int(x))
	case reflect.Int8:
		return int64(xtype.Int8(x))
	case reflect.Int16:
		return int64(xtype.Int16(x))
	case reflect.Int32:
		return int64(xtype.Int32(x))
	default:
		return xtype.Int64(x)
	}
}

func readUintValue(k reflect.Kind, x interp.Value) uint64 {
	switch k {
	case reflect.Uint:
		return uint64(xtype.Uint(x))
	case reflect.Uint8:
		return uint64(xtype.Uint8(x))
	case reflect.Uint16:
		return uint64(xtype.Uint16(x))
	case reflect.Uint32:
		return uint64(xtype.Uint32(x))
	case reflect.Uintptr:
		return uint64(xtype.Uintptr(x))
	default:
		return xtype.Uint64(x)
	}
}

func readFloatValue(k reflect.Kind, x interp.Value) float64 {
	if k == reflect.Float32 {
		return float64(xtype.Float32(x))
	}
	return xtype.Float64(x)
}

func readComplexValue(k reflect.Kind, x interp.Value) complex128 {
	if k == reflect.Complex64 {
		return complex128(xtype.Complex64(x))
	}
	return xtype.Complex128(x)
}

func boxBool(t reflect.Type, v bool) interp.Value {
	if t.PkgPath() == "" {
		return v
	}
	return xtype.MakeBool(xtype.TypeOfType(t), v)
}

func boxInt(t reflect.Type, v int64) interp.Value {
	switch t.Kind() {
	case reflect.Int:
		x := int(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeInt(xtype.TypeOfType(t), x)
	case reflect.Int8:
		x := int8(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeInt8(xtype.TypeOfType(t), x)
	case reflect.Int16:
		x := int16(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeInt16(xtype.TypeOfType(t), x)
	case reflect.Int32:
		x := int32(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeInt32(xtype.TypeOfType(t), x)
	default:
		x := v
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeInt64(xtype.TypeOfType(t), x)
	}
}

func boxUint(t reflect.Type, v uint64) interp.Value {
	switch t.Kind() {
	case reflect.Uint:
		x := uint(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUint(xtype.TypeOfType(t), x)
	case reflect.Uint8:
		x := uint8(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUint8(xtype.TypeOfType(t), x)
	case reflect.Uint16:
		x := uint16(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUint16(xtype.TypeOfType(t), x)
	case reflect.Uint32:
		x := uint32(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUint32(xtype.TypeOfType(t), x)
	case reflect.Uintptr:
		x := uintptr(v)
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUintptr(xtype.TypeOfType(t), x)
	default:
		x := v
		if t.PkgPath() == "" {
			return x
		}
		return xtype.MakeUint64(xtype.TypeOfType(t), x)
	}
}

func boxFloat32(t reflect.Type, v float32) interp.Value {
	if t.PkgPath() == "" {
		return v
	}
	return xtype.MakeFloat32(xtype.TypeOfType(t), v)
}

func boxFloat64(t reflect.Type, v float64) interp.Value {
	if t.PkgPath() == "" {
		return v
	}
	return xtype.MakeFloat64(xtype.TypeOfType(t), v)
}

func boxComplex64(t reflect.Type, v complex64) interp.Value {
	if t.PkgPath() == "" {
		return v
	}
	return xtype.MakeComplex64(xtype.TypeOfType(t), v)
}

func boxComplex128(t reflect.Type, v complex128) interp.Value {
	if t.PkgPath() == "" {
		return v
	}
	return xtype.MakeComplex128(xtype.TypeOfType(t), v)
}

// floatToIntValue converts a float to an integer using the host Go
// conversion semantics for the target type.
func floatToIntValue(x float64, target reflect.Type) interp.Value {
	switch target.Kind() {
	case reflect.Int:
		return boxInt(target, int64(int(x)))
	case reflect.Int8:
		return boxInt(target, int64(int8(x)))
	case reflect.Int16:
		return boxInt(target, int64(int16(x)))
	case reflect.Int32:
		return boxInt(target, int64(int32(x)))
	case reflect.Int64:
		return boxInt(target, int64(x))
	case reflect.Uint:
		return boxUint(target, uint64(uint(x)))
	case reflect.Uint8:
		return boxUint(target, uint64(uint8(x)))
	case reflect.Uint16:
		return boxUint(target, uint64(uint16(x)))
	case reflect.Uint32:
		return boxUint(target, uint64(uint32(x)))
	case reflect.Uint64:
		return boxUint(target, uint64(x))
	case reflect.Uintptr:
		return boxUint(target, uint64(uintptr(x)))
	}
	panic("bytecodeexec: unsupported float-to-int target")
}

func convertNumber(src, target reflect.Type, x interp.Value) (interp.Value, bool) {
	sk, tk := src.Kind(), target.Kind()
	switch {
	case sk == reflect.Bool && tk == reflect.Bool:
		return boxBool(target, xtype.Bool(x)), true
	case isIntKind(sk):
		if isSignedIntKind(sk) {
			v := readIntValue(sk, x)
			switch {
			case isSignedIntKind(tk):
				return boxInt(target, v), true
			case isIntKind(tk):
				return boxUint(target, uint64(v)), true
			case tk == reflect.Float32:
				return boxFloat32(target, float32(v)), true
			case tk == reflect.Float64:
				return boxFloat64(target, float64(v)), true
			}
		} else {
			v := readUintValue(sk, x)
			switch {
			case isSignedIntKind(tk):
				return boxInt(target, int64(v)), true
			case isIntKind(tk):
				return boxUint(target, v), true
			case tk == reflect.Float32:
				return boxFloat32(target, float32(v)), true
			case tk == reflect.Float64:
				return boxFloat64(target, float64(v)), true
			}
		}
	case isFloatKind(sk):
		v := readFloatValue(sk, x)
		switch {
		case isIntKind(tk):
			return floatToIntValue(v, target), true
		case tk == reflect.Float32:
			return boxFloat32(target, float32(v)), true
		case tk == reflect.Float64:
			return boxFloat64(target, v), true
		}
	case isComplexKind(sk):
		v := readComplexValue(sk, x)
		switch tk {
		case reflect.Complex64:
			return boxComplex64(target, complex64(v)), true
		case reflect.Complex128:
			return boxComplex128(target, v), true
		}
	}
	return nil, false
}

// BindConvert prebinds a concrete type conversion for OpChangeType and
// OpConvert. It returns nil for conversions that need the generic reflect
// path, including interfaces, strings, string/slice conversions, unsafe
// pointer/uintptr conversions, and direct-interface struct/array values.
// Same-kind pointer/chan/map/slice and func conversions are bound, as are
// supported numeric conversions.
func BindConvert(src, target reflect.Type) func(interp.Value) interp.Value {
	if src == nil || target == nil || src == target {
		return nil
	}
	if src.Kind() == reflect.Interface || target.Kind() == reflect.Interface {
		return nil
	}
	if StringSliceConversion(src, target) || PointerConversion(src.Kind(), target.Kind()) {
		return nil
	}
	if !src.ConvertibleTo(target) {
		return nil
	}
	sk, tk := src.Kind(), target.Kind()
	switch tk {
	case reflect.Pointer, reflect.Chan, reflect.Map, reflect.Slice, reflect.UnsafePointer:
		if sk != tk {
			return nil
		}
		xt := xtype.TypeOfType(target)
		return func(x interp.Value) interp.Value {
			if x == nil {
				return reflect.Zero(target).Interface()
			}
			return xtype.ConvertPtr(xt, x)
		}
	case reflect.Func:
		if sk != reflect.Func {
			return nil
		}
		xt := xtype.TypeOfType(target)
		return func(x interp.Value) interp.Value {
			if x == nil {
				return reflect.Zero(target).Interface()
			}
			return xtype.ConvertFunc(xt, x)
		}
	case reflect.Struct, reflect.Array:
		if sk != tk || IsDirectIface(src) || IsDirectIface(target) {
			return nil
		}
		xt := xtype.TypeOfType(target)
		return func(x interp.Value) interp.Value {
			if x == nil {
				return reflect.Zero(target).Interface()
			}
			return xtype.ConvertDirect(xt, x)
		}
	case reflect.String:
		// reflect reuses the source string header without allocating.
		return nil
	}
	if !convertibleNumber(src, target) {
		return nil
	}
	return func(x interp.Value) interp.Value {
		if x == nil {
			return reflect.Zero(target).Interface()
		}
		if v, ok := convertNumber(src, target, x); ok {
			return v
		}
		panic(fmt.Sprintf("bytecodeexec: unsupported numeric conversion %v -> %v", src, target))
	}
}

func convertibleNumber(src, target reflect.Type) bool {
	sk, tk := src.Kind(), target.Kind()
	if sk == reflect.Bool || tk == reflect.Bool {
		return sk == reflect.Bool && tk == reflect.Bool
	}
	if isIntKind(sk) {
		return isIntKind(tk) || isFloatKind(tk)
	}
	if isFloatKind(sk) {
		return isIntKind(tk) || isFloatKind(tk)
	}
	if isComplexKind(sk) {
		return isComplexKind(tk)
	}
	return false
}

func derefScalar(p unsafe.Pointer, t reflect.Type) interp.Value {
	switch t.Kind() {
	case reflect.Bool:
		return boxBool(t, *(*bool)(p))
	case reflect.Int:
		return boxInt(t, int64(*(*int)(p)))
	case reflect.Int8:
		return boxInt(t, int64(*(*int8)(p)))
	case reflect.Int16:
		return boxInt(t, int64(*(*int16)(p)))
	case reflect.Int32:
		return boxInt(t, int64(*(*int32)(p)))
	case reflect.Int64:
		return boxInt(t, *(*int64)(p))
	case reflect.Uint:
		return boxUint(t, uint64(*(*uint)(p)))
	case reflect.Uint8:
		return boxUint(t, uint64(*(*uint8)(p)))
	case reflect.Uint16:
		return boxUint(t, uint64(*(*uint16)(p)))
	case reflect.Uint32:
		return boxUint(t, uint64(*(*uint32)(p)))
	case reflect.Uint64:
		return boxUint(t, *(*uint64)(p))
	case reflect.Uintptr:
		return boxUint(t, uint64(*(*uintptr)(p)))
	case reflect.Float32:
		return boxFloat32(t, *(*float32)(p))
	case reflect.Float64:
		return boxFloat64(t, *(*float64)(p))
	case reflect.Complex64:
		return boxComplex64(t, *(*complex64)(p))
	case reflect.Complex128:
		return boxComplex128(t, *(*complex128)(p))
	}
	return nil
}

// BindReflectBox builds a fast boxing function for values read from a reflect
// iterator. Predeclared scalar kinds use Go conversions so small integers can
// reuse the runtime's static boxes; named scalar kinds use xtype.Make*.
func BindReflectBox(t reflect.Type) func(reflect.Value) interp.Value {
	if t == nil {
		return func(v reflect.Value) interp.Value { return v.Interface() }
	}
	named := t.PkgPath() != ""
	xt := xtype.TypeOfType(t)
	switch t.Kind() {
	case reflect.Bool:
		if !named {
			return func(v reflect.Value) interp.Value { return v.Bool() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeBool(xt, v.Bool()) }
	case reflect.Int:
		if !named {
			return func(v reflect.Value) interp.Value { return int(v.Int()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeInt(xt, int(v.Int())) }
	case reflect.Int8:
		if !named {
			return func(v reflect.Value) interp.Value { return int8(v.Int()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeInt8(xt, int8(v.Int())) }
	case reflect.Int16:
		if !named {
			return func(v reflect.Value) interp.Value { return int16(v.Int()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeInt16(xt, int16(v.Int())) }
	case reflect.Int32:
		if !named {
			return func(v reflect.Value) interp.Value { return int32(v.Int()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeInt32(xt, int32(v.Int())) }
	case reflect.Int64:
		if !named {
			return func(v reflect.Value) interp.Value { return v.Int() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeInt64(xt, v.Int()) }
	case reflect.Uint:
		if !named {
			return func(v reflect.Value) interp.Value { return uint(v.Uint()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUint(xt, uint(v.Uint())) }
	case reflect.Uint8:
		if !named {
			return func(v reflect.Value) interp.Value { return uint8(v.Uint()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUint8(xt, uint8(v.Uint())) }
	case reflect.Uint16:
		if !named {
			return func(v reflect.Value) interp.Value { return uint16(v.Uint()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUint16(xt, uint16(v.Uint())) }
	case reflect.Uint32:
		if !named {
			return func(v reflect.Value) interp.Value { return uint32(v.Uint()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUint32(xt, uint32(v.Uint())) }
	case reflect.Uint64:
		if !named {
			return func(v reflect.Value) interp.Value { return v.Uint() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUint64(xt, v.Uint()) }
	case reflect.Uintptr:
		if !named {
			return func(v reflect.Value) interp.Value { return uintptr(v.Uint()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeUintptr(xt, uintptr(v.Uint())) }
	case reflect.Float32:
		if !named {
			return func(v reflect.Value) interp.Value { return float32(v.Float()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeFloat32(xt, float32(v.Float())) }
	case reflect.Float64:
		if !named {
			return func(v reflect.Value) interp.Value { return v.Float() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeFloat64(xt, v.Float()) }
	case reflect.Complex64:
		if !named {
			return func(v reflect.Value) interp.Value { return complex64(v.Complex()) }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeComplex64(xt, complex64(v.Complex())) }
	case reflect.Complex128:
		if !named {
			return func(v reflect.Value) interp.Value { return v.Complex() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeComplex128(xt, v.Complex()) }
	case reflect.String:
		if !named {
			return func(v reflect.Value) interp.Value { return v.String() }
		}
		return func(v reflect.Value) interp.Value { return xtype.MakeString(xt, v.String()) }
	}
	return func(v reflect.Value) interp.Value { return v.Interface() }
}

package bytecodeexec

import (
	"fmt"
	"go/token"
	"math"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/reflectx"
	"github.com/visualfc/xtype"
)

// DebugRef is a cached source event with an optional observed variable value.
type DebugRef = interp.DebugRef

type DebugInstruction struct {
	Tracker  *interp.ExecutionTracker
	Hook     func(DebugRef)
	Position token.Position
	Event    DebugRef
	Operand  obj.Register
}

func (d *Instruction) runObject(fr *interp.Frame) {
	s := fr.Stack
	switch d.Op {
	case obj.OpAlloc:
		v := reflect.New(d.Type.Elem())
		if v.Type() != d.Type {
			v = v.Convert(d.Type)
		}
		s[d.Result] = v.Interface()
	case obj.OpMakeClosure:
		env := make([]interp.Value, len(d.Args))
		for i, r := range d.Args {
			env[i] = s[r]
		}
		s[d.Result] = d.Body.MakeFunction(d.Type, env).Interface()
	case obj.OpDebugRef:
		if p := d.Debug; p != nil {
			if p.Tracker != nil {
				p.Tracker.SetCurrentPosition(p.Position)
			}
			if p.Hook != nil {
				event := p.Event
				if p.Operand >= 0 {
					event.Value = s[p.Operand]
				}
				p.Hook(event)
			}
		}
	case obj.OpTypeAssert:
		x := s[d.Args[0]]
		t := reflect.TypeOf(x)
		ok := t != nil && (t == d.Type || (d.Type.Kind() == reflect.Interface && t.Implements(d.Type)))
		if !ok {
			if !d.CommaOK {
				if t == nil {
					if d.OperandType == d.Type {
						fr.RaisePlainError(d.Source, fmt.Sprintf("interface conversion: interface is nil, not %v", d.Type))
					}
					fr.RaisePlainError(d.Source, fmt.Sprintf("interface conversion: %v is nil, not %v", d.OperandType, d.Type))
				}
				if d.Type.Kind() == reflect.Interface {
					for i := 0; i < d.Type.NumMethod(); i++ {
						m := d.Type.Method(i)
						if _, found := t.MethodByName(m.Name); !found {
							fr.RaiseRuntimeError(d.Source, fmt.Sprintf("interface conversion: %v is %v, not %v: missing method %s", d.OperandType, t, d.Type, m.Name))
						}
					}
				}
				if t != nil && t.Name() == d.Type.Name() && t.PkgPath() == d.Type.PkgPath() {
					fr.RaiseRuntimeError(d.Source, fmt.Sprintf("interface conversion: %v is %v, not %v (types from different scopes)", d.OperandType, t, d.Type))
				}
				fr.RaiseRuntimeError(d.Source, fmt.Sprintf("interface conversion: %v is %v, not %v", d.OperandType, t, d.Type))
			}
			x = reflect.Zero(d.Type).Interface()
		}
		if d.CommaOK {
			x = interp.Tuple{x, ok}
		}
		s[d.Result] = x
	case obj.OpChangeType, obj.OpConvert, obj.OpSliceToArrayPointer:
		v := reflect.ValueOf(s[d.Args[0]])
		if v.IsValid() && (v.Kind() == reflect.Chan || d.Type.Kind() == reflect.Chan) && v.Type().ConvertibleTo(d.Type) {
			s[d.Result] = v.Convert(d.Type).Interface()
			break
		}
		if !v.IsValid() {
			v = reflect.Zero(d.OperandType)
		}
		if StringSliceConversion(v.Type(), d.Type) {
			s[d.Result] = convertStringSlice(v, d.Type)
			break
		}
		if n, ok := convertFloatToInt(v, d.Type); ok {
			s[d.Result] = n
			break
		}
		if PointerConversion(v.Kind(), d.Type.Kind()) {
			s[d.Result] = convertPointer(v, d.Type)
			break
		}
		array := d.Type
		if array.Kind() == reflect.Pointer {
			array = array.Elem()
		}
		if v.Kind() == reflect.Slice && array.Kind() == reflect.Array && v.Len() < array.Len() {
			fr.RaiseRuntimeError(d.Source, fmt.Sprintf("cannot convert slice with length %d to array or pointer to array with length %d", v.Len(), array.Len()))
		}
		s[d.Result] = v.Convert(d.Type).Interface()
	case obj.OpField, obj.OpFieldAddr, obj.OpIndex, obj.OpIndexAddr, obj.OpSlice:
		v := reflect.ValueOf(s[d.Args[0]])
		if v.Kind() == reflect.Pointer {
			v = v.Elem()
		}
		if !v.IsValid() {
			fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
		}
		switch d.Op {
		case obj.OpField, obj.OpFieldAddr:
			v = reflectx.FieldX(v, d.Index)
			if d.ZeroField {
				if d.Op == obj.OpFieldAddr {
					v = reflect.New(v.Type())
				} else {
					v = reflect.Zero(v.Type())
				}
			} else if d.Op == obj.OpFieldAddr {
				v = v.Addr()
			}
		case obj.OpIndex, obj.OpIndexAddr:
			i := interp.CheckedIndex(fr, d.Source, s[d.Args[1]], v.Len())
			v = v.Index(i)
			if d.Op == obj.OpIndexAddr {
				v = v.Addr()
			}
		case obj.OpSlice:
			v = d.slice(fr, v)
			if v.Type() != d.Type {
				v = v.Convert(d.Type)
			}
		}
		s[d.Result] = v.Interface()
	}
}

// slice handles in-range int bounds without boxing diagnostic metadata.
// Other integer types and errors use the common Go bounds checks.
func (d *Instruction) slice(fr *interp.Frame, v reflect.Value) reflect.Value {
	lo, okLo := intSliceBound(fr, d.Args[1], 0)
	hi, okHi := intSliceBound(fr, d.Args[2], v.Len())
	isString := v.Kind() == reflect.String
	capacity := v.Len()
	if !isString {
		capacity = v.Cap()
	}
	max, okMax := intSliceBound(fr, d.Args[3], capacity)
	if okLo && okHi && okMax && 0 <= lo && lo <= hi && hi <= max && max <= capacity {
		if isString {
			if lo == hi {
				return v.Slice(0, 0)
			}
			return v.Slice(lo, hi)
		}
		return v.Slice3(lo, hi, max)
	}
	return interp.CheckedSlice(fr, d.Source, v, objectBound(fr, d.Args[1]), objectBound(fr, d.Args[2]), objectBound(fr, d.Args[3]), d.MakeSliceCheck)
}

func intSliceBound(fr *interp.Frame, r obj.Register, omitted int) (int, bool) {
	if r < 0 {
		return omitted, true
	}
	n, ok := fr.Stack[r].(int)
	return n, ok
}

func objectBound(fr *interp.Frame, r obj.Register) interp.Value {
	if r < 0 {
		return nil
	}
	return fr.Stack[r]
}

// StringSliceConversion includes defined byte and rune element types, which
// older versions of reflect do not accept in string conversions.
func StringSliceConversion(from, to reflect.Type) bool {
	if from.Kind() == reflect.String {
		from, to = to, from
	}
	if from.Kind() != reflect.Slice || to.Kind() != reflect.String {
		return false
	}
	k := from.Elem().Kind()
	return k == reflect.Uint8 || k == reflect.Int32
}

func convertFloatToInt(v reflect.Value, target reflect.Type) (any, bool) {
	if (v.Kind() != reflect.Float32 && v.Kind() != reflect.Float64) || target.Kind() < reflect.Int || target.Kind() > reflect.Uintptr {
		return nil, false
	}
	x := v.Float()
	out := reflect.New(target).Elem()
	if target.Kind() >= reflect.Int && target.Kind() <= reflect.Int64 {
		bits := target.Bits()
		if bits == 64 {
			const min, limit = -9223372036854775808.0, 9223372036854775808.0
			switch {
			case x < min:
				out.SetInt(math.MinInt64)
			case x >= limit:
				out.SetInt(math.MaxInt64)
			default:
				out.SetInt(int64(x))
			}
			return out.Interface(), true
		}
		limit := uint64(1) << (bits - 1)
		switch {
		case x < -float64(limit):
			out.SetInt(-int64(limit))
		case x >= float64(limit):
			out.SetInt(int64(limit - 1))
		default:
			out.SetInt(int64(x))
		}
		return out.Interface(), true
	}
	bits := target.Bits()
	if bits == 64 {
		const limit = 18446744073709551616.0 // 2^64
		if x < 0 || x >= limit {
			out.SetUint(math.MaxUint64)
		} else {
			out.SetUint(uint64(x))
		}
		return out.Interface(), true
	}
	limit := uint64(1) << bits
	if x < 0 || x >= float64(limit) {
		out.SetUint(limit - 1)
	} else {
		out.SetUint(uint64(x))
	}
	return out.Interface(), true
}

func convertStringSlice(v reflect.Value, target reflect.Type) any {
	t := xtype.TypeOfType(target)
	if target.Kind() == reflect.String {
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return xtype.Make(t, string(v.Bytes()))
		}
		return xtype.Make(t, string(xtype.Runes(v.Interface())))
	}
	if target.Elem().Kind() == reflect.Uint8 {
		return xtype.Make(t, []byte(v.String()))
	}
	return xtype.Make(t, []rune(v.String()))
}

// PointerConversion identifies conversions allowed by Go's unsafe package.
func PointerConversion(from, to reflect.Kind) bool {
	return to == reflect.UnsafePointer && (from == reflect.Uintptr || from == reflect.Pointer) ||
		from == reflect.UnsafePointer && (to == reflect.Uintptr || to == reflect.Pointer)
}

func convertPointer(v reflect.Value, target reflect.Type) any {
	switch target.Kind() {
	case reflect.Pointer:
		return reflect.NewAt(target.Elem(), v.UnsafePointer()).Convert(target).Interface()
	case reflect.Uintptr:
		out := reflect.New(target).Elem()
		out.SetUint(uint64(uintptr(v.UnsafePointer())))
		return out.Interface()
	default:
		out := reflect.New(target).Elem()
		if v.Kind() == reflect.Uintptr {
			out.SetPointer(pointerFromUintptr(uintptr(v.Uint())))
		} else {
			out.SetPointer(v.UnsafePointer())
		}
		return out.Interface()
	}
}

//go:nocheckptr
func pointerFromUintptr(v uintptr) unsafe.Pointer { return unsafe.Pointer(v) }

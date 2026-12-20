package bytecodeexec

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/reflectx"
)

// DebugRef is a cached source event with an optional observed variable value.
type DebugRef struct {
	Function string
	FileSet  *token.FileSet
	Pos      token.Pos
	Object   types.Object
	Expr     ast.Expr
	IsAddr   bool
	Value    interp.Value
}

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
			v = interp.CheckedSlice(fr, d.Source, v, objectBound(fr, d.Args[1]), objectBound(fr, d.Args[2]), objectBound(fr, d.Args[3]), d.MakeSliceCheck)
			if v.Type() != d.Type {
				v = v.Convert(d.Type)
			}
		}
		s[d.Result] = v.Interface()
	}
}

func objectBound(fr *interp.Frame, r obj.Register) interp.Value {
	if r < 0 {
		return nil
	}
	return fr.Stack[r]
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

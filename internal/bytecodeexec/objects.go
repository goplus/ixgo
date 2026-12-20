package bytecodeexec

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"runtime"
	"strings"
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
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(runtime.Error); ok {
				msg := e.Error()
				if strings.Contains(msg, "slice bounds out of range") {
					msg = "slice bounds out of range"
				}
				fr.RaiseRuntimeError(d.Source, msg)
			}
			panic(r)
		}
	}()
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
		if d.Op == obj.OpSliceToArrayPointer && v.IsValid() && v.Kind() == reflect.Slice && v.Len() < d.Type.Elem().Len() {
			fr.RaiseRuntimeError(d.Source, fmt.Sprintf("cannot convert slice with length %d to array or pointer to array with length %d", v.Len(), d.Type.Elem().Len()))
		}
		if !v.IsValid() {
			v = reflect.Zero(d.OperandType)
		}
		if PointerConversion(v.Kind(), d.Type.Kind()) {
			s[d.Result] = convertPointer(v, d.Type)
			break
		}
		if !v.CanConvert(d.Type) {
			if d.Op == obj.OpSliceToArrayPointer && v.IsValid() && v.Kind() == reflect.Slice && d.Type.Kind() == reflect.Pointer && d.Type.Elem().Kind() == reflect.Array {
				fr.RaiseRuntimeError(d.Source, fmt.Sprintf("runtime error: cannot convert slice with length %d to array or pointer to array with length %d", v.Len(), d.Type.Elem().Len()))
			}
			n := d.Type
			if d.Op == obj.OpSliceToArrayPointer && v.Kind() == reflect.Slice && d.Type.Kind() == reflect.Pointer && d.Type.Elem().Kind() == reflect.Array {
				fr.RaiseRuntimeError(d.Source, fmt.Sprintf("runtime error: cannot convert slice with length %d to array or pointer to array with length %d", v.Len(), d.Type.Elem().Len()))
			}

			if n.Kind() == reflect.Pointer {
				n = n.Elem()
			}
			fr.RaiseRuntimeError(d.Source, fmt.Sprintf("cannot convert slice with length %d to %v with length %d", v.Len(), d.Type, n.Len()))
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
			if d.Op == obj.OpFieldAddr {
				v = v.Addr()
			}
		case obj.OpIndex, obj.OpIndexAddr:
			i := objectBound(fr, d.Source, s[d.Args[1]])
			if i < 0 || i >= v.Len() {
				fr.RaiseRuntimeError(d.Source, fmt.Sprintf("index out of range [%d] with length %d", i, v.Len()))
			}
			v = v.Index(i)
			if d.Op == obj.OpIndexAddr {
				v = v.Addr()
			}
		case obj.OpSlice:
			low, high, max := 0, v.Len(), v.Len()
			if v.Kind() != reflect.String {
				max = v.Cap()
			}
			limit := max
			for j, r := range d.Args[1:] {
				if r >= 0 {
					n := objectBound(fr, d.Source, s[r])
					switch j {
					case 0:
						low = n
					case 1:
						high = n
					case 2:
						max = n
					}
				}
			}
			if low < 0 || high < 0 || max < 0 || low > high || high > max || max > limit {
				fr.RaiseRuntimeError(d.Source, "slice bounds out of range")
			}
			if d.Args[3] >= 0 {
				v = v.Slice3(low, high, max)
			} else {
				v = v.Slice(low, high)
			}
			if v.Type() != d.Type {
				v = v.Convert(d.Type)
			}
		}
		s[d.Result] = v.Interface()
	}
}

func objectBound(fr *interp.Frame, source obj.Source, x interp.Value) int {
	v := reflect.ValueOf(x)
	var n uint64
	negative := false
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = uint64(v.Int())
		negative = v.Int() < 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n = v.Uint()
	default:
		fr.RaiseRuntimeError(source, "invalid index type")
	}
	if negative || int(n) < 0 || uint64(int(n)) != n {
		fr.RaiseRuntimeError(source, fmt.Sprintf("index out of range [%v]", x))
	}
	return int(n)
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

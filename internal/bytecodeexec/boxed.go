package bytecodeexec

import (
	"go/token"
	"math"
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/visualfc/xtype"
)

// SupportsBoxedBinary covers non-numeric operators whose operands already have
// their Go representation in the frame registers.
func SupportsBoxedBinary(op token.Token, left, right reflect.Type) bool {
	if left == nil || right == nil {
		return false
	}
	if left.Kind() == reflect.String && right.Kind() == reflect.String {
		switch op {
		case token.ADD, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return true
		}
	}
	return (op == token.EQL || op == token.NEQ) &&
		(left.Comparable() && right.Comparable() || left.Kind() == reflect.Slice || left.Kind() == reflect.Map || left.Kind() == reflect.Func)
}

func (d *Instruction) runBoxedBinary(fr *interp.Frame, s []interp.Value) {
	x, y := s[d.Args[0]], s[d.Args[1]]
	if d.Compare != nil && (d.Token == token.EQL || d.Token == token.NEQ) {
		if d.CompareDeref {
			px, py := xtype.Pointer(x), xtype.Pointer(y)
			if px == nil || py == nil {
				fr.RaiseRuntimeError(d.Source, "invalid memory address or nil pointer dereference")
			}
			same := d.Compare(px, py)
			s[d.Result] = same == (d.Token == token.EQL)
			return
		}
		if x != nil && y != nil {
			same := d.Compare(xtype.Pointer(x), xtype.Pointer(y))
			s[d.Result] = same == (d.Token == token.EQL)
			return
		}
	}
	if (d.Token == token.EQL || d.Token == token.NEQ) && x != nil && y != nil && d.ScalarTypes[0] == d.ScalarTypes[1] {
		switch d.ScalarTypes[0].Kind() {
		case reflect.Pointer, reflect.Chan, reflect.Struct, reflect.Array:
			if d.ScalarTypes[0].Comparable() && xtype.TypeOf(x) == xtype.TypeOf(y) {
				same := x == y
				s[d.Result] = same == (d.Token == token.EQL)
				return
			}
		}
	}
	var result any
	if d.ScalarTypes[0].Kind() == reflect.String && d.ScalarTypes[1].Kind() == reflect.String {
		a, b := reflect.ValueOf(x).String(), reflect.ValueOf(y).String()
		switch d.Token {
		case token.ADD:
			result = reflect.ValueOf(a + b).Convert(d.ScalarTypes[0]).Interface()
		case token.EQL:
			result = a == b
		case token.NEQ:
			result = a != b
		case token.LSS:
			result = a < b
		case token.LEQ:
			result = a <= b
		case token.GTR:
			result = a > b
		case token.GEQ:
			result = a >= b
		}
	} else {
		var same bool
		left, right := d.ScalarTypes[0].Kind(), d.ScalarTypes[1].Kind()
		if left == reflect.Chan && right == reflect.Chan {
			vx, vy := reflect.ValueOf(x), reflect.ValueOf(y)
			same = vx.IsValid() && vy.IsValid() && vx.Pointer() == vy.Pointer()
		} else if x == nil || y == nil {
			if left == reflect.Interface || right == reflect.Interface {
				same = x == nil && y == nil
			} else {
				same = (x == nil || reflect.ValueOf(x).IsNil()) && (y == nil || reflect.ValueOf(y).IsNil())
			}
		} else if left == reflect.Func || left == reflect.Map || left == reflect.Slice {
			same = reflect.ValueOf(x).IsNil() && reflect.ValueOf(y).IsNil()
		} else if left == reflect.Interface || right == reflect.Interface {
			same = interfaceEqual(fr, d.Source, x, y)
		} else {
			vx, vy := reflect.ValueOf(x), reflect.ValueOf(y)
			if vx.IsValid() && vy.IsValid() && vx.Type() != vy.Type() {
				if vx.Type().ConvertibleTo(vy.Type()) {
					vx = vx.Convert(vy.Type())
				} else if vy.Type().ConvertibleTo(vx.Type()) {
					vy = vy.Convert(vx.Type())
				}
			}
			same = vx.IsValid() && vy.IsValid() && vx.Type() == vy.Type() && vx.Interface() == vy.Interface()
		}
		result = same == (d.Token == token.EQL)
	}
	s[d.Result] = result
}

func interfaceEqual(fr *interp.Frame, source obj.Source, x, y any) bool {
	if x == nil || y == nil {
		return x == nil && y == nil
	}
	if xtype.TypeOf(x) != xtype.TypeOf(y) {
		return false
	}
	t := reflect.TypeOf(x)
	if !t.Comparable() {
		fr.RaiseRuntimeError(source, "comparing uncomparable type "+t.String())
	}
	return x == y
}

func reflectedNumber(t reflect.Type, bits [2]uint64) any {
	if t.PkgPath() == "" {
		return NumericValue(t, bits[:])
	}
	xt := xtype.TypeOfType(t)
	switch t.Kind() {
	case reflect.Bool:
		return xtype.MakeBool(xt, bits[0] != 0)
	case reflect.Int:
		return xtype.MakeInt(xt, int(bits[0]))
	case reflect.Int8:
		return xtype.MakeInt8(xt, int8(bits[0]))
	case reflect.Int16:
		return xtype.MakeInt16(xt, int16(bits[0]))
	case reflect.Int32:
		return xtype.MakeInt32(xt, int32(bits[0]))
	case reflect.Int64:
		return xtype.MakeInt64(xt, int64(bits[0]))
	case reflect.Uint:
		return xtype.MakeUint(xt, uint(bits[0]))
	case reflect.Uint8:
		return xtype.MakeUint8(xt, uint8(bits[0]))
	case reflect.Uint16:
		return xtype.MakeUint16(xt, uint16(bits[0]))
	case reflect.Uint32:
		return xtype.MakeUint32(xt, uint32(bits[0]))
	case reflect.Uint64:
		return xtype.MakeUint64(xt, bits[0])
	case reflect.Uintptr:
		return xtype.MakeUintptr(xt, uintptr(bits[0]))
	case reflect.Float32:
		return xtype.MakeFloat32(xt, math.Float32frombits(uint32(bits[0])))
	case reflect.Float64:
		return xtype.MakeFloat64(xt, math.Float64frombits(bits[0]))
	case reflect.Complex64:
		return xtype.MakeComplex64(xt, complex(math.Float32frombits(uint32(bits[0])), math.Float32frombits(uint32(bits[0]>>32))))
	case reflect.Complex128:
		return xtype.MakeComplex128(xt, complex(math.Float64frombits(bits[0]), math.Float64frombits(bits[1])))
	}
	panic("bytecodeexec: unsupported numeric type")
}

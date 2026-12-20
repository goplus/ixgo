package bytecodeexec

import (
	"go/token"
	"math"
	"reflect"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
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
	vx, vy := reflect.ValueOf(x), reflect.ValueOf(y)
	if !vx.IsValid() || !vy.IsValid() {
		return !vx.IsValid() && !vy.IsValid()
	}
	if vx.Type() != vy.Type() {
		return false
	}
	if !vx.Type().Comparable() {
		fr.RaiseRuntimeError(source, "comparing uncomparable type "+vx.Type().String())
	}
	return vx.Interface() == vy.Interface()
}

func reflectedNumber(t reflect.Type, bits [2]uint64) any {
	if t.PkgPath() == "" {
		return NumericValue(t, bits[:])
	}
	v := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		v.SetBool(bits[0] != 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(bits[0]))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(bits[0])
	case reflect.Float32:
		v.SetFloat(float64(math.Float32frombits(uint32(bits[0]))))
	case reflect.Float64:
		v.SetFloat(math.Float64frombits(bits[0]))
	case reflect.Complex64:
		v.SetComplex(complex(float64(math.Float32frombits(uint32(bits[0]))), float64(math.Float32frombits(uint32(bits[0]>>32)))))
	case reflect.Complex128:
		v.SetComplex(complex(math.Float64frombits(bits[0]), math.Float64frombits(bits[1])))
	}
	return v.Interface()
}

//go:build instruction

package ixgo

import (
	"fmt"
	"math"
	"reflect"

	bc "github.com/goplus/ixgo/internal/bytecode"
)

const (
	bytecodeValueMaxDepth = 64
	bytecodeValueMaxNodes = 1 << 16
)

func (e *bytecodeEncoder) value(v value) bc.Value {
	n := 0
	return e.encodeValue(v, 0, &n)
}

func (e *bytecodeEncoder) encodeValue(v value, depth int, nodes *int) bc.Value {
	if e.err != nil {
		return bc.Value{}
	}
	*nodes++
	if depth > bytecodeValueMaxDepth || *nodes > bytecodeValueMaxNodes {
		e.err = fmt.Errorf("bytecode values: value graph exceeds limit")
		return bc.Value{}
	}
	if v == nil {
		return bc.Value{Kind: bc.ValueNil}
	}
	if rv, ok := v.(reflect.Value); ok {
		if !rv.IsValid() {
			return bc.Value{Kind: bc.ValueInvalidReflect}
		}
		if !rv.CanInterface() {
			e.err = fmt.Errorf("bytecode values: inaccessible reflect.Value")
			return bc.Value{}
		}
		return bc.Value{Kind: bc.ValueReflect, Type: e.reflectType(rv.Type()), Env: []bc.Value{e.encodeValue(rv.Interface(), depth+1, nodes)}}
	}
	rv := reflect.ValueOf(v)
	b := bc.Value{Type: e.reflectType(rv.Type())}
	if e.err != nil {
		return b
	}
	switch rv.Kind() {
	case reflect.Bool:
		b.Kind = bc.ValueBool
		if rv.Bool() {
			b.Bits = 1
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		b.Kind, b.Bits = bc.ValueInt, uint64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		b.Kind, b.Bits = bc.ValueUint, rv.Uint()
	case reflect.Float32:
		b.Kind, b.Bits = bc.ValueFloat32, uint64(math.Float32bits(float32(rv.Float())))
	case reflect.Float64:
		b.Kind, b.Bits = bc.ValueFloat64, math.Float64bits(rv.Float())
	case reflect.Complex64:
		c := complex64(rv.Complex())
		b.Kind, b.Bits, b.Imag = bc.ValueComplex64, uint64(math.Float32bits(real(c))), uint64(math.Float32bits(imag(c)))
	case reflect.Complex128:
		c := rv.Complex()
		b.Kind, b.Bits, b.Imag = bc.ValueComplex128, math.Float64bits(real(c)), math.Float64bits(imag(c))
	case reflect.String:
		b.Kind, b.Text = bc.ValueString, rv.String()
	case reflect.Ptr:
		if rv.IsNil() {
			b.Kind = bc.ValueZero
			break
		}
		if symbol := e.globals[bytecodeGlobalStorage(rv)]; symbol != "" {
			return e.globalValue(b.Type, symbol)
		} else {
			e.err = fmt.Errorf("bytecode values: cannot snapshot live pointer of type %v", rv.Type())
		}
	case reflect.Func:
		if rv.IsNil() {
			b.Kind = bc.ValueZero
			break
		}
		if c := e.interp.getMakeFuncVal(v); c != nil {
			if c.interp != e.interp || c.pfn == nil || e.functions[c.pfn] == 0 {
				e.err = fmt.Errorf("bytecode values: unregistered interpreted function %v", rv.Type())
				break
			}
			b.Kind, b.Body = bc.ValueFunction, e.functions[c.pfn]
			if len(c.env) > bytecodeValueMaxNodes-*nodes {
				e.err = fmt.Errorf("bytecode values: closure environment exceeds limit")
				break
			}
			b.Env = make([]bc.Value, len(c.env))
			for j, item := range c.env {
				b.Env[j] = e.encodeValue(item, depth+1, nodes)
				if e.err != nil {
					break
				}
			}
		} else {
			b.Kind, b.Text = bc.ValueExternal, e.externalFunction(rv)
			if b.Text == "" && e.err == nil {
				e.err = fmt.Errorf("bytecode values: unresolved external function %v", rv.Type())
			}
		}
	default:
		if rv.IsZero() {
			b.Kind = bc.ValueZero
		} else {
			e.err = fmt.Errorf("bytecode values: cannot snapshot nonzero %v", rv.Type())
		}
	}
	return b
}

func (e *bytecodeEncoder) globalValue(t bc.TypeID, symbol string) bc.Value {
	if e.usedGlobals != nil {
		e.usedGlobals[symbol] = true
	}
	return bc.Value{Kind: bc.ValueGlobal, Type: t, Text: symbol}
}

func (d *bytecodeDecoder) value(b bc.Value) value {
	n := 0
	return d.decodeValue(b, 0, &n)
}

func (d *bytecodeDecoder) decodeValue(b bc.Value, depth int, nodes *int) value {
	if d.err != nil {
		return nil
	}
	fail := func(reason string) value {
		if d.err == nil {
			d.err = fmt.Errorf("bytecode values: %s (%s)", reason, b.Kind)
		}
		return nil
	}
	*nodes++
	if depth > bytecodeValueMaxDepth || *nodes > bytecodeValueMaxNodes || len(b.Env) > bytecodeValueMaxNodes-*nodes {
		return fail("value graph exceeds limit")
	}
	// Reject extraneous payloads as well as unknown tags before resolving types.
	if b.Bits != 0 && b.Kind != bc.ValueBool && b.Kind != bc.ValueInt && b.Kind != bc.ValueUint && b.Kind != bc.ValueFloat32 && b.Kind != bc.ValueFloat64 && b.Kind != bc.ValueComplex64 && b.Kind != bc.ValueComplex128 {
		return fail("unexpected numeric payload")
	}
	if b.Imag != 0 && b.Kind != bc.ValueComplex64 && b.Kind != bc.ValueComplex128 {
		return fail("unexpected imaginary payload")
	}
	if b.Text != "" && b.Kind != bc.ValueString && b.Kind != bc.ValueGlobal && b.Kind != bc.ValueExternal {
		return fail("unexpected text payload")
	}
	if b.Body != 0 && b.Kind != bc.ValueFunction {
		return fail("unexpected function body")
	}
	if len(b.Env) != 0 && b.Kind != bc.ValueFunction && b.Kind != bc.ValueReflect {
		return fail("unexpected environment")
	}
	switch b.Kind {
	case bc.ValueNil, bc.ValueInvalidReflect:
		if b.Type != 0 {
			return fail("unexpected type")
		}
		if b.Kind == bc.ValueInvalidReflect {
			return reflect.Value{}
		}
		return nil
	case bc.ValueReflect:
		if b.Type == 0 || len(b.Env) != 1 {
			return fail("invalid reflect.Value payload")
		}
		t := d.reflectType(b.Type)
		if d.err != nil {
			return nil
		}
		if t == nil {
			return fail("unresolved reflect.Value type")
		}
		v := d.decodeValue(b.Env[0], depth+1, nodes)
		if d.err != nil {
			return nil
		}
		rv := reflect.New(t).Elem()
		if v == nil {
			if t.Kind() != reflect.Interface {
				return fail("reflect.Value type mismatch")
			}
		} else {
			inner := reflect.ValueOf(v)
			if !inner.Type().AssignableTo(t) {
				return fail("reflect.Value type mismatch")
			}
			rv.Set(inner)
		}
		return rv
	case bc.ValueZero, bc.ValueBool, bc.ValueInt, bc.ValueUint, bc.ValueFloat32, bc.ValueFloat64, bc.ValueComplex64, bc.ValueComplex128, bc.ValueString, bc.ValueGlobal, bc.ValueFunction, bc.ValueExternal:
	default:
		return fail("unknown value tag")
	}
	if b.Type == 0 {
		return fail("missing type")
	}
	t := d.reflectType(b.Type)
	if d.err != nil {
		return nil
	}
	if t == nil {
		return fail("unresolved type")
	}
	rv := reflect.New(t).Elem()
	switch b.Kind {
	case bc.ValueZero:
		return rv.Interface()
	case bc.ValueBool:
		if t.Kind() != reflect.Bool || b.Bits > 1 {
			return fail("invalid boolean")
		}
		rv.SetBool(b.Bits != 0)
	case bc.ValueInt:
		if t.Kind() < reflect.Int || t.Kind() > reflect.Int64 || rv.OverflowInt(int64(b.Bits)) {
			return fail("invalid signed integer")
		}
		rv.SetInt(int64(b.Bits))
	case bc.ValueUint:
		if t.Kind() < reflect.Uint || t.Kind() > reflect.Uintptr || rv.OverflowUint(b.Bits) {
			return fail("invalid unsigned integer")
		}
		rv.SetUint(b.Bits)
	case bc.ValueFloat32:
		if t.Kind() != reflect.Float32 || b.Bits > math.MaxUint32 {
			return fail("invalid float32")
		}
		rv.SetFloat(float64(math.Float32frombits(uint32(b.Bits))))
	case bc.ValueFloat64:
		if t.Kind() != reflect.Float64 {
			return fail("invalid float64")
		}
		rv.SetFloat(math.Float64frombits(b.Bits))
	case bc.ValueComplex64:
		if t.Kind() != reflect.Complex64 || b.Bits > math.MaxUint32 || b.Imag > math.MaxUint32 {
			return fail("invalid complex64")
		}
		rv.SetComplex(complex128(complex(math.Float32frombits(uint32(b.Bits)), math.Float32frombits(uint32(b.Imag)))))
	case bc.ValueComplex128:
		if t.Kind() != reflect.Complex128 {
			return fail("invalid complex128")
		}
		rv.SetComplex(complex(math.Float64frombits(b.Bits), math.Float64frombits(b.Imag)))
	case bc.ValueString:
		if t.Kind() != reflect.String {
			return fail("invalid string")
		}
		rv.SetString(b.Text)
	case bc.ValueGlobal:
		if t.Kind() != reflect.Ptr || b.Text == "" {
			return fail("invalid global reference")
		}
		v, ok := d.interp.globals[b.Text]
		if !ok || v == nil {
			return fail("unresolved global reference")
		}
		gv := reflect.ValueOf(v)
		if gv.Type() != t || gv.IsNil() {
			return fail("global reference type mismatch")
		}
		return v
	case bc.ValueExternal:
		if t.Kind() != reflect.Func || b.Text == "" {
			return fail("invalid external function")
		}
		v := d.externalFunction(b.Text)
		if d.err != nil {
			return nil
		}
		if !v.IsValid() || v.Type() != t || v.IsNil() {
			return fail("external function type mismatch")
		}
		return v.Interface()
	case bc.ValueFunction:
		if t.Kind() != reflect.Func || b.Body == 0 {
			return fail("invalid function reference")
		}
		p := d.function(b.Body)
		if d.err != nil {
			return nil
		}
		if p == nil || p.Interp != d.interp {
			return fail("unresolved function body")
		}
		env := make([]value, len(b.Env))
		for j, item := range b.Env {
			env[j] = d.decodeValue(item, depth+1, nodes)
			if d.err != nil {
				return nil
			}
		}
		return p.makeFunction(t, env).Interface()
	}
	return rv.Interface()
}

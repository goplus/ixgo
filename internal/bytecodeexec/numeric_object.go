package bytecodeexec

import (
	"math"
	"reflect"
	"unicode/utf8"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/visualfc/xtype"
)

func setScalarReflect(v reflect.Value, kind reflect.Kind, bits uint64) {
	switch kind {
	case reflect.Bool:
		v.SetBool(bits != 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(bits))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(bits)
	case reflect.Float32:
		v.SetFloat(float64(math.Float32frombits(uint32(bits))))
	case reflect.Float64:
		v.SetFloat(math.Float64frombits(bits))
	}
}

func reflectScalarValue(t reflect.Type, kind reflect.Kind, bits uint64) reflect.Value {
	v := reflect.New(t).Elem()
	setScalarReflect(v, kind, bits)
	return v
}

// numericObjectScratch holds reusable addressable values for map keys and
// values so scalar updates avoid allocating a reflect.Value per iteration.
type numericObjectScratch struct {
	keyType, valType reflect.Type
	key, val         reflect.Value
}

func (s *numericObjectScratch) mapKey(t reflect.Type, kind reflect.Kind, bits uint64) reflect.Value {
	if s.keyType != t {
		s.keyType = t
		s.key = reflect.New(t).Elem()
	}
	setScalarReflect(s.key, kind, bits)
	return s.key
}

func (s *numericObjectScratch) mapVal(t reflect.Type, kind reflect.Kind, bits uint64) reflect.Value {
	if s.valType != t {
		s.valType = t
		s.val = reflect.New(t).Elem()
	}
	setScalarReflect(s.val, kind, bits)
	return s.val
}

// objectReflectValue boxes an object slot into a reflect.Value assignable to t.
// A nil slot represents the zero value of the target type, preserving nil map
// entries and interface stores instead of producing an invalid Value.
func objectReflectValue(v any, t reflect.Type) reflect.Value {
	if v == nil {
		return reflect.Zero(t)
	}
	return reflect.ValueOf(v)
}

func reflectScalarBits(v reflect.Value, kind reflect.Kind) uint64 {
	switch kind {
	case reflect.Bool:
		if v.Bool() {
			return 1
		}
		return 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return uint64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint()
	case reflect.Float32:
		return uint64(math.Float32bits(float32(v.Float())))
	case reflect.Float64:
		return math.Float64bits(v.Float())
	}
	return 0
}

func readScalarBits(p unsafe.Pointer, t reflect.Type) uint64 {
	switch t.Kind() {
	case reflect.Bool:
		if *(*bool)(p) {
			return 1
		}
		return 0
	case reflect.Int:
		return uint64(int64(*(*int)(p)))
	case reflect.Int8:
		return uint64(int64(*(*int8)(p)))
	case reflect.Int16:
		return uint64(int64(*(*int16)(p)))
	case reflect.Int32:
		return uint64(int64(*(*int32)(p)))
	case reflect.Int64:
		return uint64(*(*int64)(p))
	case reflect.Uint:
		return uint64(*(*uint)(p))
	case reflect.Uint8:
		return uint64(*(*uint8)(p))
	case reflect.Uint16:
		return uint64(*(*uint16)(p))
	case reflect.Uint32:
		return uint64(*(*uint32)(p))
	case reflect.Uint64:
		return *(*uint64)(p)
	case reflect.Uintptr:
		return uint64(*(*uintptr)(p))
	case reflect.Float32:
		return uint64(math.Float32bits(*(*float32)(p)))
	case reflect.Float64:
		return math.Float64bits(*(*float64)(p))
	}
	return 0
}

func (p *NumericCode) runObjectOp(fr *interp.Frame, d *NumberInstruction, regs []uint64, objs []any, iters []numericIter, scratch *numericObjectScratch) {
	op := &p.ObjectOps[d.Obj]
	src := p.Fallback[op.PC].Source
	raiseNil := func() {
		if fr != nil {
			fr.RaiseRuntimeError(src, "invalid memory address or nil pointer dereference")
		}
		panic("invalid memory address or nil pointer dereference")
	}
	switch d.Op {
	case NumberObjectDeref:
		v := reflect.ValueOf(objs[op.Src])
		if !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
			raiseNil()
		}
		objs[op.Dst] = v.Elem().Interface()
	case NumberObjectLen:
		v := reflect.ValueOf(objs[op.Src])
		if !v.IsValid() {
			raiseNil()
		}
		// Go defines len(p) for *[N]T as N without dereferencing p, including
		// when p is nil.
		if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() == reflect.Array {
			regs[op.Dst] = uint64(v.Type().Elem().Len())
			break
		}
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				raiseNil()
			}
			v = v.Elem()
		}
		regs[op.Dst] = uint64(v.Len())
	case NumberMakeMap:
		n := 0
		if op.Src >= 0 {
			n = int(regs[op.Src])
			if n < 0 {
				n = 0
			}
		}
		objs[op.Dst] = reflect.MakeMapWithSize(op.Type, n).Interface()
	case NumberStore:
		addr := reflect.ValueOf(objs[op.Src])
		if !addr.IsValid() || addr.Kind() != reflect.Pointer || addr.IsNil() {
			raiseNil()
		}
		elem := addr.Elem()
		if op.Flags&ObjectSrc2IsObject != 0 {
			elem.Set(objectReflectValue(objs[op.Src2], elem.Type()))
		} else {
			setScalarReflect(elem, reflect.Kind(op.Kind1), regs[op.Src2])
		}
	case NumberMapUpdate:
		m := reflect.ValueOf(objs[op.Src])
		var key, val reflect.Value
		if op.Flags&ObjectKeyIsObject != 0 {
			key = objectReflectValue(objs[op.Key], op.Type.Key())
		} else {
			key = scratch.mapKey(op.Type.Key(), reflect.Kind(op.Kind1), regs[op.Key])
		}
		if op.Flags&ObjectValIsObject != 0 {
			val = objectReflectValue(objs[op.Val], op.Type.Elem())
		} else {
			val = scratch.mapVal(op.Type.Elem(), reflect.Kind(op.Kind2), regs[op.Val])
		}
		m.SetMapIndex(key, val)
	case NumberRange:
		it := &iters[op.Iter]
		if op.Type.Kind() == reflect.String {
			if v := reflect.ValueOf(objs[op.Src]); v.IsValid() {
				it.text = v.String()
			} else {
				it.text = ""
			}
			it.pos = 0
			it.isString = true
			it.done = false
			return
		}
		m := reflect.ValueOf(objs[op.Src])
		if !m.IsValid() {
			m = reflect.Zero(op.Type)
		}
		it.iter.Reset(m)
		it.isString = false
		it.done = false
	case NumberNext:
		it := &iters[op.Iter]
		if it.isString {
			ok := false
			var key int
			var val rune
			if !it.done && it.pos < len(it.text) {
				r, width := utf8.DecodeRuneInString(it.text[it.pos:])
				key, val = it.pos, r
				it.pos += width
				ok = true
			} else {
				it.done = true
			}
			if op.OK >= 0 {
				regs[op.OK] = bit(ok)
			}
			if op.Key >= 0 {
				if op.Flags&ObjectKeyIsObject != 0 {
					if ok {
						objs[op.Key] = op.KeyBox(reflect.ValueOf(key))
					} else {
						objs[op.Key] = nil
					}
				} else if ok {
					regs[op.Key] = uint64(key)
				} else {
					regs[op.Key] = 0
				}
			}
			if op.Val >= 0 {
				if op.Flags&ObjectValIsObject != 0 {
					if ok {
						objs[op.Val] = op.ValBox(reflect.ValueOf(val))
					} else {
						objs[op.Val] = nil
					}
				} else if ok {
					regs[op.Val] = uint64(int64(val))
				} else {
					regs[op.Val] = 0
				}
			}
			return
		}
		ok := false
		if !it.done && it.iter.Next() {
			ok = true
			if op.Key >= 0 {
				if !it.key.IsValid() {
					it.key = reflect.New(op.Type.Key()).Elem()
				}
				it.key.SetIterKey(&it.iter)
			}
			if op.Val >= 0 {
				if !it.val.IsValid() {
					it.val = reflect.New(op.Type.Elem()).Elem()
				}
				it.val.SetIterValue(&it.iter)
			}
		} else {
			it.done = true
		}
		if op.OK >= 0 {
			regs[op.OK] = bit(ok)
		}
		if ok {
			if op.Key >= 0 {
				if op.Flags&ObjectKeyIsObject != 0 {
					objs[op.Key] = op.KeyBox(it.key)
				} else {
					regs[op.Key] = reflectScalarBits(it.key, reflect.Kind(op.Kind1))
				}
			}
			if op.Val >= 0 {
				if op.Flags&ObjectValIsObject != 0 {
					objs[op.Val] = op.ValBox(it.val)
				} else {
					regs[op.Val] = reflectScalarBits(it.val, reflect.Kind(op.Kind2))
				}
			}
		} else {
			if op.Key >= 0 {
				if op.Flags&ObjectKeyIsObject != 0 {
					objs[op.Key] = nil
				} else {
					regs[op.Key] = 0
				}
			}
			if op.Val >= 0 {
				if op.Flags&ObjectValIsObject != 0 {
					objs[op.Val] = nil
				} else {
					regs[op.Val] = 0
				}
			}
		}
	case NumberAlloc:
		objs[op.Dst] = xtype.New(xtype.TypeOfType(op.Type.Elem()), xtype.TypeOfType(op.Type))
	case NumberFieldAddr:
		p := xtype.Pointer(objs[op.Src])
		if p == nil {
			raiseNil()
		}
		objs[op.Dst] = reflect.NewAt(op.Type, unsafe.Add(p, uintptr(op.Index))).Interface()
	case NumberSlice:
		base := reflect.ValueOf(objs[op.Src])
		if !base.IsValid() {
			raiseNil()
		}
		if base.Kind() == reflect.Pointer {
			if base.IsNil() {
				raiseNil()
			}
			base = base.Elem()
		}
		var out reflect.Value
		switch base.Kind() {
		case reflect.String:
			out = base.Slice(0, base.Len())
		case reflect.Slice:
			out = base.Slice3(0, base.Len(), base.Cap())
		case reflect.Array:
			out = base.Slice3(0, base.Len(), base.Cap())
		default:
			panic("bytecodeexec: invalid numeric slice operand")
		}
		if out.Type() != op.Type {
			out = out.Convert(op.Type)
		}
		objs[op.Dst] = out.Interface()
	case NumberIndexAddr:
		base := reflect.ValueOf(objs[op.Src])
		if !base.IsValid() {
			raiseNil()
		}
		if base.Kind() == reflect.Pointer {
			if base.IsNil() {
				raiseNil()
			}
			base = base.Elem()
		}
		idx := int(int64(regs[op.Src2]))
		if idx < 0 || idx >= base.Len() {
			idx = interp.CheckedIndex(fr, src, idx, base.Len())
		}
		objs[op.Dst] = base.Index(idx).Addr().Interface()
	case NumberObjectDerefScalar:
		ptr := xtype.Pointer(objs[op.Src])
		if ptr == nil {
			raiseNil()
		}
		regs[op.Dst] = readScalarBits(ptr, op.Type)
	case NumberObjectCompare:
		p1, p2 := xtype.Pointer(objs[op.Src]), xtype.Pointer(objs[op.Src2])
		if p1 == nil || p2 == nil {
			if op.Flags&ObjectCompareDeref != 0 {
				raiseNil()
			}
			if p1 == nil && p2 == nil {
				regs[op.Dst] = bit(op.Flags&ObjectCompareNotEqual == 0)
				break
			}
			if op.Type == nil {
				regs[op.Dst] = bit(op.Flags&ObjectCompareNotEqual != 0)
				break
			}
			// A nil object slot is the zero value of the compared type.
			zero := reflect.New(op.Type).Elem()
			if p1 == nil {
				p1 = unsafe.Pointer(zero.UnsafeAddr())
			} else {
				p2 = unsafe.Pointer(zero.UnsafeAddr())
			}
		}
		same := p.Comparators[op.Cmp](p1, p2)
		if op.Flags&ObjectCompareNotEqual != 0 {
			same = !same
		}
		regs[op.Dst] = bit(same)
	case NumberSliceLoad:
		base := reflect.ValueOf(objs[op.Src])
		if !base.IsValid() {
			raiseNil()
		}
		if base.Kind() == reflect.Pointer {
			if base.IsNil() {
				raiseNil()
			}
			base = base.Elem()
		}
		idx := int(int64(regs[op.Src2]))
		if idx < 0 || idx >= base.Len() {
			idx = interp.CheckedIndex(fr, src, idx, base.Len())
		}
		regs[op.Dst] = reflectScalarBits(base.Index(idx), op.Type.Kind())
	case NumberFieldLoadScalar:
		p := xtype.Pointer(objs[op.Src])
		if p == nil {
			raiseNil()
		}
		regs[op.Dst] = readScalarBits(unsafe.Add(p, uintptr(op.Index)), op.Type)
	}
}

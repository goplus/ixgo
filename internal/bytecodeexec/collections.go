package bytecodeexec

import (
	"math"
	"reflect"
	"unicode/utf8"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// Collection flags describe bound instructions, independently of the wire format.
const (
	CollectionCommaOK uint16 = 1 << iota
	CollectionStringIter
	CollectionBlocking
	CollectionIntMapLookup
	CollectionFusedLookup
)

const collectionSliceLimit = min(1<<59, math.MaxInt)

type collectionStringIter struct {
	text string
	pos  int
}

type collectionMapIter struct {
	iter           reflect.MapIter
	keyBox, valBox func(reflect.Value) interp.Value
	done           bool
}

// NextPlan holds the direct destinations of a fused range iteration.
type NextPlan struct {
	OK, Key, Value obj.Register
}

func (d *Instruction) runCollection(fr *interp.Frame) {
	s := fr.Stack
	switch d.Op {
	case obj.OpMakeChan:
		n, ok := collectionSize(s[d.Args[0]])
		if !ok {
			fr.RaiseRuntimeError(d.Source, "makechan: size out of range")
		}
		t := d.Type
		if t.ChanDir() != reflect.BothDir {
			t = reflect.ChanOf(reflect.BothDir, t.Elem())
		}
		v := reflect.MakeChan(t, n)
		if t != d.Type {
			v = v.Convert(d.Type)
		}
		s[d.Result] = v.Interface()
	case obj.OpMakeMap:
		n := 0
		if len(d.Args) != 0 {
			// A negative or unrepresentable map hint is equivalent to no hint.
			n, _ = collectionSize(s[d.Args[0]])
		}
		s[d.Result] = reflect.MakeMapWithSize(d.Type, n).Interface()
	case obj.OpMakeSlice:
		n, ok := collectionSize(s[d.Args[0]])
		if !ok || n >= collectionSliceLimit {
			fr.RaiseRuntimeError(d.Source, "makeslice: len out of range")
		}
		c, ok := collectionSize(s[d.Args[1]])
		if !ok || c >= collectionSliceLimit {
			fr.RaiseRuntimeError(d.Source, "makeslice: cap out of range")
		}
		if c < n {
			fr.RaiseRuntimeError(d.Source, "makeslice: cap out of range")
		}
		v, panicked := makeSlice(d.Type, n, c)
		if panicked != nil {
			if c < n {
				fr.RaiseRuntimeError(d.Source, "makeslice: cap out of range")
			}
			fr.RaiseRuntimeError(d.Source, "makeslice: len out of range")
		}
		s[d.Result] = v.Interface()
	case obj.OpLookup:
		x, key := s[d.Args[0]], s[d.Args[1]]
		if d.Flags&CollectionIntMapLookup != 0 {
			m, mapOK := x.(map[int]int)
			k, keyOK := key.(int)
			if mapOK && keyOK {
				v, ok := m[k]
				d.writeLookup(fr, v, ok)
				return
			}
		}
		container := collectionValue(x, d.Type)
		if d.Type.Kind() == reflect.String {
			str := container.String()
			i := interp.CheckedIndex(fr, d.Source, key, len(str))
			s[d.Result] = str[i]
			return
		}
		v := container.MapIndex(collectionValue(key, d.Type.Key()))
		ok := v.IsValid()
		if !ok {
			v = reflect.Zero(d.Type.Elem())
		}
		d.writeLookup(fr, v.Interface(), ok)
	case obj.OpRange:
		x := collectionValue(s[d.Args[0]], d.Type)
		if d.Type.Kind() == reflect.String {
			s[d.Result] = &collectionStringIter{text: x.String()}
		} else {
			it := &collectionMapIter{
				keyBox: d.KeyBox,
				valBox: d.ElemBox,
			}
			it.iter.Reset(x)
			s[d.Result] = it
		}
	case obj.OpNext:
		if d.Next != nil {
			d.runNextFused(fr, s)
			return
		}
		result := interp.Tuple{false, nil, nil}
		if d.Flags&CollectionStringIter != 0 {
			it := s[d.Args[0]].(*collectionStringIter)
			if it.pos < len(it.text) {
				r, width := utf8.DecodeRuneInString(it.text[it.pos:])
				result[0], result[1], result[2] = true, it.pos, r
				it.pos += width
			}
		} else {
			it := s[d.Args[0]].(*collectionMapIter)
			if !it.done && it.iter.Next() {
				result[0], result[1], result[2] = true, it.keyBox(it.iter.Key()), it.valBox(it.iter.Value())
			} else {
				it.done = true
			}
		}
		s[d.Result] = result
	case obj.OpSelect:
		d.runCollectionSelect(fr)
	case obj.OpSend:
		ch := collectionValue(s[d.Args[0]], d.Type)
		value := collectionValue(s[d.Args[1]], d.Type.Elem())
		if d.GC {
			fr.Release()
		}
		fr.ChanSend(ch, value)
	case obj.OpMapUpdate:
		m := collectionValue(s[d.Args[0]], d.Type)
		key := collectionValue(s[d.Args[1]], d.Type.Key())
		// An invalid reflect.Value would delete the entry instead of storing nil.
		m.SetMapIndex(key, collectionValue(s[d.Args[2]], d.Type.Elem()))
	case obj.OpUnOp:
		ch := collectionValue(s[d.Args[0]], d.Type)
		if d.GC {
			fr.Release()
		}
		if v, ok := fr.ChanRecv(ch); v.IsValid() {
			s[d.Result] = d.collectionResult(v, ok)
		}
	default:
		panic("bytecodeexec: unbound collection opcode")
	}
}

func (d *Instruction) runNextFused(fr *interp.Frame, s []interp.Value) {
	p := d.Next
	if d.Flags&CollectionStringIter != 0 {
		it := s[d.Args[0]].(*collectionStringIter)
		if it.pos < len(it.text) {
			r, width := utf8.DecodeRuneInString(it.text[it.pos:])
			if p.OK >= 0 {
				s[p.OK] = true
			}
			if p.Key >= 0 {
				s[p.Key] = it.pos
			}
			if p.Value >= 0 {
				s[p.Value] = r
			}
			it.pos += width
		} else {
			if p.OK >= 0 {
				s[p.OK] = false
			}
			if p.Key >= 0 {
				s[p.Key] = nil
			}
			if p.Value >= 0 {
				s[p.Value] = nil
			}
		}
		return
	}
	it := s[d.Args[0]].(*collectionMapIter)
	ok := false
	if !it.done && it.iter.Next() {
		ok = true
	} else {
		it.done = true
	}
	if p.OK >= 0 {
		s[p.OK] = ok
	}
	if ok {
		if p.Key >= 0 {
			s[p.Key] = it.keyBox(it.iter.Key())
		}
		if p.Value >= 0 {
			s[p.Value] = it.valBox(it.iter.Value())
		}
	} else {
		if p.Key >= 0 {
			s[p.Key] = nil
		}
		if p.Value >= 0 {
			s[p.Value] = nil
		}
	}
}

func (d *Instruction) writeLookup(fr *interp.Frame, v interp.Value, ok bool) {
	s := fr.Stack
	if d.Flags&CollectionFusedLookup != 0 {
		s[d.Result], s[d.Index] = v, ok
		fr.PC += 2
	} else if d.Flags&CollectionCommaOK != 0 {
		s[d.Result] = interp.Tuple{v, ok}
	} else {
		s[d.Result] = v
	}
}

func (d *Instruction) collectionResult(v reflect.Value, ok bool) interp.Value {
	if d.Flags&CollectionCommaOK != 0 {
		return interp.Tuple{v.Interface(), ok}
	}
	return v.Interface()
}

func (d *Instruction) runCollectionSelect(fr *interp.Frame) {
	s := fr.Stack
	n := len(d.SelectDirs)
	cases := make([]reflect.SelectCase, n, n+1)
	for i, dir := range d.SelectDirs {
		ch := reflect.ValueOf(s[d.Args[2*i]])
		c := reflect.SelectCase{Dir: dir, Chan: ch}
		if dir == reflect.SelectSend {
			c.Send = collectionValue(s[d.Args[2*i+1]], ch.Type().Elem())
		}
		cases[i] = c
	}
	if d.Flags&CollectionBlocking == 0 {
		cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
	}
	if d.GC {
		fr.Release()
	}
	chosen, recv, ok := fr.ChanSelect(cases, d.Flags&CollectionBlocking != 0)
	if chosen < 0 {
		return
	}
	if chosen == n {
		chosen = -1
	}
	result := make(interp.Tuple, 2, 2+d.Index)
	result[0], result[1] = chosen, ok
	for i, c := range cases[:n] {
		if c.Dir == reflect.SelectRecv {
			v := recv
			if i != chosen || !ok {
				v = reflect.Zero(c.Chan.Type().Elem())
			}
			result = append(result, v.Interface())
		}
	}
	s[d.Result] = result
}

func makeSlice(t reflect.Type, n, c int) (v reflect.Value, err any) {
	defer func() { err = recover() }()
	return reflect.MakeSlice(t, n, c), nil
}

func collectionValue(x interp.Value, t reflect.Type) reflect.Value {
	if x == nil {
		return reflect.Zero(t)
	}
	return reflect.ValueOf(x)
}

// collectionSize accepts any non-negative integer representable as an int.
func collectionSize(x interp.Value) (int, bool) {
	if n, ok := x.(int); ok {
		if n < 0 {
			return 0, false
		}
		return n, true
	}
	v := reflect.ValueOf(x)
	var n uint64
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = uint64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n = v.Uint()
	default:
		return 0, false
	}
	if n > math.MaxInt {
		return 0, false
	}
	return int(n), true
}

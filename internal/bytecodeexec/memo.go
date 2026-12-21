package bytecodeexec

import (
	"encoding/binary"
	"reflect"
	"slices"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/memo"
	"github.com/goplus/ixgo/internal/obj"
)

const memoCacheLimit = 4096

// MemoCode wraps boxed dispatch without changing instruction or block PCs.
type MemoCode struct {
	Body   Code
	slot   int
	output int // negative for scalar results
	state  bool
}

func NewScalarMemo(fn *interp.Function, body Code) *MemoCode {
	return NewAccumulatorMemo(fn, body, -1, false)
}

func NewAccumulatorMemo(fn *interp.Function, body Code, output int, state bool) *MemoCode {
	m := &MemoCode{Body: body, slot: len(fn.Stack), output: output, state: state}
	fn.Stack = append(fn.Stack, nil)
	return m
}

func (m *MemoCode) Run(fr *interp.Frame) {
	if fr.PC != 0 || fr.Block != 0 || fr.Pred != 0 || fr.Function.Interp.Exited() || fr.Cancellation().Canceled() {
		m.Body.Run(fr)
		return
	}
	if m.output < 0 {
		m.runScalar(fr)
	} else {
		m.runAccumulator(fr)
	}
}

func parentMemo(fr *interp.Frame) any {
	if caller := fr.Caller; caller != nil && caller.Function != nil {
		switch d := caller.Function.Dispatch.(type) {
		case *MemoCode:
			return caller.Stack[d.slot]
		case *NumericCode:
			if d.scalarMemo != nil {
				return caller.Stack[d.scalarMemo.slot]
			}
		}
	}
	return nil
}

type scalarMemo map[uint64][]interp.Value

func (m *MemoCode) runScalar(fr *interp.Frame) {
	s := fr.Stack
	n := fr.Function.Results
	if !memoNumber(reflect.ValueOf(s[n]), true) {
		m.Body.Run(fr)
		return
	}
	var cache scalarMemo
	if fr.Caller != nil && fr.Caller.Function == fr.Function {
		cache, _ = parentMemo(fr).(scalarMemo)
	}
	if cache == nil {
		cache = make(scalarMemo)
	}
	key := memo.ScalarKey(s[n])
	if result, ok := cache[key]; ok {
		copy(s[:n], result)
		interp.RunReturn0(fr)
		return
	}
	s[m.slot] = cache
	defer func() { s[m.slot] = nil }()
	m.Body.Run(fr)
	if fr.PC == obj.InvalidPC && len(cache) < memoCacheLimit {
		cache[key] = slices.Clone(s[:n])
	}
}

type accumulatorKey struct {
	fn     *interp.Function
	inputs string
}

type accumulatorMemo struct {
	output   any // keep the accumulator alive and share only along its call tree
	values   map[accumulatorKey]uint64
	disabled bool
}

func (m *MemoCode) runAccumulator(fr *interp.Frame) {
	s := fr.Stack
	out := reflect.ValueOf(s[m.output])
	cache, _ := parentMemo(fr).(*accumulatorMemo)
	if cache != nil && cache.disabled {
		// Propagate disabled state through descendants as well.
		s[m.slot] = cache
		defer func() { s[m.slot] = nil }()
		m.Body.Run(fr)
		return
	}
	if out.Kind() != reflect.Pointer || out.IsNil() || !memoNumber(out.Elem(), m.state) {
		m.Body.Run(fr)
		return
	}
	if cache == nil || cache.output != s[m.output] {
		cache = &accumulatorMemo{output: s[m.output], values: make(map[accumulatorKey]uint64)}
	}
	s[m.slot] = cache
	defer func() { s[m.slot] = nil }()
	var buf [32]byte
	keys := buf[:0]
	for j, arg := range s[:fr.Function.Args] {
		if j == m.output && !m.state {
			continue
		}
		v := reflect.ValueOf(arg)
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				m.Body.Run(fr)
				return
			}
			if j != m.output && overlap(out, v) {
				cache.disabled = true
				m.Body.Run(fr)
				return
			}
			v = v.Elem()
		}
		if !memoNumber(v, m.state) {
			m.Body.Run(fr)
			return
		}
		keys = binary.LittleEndian.AppendUint64(keys, memo.ValueBits(v))
	}
	key := accumulatorKey{fr.Function, string(keys)}
	end, hit := cache.values[key]
	if hit {
		if !m.state {
			end += memo.IntegerBits(out.Elem())
		}
		memo.SetScalarBits(out.Elem(), end)
		interp.RunReturn0(fr)
		return
	}
	var start uint64
	if !m.state {
		start = memo.IntegerBits(out.Elem())
	}
	m.Body.Run(fr)
	if fr.PC == obj.InvalidPC && !cache.disabled && len(cache.values) < memoCacheLimit {
		cache.values[key] = memo.ValueBits(out.Elem()) - start
	}
}

func overlap(a, b reflect.Value) bool {
	x, y := a.Pointer(), b.Pointer()
	return (x >= y && x-y < b.Type().Elem().Size()) || (y >= x && y-x < a.Type().Elem().Size())
}

func memoNumber(v reflect.Value, floats bool) bool {
	k := v.Kind()
	return (k >= reflect.Int && k <= reflect.Uintptr) || (floats && (k == reflect.Float32 || k == reflect.Float64))
}

// EnableScalarMemo keeps scalar self-recursion in unboxed dispatch. Numeric
// callers enter with a fresh cache; self-calls share it with their caller.
func (p *NumericCode) EnableScalarMemo(fn *interp.Function) {
	if len(p.Args) == 0 || len(p.Results) == 0 || !memoNumber(reflect.Zero(p.Args[0]), true) {
		return
	}
	for _, typ := range p.Results {
		if typ != p.Args[0] {
			return
		}
	}
	p.scalarMemo = NewScalarMemo(fn, p.Fallback)
}

func (p *NumericCode) runFallback(fr *interp.Frame) {
	if p.scalarMemo != nil {
		p.scalarMemo.Run(fr)
	} else {
		p.Fallback.Run(fr)
	}
}

type numericMemo map[uint64][]uint64

func (cache numericMemo) save(key uint64, returns []obj.Register, regs []uint64) {
	result := make([]uint64, len(returns))
	for j, r := range returns {
		result[j] = regs[r]
	}
	cache[key] = result
}

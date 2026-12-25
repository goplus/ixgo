package interp

import (
	"fmt"
	"math"

	"github.com/goplus/ixgo/internal/directfunc"
	"github.com/goplus/ixgo/internal/obj"
)

func callDirectFunc0Float64(state any) float64 {
	v := state.(*functionValue)
	return v.Function.CallValues0Float64(v.Env)
}

func callDirectFunc1Float64(state any, a0 any) float64 {
	v := state.(*functionValue)
	return v.Function.CallValues1Float64(a0, v.Env)
}

func callDirectFunc2Float64(state any, a0, a1 any) float64 {
	v := state.(*functionValue)
	return v.Function.CallValues2Float64(a0, a1, v.Env)
}

func callDirectFunc3Float64(state any, a0, a1, a2 any) float64 {
	v := state.(*functionValue)
	return v.Function.CallValues3Float64(a0, a1, a2, v.Env)
}

func callDirectFunc0Int(state any) int {
	v := state.(*functionValue)
	return v.Function.CallValues0Int(v.Env)
}

func callDirectFunc1Int(state any, a0 any) int {
	v := state.(*functionValue)
	return v.Function.CallValues1Int(a0, v.Env)
}

func callDirectFunc2Int(state any, a0, a1 any) int {
	v := state.(*functionValue)
	return v.Function.CallValues2Int(a0, a1, v.Env)
}

func callDirectFunc3Int(state any, a0, a1, a2 any) int {
	v := state.(*functionValue)
	return v.Function.CallValues3Int(a0, a1, a2, v.Env)
}

func callDirectFunc0Bool(state any) bool {
	v := state.(*functionValue)
	return v.Function.CallValues0Bool(v.Env)
}

func callDirectFunc1Bool(state any, a0 any) bool {
	v := state.(*functionValue)
	return v.Function.CallValues1Bool(a0, v.Env)
}

func callDirectFunc2Bool(state any, a0, a1 any) bool {
	v := state.(*functionValue)
	return v.Function.CallValues2Bool(a0, a1, v.Env)
}

func callDirectFunc3Bool(state any, a0, a1, a2 any) bool {
	v := state.(*functionValue)
	return v.Function.CallValues3Bool(a0, a1, a2, v.Env)
}

var directFuncCalls = &directfunc.Calls{
	Call:  callDirectFunc,
	Call1: callDirectFunc1,
	Call2: callDirectFunc2,
	Call3: callDirectFunc3,
	Call4: callDirectFunc4,

	Call0Float64: callDirectFunc0Float64,
	Call1Float64: callDirectFunc1Float64,
	Call2Float64: callDirectFunc2Float64,
	Call3Float64: callDirectFunc3Float64,
	Call0Int:     callDirectFunc0Int,
	Call1Int:     callDirectFunc1Int,
	Call2Int:     callDirectFunc2Int,
	Call3Int:     callDirectFunc3Int,
	Call0Bool:    callDirectFunc0Bool,
	Call1Bool:    callDirectFunc1Bool,
	Call2Bool:    callDirectFunc2Bool,
	Call3Bool:    callDirectFunc3Bool,
}

// callRaw runs a single-result callback and returns its scalar result as raw
// bits when the dispatcher supports an unboxed handoff.
func (i *Interp) callRaw(caller *Frame, f *Function, a0, a1, a2 Value, n int, env []Value) (bits uint64, raw bool, result Value) {
	if caller.DeferID != 0 {
		defer i.trackDeferFrame(caller)
	}
	fr := f.AllocFrame(caller)
	switch n {
	case 0:
	case 1:
		if f.Args > 0 {
			fr.Stack[f.Results] = a0
		}
	case 2:
		if f.Args > 0 {
			fr.Stack[f.Results] = a0
		}
		if f.Args > 1 {
			fr.Stack[f.Results+1] = a1
		}
	case 3:
		if f.Args > 0 {
			fr.Stack[f.Results] = a0
		}
		if f.Args > 1 {
			fr.Stack[f.Results+1] = a1
		}
		if f.Args > 2 {
			fr.Stack[f.Results+2] = a2
		}
	}
	if f.Env != 0 {
		copyCallValues(fr.Stack[f.Results+f.Args:f.Results+f.Args+f.Env], env)
	}
	if f.RunMode == RunNormal && f.Results == 1 {
		if rawDispatch, ok := f.Dispatch.(RawScalarDispatch); ok {
			if b, done := rawDispatch.RunScalar(fr); done {
				f.DeleteFrame(caller, fr)
				return b, true, nil
			}
		}
	}
	if f.Dispatch != nil {
		f.RunDispatch(fr)
	} else {
		f.Run(fr)
	}
	if fr.PC == obj.InvalidPC && f.Results == 1 {
		result = fr.Stack[0]
	}
	f.DeleteFrame(caller, fr)
	return 0, false, result
}

// typedCallbackResult enforces the typed directfunc boundary. A normal
// single-result callback stores its concrete result in Stack[0]; a mismatch
// (including nil from an interrupted call) is an invariant violation rather
// than a zero value.
func typedCallbackResult[T any](name string, v Value) T {
	if x, ok := v.(T); ok {
		return x
	}
	var zero T
	if v == nil {
		panic(fmt.Sprintf("ixgo: %s callback returned no value, want %T", name, zero))
	}
	panic(fmt.Sprintf("ixgo: %s callback returned %T, want %T", name, v, zero))
}

func (f *Function) CallValues0Float64(env []Value) float64 {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, nil, nil, nil, 0, env)
	if raw {
		return math.Float64frombits(bits)
	}
	return typedCallbackResult[float64]("float64", v)
}

func (f *Function) CallValues1Float64(a0 Value, env []Value) float64 {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, nil, nil, 1, env)
	if raw {
		return math.Float64frombits(bits)
	}
	return typedCallbackResult[float64]("float64", v)
}

func (f *Function) CallValues2Float64(a0, a1 Value, env []Value) float64 {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, nil, 2, env)
	if raw {
		return math.Float64frombits(bits)
	}
	return typedCallbackResult[float64]("float64", v)
}

func (f *Function) CallValues3Float64(a0, a1, a2 Value, env []Value) float64 {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, a2, 3, env)
	if raw {
		return math.Float64frombits(bits)
	}
	return typedCallbackResult[float64]("float64", v)
}

func (f *Function) CallValues0Int(env []Value) int {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, nil, nil, nil, 0, env)
	if raw {
		return int(bits)
	}
	return typedCallbackResult[int]("int", v)
}

func (f *Function) CallValues1Int(a0 Value, env []Value) int {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, nil, nil, 1, env)
	if raw {
		return int(bits)
	}
	return typedCallbackResult[int]("int", v)
}

func (f *Function) CallValues2Int(a0, a1 Value, env []Value) int {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, nil, 2, env)
	if raw {
		return int(bits)
	}
	return typedCallbackResult[int]("int", v)
}

func (f *Function) CallValues3Int(a0, a1, a2 Value, env []Value) int {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, a2, 3, env)
	if raw {
		return int(bits)
	}
	return typedCallbackResult[int]("int", v)
}

func (f *Function) CallValues0Bool(env []Value) bool {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, nil, nil, nil, 0, env)
	if raw {
		return bits != 0
	}
	return typedCallbackResult[bool]("bool", v)
}

func (f *Function) CallValues1Bool(a0 Value, env []Value) bool {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, nil, nil, 1, env)
	if raw {
		return bits != 0
	}
	return typedCallbackResult[bool]("bool", v)
}

func (f *Function) CallValues2Bool(a0, a1 Value, env []Value) bool {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, nil, 2, env)
	if raw {
		return bits != 0
	}
	return typedCallbackResult[bool]("bool", v)
}

func (f *Function) CallValues3Bool(a0, a1, a2 Value, env []Value) bool {
	i := f.Interp
	defer unwrapCallbackPanic()
	bits, raw, v := i.callRaw(i.callbackCaller(), f, a0, a1, a2, 3, env)
	if raw {
		return bits != 0
	}
	return typedCallbackResult[bool]("bool", v)
}

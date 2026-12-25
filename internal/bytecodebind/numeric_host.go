package bytecodebind

import (
	"math"
	"reflect"

	ex "github.com/goplus/ixgo/internal/bytecodeexec"
)

var (
	hostIntType     = reflect.TypeFor[int]()
	hostFloat64Type = reflect.TypeFor[float64]()
)

type hostScalarKind uint8

const (
	hostVoid hostScalarKind = iota
	hostInt
	hostFloat64
)

func hostScalarOf(t reflect.Type) (hostScalarKind, bool) {
	switch t {
	case nil:
		return hostVoid, true
	case hostIntType:
		return hostInt, true
	case hostFloat64Type:
		return hostFloat64, true
	}
	return 0, false
}

// hostSig identifies a scalar host signature without bit-packed magic keys.
type hostSig struct {
	arity  int
	result hostScalarKind
	a0, a1 hostScalarKind
}

// bindNumericHostCall builds an unboxed call for host functions with zero, one,
// or two int/float64 arguments and an int, float64, or void result. Unsupported
// signatures return false, rejecting the enclosing numeric plan.
func bindNumericHostCall(host reflect.Value, result reflect.Type, args []reflect.Type) (ex.NumericHostCall, bool) {
	if len(args) > 2 {
		return nil, false
	}
	res, ok := hostScalarOf(result)
	if !ok {
		return nil, false
	}
	sig := hostSig{arity: len(args), result: res}
	switch len(args) {
	case 1:
		kind, ok := hostScalarOf(args[0])
		if !ok {
			return nil, false
		}
		sig.a0 = kind
	case 2:
		kind0, ok := hostScalarOf(args[0])
		if !ok {
			return nil, false
		}
		kind1, ok := hostScalarOf(args[1])
		if !ok {
			return nil, false
		}
		sig.a0, sig.a1 = kind0, kind1
	}
	fn := host.Interface()
	switch sig {
	case hostSig{arity: 0, result: hostVoid}:
		f, ok := fn.(func())
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			f()
			return 0
		}, true
	case hostSig{arity: 0, result: hostInt}:
		f, ok := fn.(func() int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			return uint64(f())
		}, true
	case hostSig{arity: 0, result: hostFloat64}:
		f, ok := fn.(func() float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			return math.Float64bits(f())
		}, true
	case hostSig{arity: 1, result: hostVoid, a0: hostInt}:
		f, ok := fn.(func(int))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			f(a0)
			return 0
		}, true
	case hostSig{arity: 1, result: hostInt, a0: hostInt}:
		f, ok := fn.(func(int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			return uint64(f(a0))
		}, true
	case hostSig{arity: 1, result: hostFloat64, a0: hostInt}:
		f, ok := fn.(func(int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			return math.Float64bits(f(a0))
		}, true
	case hostSig{arity: 1, result: hostVoid, a0: hostFloat64}:
		f, ok := fn.(func(float64))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			f(a0)
			return 0
		}, true
	case hostSig{arity: 1, result: hostInt, a0: hostFloat64}:
		f, ok := fn.(func(float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			return uint64(f(a0))
		}, true
	case hostSig{arity: 1, result: hostFloat64, a0: hostFloat64}:
		f, ok := fn.(func(float64) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			return math.Float64bits(f(a0))
		}, true
	case hostSig{arity: 2, result: hostVoid, a0: hostInt, a1: hostInt}:
		f, ok := fn.(func(int, int))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := int(x1)
			f(a0, a1)
			return 0
		}, true
	case hostSig{arity: 2, result: hostInt, a0: hostInt, a1: hostInt}:
		f, ok := fn.(func(int, int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := int(x1)
			return uint64(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostFloat64, a0: hostInt, a1: hostInt}:
		f, ok := fn.(func(int, int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := int(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostVoid, a0: hostInt, a1: hostFloat64}:
		f, ok := fn.(func(int, float64))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := math.Float64frombits(x1)
			f(a0, a1)
			return 0
		}, true
	case hostSig{arity: 2, result: hostInt, a0: hostInt, a1: hostFloat64}:
		f, ok := fn.(func(int, float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := math.Float64frombits(x1)
			return uint64(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostFloat64, a0: hostInt, a1: hostFloat64}:
		f, ok := fn.(func(int, float64) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := math.Float64frombits(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostVoid, a0: hostFloat64, a1: hostInt}:
		f, ok := fn.(func(float64, int))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := int(x1)
			f(a0, a1)
			return 0
		}, true
	case hostSig{arity: 2, result: hostInt, a0: hostFloat64, a1: hostInt}:
		f, ok := fn.(func(float64, int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := int(x1)
			return uint64(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostFloat64, a0: hostFloat64, a1: hostInt}:
		f, ok := fn.(func(float64, int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := int(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostVoid, a0: hostFloat64, a1: hostFloat64}:
		f, ok := fn.(func(float64, float64))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := math.Float64frombits(x1)
			f(a0, a1)
			return 0
		}, true
	case hostSig{arity: 2, result: hostInt, a0: hostFloat64, a1: hostFloat64}:
		f, ok := fn.(func(float64, float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := math.Float64frombits(x1)
			return uint64(f(a0, a1))
		}, true
	case hostSig{arity: 2, result: hostFloat64, a0: hostFloat64, a1: hostFloat64}:
		f, ok := fn.(func(float64, float64) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := math.Float64frombits(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	}
	return nil, false
}

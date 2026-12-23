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

// bindNumericHostCall builds an unboxed call for host functions with zero, one,
// or two int/float64 arguments and an int, float64, or void result. Unsupported
// signatures return false, rejecting the enclosing numeric plan.
func bindNumericHostCall(host reflect.Value, result reflect.Type, args []ex.NumericHostArg) (ex.NumericHostCall, bool) {
	if len(args) > 8 {
		return nil, false
	}
	res := 0
	switch result {
	case nil:
	case hostIntType:
		res = 1
	case hostFloat64Type:
		res = 2
	default:
		return nil, false
	}
	key := len(args)<<4 | res
	for i, arg := range args {
		switch arg.Type {
		case hostIntType:
			key |= 1 << (8 + 4*i)
		case hostFloat64Type:
			key |= 2 << (8 + 4*i)
		default:
			return nil, false
		}
	}
	fn := host.Interface()
	switch key {
	case 0: // func()
		f, ok := fn.(func())
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			f()
			return 0
		}, true
	case 1: // func() int
		f, ok := fn.(func() int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			return uint64(f())
		}, true
	case 2: // func() float64
		f, ok := fn.(func() float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			return math.Float64bits(f())
		}, true
	case 272: // func(int)
		f, ok := fn.(func(int))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			f(a0)
			return 0
		}, true
	case 273: // func(int) int
		f, ok := fn.(func(int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			return uint64(f(a0))
		}, true
	case 274: // func(int) float64
		f, ok := fn.(func(int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			return math.Float64bits(f(a0))
		}, true
	case 528: // func(float64)
		f, ok := fn.(func(float64))
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			f(a0)
			return 0
		}, true
	case 529: // func(float64) int
		f, ok := fn.(func(float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			return uint64(f(a0))
		}, true
	case 530: // func(float64) float64
		f, ok := fn.(func(float64) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			return math.Float64bits(f(a0))
		}, true
	case 4384: // func(int, int)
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
	case 4385: // func(int, int) int
		f, ok := fn.(func(int, int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := int(x1)
			return uint64(f(a0, a1))
		}, true
	case 4386: // func(int, int) float64
		f, ok := fn.(func(int, int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := int(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case 8480: // func(int, float64)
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
	case 8481: // func(int, float64) int
		f, ok := fn.(func(int, float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := math.Float64frombits(x1)
			return uint64(f(a0, a1))
		}, true
	case 8482: // func(int, float64) float64
		f, ok := fn.(func(int, float64) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := int(x0)
			a1 := math.Float64frombits(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case 4640: // func(float64, int)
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
	case 4641: // func(float64, int) int
		f, ok := fn.(func(float64, int) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := int(x1)
			return uint64(f(a0, a1))
		}, true
	case 4642: // func(float64, int) float64
		f, ok := fn.(func(float64, int) float64)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := int(x1)
			return math.Float64bits(f(a0, a1))
		}, true
	case 8736: // func(float64, float64)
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
	case 8737: // func(float64, float64) int
		f, ok := fn.(func(float64, float64) int)
		if !ok {
			return nil, false
		}
		return func(x0, x1 uint64) uint64 {
			a0 := math.Float64frombits(x0)
			a1 := math.Float64frombits(x1)
			return uint64(f(a0, a1))
		}, true
	case 8738: // func(float64, float64) float64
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

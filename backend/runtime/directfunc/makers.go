// Package directfunc registers ixgo's built-in DirectFunc callback makers.
// The ixgo package imports this package by default. Hosts can customize
// signatures and result types through github.com/goplus/ixgo/directfunc.
package directfunc

import (
	"reflect"

	intdirect "github.com/goplus/ixgo/internal/directfunc"
)

// Val is the payload embedded as the first field of a built-in DirectFunc
// method receiver.
type Val = intdirect.Val

// Common callback signatures are built in so bound entries avoid reflect.MakeFunc
// even when the host does not register a maker explicitly.

type fIntInt struct{ Val }

func (f fIntInt) call(a int) int { return f.Call1Int(a) }

type fIntFloat64 struct{ Val }

func (f fIntFloat64) call(a int) float64 { return f.Call1Float64(a) }

type fIntBool struct{ Val }

func (f fIntBool) call(a int) bool { return f.Call1Bool(a) }

type fIntString struct{ Val }

func (f fIntString) call(a int) string { return f.Call1(a).(string) }

type fIntVoid struct{ Val }

func (f fIntVoid) call(a int) { f.CallDiscard1(a) }

type fInt64Int64 struct{ Val }

func (f fInt64Int64) call(a int64) int64 { return f.Call1(a).(int64) }

type fFloat64Float64 struct{ Val }

func (f fFloat64Float64) call(a float64) float64 { return f.Call1Float64(a) }

type fFloat64Int struct{ Val }

func (f fFloat64Int) call(a float64) int { return f.Call1Int(a) }

type fFloat64Bool struct{ Val }

func (f fFloat64Bool) call(a float64) bool { return f.Call1Bool(a) }

type fFloat64Void struct{ Val }

func (f fFloat64Void) call(a float64) { f.CallDiscard1(a) }

type fStringString struct{ Val }

func (f fStringString) call(a string) string { return f.Call1(a).(string) }

type fStringVoid struct{ Val }

func (f fStringVoid) call(a string) { f.CallDiscard1(a) }

type fIntIntInt struct{ Val }

func (f fIntIntInt) call(a, b int) int { return f.Call2Int(a, b) }

type fIntIntFloat64 struct{ Val }

func (f fIntIntFloat64) call(a, b int) float64 { return f.Call2Float64(a, b) }

type fIntIntBool struct{ Val }

func (f fIntIntBool) call(a, b int) bool { return f.Call2Bool(a, b) }

type fIntIntVoid struct{ Val }

func (f fIntIntVoid) call(a, b int) { f.CallDiscard2(a, b) }

type fFloat64Float64Float64 struct{ Val }

func (f fFloat64Float64Float64) call(a, b float64) float64 { return f.Call2Float64(a, b) }

type fFloat64Float64Bool struct{ Val }

func (f fFloat64Float64Bool) call(a, b float64) bool { return f.Call2Bool(a, b) }

type fFloat64Float64Void struct{ Val }

func (f fFloat64Float64Void) call(a, b float64) { f.CallDiscard2(a, b) }

type fStringStringString struct{ Val }

func (f fStringStringString) call(a, b string) string { return f.Call2(a, b).(string) }

type fIntIntIntInt struct{ Val }

func (f fIntIntIntInt) call(a, b, c int) int { return f.Call3Int(a, b, c) }

type fFloat64Float64Float64Float64 struct{ Val }

func (f fFloat64Float64Float64Float64) call(a, b, c float64) float64 {
	return f.Call3Float64(a, b, c)
}

type fIntStringStringString struct{ Val }

func (f fIntStringStringString) call(a int, b, c string) string {
	return f.Call3(a, b, c).(string)
}

type fZeroResult[T any] struct {
	Val
	eval func(Val) T
}

func (f fZeroResult[T]) call() T { return f.eval(f.Val) }

func zeroValue[T any](v Val) T {
	r := v.Call()
	if r == nil {
		var zero T
		return zero
	}
	return r.(T)
}

func zeroBool(v Val) bool       { return v.Call0Bool() }
func zeroInt(v Val) int         { return v.Call0Int() }
func zeroFloat64(v Val) float64 { return v.Call0Float64() }

func registerMaker[F any](fn func(Val) reflect.Value) {
	intdirect.RegisterDefault(reflect.TypeFor[F](), func(v Val) reflect.Value { return fn(v) })
}

func registerZeroResult[T any](eval func(Val) T) {
	registerMaker[func() T](func(v Val) reflect.Value {
		return reflect.ValueOf(fZeroResult[T]{Val: v, eval: eval}.call)
	})
}

func init() {
	if !intdirect.DirectMakers {
		return
	}
	registerZeroResult[bool](zeroBool)
	registerZeroResult[int](zeroInt)
	registerZeroResult[int64](zeroValue[int64])
	registerZeroResult[float64](zeroFloat64)
	registerZeroResult[string](zeroValue[string])
	registerZeroResult[error](zeroValue[error])
	registerZeroResult[int8](zeroValue[int8])
	registerZeroResult[int16](zeroValue[int16])
	registerZeroResult[int32](zeroValue[int32])
	registerZeroResult[uint](zeroValue[uint])
	registerZeroResult[uint8](zeroValue[uint8])
	registerZeroResult[uint16](zeroValue[uint16])
	registerZeroResult[uint32](zeroValue[uint32])
	registerZeroResult[uint64](zeroValue[uint64])
	registerZeroResult[uintptr](zeroValue[uintptr])
	registerZeroResult[float32](zeroValue[float32])
	registerMaker[func(int) int](func(v Val) reflect.Value { return reflect.ValueOf(fIntInt{v}.call) })
	registerMaker[func(int) float64](func(v Val) reflect.Value { return reflect.ValueOf(fIntFloat64{v}.call) })
	registerMaker[func(int) bool](func(v Val) reflect.Value { return reflect.ValueOf(fIntBool{v}.call) })
	registerMaker[func(int) string](func(v Val) reflect.Value { return reflect.ValueOf(fIntString{v}.call) })
	registerMaker[func(int)](func(v Val) reflect.Value { return reflect.ValueOf(fIntVoid{v}.call) })
	registerMaker[func(int64) int64](func(v Val) reflect.Value { return reflect.ValueOf(fInt64Int64{v}.call) })
	registerMaker[func(float64) float64](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Float64{v}.call) })
	registerMaker[func(float64) int](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Int{v}.call) })
	registerMaker[func(float64) bool](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Bool{v}.call) })
	registerMaker[func(float64)](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Void{v}.call) })
	registerMaker[func(string) string](func(v Val) reflect.Value { return reflect.ValueOf(fStringString{v}.call) })
	registerMaker[func(string)](func(v Val) reflect.Value { return reflect.ValueOf(fStringVoid{v}.call) })
	registerMaker[func(int, int) int](func(v Val) reflect.Value { return reflect.ValueOf(fIntIntInt{v}.call) })
	registerMaker[func(int, int) float64](func(v Val) reflect.Value { return reflect.ValueOf(fIntIntFloat64{v}.call) })
	registerMaker[func(int, int) bool](func(v Val) reflect.Value { return reflect.ValueOf(fIntIntBool{v}.call) })
	registerMaker[func(int, int)](func(v Val) reflect.Value { return reflect.ValueOf(fIntIntVoid{v}.call) })
	registerMaker[func(float64, float64) float64](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Float64Float64{v}.call) })
	registerMaker[func(float64, float64) bool](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Float64Bool{v}.call) })
	registerMaker[func(float64, float64)](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Float64Void{v}.call) })
	registerMaker[func(string, string) string](func(v Val) reflect.Value { return reflect.ValueOf(fStringStringString{v}.call) })
	registerMaker[func(int, int, int) int](func(v Val) reflect.Value { return reflect.ValueOf(fIntIntIntInt{v}.call) })
	registerMaker[func(float64, float64, float64) float64](func(v Val) reflect.Value { return reflect.ValueOf(fFloat64Float64Float64Float64{v}.call) })
	registerMaker[func(int, string, string) string](func(v Val) reflect.Value { return reflect.ValueOf(fIntStringStringString{v}.call) })
}

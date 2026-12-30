package directfunc

import (
	"reflect"

	"github.com/visualfc/funcval"
)

// Calls holds the entry points used to invoke an interpreted callback. Fixed
// arity entries avoid allocating an argument slice on every direct call, and
// scalar result entries avoid boxing numeric results into an interface.
type Calls struct {
	Call  func(any, []any, bool) any
	Call1 func(any, any, bool) any
	Call2 func(any, any, any, bool) any
	Call3 func(any, any, any, any, bool) any
	Call4 func(any, any, any, any, any, bool) any

	Call0Float64 func(any) float64
	Call1Float64 func(any, any) float64
	Call2Float64 func(any, any, any) float64
	Call3Float64 func(any, any, any, any) float64
	Call0Int     func(any) int
	Call1Int     func(any, any) int
	Call2Int     func(any, any, any) int
	Call3Int     func(any, any, any, any) int
	Call0Bool    func(any) bool
	Call1Bool    func(any, any) bool
	Call2Bool    func(any, any, any) bool
	Call3Bool    func(any, any, any, any) bool
}

// Val is the first field of a DirectFunc method receiver.
type Val struct {
	state any
	calls *Calls
}

func New(state any, calls *Calls) Val {
	return Val{state: state, calls: calls}
}

func (v Val) requireCalls() *Calls {
	if v.calls == nil {
		panic("directfunc: Val has no Calls")
	}
	return v.calls
}

func (v Val) Call(args ...any) any {
	c := v.requireCalls()
	if c.Call == nil {
		panic("directfunc: Calls.Call is nil")
	}
	return c.Call(v.state, args, false)
}

func (v Val) CallDiscard(args ...any) {
	c := v.requireCalls()
	if c.Call == nil {
		panic("directfunc: Calls.Call is nil")
	}
	c.Call(v.state, args, true)
}

func (v Val) Call1(a0 any) any {
	if v.calls != nil && v.calls.Call1 != nil {
		return v.calls.Call1(v.state, a0, false)
	}
	return v.Call(a0)
}

func (v Val) Call2(a0, a1 any) any {
	if v.calls != nil && v.calls.Call2 != nil {
		return v.calls.Call2(v.state, a0, a1, false)
	}
	return v.Call(a0, a1)
}

func (v Val) Call3(a0, a1, a2 any) any {
	if v.calls != nil && v.calls.Call3 != nil {
		return v.calls.Call3(v.state, a0, a1, a2, false)
	}
	return v.Call(a0, a1, a2)
}

func (v Val) Call4(a0, a1, a2, a3 any) any {
	if v.calls != nil && v.calls.Call4 != nil {
		return v.calls.Call4(v.state, a0, a1, a2, a3, false)
	}
	return v.Call(a0, a1, a2, a3)
}

func (v Val) CallDiscard1(a0 any) {
	if v.calls != nil && v.calls.Call1 != nil {
		v.calls.Call1(v.state, a0, true)
		return
	}
	v.CallDiscard(a0)
}

func (v Val) CallDiscard2(a0, a1 any) {
	if v.calls != nil && v.calls.Call2 != nil {
		v.calls.Call2(v.state, a0, a1, true)
		return
	}
	v.CallDiscard(a0, a1)
}

func (v Val) CallDiscard3(a0, a1, a2 any) {
	if v.calls != nil && v.calls.Call3 != nil {
		v.calls.Call3(v.state, a0, a1, a2, true)
		return
	}
	v.CallDiscard(a0, a1, a2)
}

func (v Val) CallDiscard4(a0, a1, a2, a3 any) {
	if v.calls != nil && v.calls.Call4 != nil {
		v.calls.Call4(v.state, a0, a1, a2, a3, true)
		return
	}
	v.CallDiscard(a0, a1, a2, a3)
}

func (v Val) Call0Float64() float64 {
	if v.calls != nil && v.calls.Call0Float64 != nil {
		return v.calls.Call0Float64(v.state)
	}
	return v.Call().(float64)
}

func (v Val) Call1Float64(a0 any) float64 {
	if v.calls != nil && v.calls.Call1Float64 != nil {
		return v.calls.Call1Float64(v.state, a0)
	}
	return v.Call1(a0).(float64)
}

func (v Val) Call2Float64(a0, a1 any) float64 {
	if v.calls != nil && v.calls.Call2Float64 != nil {
		return v.calls.Call2Float64(v.state, a0, a1)
	}
	return v.Call2(a0, a1).(float64)
}

func (v Val) Call3Float64(a0, a1, a2 any) float64 {
	if v.calls != nil && v.calls.Call3Float64 != nil {
		return v.calls.Call3Float64(v.state, a0, a1, a2)
	}
	return v.Call3(a0, a1, a2).(float64)
}

func (v Val) Call0Int() int {
	if v.calls != nil && v.calls.Call0Int != nil {
		return v.calls.Call0Int(v.state)
	}
	return v.Call().(int)
}

func (v Val) Call1Int(a0 any) int {
	if v.calls != nil && v.calls.Call1Int != nil {
		return v.calls.Call1Int(v.state, a0)
	}
	return v.Call1(a0).(int)
}

func (v Val) Call2Int(a0, a1 any) int {
	if v.calls != nil && v.calls.Call2Int != nil {
		return v.calls.Call2Int(v.state, a0, a1)
	}
	return v.Call2(a0, a1).(int)
}

func (v Val) Call3Int(a0, a1, a2 any) int {
	if v.calls != nil && v.calls.Call3Int != nil {
		return v.calls.Call3Int(v.state, a0, a1, a2)
	}
	return v.Call3(a0, a1, a2).(int)
}

func (v Val) Call0Bool() bool {
	if v.calls != nil && v.calls.Call0Bool != nil {
		return v.calls.Call0Bool(v.state)
	}
	return v.Call().(bool)
}

func (v Val) Call1Bool(a0 any) bool {
	if v.calls != nil && v.calls.Call1Bool != nil {
		return v.calls.Call1Bool(v.state, a0)
	}
	return v.Call1(a0).(bool)
}

func (v Val) Call2Bool(a0, a1 any) bool {
	if v.calls != nil && v.calls.Call2Bool != nil {
		return v.calls.Call2Bool(v.state, a0, a1)
	}
	return v.Call2(a0, a1).(bool)
}

func (v Val) Call3Bool(a0, a1, a2 any) bool {
	if v.calls != nil && v.calls.Call3Bool != nil {
		return v.calls.Call3Bool(v.state, a0, a1, a2)
	}
	return v.Call3(a0, a1, a2).(bool)
}

func (v Val) State() any { return v.state }

type voidFunc struct{ Val }

func (v voidFunc) run() { v.CallDiscard() }

var voidType = reflect.TypeFor[func()]()

// LLGo may emit a distinct method wrapper at each method-value expression.
func makeVoid(v Val) reflect.Value { return reflect.ValueOf(voidFunc{v}.run) }

var voidPC = makeVoid(Val{}).Pointer()

// Make returns the bound function and whether its state can be decoded.
func Make(typ reflect.Type, v Val) (reflect.Value, bool) {
	if e, ok := loadSnapshot().makers[typ]; ok {
		return e.maker(v), e.pc != 0
	}
	if typ == voidType && Supported {
		return makeVoid(v), funcval.IsSupport
	}
	return reflect.Value{}, false
}

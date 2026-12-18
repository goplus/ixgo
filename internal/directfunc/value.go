package directfunc

import "reflect"

// Val is the first field of a DirectFunc method receiver.
type Val struct {
	state any
	call  func(any, []any, bool) any
}

func New(state any, call func(any, []any, bool) any) Val {
	return Val{state: state, call: call}
}

func (v Val) Call(args ...any) any { return v.call(v.state, args, false) }

func (v Val) CallDiscard(args ...any) { v.call(v.state, args, true) }

func (v Val) State() any { return v.state }

type voidFunc struct{ Val }

func (v voidFunc) run() { v.CallDiscard() }

var voidType = reflect.TypeFor[func()]()
var voidPC = reflect.ValueOf(voidFunc{}.run).Pointer()

func Make(typ reflect.Type, v Val) (reflect.Value, bool) {
	if typ == voidType {
		return reflect.ValueOf(voidFunc{v}.run), true
	}
	if maker, ok := lookup(typ); ok {
		return maker(v), true
	}
	return reflect.Value{}, false
}

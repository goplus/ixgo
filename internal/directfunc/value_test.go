package directfunc

import (
	"reflect"
	"strings"
	"testing"
)

func TestValNilCallsPanicMessage(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("zero Val Call1 did not panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "directfunc") {
			t.Fatalf("zero Val panic = %#v, want descriptive directfunc error", r)
		}
	}()
	Val{}.Call1(1)
}

type customVoidFn struct{ Val }

func (f customVoidFn) run() { f.CallDiscard() }

func TestMakeCustomFuncOverridesVoidBuiltin(t *testing.T) {
	t.Cleanup(IsolateForTest())
	typ := reflect.TypeFor[func()]()
	Register(typ, func(v Val) reflect.Value {
		return reflect.ValueOf(customVoidFn{v}.run)
	})
	discarded := false
	fn, decodable := Make(typ, New(nil, &Calls{Call: func(any, []any, bool) any {
		discarded = true
		return nil
	}}))
	if !fn.IsValid() {
		t.Fatal("Make(func()) did not find registration")
	}
	if decodable != ValidateUserMaker {
		t.Fatalf("decodable = %v, want %v", decodable, ValidateUserMaker)
	}
	fn.Interface().(func())()
	if !discarded {
		t.Fatal("Make(func()) used the built-in void wrapper instead of the custom registration")
	}
}

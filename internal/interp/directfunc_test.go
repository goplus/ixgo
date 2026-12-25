package interp

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo/internal/directfunc"
)

type registeredIntFunc struct{ directfunc.Val }

func (f registeredIntFunc) call(n int) int { return f.Call(n).(int) }

func newDirectFuncTestFunction(i *Interp) *Function {
	fn := i.ReserveFunction(1, 1, 1, 3)
	fn.Instructions = []Instruction{func(fr *Frame) {
		fr.Stack[0] = fr.Stack[1].(int) + fr.Stack[2].(int)
		RunReturn0(fr)
	}}
	return fn
}

func TestRegisteredDirectFunc(t *testing.T) {
	t.Cleanup(directfunc.IsolateForTest())
	typ := reflect.TypeFor[func(int) int]()
	directfunc.Register(typ, func(v directfunc.Val) reflect.Value {
		return reflect.ValueOf(registeredIntFunc{v}.call)
	})

	i := New(Config{})
	fn := newDirectFuncTestFunction(i)
	rv := fn.MakeFunction(typ, []Value{1})
	value := rv.Interface().(func(int) int)
	if got := value(41); got != 42 {
		t.Fatalf("registered direct function result = %d; want 42", got)
	}
	if c := i.interpretedFunction(rv, rv); c == nil {
		t.Fatal("registered direct function was not recognized")
	}
}

func TestTypedCallbackResultPanicsOnMismatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(*Function)
		want string
	}{
		{"float64", func(f *Function) { f.CallValues0Float64(nil) }, "want float64"},
		{"int", func(f *Function) { f.CallValues0Int(nil) }, "want int"},
		{"bool", func(f *Function) { f.CallValues0Bool(nil) }, "want bool"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := New(Config{})
			fn := i.ReserveFunction(1, 0, 0, 1)
			fn.Instructions = []Instruction{func(fr *Frame) {
				fr.Stack[0] = "wrong"
				RunReturn0(fr)
			}}
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("expected panic")
				}
				msg := fmt.Sprint(r)
				if !strings.Contains(msg, tc.want) || !strings.Contains(msg, "string") {
					t.Fatalf("panic = %q", msg)
				}
			}()
			tc.call(fn)
		})
	}
	t.Run("nil", func(t *testing.T) {
		i := New(Config{})
		fn := i.ReserveFunction(1, 0, 0, 1)
		fn.Instructions = []Instruction{func(fr *Frame) { RunReturn0(fr) }}
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic")
			}
			if msg := fmt.Sprint(r); !strings.Contains(msg, "no value") {
				t.Fatalf("panic = %q", msg)
			}
		}()
		fn.CallValues0Int(nil)
	})
}

func BenchmarkDirectFuncRegistration(b *testing.B) {
	typ := reflect.TypeFor[func(int) int]()
	for _, tc := range []struct {
		name       string
		registered bool
	}{
		{"registered", true},
		{"reflect_fallback", false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.Cleanup(directfunc.IsolateForTest())
			if tc.registered {
				directfunc.Register(typ, func(v directfunc.Val) reflect.Value {
					return reflect.ValueOf(registeredIntFunc{v}.call)
				})
			}
			i := New(Config{})
			fn := newDirectFuncTestFunction(i)
			b.ReportAllocs()
			b.ResetTimer()
			for n := 0; n < b.N; n++ {
				value := fn.MakeFunction(typ, []Value{1}).Interface().(func(int) int)
				if value(41) != 42 {
					b.Fatal("unexpected result")
				}
			}
		})
	}
}

//go:build !ixgo_legacy_stack

package ixgo

import (
	"reflect"
	"testing"

	"github.com/goplus/ixgo/reg"
)

func TestDirectFuncCompatibilityAPI(t *testing.T) {
	RegisterDirectFunc(reflect.TypeFor[func(int) int](), func(v DirectFuncVal) reflect.Value {
		return reflect.ValueOf(func(n int) int { return v.Call(n).(int) + 1 })
	})
	RegisterDirectFuncFor(func(v DirectFuncVal) func(int) int {
		return func(n int) int { return v.Call(n).(int) + 1 }
	})
}

func TestDirectCallCompatibilityAPI(t *testing.T) {
	var stack = []any{int(41), nil}
	ctx := reg.NewDirectCallContext(&stack, 1, []reg.Register{0})
	var legacy DirectCallContext = ctx
	if got := DirectCallArg[int](legacy, 0); got != 41 {
		t.Fatalf("DirectCallArg = %d, want 41", got)
	}
	var adapter DirectCallAdapter = func(c DirectCallContext) {
		c.SetResult(DirectCallArg[int](c, 0) + 1)
	}
	adapter(ctx)
	if got := stack[1]; got != 42 {
		t.Fatalf("SetResult = %v, want 42", got)
	}
}

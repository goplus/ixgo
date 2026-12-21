package bytecodeexec

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
	"github.com/goplus/ixgo/reg"
)

type invokeReceiverA int

func (v invokeReceiverA) Value() int { return int(v) }

type invokeReceiverB int

func (v invokeReceiverB) Value() int { return int(v) * 2 }

func TestInvokeCache(t *testing.T) {
	var lookups, version atomic.Uint64
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(0, 0, 0, 0)
	plan := &CallPlan{Method: "Value"}
	plan.BindInvoke(func(typ reflect.Type, _ string) (reg.DirectCallAdapter, bool) {
		lookups.Add(1)
		if typ == reflect.TypeFor[invokeReceiverA]() {
			return func(c reg.DirectCallContext) {
				c.SetResult(int(reg.DirectCallArg[invokeReceiverA](c, 0)))
			}, true
		}
		return nil, false
	}, version.Load)
	call := Instruction{Op: obj.OpCall, Call: plan, Target: 0, Result: 1, Args: []obj.Register{0}}
	check := func(recv interp.Value, want int) {
		t.Helper()
		fr := &interp.Frame{Function: fn, Stack: []interp.Value{recv, nil}}
		call.runSpecialCall(fr)
		if got := fr.Stack[1]; got != want {
			t.Errorf("Value(%v) = %v; want %d", recv, got, want)
		}
	}
	for j := 1; j <= 4; j++ {
		check(invokeReceiverA(j), j)
		check(invokeReceiverB(j), j*2)
	}
	if got := lookups.Load(); got != 2 {
		t.Fatalf("polymorphic call site performed %d lookups; want 2", got)
	}
	version.Add(1)
	check(invokeReceiverA(3), 3)
	check(invokeReceiverB(3), 6)
	if got := lookups.Load(); got != 4 {
		t.Fatalf("after invalidation performed %d lookups; want 4", got)
	}

	// Exercise concurrent cache fills with separate frames at the same call site.
	version.Add(1)
	var wg sync.WaitGroup
	for j := 1; j <= 8; j++ {
		wg.Go(func() {
			check(invokeReceiverA(j), j)
			check(invokeReceiverB(j), j*2)
		})
	}
	wg.Wait()
	before := lookups.Load()
	check(invokeReceiverA(7), 7)
	check(invokeReceiverB(7), 14)
	if got := lookups.Load(); got != before {
		t.Fatalf("warm site performed %d additional lookups", got-before)
	}
}

package bytecodeexec

import (
	"reflect"
	"runtime"

	"testing"
	"weak"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestCallRootsAfterRelease(t *testing.T) {
	for _, op := range []obj.Opcode{obj.OpCall, obj.OpGo, obj.OpDefer} {
		t.Run(op.String(), func(t *testing.T) {
			fn := interp.New(interp.Config{}).ReserveFunction(0, 0, 0, 1)
			fn.GCRegsForPC = func(int) []obj.Register { return []obj.Register{0} }
			fr := fn.NewFrame()
			root := new([64]byte)
			w := weak.Make(root)
			fr.Set(0, root)
			gate := make(chan struct{})
			observed := make(chan bool, 1)
			host := func() bool {
				if op == obj.OpCall {
					fr.Release()
				} else {
					<-gate
				}
				runtime.GC()
				live := w.Value() != nil
				observed <- live
				return live
			}
			code := Code{{Op: op, Host: reflect.ValueOf(host), Target: -1, DeferStack: -1, Call: &CallPlan{Roots: []obj.Register{0}}, Result: 0}}
			if op != obj.OpCall {
				code = append(code, Instruction{Op: obj.OpCall, Target: -1, Host: reflect.ValueOf(func() {
					fr.Release()
					close(gate)
				})})
				if op == obj.OpDefer {
					code = append(code, Instruction{Op: obj.OpRunDefers})
				}
			}
			code = append(code, Instruction{Op: obj.OpReturn})
			code.Run(fr)
			if op == obj.OpCall && fr.Get(0) != true {
				t.Errorf("unexpected call result: %v", fr.Get(0))
			}
			if !<-observed {
				t.Error("call root reclaimed after frame release")
			}
		})
	}
}

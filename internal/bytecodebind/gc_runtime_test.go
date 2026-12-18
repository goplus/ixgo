package bytecodebind

import (
	"reflect"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestGCPlanReleasesDeadRegistersAtRuntime(t *testing.T) {
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(0, 0, 0, 4)
	fn.Instructions = []interp.Instruction{func(fr *interp.Frame) {
		fr.Set(0, &struct{ Value int }{1})
		fr.Set(1, &struct{ Value int }{2})
		fr.Set(2, &struct{ Value int }{3})
		fr.Set(3, &struct{ Value int }{4})
		interp.RunReturn0(fr)
	}, interp.RunReturn0}
	plan := &bc.GCPlan{
		Registers: []obj.Register{0, 1, 2, 3},
		Blocks:    []bc.GCBlock{{LiveOut: []obj.Register{3}, Transfers: []bc.GCTransfer{{Def: 0}, {Def: -1}}}},
		Points:    []bc.GCPoint{{Block: 0, Instr: 0}, {Block: -1}},
	}
	bindGC(bc.Function{HasGC: true, GCPlan: plan}, fn)
	fr := fn.NewFrame()
	fr.Stack = []interp.Value{1, 2, 3, 4}
	fr.PC = 1
	fr.Release()
	if got := fr.Stack; !reflect.DeepEqual(got[:3], []interp.Value{nil, nil, nil}) || got[3] == nil {
		t.Fatalf("stack after runtime release = %v; want dead registers cleared and live register retained", got)
	}
}

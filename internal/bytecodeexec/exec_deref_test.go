package bytecodeexec

import (
	"go/token"
	"reflect"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestBoxedNumericDerefChecksRuntimeType(t *testing.T) {
	fn := interp.New(interp.Config{}).ReserveFunction(1, 2, 0, 4)
	run := func(value any) interp.Value {
		fr := fn.NewFrame()
		fr.Stack[0] = value
		code := Code{
			{
				Op:          obj.OpUnOp,
				Token:       token.ILLEGAL,
				Type:        reflect.TypeFor[int64](),
				OperandType: reflect.TypeFor[*int64](),
				Args:        []obj.Register{0},
				Result:      1,
			},
			{Op: obj.OpReturn, Args: []obj.Register{1}},
		}
		code.Run(fr)
		return fr.Stack[0]
	}
	want := int64(7)
	if got := run(&want); got != want {
		t.Fatalf("matching deref = %v (%T), want %v", got, got, want)
	}
	other := int32(9)
	if got := run(&other); got != other {
		t.Fatalf("mismatched deref = %v (%T), want %v", got, got, other)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("non-pointer deref did not raise a runtime error")
			}
		}()
		run(7)
	}()
}

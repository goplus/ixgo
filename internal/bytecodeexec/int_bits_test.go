package bytecodeexec

import (
	"go/token"
	"reflect"
	"runtime"
	"strconv"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestIntBitwiseDispatch(t *testing.T) {
	fn := &interp.Function{Interp: interp.New(interp.Config{})}
	for _, tc := range []struct {
		op         token.Token
		x, y, want int
	}{
		{token.AND, -2, 3, 2}, {token.OR, -4, 1, -3}, {token.XOR, -1, 3, -4}, {token.AND_NOT, -1, 3, -4},
		{token.SHL, -2, 2, -8}, {token.SHL, 1, strconv.IntSize, 0}, {token.SHR, -8, 2, -2}, {token.SHR, -8, strconv.IntSize, -1},
		{token.SHL, 1, -1, 0}, {token.SHR, 1, -1, 0},
	} {
		t.Run(tc.op.String(), func(t *testing.T) {
			fr := interp.Frame{Function: fn, Stack: []interp.Value{tc.x, tc.y}}
			typ := reflect.TypeFor[int]()
			code := Code{{Op: obj.OpBinOp, Token: tc.op, Args: []obj.Register{0, 1}, Result: 0, ScalarTypes: [2]reflect.Type{typ, typ}, ScalarResult: typ, Scalar: BindScalar(tc.op, reflect.Int, reflect.Int, false)}, {Op: obj.OpReturn}}
			if tc.y < 0 {
				defer func() {
					e, ok := recover().(runtime.Error)
					if !ok || e.Error() != "runtime error: negative shift amount" {
						t.Fatalf("expected negative shift panic, got %v", e)
					}
				}()
			}
			code.Run(&fr)
			if got := fr.Stack[0]; got != tc.want {
				t.Errorf("%d %v %d = %v; want %d", tc.x, tc.op, tc.y, got, tc.want)
			}
		})
	}
}

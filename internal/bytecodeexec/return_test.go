package bytecodeexec

import (
	"slices"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestReturnRegisters(t *testing.T) {
	fn := &interp.Function{Interp: interp.New(interp.Config{})}
	for _, tc := range []struct {
		name string
		src  []obj.Register
		want []interp.Value
	}{
		{"void", nil, []interp.Value{"a", nil, "c"}},
		{"single", []obj.Register{1}, []interp.Value{nil, nil, "c"}},
		{"swap", []obj.Register{1, 0}, []interp.Value{nil, "a", "c"}},
		{"duplicate", []obj.Register{2, 2}, []interp.Value{"c", "c", "c"}},
		{"rotate", []obj.Register{1, 2, 0}, []interp.Value{nil, "c", "a"}},
		{"four", []obj.Register{3, 0, 1, 2}, []interp.Value{"d", "a", nil, "c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := interp.Frame{Function: fn, Stack: []interp.Value{"a", nil, "c"}}
			if len(tc.src) == 4 {
				fr.Stack = append(fr.Stack, "d")
			}
			code := Code{{Op: obj.OpReturn, Args: tc.src}}
			code.Run(&fr)
			if fr.PC != obj.InvalidPC || !slices.Equal(fr.Stack, tc.want) {
				t.Fatalf("return: PC=%d stack=%v; want %v", fr.PC, fr.Stack, tc.want)
			}
		})
	}
}

func BenchmarkReturnRegisters(b *testing.B) {
	for _, tc := range []struct {
		name string
		src  []obj.Register
	}{{"void", nil}, {"single", []obj.Register{1}}, {"swap", []obj.Register{1, 0}}, {"rotate", []obj.Register{1, 2, 0}}} {
		b.Run(tc.name, func(b *testing.B) {
			fr := interp.Frame{Function: &interp.Function{Interp: interp.New(interp.Config{})}, Stack: []interp.Value{"a", "b", "c"}}
			code := Code{{Op: obj.OpReturn, Args: tc.src}}
			for b.Loop() {
				fr.PC = 0
				code.Run(&fr)
			}
		})
	}
}

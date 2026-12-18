package interp

import (
	"go/token"
	"reflect"
	"testing"
)

func TestRuntimeQueries(t *testing.T) {
	i := New(Config{})
	f := i.ReserveFunction(0, 0, 0, 2)
	if f.Base == 0 {
		t.Fatal("ReserveFunction assigned zero base")
	}
	f.Instructions = []Instruction{func(*Frame) {}, RunReturn0}
	f.Metadata = Metadata{
		Name:            "main.Run",
		RuntimeName:     "main.Run",
		Entry:           token.Pos(1),
		FileSet:         token.NewFileSet(),
		SourcePositions: []token.Pos{token.NoPos, token.NoPos},
	}
	if got, ok := i.FindFunctionByEntry(100); !ok || got != f {
		t.Fatalf("FindFunctionByEntry = %p, %v", got, ok)
	}
	for _, tc := range []struct {
		pc   uintptr
		want PC
		ok   bool
	}{
		{100, 0, true},
		{101, 1, true},
		{102, 2, true},
		{103, 0, false},
	} {
		got, pc, ok := i.FindFunctionByPC(tc.pc)
		if ok != tc.ok || (ok && (got != f || pc != tc.want)) {
			t.Fatalf("FindFunctionByPC(%d) = %p, %d, %v", tc.pc, got, pc, ok)
		}
	}
	caller := &Frame{}
	fr := &Frame{Function: f, PC: 1, Caller: caller}
	if fr.Caller != caller || fr.RuntimePC() != 101 {
		t.Fatalf("frame query = %p, %d", fr.Caller, fr.RuntimePC())
	}
	if f.RuntimeName() != "main.Run" || f.PositionForPC(0) != (token.Position{}) {
		t.Fatalf("function metadata query failed")
	}
	_ = reflect.TypeOf(f)
}

package bytecodeexec

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestSliceResultAcrossGC(t *testing.T) {
	type pointers []*int
	a := pointers{new(int), new(int), new(int)}
	*a[1] = 42
	d := Instruction{Op: obj.OpSlice, Type: reflect.TypeOf(a), Args: []obj.Register{0, 1, 2, 3}, Result: 0}
	fr := interp.Frame{Stack: []interp.Value{a[:1], 1, 2, 3}}
	// The high bound can exceed len, and the result may overwrite the source.
	d.runObject(&fr)
	first := fr.Stack[0].(pointers)
	if len(first) != 1 || cap(first) != 2 || &first[0] != &a[1] {
		t.Fatal("lost slice header or backing array alias")
	}
	fr.Stack[0], fr.Stack[1], fr.Stack[2] = a, 0, 0
	d.runObject(&fr)
	clear(fr.Stack)
	a = nil
	runtime.GC()
	if len(first) != 1 || *first[0] != 42 {
		t.Fatal("escaped slice changed or lost its pointee")
	}
}

func TestSliceBoundsAllocations(t *testing.T) {
	a := []byte{1, 2, 3}
	fr := interp.Frame{Stack: []interp.Value{a, 1, 2, 3, nil}}
	d := Instruction{Op: obj.OpSlice, Type: reflect.TypeOf(a), Args: []obj.Register{0, 1, 2, 3}, Result: 4}
	// The boxed result header may escape; diagnostic metadata should not.
	if n := testing.AllocsPerRun(100, func() { d.runObject(&fr) }); n > 1 {
		t.Fatalf("in-range slice allocated %v times; want at most one", n)
	}
}

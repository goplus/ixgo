package bytecodeexec

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func newObjectOpTestFrame() *interp.Frame {
	fn := interp.New(interp.Config{}).ReserveFunction(0, 0, 0, 0)
	return fn.NewFrame()
}

func callObjectOp(t *testing.T, fr *interp.Frame, op NumberOp, desc NumberObjectOp, regs []uint64, objs []any, iters []numericIter) (panicked any) {
	t.Helper()
	p := &NumericCode{
		ObjectOps: []NumberObjectOp{desc},
		Fallback:  Code{{}},
	}
	d := &NumberInstruction{Op: op, Obj: 0}
	defer func() { panicked = recover() }()
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	return nil
}

func TestScalarBitsUnsupportedFallbacks(t *testing.T) {
	if got := reflectScalarBits(reflect.ValueOf("x"), reflect.String); got != 0 {
		t.Fatalf("reflectScalarBits(string) = %d, want 0", got)
	}
	v := false
	if got := readScalarBits(unsafe.Pointer(&v), reflect.TypeFor[bool]()); got != 0 {
		t.Fatalf("readScalarBits(false) = %d, want 0", got)
	}
	if got := readScalarBits(unsafe.Pointer(&v), reflect.TypeFor[string]()); got != 0 {
		t.Fatalf("readScalarBits(string) = %d, want 0", got)
	}
}

func TestRunObjectOpNilAndBounds(t *testing.T) {
	fr := newObjectOpTestFrame()
	panicNil := func(name string, fr *interp.Frame, op NumberOp, desc NumberObjectOp, regs []uint64, objs []any) {
		t.Helper()
		if p := callObjectOp(t, fr, op, desc, regs, objs, nil); p == nil {
			t.Fatalf("%s did not panic", name)
		}
	}
	panicNil("deref nil", nil, NumberObjectDeref, NumberObjectOp{Dst: 0, Src: 0}, []uint64{0}, []any{nil})
	panicNil("deref nil frame", fr, NumberObjectDeref, NumberObjectOp{Dst: 0, Src: 0}, []uint64{0}, []any{nil})
	panicNil("len invalid", fr, NumberObjectLen, NumberObjectOp{Dst: 0, Src: 0}, []uint64{0}, []any{nil})
	panicNil("len nil pointer", fr, NumberObjectLen, NumberObjectOp{Dst: 0, Src: 0}, []uint64{0}, []any{(*[]int)(nil)})
	panicNil("store nil", fr, NumberStore, NumberObjectOp{Src: 0, Src2: 1, Kind1: uint8(reflect.Int)}, []uint64{0, 1}, []any{nil})
	panicNil("field addr nil", fr, NumberFieldAddr, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[int]()}, []uint64{0}, []any{(*struct{ X int })(nil)})
	panicNil("slice invalid", fr, NumberSlice, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[[]int]()}, []uint64{0}, []any{nil})
	panicNil("slice nil pointer", fr, NumberSlice, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[[]int]()}, []uint64{0}, []any{(*[]int)(nil)})
	panicNil("slice bad kind", fr, NumberSlice, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[[]int]()}, []uint64{0}, []any{42})
	panicNil("index addr invalid", fr, NumberIndexAddr, NumberObjectOp{Dst: 1, Src: 0, Src2: 1}, []uint64{0, 0}, []any{nil})
	panicNil("index addr nil pointer", fr, NumberIndexAddr, NumberObjectOp{Dst: 1, Src: 0, Src2: 1}, []uint64{0, 0}, []any{(*[]int)(nil)})
	panicNil("index addr bounds", fr, NumberIndexAddr, NumberObjectOp{Dst: 1, Src: 0, Src2: 1}, []uint64{0, 5}, []any{[]int{1, 2}})
	panicNil("deref scalar nil", fr, NumberObjectDerefScalar, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[int]()}, []uint64{0}, []any{(*int)(nil)})
	panicNil("compare deref nil", fr, NumberObjectCompare, NumberObjectOp{Dst: 0, Src: 0, Src2: 1, Cmp: 0, Flags: ObjectCompareDeref}, []uint64{0}, []any{nil, nil})
	panicNil("slice load invalid", fr, NumberSliceLoad, NumberObjectOp{Dst: 1, Src: 0, Src2: 1, Type: reflect.TypeFor[int]()}, []uint64{0, 0}, []any{nil})
	panicNil("slice load nil pointer", fr, NumberSliceLoad, NumberObjectOp{Dst: 1, Src: 0, Src2: 1, Type: reflect.TypeFor[int]()}, []uint64{0, 0}, []any{(*[]int)(nil)})
	panicNil("slice load bounds", fr, NumberSliceLoad, NumberObjectOp{Dst: 1, Src: 0, Src2: 1, Type: reflect.TypeFor[int]()}, []uint64{0, negBits(-1)}, []any{[]int{1, 2}})
	panicNil("field load nil", fr, NumberFieldLoadScalar, NumberObjectOp{Dst: 0, Src: 0, Type: reflect.TypeFor[float64]()}, []uint64{0}, []any{(*struct{ F float64 })(nil)})

	// Valid slice forms.
	regs := make([]uint64, 2)
	objs := make([]any, 2)
	if p := callObjectOp(t, fr, NumberSlice, NumberObjectOp{Dst: 1, Src: 0, Type: reflect.TypeFor[[]byte]()}, regs, []any{"abc", nil}, nil); p != nil {
		t.Fatalf("string slice panicked: %v", p)
	}
	// Re-run to inspect the result object.
	p := &NumericCode{ObjectOps: []NumberObjectOp{{Dst: 1, Src: 0, Type: reflect.TypeFor[[]byte]()}}, Fallback: Code{{}}}
	d := &NumberInstruction{Op: NumberSlice, Obj: 0}
	objs = []any{"abc", nil}
	p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
	if got, ok := objs[1].([]byte); !ok || string(got) != "abc" {
		t.Fatalf("string slice = %#v, want []byte(abc)", objs[1])
	}
	objs = []any{[]int{1, 2}, nil}
	p.ObjectOps[0].Type = reflect.TypeFor[[]int]()
	p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
	if got, ok := objs[1].([]int); !ok || len(got) != 2 {
		t.Fatalf("slice slice = %#v, want []int len 2", objs[1])
	}
	objs = []any{&[2]int{1, 2}, nil}
	p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
	if got, ok := objs[1].([]int); !ok || len(got) != 2 {
		t.Fatalf("array slice = %#v, want []int len 2", objs[1])
	}
	// Pointer to slice length.
	p.ObjectOps[0] = NumberObjectOp{Dst: 1, Src: 0}
	d.Op = NumberObjectLen
	objs = []any{&[]int{1, 2}, nil}
	p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
	if regs[1] != 2 {
		t.Fatalf("len pointer slice = %d, want 2", regs[1])
	}
	// Pointer to array length does not dereference a nil pointer.
	regs = make([]uint64, 2)
	objs = []any{(*[4]int)(nil), nil}
	p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
	if regs[1] != 4 {
		t.Fatalf("len nil pointer array = %d, want 4", regs[1])
	}
	// Nil object values store as typed zero values.
	var out any = 1
	p.ObjectOps[0] = NumberObjectOp{Src: 0, Src2: 1, Flags: ObjectSrc2IsObject}
	d.Op = NumberStore
	p.runObjectOp(fr, d, make([]uint64, 2), []any{&out, nil}, nil, &numericObjectScratch{})
	if out != nil {
		t.Fatalf("nil object store = %v, want nil", out)
	}
	nm := make(map[int]any, 1)
	p.ObjectOps[0] = NumberObjectOp{Src: 0, Key: 1, Val: 2, Type: reflect.TypeFor[map[int]any](), Flags: ObjectValIsObject}
	d.Op = NumberMapUpdate
	regs2 := []uint64{0, 0, 0}
	p.runObjectOp(fr, d, regs2, []any{nm, nil, nil}, nil, &numericObjectScratch{})
	if v, ok := nm[0]; !ok || v != nil {
		t.Fatalf("nil map value = %v, %v", v, ok)
	}
	nmk := make(map[any]int, 1)
	p.ObjectOps[0] = NumberObjectOp{Src: 0, Key: 2, Val: 1, Type: reflect.TypeFor[map[any]int](), Flags: ObjectKeyIsObject, Kind2: uint8(reflect.Int)}
	d.Op = NumberMapUpdate
	regs2[1] = 7
	p.runObjectOp(fr, d, regs2, []any{nmk, nil, nil}, nil, &numericObjectScratch{})
	if v, ok := nmk[nil]; !ok || v != 7 {
		t.Fatalf("nil map key = %v, %v", v, ok)
	}

	// Invalid range map falls back to a zero map.
	iters := make([]numericIter, 1)
	p.ObjectOps[0] = NumberObjectOp{Src: 0, Iter: 0, Type: reflect.TypeFor[map[int]int]()}
	d.Op = NumberRange
	objs = []any{nil}
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	if iters[0].done {
		t.Fatal("invalid range iterator done")
	}
}

func TestNumericObjectArgValidation(t *testing.T) {
	type S struct{ X int }
	sType := reflect.TypeFor[*S]()
	if !numericObjectArgOK(nil, sType) || !numericObjectArgOK(&S{}, sType) {
		t.Fatal("valid pointer object argument rejected")
	}
	if numericObjectArgOK(42, sType) || numericObjectArgOK(&S{}, reflect.TypeFor[*struct{ Y int }]()) {
		t.Fatal("mismatched object argument accepted")
	}
	if numericObjectArgOK(nil, reflect.TypeFor[S]()) || !numericObjectArgOK(nil, reflect.TypeFor[error]()) {
		t.Fatal("nilability check failed")
	}
	if !numericObjectArgOK(42, reflect.TypeFor[any]()) {
		t.Fatal("interface object argument rejected")
	}

	fn := interp.New(interp.Config{}).ReserveFunction(1, 1, 0, 2)
	fallback := &NumericCode{
		Results:  []reflect.Type{reflect.TypeFor[int]()},
		Args:     []reflect.Type{nil},
		ArgTypes: []reflect.Type{sType},
		ArgObjs:  []int32{0},
		Fallback: Code{{Op: obj.OpReturn}},
	}
	fr := fn.NewFrame()
	fr.Stack[1] = 42
	fallback.Run(fr)
	if fr.PC != obj.InvalidPC {
		t.Fatalf("object argument mismatch did not use fallback, PC = %v", fr.PC)
	}
}

func TestRunObjectOpCompareNil(t *testing.T) {
	fr := newObjectOpTestFrame()
	type pair struct{ A, B int }
	typ := reflect.TypeFor[pair]()
	cmp := BindComparer(typ)
	if cmp == nil {
		t.Fatal("BindComparer(pair) = nil")
	}
	p := &NumericCode{
		ObjectOps:   []NumberObjectOp{{Dst: 0, Src: 0, Src2: 1, Cmp: 0, Type: typ}},
		Comparators: []Comparer{cmp},
		Fallback:    Code{{}},
	}
	d := &NumberInstruction{Op: NumberObjectCompare, Obj: 0}
	run := func(objs []any, flags uint8) uint64 {
		p.ObjectOps[0].Flags = flags
		regs := make([]uint64, 1)
		p.runObjectOp(fr, d, regs, objs, nil, &numericObjectScratch{})
		return regs[0]
	}
	if got := run([]any{nil, nil}, 0); got != 1 {
		t.Fatalf("nil == nil = %d, want 1", got)
	}
	if got := run([]any{nil, pair{}}, 0); got != 1 {
		t.Fatalf("nil == zero = %d, want 1", got)
	}
	if got := run([]any{nil, pair{A: 1}}, 0); got != 0 {
		t.Fatalf("nil == nonzero = %d, want 0", got)
	}
	if got := run([]any{pair{}, pair{}}, 0); got != 1 {
		t.Fatalf("zero == zero = %d, want 1", got)
	}
	if got := run([]any{nil, pair{}}, ObjectCompareNotEqual); got != 0 {
		t.Fatalf("nil != zero = %d, want 0", got)
	}
	if got := run([]any{nil, pair{A: 1}}, ObjectCompareNotEqual); got != 1 {
		t.Fatalf("nil != nonzero = %d, want 1", got)
	}
}

func TestRunObjectOpRangeLazyKeyVal(t *testing.T) {
	fr := newObjectOpTestFrame()
	mapType := reflect.TypeFor[map[int]string]()
	p := &NumericCode{
		ObjectOps: []NumberObjectOp{{Src: 0, Iter: 0, Type: mapType}},
		Fallback:  Code{{}},
	}
	d := &NumberInstruction{Op: NumberRange, Obj: 0}
	iters := make([]numericIter, 1)
	objs := []any{map[int]string{1: "a"}, nil}
	regs := make([]uint64, 2)
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	if iters[0].key.IsValid() || iters[0].val.IsValid() {
		t.Fatal("range allocated key/value before they were requested")
	}

	// Key-only iteration allocates and fills only the key.
	p.ObjectOps[0] = NumberObjectOp{Iter: 0, OK: 0, Key: 1, Val: -1, Type: mapType, Kind1: uint8(reflect.Int)}
	d.Op = NumberNext
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	if regs[0] != 1 || regs[1] != 1 || !iters[0].key.IsValid() || iters[0].val.IsValid() {
		t.Fatalf("key-only next = ok %d key %d keyValid %v valValid %v", regs[0], regs[1], iters[0].key.IsValid(), iters[0].val.IsValid())
	}

	// Value-only iteration allocates and fills only the value.
	iters = make([]numericIter, 1)
	p.ObjectOps[0] = NumberObjectOp{Src: 0, Iter: 0, Type: mapType}
	d.Op = NumberRange
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	p.ObjectOps[0] = NumberObjectOp{Iter: 0, OK: 0, Key: -1, Val: 1, Type: mapType, Flags: ObjectValIsObject, ValBox: func(v reflect.Value) interp.Value { return v.Interface() }}
	d.Op = NumberNext
	p.runObjectOp(fr, d, regs, objs, iters, &numericObjectScratch{})
	if regs[0] != 1 || iters[0].key.IsValid() || !iters[0].val.IsValid() {
		t.Fatalf("value-only next = ok %d keyValid %v valValid %v", regs[0], iters[0].key.IsValid(), iters[0].val.IsValid())
	}
	if got, ok := objs[1].(string); !ok || got != "a" {
		t.Fatalf("value-only result = %#v, want a", objs[1])
	}
}

func TestNumericRunScalarAndFallbackEdges(t *testing.T) {
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(1, 1, 0, 2)

	if _, ok := (&NumericCode{}).RunScalar(fn.NewFrame()); ok {
		t.Fatal("RunScalar with no results succeeded")
	}
	complexCode := &NumericCode{Results: []reflect.Type{reflect.TypeFor[complex128]()}}
	if _, ok := complexCode.RunScalar(fn.NewFrame()); ok {
		t.Fatal("RunScalar with complex result succeeded")
	}
	nilResult := &NumericCode{Results: []reflect.Type{nil}}
	if _, ok := nilResult.RunScalar(fn.NewFrame()); ok {
		t.Fatal("RunScalar with nil result succeeded")
	}
	intCode := &NumericCode{
		Results: []reflect.Type{reflect.TypeFor[int]()},
		Args:    []reflect.Type{reflect.TypeFor[int]()},
		ArgRegs: []obj.Register{0},
		ArgObjs: []int32{-1},
	}
	fr := fn.NewFrame()
	fr.PC = 1
	if _, ok := intCode.RunScalar(fr); ok {
		t.Fatal("RunScalar with nonzero PC succeeded")
	}
	fr = fn.NewFrame()
	fr.Stack[1] = "bad"
	if _, ok := intCode.RunScalar(fr); ok {
		t.Fatal("RunScalar with mismatched arg succeeded")
	}
	complexArg := &NumericCode{
		Results: []reflect.Type{reflect.TypeFor[int]()},
		Args:    []reflect.Type{reflect.TypeFor[complex128]()},
		ArgRegs: []obj.Register{-1},
		ArgObjs: []int32{-1},
	}
	fr = fn.NewFrame()
	fr.Stack[1] = "bad"
	if _, ok := complexArg.RunScalar(fr); ok {
		t.Fatal("RunScalar with mismatched complex arg succeeded")
	}

	// Non-raw mismatches execute the boxed fallback.
	fallback := &NumericCode{
		Results:  []reflect.Type{reflect.TypeFor[int]()},
		Args:     []reflect.Type{reflect.TypeFor[int]()},
		ArgRegs:  []obj.Register{0},
		ArgObjs:  []int32{-1},
		Fallback: Code{{Op: obj.OpReturn}},
	}
	fr = fn.NewFrame()
	fr.Stack[1] = "bad"
	fallback.Run(fr)
	if fr.PC != obj.InvalidPC {
		t.Fatalf("fallback numeric mismatch PC = %v", fr.PC)
	}
	complexFallback := &NumericCode{
		Results:  []reflect.Type{reflect.TypeFor[int]()},
		Args:     []reflect.Type{reflect.TypeFor[complex128]()},
		ArgRegs:  []obj.Register{-1},
		ArgObjs:  []int32{-1},
		Fallback: Code{{Op: obj.OpReturn}},
	}
	fr = fn.NewFrame()
	fr.Stack[1] = "bad"
	complexFallback.Run(fr)
	if fr.PC != obj.InvalidPC {
		t.Fatalf("fallback complex mismatch PC = %v", fr.PC)
	}

	// Raw fallback entry is a no-op.
	rawFallback := &NumericCode{Fallback: Code{{Op: obj.OpReturn}, {Op: obj.OpReturn}}}
	fr = fn.NewFrame()
	fr.PC = 1
	fr.RawResult = true
	rawFallback.Run(fr)
	if fr.PC != 1 {
		t.Fatalf("raw fallback PC = %v, want 1", fr.PC)
	}
	fr.RawResult = false
	rawFallback.Run(fr)
	if fr.PC != obj.InvalidPC {
		t.Fatalf("fallback PC = %v", fr.PC)
	}

	// Aborted raw execution leaves the frame at the interrupted instruction.
	abortInterp := interp.New(interp.Config{})
	abortInterp.Abort()
	abortFn := abortInterp.ReserveFunction(1, 0, 0, 2)
	abortCode := &NumericCode{Results: []reflect.Type{reflect.TypeFor[int]()}}
	abortFrame := abortFn.NewFrame()
	if _, ok := abortCode.RunScalar(abortFrame); ok {
		t.Fatal("RunScalar after abort succeeded")
	}
	if abortFrame.ScalarDone || abortFrame.PC == obj.InvalidPC {
		t.Fatalf("aborted raw frame state: done=%v pc=%v", abortFrame.ScalarDone, abortFrame.PC)
	}

	// codePC maps both in-range and end indices.
	pcCode := &NumericCode{FastCode: []int32{3}, Code: make([]NumberInstruction, 5)}
	if got := pcCode.codePC(0); got != 3 {
		t.Fatalf("codePC(0) = %d, want 3", got)
	}
	if got := pcCode.codePC(1); got != 5 {
		t.Fatalf("codePC(1) = %d, want 5", got)
	}

	// run exits immediately when the interpreter is aborted or canceled.
	empty := &NumericCode{}
	i.Abort()
	if ret := empty.run(i, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); ret != nil {
		t.Fatal("run after abort returned non-nil")
	}
	ch := make(chan struct{})
	close(ch)
	if ret := empty.run(interp.New(interp.Config{}), interp.Cancellation(ch), nil, nil, nil, nil, nil, nil, nil, nil, nil); ret != nil {
		t.Fatal("run after cancel returned non-nil")
	}
}

func TestRunHotBranchTickLimit(t *testing.T) {
	ops := []NumberOp{
		NumberBranchLess, NumberBranchEqual,
		NumberBranchFloat64Less, NumberBranchFloat64Leq, NumberBranchFloat64Gtr,
		NumberBranchFloat64Geq, NumberBranchFloat64Equal, NumberBranchFloat64NotEqual,
		NumberBranchLessAdd, NumberBranchEqualAdd,
		NumberBranchFloat64LessAdd, NumberBranchFloat64LeqAdd, NumberBranchFloat64GtrAdd,
		NumberBranchFloat64GeqAdd, NumberBranchFloat64EqualAdd, NumberBranchFloat64NotEqualAdd,
		NumberJump, NumberIf,
	}
	for _, op := range ops {
		fast := make([]NumberFast, 2)
		fast[1] = NumberFast{Op: op}
		regs := make([]uint64, 4)
		code := make([]NumberInstruction, 1)
		pc, _, _, ticks, slow := runHot(
			unsafe.Pointer(unsafe.SliceData(fast)),
			unsafe.Pointer(unsafe.SliceData(code)),
			unsafe.Pointer(unsafe.SliceData(regs)),
			unsafe.Pointer(unsafe.SliceData(regs)),
			unsafe.Pointer(unsafe.SliceData(regs)),
			unsafe.Pointer(unsafe.SliceData(regs)),
			nil, nil, nil, 1, 0, 0, numericTickLimit-1,
		)
		if slow != -2 || pc != 0 || ticks != numericTickLimit {
			t.Fatalf("op %d: pc=%d ticks=%d slow=%d", op, pc, ticks, slow)
		}
	}
}

func TestRunObjectPhiMoves(t *testing.T) {
	regs := []uint64{11, 0, 0, 0}
	scratch := make([]uint64, 4)
	wide := []complex128{complex(1, 2), 0}
	wideScratch := make([]complex128, 2)
	objs := []any{"a", "b", nil, nil}
	d := &NumberInstruction{
		Op: NumberPhi,
		Edges: []NumberEdge{
			{
				Pred:     0,
				Parallel: true,
				Narrow:   []NumberMove{{Dst: 1, Src: 0}},
				Complex:  []NumberMove{{Dst: 1, Src: 0}},
				Objects:  []NumberMove{{Dst: 2, Src: 1}},
			},
			{
				Pred:     1,
				Parallel: false,
				Narrow:   []NumberMove{{Dst: 2, Src: 0}},
				Complex:  []NumberMove{{Dst: 0, Src: 1}},
				Objects:  []NumberMove{{Dst: 3, Src: 1}},
			},
		},
	}
	p := &NumericCode{}
	p.runObjectPhi(d, 0, regs, scratch, wide, wideScratch, objs)
	if regs[1] != 11 || wide[1] != complex(1, 2) || objs[2] != "b" {
		t.Fatalf("parallel phi: regs=%v wide=%v objs=%v", regs, wide, objs)
	}
	regs = []uint64{11, 0, 0, 0}
	wide = []complex128{complex(1, 2), 0}
	objs = []any{"a", "b", nil, nil}
	p.runObjectPhi(d, 1, regs, scratch, wide, wideScratch, objs)
	if regs[2] != 11 || wide[0] != 0 || objs[3] != "b" {
		t.Fatalf("sequential phi: regs=%v wide=%v objs=%v", regs, wide, objs)
	}
}

func TestMapUpdateNoAlloc(t *testing.T) {
	m := make(map[int]int, 1)
	m[1] = 0
	p := &NumericCode{
		ObjectOps: []NumberObjectOp{{
			Src: 0, Key: 1, Val: 2,
			Type:  reflect.TypeFor[map[int]int](),
			Kind1: uint8(reflect.Int),
			Kind2: uint8(reflect.Int),
		}},
		Fallback: Code{{}},
	}
	d := &NumberInstruction{Op: NumberMapUpdate, Obj: 0}
	objs := []any{m}
	regs := []uint64{0, 1, 2}
	scratch := &numericObjectScratch{}
	allocs := testing.AllocsPerRun(100, func() {
		p.runObjectOp(nil, d, regs, objs, nil, scratch)
	})
	if allocs != 0 {
		t.Fatalf("MapUpdate allocs = %v, want 0", allocs)
	}
	if m[1] != 2 {
		t.Fatalf("m[1] = %d, want 2", m[1])
	}
	var out int
	store := &NumericCode{
		ObjectOps: []NumberObjectOp{{Src: 0, Src2: 1, Kind1: uint8(reflect.Int)}},
		Fallback:  Code{{}},
	}
	storeIns := &NumberInstruction{Op: NumberStore, Obj: 0}
	storeObjs := []any{&out}
	storeRegs := []uint64{0, 9}
	allocs = testing.AllocsPerRun(100, func() {
		store.runObjectOp(nil, storeIns, storeRegs, storeObjs, nil, scratch)
	})
	if allocs != 0 {
		t.Fatalf("Store allocs = %v, want 0", allocs)
	}
	if out != 9 {
		t.Fatalf("out = %d, want 9", out)
	}
}

func TestRunNumericLeafStoreAndUnsupported(t *testing.T) {
	var out int64
	leaf := &NumericCode{
		Initial: []uint64{42},
		Memory:  []unsafe.Pointer{unsafe.Pointer(&out)},
		Code: []NumberInstruction{
			{Op: NumberStoreScalar, X: 0, Y: 0},
			{Op: NumberReturn},
		},
	}
	call := &NumberInstruction{Callee: leaf}
	runNumericLeaf(call, make([]uint64, 1), make([]uint64, 1), nil, nil, unsafe.Pointer(unsafe.SliceData(leaf.Memory)))
	if out != 42 {
		t.Fatalf("leaf store = %d, want 42", out)
	}

	bad := &NumericCode{Code: []NumberInstruction{{Op: NumberJump}, {Op: NumberReturn}}}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected unsupported leaf op panic")
		}
	}()
	runNumericLeaf(&NumberInstruction{Callee: bad}, make([]uint64, 1), make([]uint64, 1), nil, nil, nil)
}

func TestRunUnsupportedSlowOpPanics(t *testing.T) {
	p := &NumericCode{
		Fast: []NumberFast{{Op: NumberFastSlow, X: 0}},
		Code: []NumberInstruction{{Op: NumberJump}},
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected unsupported slow op panic")
		}
	}()
	p.run(interp.New(interp.Config{}), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
}

func TestRunNumericLeafArithmeticOps(t *testing.T) {
	leaf := &NumericCode{
		Initial: []uint64{5, math.Float64bits(6.0), math.Float64bits(2.0), 0},
		Code: []NumberInstruction{
			{Op: NumberFloat64Div, Dst: 3, X: 1, Y: 2},
			{Op: NumberIntToFloat64, Dst: 2, X: 0},
			{Op: NumberFloat64ToInt, Dst: 1, X: 2},
			{Op: NumberReturn},
		},
	}
	call := &NumberInstruction{
		Callee: leaf,
		CallResults: NumberMoves{Narrow: []NumberMove{
			{Dst: 0, Src: 3}, {Dst: 1, Src: 2}, {Dst: 2, Src: 1},
		}},
	}
	caller := make([]uint64, 4)
	regs := make([]uint64, 4)
	runNumericLeaf(call, caller, regs, nil, nil, nil)
	if caller[0] != math.Float64bits(3) || caller[1] != math.Float64bits(5) || caller[2] != 5 {
		t.Fatalf("leaf arithmetic = %v", caller)
	}

	complexLeaf := &NumericCode{
		InitialComplex: []complex128{6 + 2i, 2},
		Code: []NumberInstruction{
			{Op: NumberComplexDiv, Dst: 2, X: 0, Y: 1},
			{Op: NumberReturn},
		},
	}
	complexCall := &NumberInstruction{
		Callee:      complexLeaf,
		CallResults: NumberMoves{Complex: []NumberMove{{Dst: 0, Src: 2}}},
	}
	callerWide := make([]complex128, 1)
	wide := make([]complex128, 3)
	runNumericLeaf(complexCall, nil, make([]uint64, 1), callerWide, wide, nil)
	if callerWide[0] != 3+1i {
		t.Fatalf("leaf complex div = %v", callerWide[0])
	}
}

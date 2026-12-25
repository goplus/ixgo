package bytecodeexec

import (
	"go/token"
	"reflect"
	"testing"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestCollectionMapNextUnfused(t *testing.T) {
	fn := interp.New(interp.Config{}).ReserveFunction(0, 0, 0, 4)
	fr := fn.NewFrame()
	fr.Stack[0] = map[int]int{1: 2}
	box := func(v reflect.Value) interp.Value { return v.Interface() }
	rangeInstr := Instruction{Op: obj.OpRange, Type: reflect.TypeFor[map[int]int](), Args: []obj.Register{0}, Result: 1, KeyBox: box, ElemBox: box}
	rangeInstr.runCollection(fr)
	next := Instruction{Op: obj.OpNext, Args: []obj.Register{1}, Result: 0, KeyBox: box, ElemBox: box}
	next.runCollection(fr)
	next.runCollection(fr)
}

func TestBoxedCompareDerefNilAndHelpers(t *testing.T) {
	fn := interp.New(interp.Config{}).ReserveFunction(1, 2, 0, 4)
	fr := fn.NewFrame()
	cmp := Comparer(func(a, b unsafe.Pointer) bool { return a == b })
	d := Instruction{
		Op: obj.OpBinOp, Token: token.EQL, Compare: cmp, CompareDeref: true,
		Args: []obj.Register{0, 1}, Result: 0,
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("boxed deref compare did not panic")
			}
		}()
		d.runBoxedBinary(fr, fr.Stack)
	}()
	if !interfaceEqual(fr, obj.Source{}, nil, nil) || interfaceEqual(fr, obj.Source{}, nil, 1) {
		t.Fatal("interfaceEqual nil results")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("reflectedNumber unsupported type did not panic")
			}
		}()
		reflectedNumber(reflect.TypeFor[namedString](), [2]uint64{})
	}()
}

func TestAddCompareRunZero(t *testing.T) {
	var runs []cmpRun
	addCompareRun(&runs, cmpBytes, 0, 1, 0)
	addCompareRun(&runs, cmpBytes, 0, 0, 1)
	if len(runs) != 0 {
		t.Fatalf("runs = %v, want empty", runs)
	}
}

func TestConvertPointerUnnamedTarget(t *testing.T) {
	x := 1
	got, ok := convertPointer(reflect.ValueOf(&x), reflect.TypeFor[any]()).(unsafe.Pointer)
	if !ok || got != unsafe.Pointer(&x) {
		t.Fatalf("convertPointer(any) = %v, %v", got, ok)
	}
}

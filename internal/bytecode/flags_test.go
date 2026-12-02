package bytecode

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestAuxFlags(t *testing.T) {
	var a Aux
	for bit := AuxFlags(1); bit <= AuxConstant1; bit <<= 1 {
		a.Flags = bit
		if codecbytecodeAuxZero(&a) {
			t.Fatalf("flag %x classified as zero", bit)
		}
		e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
		codecbytecodeAuxEncode(&e, &a)
		d := bytecodeDataDecoder{data: e.data, budget: bytecodeCodecBudget}
		var got Aux
		codecbytecodeAuxDecode(&d, &got)
		if e.err != nil || d.err != nil || !reflect.DeepEqual(a, got) {
			t.Fatalf("flag %x: %#v %v %v", bit, got, e.err, d.err)
		}
	}
	for _, name := range []string{"CommaOk", "Global", "Cached", "Condition", "BasicBool", "IsString", "Low", "High", "Max", "MakeSliceCheck", "Heap", "Blocking", "IsAddr"} {
		a = Aux{}
		for _, value := range []bool{true, false} {
			reflect.ValueOf(&a).MethodByName("Set" + name).Call([]reflect.Value{reflect.ValueOf(value)})
			if got := reflect.ValueOf(a).MethodByName(name).Call(nil)[0].Bool(); got != value {
				t.Fatalf("%s: %v", name, got)
			}
		}
	}
	a = Aux{Flags: 1 << 15}
	if codecbytecodeAuxZero(&a) {
		t.Fatal("unknown flag classified as zero")
	}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	codecbytecodeAuxEncode(&e, &a)
	if e.err == nil {
		t.Fatal("accepted unknown flag")
	}
	a = Aux{}

	a.SetConstant([2]bool{true, true})
	a.SetConstant([2]bool{})
	if a.Constant() != [2]bool{} {
		t.Fatal("constant flags not cleared")
	}
	t.Logf("Aux size: %d", unsafe.Sizeof(Aux{}))
}

func TestCodecLayoutBudgets(t *testing.T) {
	// Budgets use conservative 64-bit sizes on every target. A 32-bit build may
	// use less memory, while additions must never exceed the wire budget.
	if size := unsafe.Sizeof(Aux{}); size > bytecodeAuxBudget || (unsafe.Sizeof(uintptr(0)) == 8 && size != bytecodeAuxBudget) {
		t.Fatalf("Aux budget %d, layout %d", bytecodeAuxBudget, size)
	}
	if size := unsafe.Sizeof(Instruction{}); size > bytecodeInstructionBudget || (unsafe.Sizeof(uintptr(0)) == 8 && size != bytecodeInstructionBudget) {
		t.Fatalf("Instruction budget %d, layout %d", bytecodeInstructionBudget, size)
	}
}

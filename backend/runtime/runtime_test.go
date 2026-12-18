package runtime

import (
	"go/token"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/goplus/ixgo/internal/interp"
)

func testFunction() (*interp.Interp, *interp.Function, *interp.Frame) {
	i := interp.New(interp.Config{})
	f := i.ReserveFunction(0, 0, 0, 0)
	f.Instructions = []interp.Instruction{interp.RunReturn0, interp.RunReturn0}
	f.AssignPCs(len(f.Instructions))
	f.Metadata.RuntimeName = "main.test"
	f.Metadata.Name = "main.test"
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("main.go", -1, 10)
	file.AddLine(1)
	file.AddLine(2)
	f.Metadata.FileSet = fileSet
	f.Metadata.Entry = file.Pos(3)
	f.Metadata.SourcePositions = []token.Pos{file.Pos(3), file.Pos(4)}
	fr := f.NewFrame()
	fr.PC = 1
	return i, f, fr
}

func TestRuntimeFunction(t *testing.T) {
	i, f, fr := testFunction()
	got, pc, ok := i.FindFunctionByPC(fr.RuntimePC())
	if !ok || got != f || pc != 1 {
		t.Fatalf("FindFunctionByPC = %p, %d, %v", got, pc, ok)
	}
	rf := runtimeFunc(f)
	if rf == nil || rf.Name() != "main.test" || rf.Entry() != uintptr(f.Base) {
		t.Fatalf("runtime.Func = %v", rf)
	}
	if file, line := funcFileLine(fr, rf, rf.Entry()); file != "main.go" || line != 3 {
		t.Fatalf("FileLine = %q:%d", file, line)
	}
}

func TestRuntimeCallersAndFrames(t *testing.T) {
	i, f, fr := testFunction()
	_ = i
	pcs := make([]uintptr, 8)
	if n := callers(fr, 0, pcs); n == 0 {
		t.Fatal("callers returned no frames")
	}
	frames := runtime.CallersFrames(pcs)
	first, more := framesNext(fr, frames)
	if first.Func == nil || first.Function != f.RuntimeName() || first.PC != fr.RuntimePC() {
		t.Fatalf("first frame = %+v", first)
	}
	if more {
		second, _ := framesNext(fr, frames)
		if second.Func == nil {
			t.Fatalf("second frame = %+v", second)
		}
	}
}

func TestRuntimeStack(t *testing.T) {
	_, _, fr := testFunction()
	buf := make([]byte, 4096)
	n := stack(fr, buf, false)
	if n == 0 {
		t.Fatal("runtime.Stack returned no data")
	}
	text := string(buf[:n])
	if !strings.Contains(text, "goroutine") {
		t.Fatalf("stack = %q", text)
	}
	if len(debugStack(fr)) == 0 {
		t.Fatal("debug.Stack returned no data")
	}
}

func TestRuntimeReflectFunctionPointer(t *testing.T) {
	_, f, fr := testFunction()
	rv := f.MakeFunction(reflect.TypeFor[func()](), nil)
	if got := valuePointer(fr, rv); got != uintptr(f.Base) {
		t.Fatalf("Pointer = %d, want %d", got, f.Base)
	}
	if got := valueUnsafePointer(fr, rv); uintptr(got) != uintptr(f.Base) {
		t.Fatalf("UnsafePointer = %d, want %d", uintptr(got), f.Base)
	}
}

func TestRuntimeExternalRegistration(t *testing.T) {
	for _, name := range []string{
		"os.Exit", "runtime.Goexit", "runtime.Caller", "runtime.FuncForPC",
		"runtime.Callers", "(*runtime.Frames).Next", "(*runtime.Func).FileLine",
		"runtime.Stack", "runtime/debug.Stack", "runtime/debug.PrintStack", "runtime.GC",
	} {
		if value, ok := lookupExternal(name); !ok || !value.IsValid() {
			t.Fatalf("missing registration %q", name)
		}
	}
}

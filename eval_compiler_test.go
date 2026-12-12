package ixgo

import (
	"errors"
	"strings"
	"testing"
)

func TestRunIncrementalErrors(t *testing.T) {
	ctx := NewContext(0)
	ctx.SetEvalMode(true)
	ctx.RegisterExternal("main.stop", func() { panic(exitPanic(7)) })
	pkg, err := ctx.LoadFile("incremental.go", `package main
func stop()
func exit() { stop() }
func fail() { panic("failed") }
func needsArg(n int) {}
func generic[T any](v T) T { return v }
func main() {}
`)
	if err != nil {
		t.Fatal(err)
	}
	c := NewEvalCompiler(ctx, pkg, "")
	i, err := c.NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := c.CompiledFunc(i, pkg.Func("generic")); ok || got != nil {
		t.Fatalf("CompiledFunc(generic) = %v, %t; want no executable binding", got, ok)
	}
	for _, tc := range []struct{ name, want string }{
		{"missing", "no function missing"},
		{"needsArg", "no executable function needsArg"},
	} {
		if state, err := c.RunIncremental(pkg, tc.name, nil, 0); state != nil || err == nil || err.Error() != tc.want {
			t.Errorf("RunIncremental(%q) = %v, %v; want %q", tc.name, state, err, tc.want)
		}
	}
	if state, err := c.RunIncremental(pkg, "fail", nil, 0); state != nil {
		t.Fatal("RunIncremental(fail) retained a frame after panic")
	} else {
		var panicErr PanicError
		if !errors.As(err, &panicErr) || panicErr.Value != "failed" || len(panicErr.Stack()) == 0 {
			t.Fatalf("RunIncremental(fail) = %T %v; want PanicError with value and stack", err, err)
		}
	}
	if state, err := c.RunIncremental(pkg, "exit", nil, 0); state != nil || err != ExitError(7) {
		t.Errorf("RunIncremental(exit) = %v, %v; want exit status 7", state, err)
	}
	state, err := c.RunIncremental(pkg, "main", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RunIncremental(pkg, "main", state, -1); err == nil {
		t.Fatal("RunIncremental accepted a negative rewind")
	}
	if err := c.RunIncrementalInit(c); err == nil {
		t.Fatal("RunIncrementalInit accepted a revision without an initialization boundary")
	}
}

func TestIncrementalInitLayoutErrors(t *testing.T) {
	const marker = `
func customBoundary() int { return 0 }
var _ = customBoundary()
`
	build := func(src string) (*EvalCompiler, error) {
		ctx := NewContext(0)
		ctx.SetEvalMode(true)
		pkg, err := ctx.LoadFile("incremental.go", "package main\n"+src)
		if err != nil {
			return nil, err
		}
		c := NewEvalCompiler(ctx, pkg, "customBoundary")
		_, err = c.NewInterp()
		return c, err
	}
	if _, err := build(marker + "var _ = customBoundary()\n"); err == nil || !strings.Contains(err.Error(), "multiple incremental initialization boundaries") {
		t.Fatalf("duplicate boundary: %v", err)
	}
	for _, tc := range []struct{ name, prev, current, want string }{
		{"missing current", marker, "", "current revision is missing"},
		{"missing previous", "", marker, "previous revision is missing"},
		{"removed init", marker + "func init() {}", marker, "count decreased from 1 to 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous, err := build(tc.prev)
			if err != nil {
				t.Fatal(err)
			}
			if err := previous.RunIncrementalInit(nil); err != nil {
				t.Fatal(err)
			}
			current, err := build(tc.current)
			if err != nil {
				t.Fatal(err)
			}
			if err := current.RunIncrementalInit(previous); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("RunIncrementalInit = %v; want %q", err, tc.want)
			}
		})
	}
}

func TestEvalCompilerRevisions(t *testing.T) {
	ctx := NewContext(SupportMultipleInterp)
	const marker = "customBoundary"
	declarations := `package main
func ` + marker + `() int { return 0 }
var Count = 1
func init() { Count += 10 }
func value() int { return Count }
`
	boundary := `var _ = ` + marker + "()\n"
	firstPkg, err := ctx.LoadFile("incremental.go", declarations+boundary+`func main() { Count++ }`)
	if err != nil {
		t.Fatal(err)
	}
	first := NewEvalCompiler(ctx, firstPkg, marker)
	i, err := first.NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	if first.MainPkg() != firstPkg {
		t.Fatal("MainPkg did not return the source package")
	}
	if sym, ok := first.GetSymbol("main.value"); !ok || sym != firstPkg.Func("value") {
		t.Fatalf("GetSymbol(main.value) = %v, %t", sym, ok)
	}
	if err := first.RunIncrementalInit(nil); err != nil {
		t.Fatal(err)
	}
	state, err := first.RunIncremental(firstPkg, "main", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	count, ok := i.GetSymbol("Count")
	if !ok || *count.(*int) != 12 {
		t.Fatalf("Count = %v, %t; want address of 12", count, ok)
	}

	secondPkg, err := ctx.LoadFile("incremental.go", declarations+boundary+`var New = Count
func main() { Count++; Count += New }
`)
	if err != nil {
		t.Fatal(err)
	}
	second := NewEvalCompiler(ctx, secondPkg, marker)
	next, err := second.NewInterpWithPrevious(i)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.RunIncrementalInit(first); err != nil {
		t.Fatal(err)
	}
	if addr, ok := next.GetSymbol("Count"); !ok || addr != count {
		t.Fatalf("Count address = %v, %t; want %v", addr, ok, count)
	}
	if _, err := second.RunIncremental(secondPkg, "main", state, 0); err != nil {
		t.Fatal(err)
	}
	value, ok := second.CompiledFunc(next, secondPkg.Func("value"))
	if !ok {
		t.Fatal("CompiledFunc did not find the second revision's binding")
	}
	if got := value.(func() int)(); got != 24 {
		t.Fatalf("value() = %d; want 24 after running only the new initializer and statement", got)
	}
	if _, ok := second.CompiledFunc(i, secondPkg.Func("value")); ok {
		t.Fatal("CompiledFunc returned a binding with the first revision's interpreter")
	}
	if _, err := second.NewInterp(); err == nil || !strings.Contains(err.Error(), "compiler has already been used") {
		t.Fatalf("second compilation error = %v; want single-use error", err)
	}
}

func TestCompilerIgnoresEvalBoundary(t *testing.T) {
	ctx := NewContext(0)
	ctx.SetEvalMode(true)
	pkg, err := ctx.LoadFile("main.go", `package main
func customBoundary() int { return 0 }
var _ = customBoundary()
var _ = customBoundary()
func main() {}
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := NewCompiler(ctx, pkg, nil).NewInterp()
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
}

func TestEvalCompilerRejectsIncompatibleResumeFrame(t *testing.T) {
	ctx := NewContext(0)
	pkg, err := ctx.LoadFile("main.go", "package main; func main() {}")
	if err != nil {
		t.Fatal(err)
	}
	c := NewEvalCompiler(ctx, pkg, "")
	if _, err := c.NewInterp(); err != nil {
		t.Fatal(err)
	}
	state, err := c.RunIncremental(pkg, "main", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		fr   *frame
		want string
	}{
		{"wider previous frame", &frame{pfn: state.fr.pfn, stack: make([]value, len(state.fr.stack)+1)}, "incompatible resume frame for main"},
		{"detached interpreter", &frame{pfn: &function{}}, "invalid previous frame for main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous := &FunctionState{fr: tc.fr, pc: state.pc}
			if got, err := c.RunIncremental(pkg, "main", previous, 0); got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("RunIncremental = %v, %v; want %q", got, err, tc.want)
			}
		})
	}
}

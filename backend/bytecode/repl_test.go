//go:build !ixgo_legacy_stack

package bytecode_test

import (
	"fmt"
	"testing"

	"github.com/goplus/ixgo"
)

func TestBytecodeReplEvaluatesExpression(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	if _, values, err := r.Eval("1 + 2"); err != nil || len(values) != 1 || values[0].Value != 3 {
		t.Fatalf("Eval = %#v, %v", values, err)
	}
}

// Each revision compiles a fresh SSA package. Previously captured pointers,
// closures and host effects still belong to the same live session.
func TestBytecodeReplResumesOnce(t *testing.T) {
	ctx := ixgo.NewContext(0)
	calls := 0
	ctx.RegisterExternal("main.next", func() int { calls++; return calls })
	r := ixgo.NewRepl(ctx)
	for _, step := range []struct{ src, want string }{
		{"func next() int", "[]"}, {"var g = next()", "[]"}, {"a := next()", "[]"}, {"p := &a", "[]"}, {"f := func() int { *p++; return g + a }", "[]"}, {"f()", "[4 int]"}, {"a", "[3 int]"}, {"a == *p", "[true bool]"},
	} {
		_, values, err := r.Eval(step.src)
		if err != nil || fmt.Sprint(values) != step.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", step.src, values, err, step.want)
		}
	}
	if calls != 2 {
		t.Fatalf("next called %d times, want 2", calls)
	}
	last := r.Interp()
	source := r.Source()
	if _, _, err := r.Eval("bad := missing"); err == nil {
		t.Fatal("invalid declaration accepted")
	}
	if r.Interp() != last || r.Source() != source {
		t.Fatal("failed revision replaced session")
	}
}

func TestBytecodeReplInitAndSymbols(t *testing.T) {
	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile("example.org/repldep", "dep.go", `package dep
 var N int
 func init(){N++}`); err != nil {
		t.Fatal(err)
	}
	r := ixgo.NewRepl(ctx)
	for _, step := range []struct{ src, want string }{
		{`import d "example.org/repldep"`, "[]"},
		{`type counter struct { N int }`, "[]"},
		{`var c = counter{N: d.N}`, "[]"},
		{`func init() { c.N++ }`, "[]"},
		{`func pair() (int,int) { return c.N,d.N }`, "[]"},
		{`pair()`, "[2 int 1 int]"},
		{`func init() { c.N += 2 }`, "[]"},
		{`pair()`, "[4 int 1 int]"},
		{`a, b := pair()`, "[]"},
		{`a + b`, "[5 int]"},
	} {
		_, out, err := r.Eval(step.src)
		if err != nil || fmt.Sprint(out) != step.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", step.src, out, err, step.want)
		}
	}
	_, v, ok := r.InspectSymbol("d.N")
	if !ok || *v.(*int) != 1 {
		t.Fatalf("d.N = %v, %t", v, ok)
	}
	last := r.Interp()
	source := r.Source()
	if _, _, err := r.Eval(`panic("REPL error")`); err == nil {
		t.Fatal("expected runtime error")
	}
	if r.Interp() != last || r.Source() != source {
		t.Fatal("failed evaluation replaced session")
	}
	if _, out, err := r.Eval(`pair()`); err != nil || fmt.Sprint(out) != "[4 int 1 int]" {
		t.Fatalf("after error = %v, %v", out, err)
	}
}

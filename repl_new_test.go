//go:build !ixgo_legacy_stack

package ixgo_test

import (
	"fmt"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
)

func TestNewReplEvaluatesExpression(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	if _, values, err := r.Eval("1 + 2"); err != nil || len(values) != 1 || values[0].Value != 3 {
		t.Fatalf("Eval = %#v, %v", values, err)
	}
}

// Each revision compiles a fresh SSA package. Previously captured pointers,
// closures and host effects still belong to the same live session.
func TestNewReplResumesOnce(t *testing.T) {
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

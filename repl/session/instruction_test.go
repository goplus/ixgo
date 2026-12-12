//go:build instruction

package session_test

import (
	"fmt"
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/repl/session"
	"testing"
)

func TestBytecodeDispatchRepl(t *testing.T) {
	repl := session.New(ixgo.NewContext(ixgo.EnableBytecodeDispatch | ixgo.DisableMemo))
	for _, tc := range []struct{ source, want string }{{"a := 1", "[]"}, {"b := 2", "[]"}, {"a+b", "[3 int]"}, {"a += 4", "[]"}, {"a+b", "[7 int]"}, {"func inc(n int)int{return n+1}", "[]"}, {"inc(a)", "[6 int]"}, {"for j:=0;j<2;j++{a=inc(a)}", "[]"}, {"inc(a)", "[8 int]"}} {
		_, v, err := repl.Eval(tc.source)
		if err != nil || fmt.Sprint(v) != tc.want {
			t.Fatalf("Eval(%q)=%v,%v want %s", tc.source, v, err, tc.want)
		}
	}
}

func TestInstructionReplInitAfterDeclaration(t *testing.T) {
	checkReplInitAfterDeclaration(t, ixgo.EnableInstructionExecution)
	checkReplInitAfterDeclaration(t, ixgo.EnableBytecodeDispatch|ixgo.DisableMemo)
}

package stack_test

import (
	"strings"
	"testing"
)

func TestStackTypeAssertionDiagnostics(t *testing.T) {
	i := compileBackendCase(t, "stack", backendCompareCase{name: "assertions", src: `package main

type M interface { m() }
func value() any { type T struct{}; return T{} }
func wrongScope() { type T struct{}; _ = value().(T) }
func missingMethod() { var x any = 1; _ = x.(M) }
`})
	t.Cleanup(i.(backendReleasable).UnsafeRelease)
	for _, tc := range []struct{ fn, want string }{
		{"wrongScope", "types from different scopes"},
		{"missingMethod", "missing method m"},
	} {
		if _, err := i.RunFunc(tc.fn); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.fn, err, tc.want)
		}
	}
}

func TestStackNativeInitTaskLink(t *testing.T) {
	i := compileBackendCase(t, "stack", backendCompareCase{name: "init_task", src: `package main
import _ "unsafe"

type initTask struct { state, nfns uint32 }
//go:linkname task main..inittask
var task initTask
func nfns() uint32 { return task.nfns }
`})
	t.Cleanup(i.(backendReleasable).UnsafeRelease)
	if got, err := i.RunFunc("nfns"); err != nil || got != uint32(0) {
		t.Fatalf("nfns = %v, %v; want 0", got, err)
	}
}

//go:build !ixgo_legacy_stack

package stack_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/runtime"
)

func TestStackUintptrCallRoots(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("../../testdata/uintptrescapes/uintptrescapes.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	i, err := stack.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	if _, err := i.RunFunc("run"); err != nil {
		t.Fatal(err)
	}
}

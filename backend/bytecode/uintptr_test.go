//go:build !ixgo_legacy_stack

package bytecode_test

import (
	"bytes"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	_ "github.com/goplus/ixgo/pkg/runtime"
)

func TestUintptrCallRoots(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("../../testdata/uintptrescapes/uintptrescapes.go", nil)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	p, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"source", "regular", "compact"} {
		t.Run(format, func(t *testing.T) {
			var vm *interp.Interp
			var err error
			switch format {
			case "source":
				vm, err = c.Compile(pkg)
			case "regular":
				data, e := bytecode.MarshalBytecode(p)
				if e != nil {
					t.Fatal(e)
				}
				vm, err = bytecode.NewCompiler(ixgo.NewContext(ixgo.ExperimentalSupportGC)).Load(bytes.NewReader(data), true)
			case "compact":
				data, e := bytecode.MarshalCompact(p)
				if e != nil {
					t.Fatal(e)
				}
				vm, err = bytecode.NewCompiler(ixgo.NewContext(ixgo.ExperimentalSupportGC)).LoadCompact(data)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer vm.UnsafeRelease()
			if err := vm.RunInit(); err != nil {
				t.Fatal(err)
			}
			if _, err := vm.RunFunc("run"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

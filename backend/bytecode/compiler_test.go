package bytecode_test

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
)

func TestLoad(t *testing.T) {
	p := bc.Program{Version: bc.Version, Main: "main", GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler,
		Packages: []bc.Package{{Path: "main", Name: "main"}},
	}
	for _, name := range []string{"init", "main"} {
		p.Functions = append(p.Functions, bc.Function{Name: "main." + name, Package: "main", Member: name, ChildFrame: -1, Blocks: []int{0},
			Code: []bc.Instruction{{Op: obj.OpReturn, Result: -1, RuntimeResult: -1, RuntimeBound: true, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxReturn})}},
		})
	}
	c := bytecode.NewCompiler(ixgo.NewContext(0))
	data, err := bc.Marshal(&p)
	if err != nil {
		t.Fatal(err)
	}
	i, err := c.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := i.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = %d, %v", code, err)
	}
	data[len(data)-1] ^= 1
	if i, err := c.Load(bytes.NewReader(data)); i != nil || err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Load(corrupt) = %v, %v", i, err)
	}
}

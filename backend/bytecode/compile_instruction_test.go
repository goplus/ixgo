//go:build instruction

package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/pkg/strconv"
)

func TestCompile(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strconv"
var result = 40
func main() { n, _ := strconv.Atoi("2"); result += n }
func Result() int { return result }
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := i.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = %d, %v", code, err)
	}
	if got, err := i.RunFunc("Result"); got != 42 || err != nil {
		t.Fatalf("Result = %v, %v", got, err)
	}
}

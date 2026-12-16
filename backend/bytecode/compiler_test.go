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
	_ "github.com/goplus/ixgo/pkg/strconv"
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

func TestCompileSSA(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
 type counter struct { n int }
 func (c counter) Get(x int) int { return c.n+x }
 type getter interface { Get(int) int }
 func invoke(g getter, n int) int { return g.Get(n) }
 func generic[T any](x T) T { return x }
 func fact(n int) int { if n == 0 { return 1 }; return n*fact(n-1) }
 func recoverValue() (n int) { defer func(){ n = recover().(int) }(); panic(7) }
 func Run() int {
  vals := map[string]int{"a": 1, "b": 2}
  sum := 0
  for _, n := range vals { sum += n }
  c := make(chan int, 1)
  go func() { c <- fact(4) }()
  select { case n := <-c: sum += n }
  f := func(x int) int { return invoke(counter{sum},x) }
  return generic(f(recoverValue()))
 }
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
	if v, err := i.RunFunc("Run"); err != nil || v != 34 {
		t.Fatalf("Run = %v, %v; want 34", v, err)
	}
}

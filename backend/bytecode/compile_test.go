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

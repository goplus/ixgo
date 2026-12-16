package stack_test

import (
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/strconv"
)

func TestCompile(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strconv"
var state = 3
var result int
func main() { result = Run() }
func Result() int { return result }
type counter int
func (c counter) Get() int { return int(c) }
func Value() any { return counter(state) }
func set(n int) { state = n }
func identity[T any](x T) T { return x }
type getter interface { Get() int }
func invoke(g getter) int { return g.Get() }
func fact(n int) int { if n < 2 { return 1 }; return n*fact(n-1) }
func Run() int {
 n, _ := strconv.Atoi("5")
 f := func() int { return invoke(counter(state)) }
 return identity(f()+fact(n))
}
`)
	if err != nil {
		t.Fatal(err)
	}
	compiler := stack.NewCompiler(ctx)
	var values []interface{ Get() int }
	for n := range 2 {
		i, err := compiler.Compile(pkg)
		if err != nil {
			t.Fatal(err)
		}
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		if code, err := i.RunMain(); code != 0 || err != nil {
			t.Fatalf("RunMain = %d, %v", code, err)
		}
		if result, err := i.RunFunc("Result"); result != 123 || err != nil {
			t.Fatalf("Result = %v, %v", result, err)
		}
		if _, err := i.RunFunc("set", n+7); err != nil {
			t.Fatal(err)
		}
		result, err := i.RunFunc("Value")
		if err != nil {
			t.Fatal(err)
		}
		values = append(values, result.(interface{ Get() int }))
	}
	for n, v := range values {
		if got := v.Get(); got != n+7 {
			t.Fatalf("Get() = %d, want %d", got, n+7)
		}
	}
}

func TestUnresolvedFunction(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
func external() int
func main() { external() }
`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := stack.NewCompiler(ctx).Compile(pkg)
	if i != nil || err == nil || !strings.Contains(err.Error(), "unresolved function") {
		t.Fatalf("Compile = %v, %v", i, err)
	}
}

package bytecode_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
)

func BenchmarkSSABBytecodeLifecycle(b *testing.B) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	pkg, err := ctx.LoadFile("lifecycle.go", `package main
 type counter struct { n int }
 func (c counter) Add(x int) int { return c.n+x }
 func fib(n int) int { if n < 2 { return n }; return fib(n-1)+fib(n-2) }
 func Run(n int) int {
  c := counter{n}
  total := 0
  for i := 0; i < n; i++ { total += c.Add(i) }
  return total + fib(10)
 }
 func main() { Run(8) }
`)
	if err != nil {
		b.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	artifact, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		b.Fatal(err)
	}
	data, err := bytecode.MarshalBytecode(artifact)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(data)), "bytes/image")
	b.ReportMetric(float64(len(artifact.Types.Types)), "types/image")

	b.Run("ssa-to-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo)).Compile(pkg)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	b.Run("load-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo)).Load(bytes.NewReader(data), true)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	linked, err := c.Compile(pkg)
	if err != nil {
		b.Fatal(err)
	}
	defer linked.UnsafeRelease()
	if err := linked.RunInit(); err != nil {
		b.Fatal(err)
	}
	b.Run("run-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got, err := linked.RunFunc("Run", 8)
			if err != nil || got != 147 {
				b.Fatalf("Run = %v, %v; want 147", got, err)
			}
		}
	})
}

func largeLifecycleSource() string {
	var s strings.Builder
	s.WriteString("package main\n")
	s.WriteString("type counter struct { n int }\n")
	s.WriteString("func (c counter) Add(x int) int { return c.n+x }\n")
	s.WriteString("func fib(n int) int { if n < 2 { return n }; return fib(n-1)+fib(n-2) }\n")
	for i := 0; i < 500; i++ {
		fmt.Fprintf(&s, "func step%d(c counter, x int) int { return c.Add(x)+%d }\n", i, i)
	}
	s.WriteString("func Run(n int) int { c:=counter{n}; total:=0; for i:=0; i<n; i++ { total += c.Add(i) }; return total+fib(10) }\n")
	s.WriteString("func main() { Run(8) }\n")
	return s.String()
}

func BenchmarkLargeSSABBytecodeLifecycle(b *testing.B) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	pkg, err := ctx.LoadFile("large_lifecycle.go", largeLifecycleSource())
	if err != nil {
		b.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	artifact, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		b.Fatal(err)
	}
	data, err := bytecode.MarshalBytecode(artifact)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(data)), "bytes/image")
	b.ReportMetric(float64(len(artifact.Types.Types)), "types/image")
	b.ReportMetric(float64(len(artifact.Functions)), "functions/image")

	b.Run("ssa-to-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo)).Compile(pkg)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	b.Run("load-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ixgo.NewContext(ixgo.DisableMemo)).Load(bytes.NewReader(data), true)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	linked, err := c.Compile(pkg)
	if err != nil {
		b.Fatal(err)
	}
	defer linked.UnsafeRelease()
	if err := linked.RunInit(); err != nil {
		b.Fatal(err)
	}
	b.Run("run-bytecode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got, err := linked.RunFunc("Run", 8)
			if err != nil || got != 147 {
				b.Fatalf("Run = %v, %v; want 147", got, err)
			}
		}
	})
}

func BenchmarkBranchPhi(b *testing.B) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("branches.go", `package main
func Run(n int, m map[int]int) int {
 total:=0
 for j:=0; j<n; j++ { if v,ok:=m[j&3]; ok {total+=v} else {total--} }
 return total
}`)
	if err != nil {
		b.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	p, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("lower", func(b *testing.B) {
		for b.Loop() {
			if _, err := bytecode.ExportBytecode(c, pkg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("link", func(b *testing.B) {
		for b.Loop() {
			i, err := c.Link(p)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	b.Run("compile", func(b *testing.B) {
		for b.Loop() {
			i, err := c.Compile(pkg)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	i, err := c.Compile(pkg)
	if err != nil {
		b.Fatal(err)
	}
	defer i.UnsafeRelease()
	if err := i.RunInit(); err != nil {
		b.Fatal(err)
	}
	sym, _ := i.GetSymbol("Run")
	fn, _, ok := i.LookupFunctionValue(sym)
	if !ok {
		b.Fatal("missing Run")
	}
	if _, ok := fn.Dispatch.(bytecodeexec.Code); !ok {
		b.Fatalf("unexpected dispatch %T", fn.Dispatch)
	}
	b.Run("run", func(b *testing.B) {
		m := map[int]int{0: 2, 2: 4}
		for b.Loop() {
			if got, err := i.RunFunc("Run", 128, m); err != nil || got != 128 {
				b.Fatalf("Run = %v, %v", got, err)
			}
		}
	})
}

func TestPhiParallelAssignment(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("rotate.go", `package main
var ticks int
func again() bool { ticks--; return ticks>=0 }
func Swap(n int) string { ticks=n; a,b:="a","b"; for again(){a,b=b,a}; return a+b }
func Rotate(n int) string { ticks=n; a,b,c:="a","b","c"; for again(){a,b,c=b,c,a}; return a+b+c }`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want []string
	}{{"Swap", []string{"ab", "ba", "ab"}}, {"Rotate", []string{"abc", "bca", "cab"}}} {
		for n, want := range tc.want {
			if got, err := i.RunFunc(tc.name, n); got != want || err != nil {
				t.Errorf("%s(%d) = %v, %v; want %q", tc.name, n, got, err, want)
			}
		}
	}
}

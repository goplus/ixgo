package bytecode_test

import (
	"bytes"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
)

const compactSource = `package main
func add(a, b int) int { return a+b }
func Run() int { return add(20, 22) }
func main() { _ = Run() }`

func compactProgram(t testing.TB) (*ixgo.Context, *bytecode.Program, []byte) {
	t.Helper()
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("compact.go", compactSource)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.MarshalCompact(p)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, p, data
}

func TestCompactRoundTrip(t *testing.T) {
	_, p, data := compactProgram(t)
	var got bytecode.Program
	if err := bytecode.UnmarshalCompact(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Functions) != len(p.Functions) {
		t.Fatalf("functions = %d, want %d", len(got.Functions), len(p.Functions))
	}
	for i := range p.Functions {
		if got.Functions[i].Name != p.Functions[i].Name || len(got.Functions[i].Code) != len(p.Functions[i].Code) {
			t.Fatalf("function %d mismatch", i)
		}
	}
}

func TestCompactLoadAndRun(t *testing.T) {
	ctx, _, data := compactProgram(t)
	i, err := bytecode.NewCompiler(ctx).LoadCompact(data)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("Run"); err != nil || got != 42 {
		t.Fatalf("Run = %v, %v; want 42", got, err)
	}
}

func TestCompactMatchesRegularImage(t *testing.T) {
	_, p, compact := compactProgram(t)
	regular, err := bytecode.MarshalBytecode(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(compact) >= len(regular) {
		t.Logf("compact=%d regular=%d; compression depends on program entropy", len(compact), len(regular))
	}
	var restored bytecode.Program
	if err := bytecode.UnmarshalCompact(compact, &restored); err != nil {
		t.Fatal(err)
	}
	regularRestored, err := bytecode.MarshalBytecode(&restored)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(regular, regularRestored) {
		t.Fatal("compact round-trip changed the regular artifact")
	}
}

func BenchmarkCompactLoad(b *testing.B) {
	ctx, _, compact := compactProgram(b)
	regularProgram := func() *bytecode.Program {
		_, p, _ := compactProgram(b)
		return p
	}()
	regular, err := bytecode.MarshalBytecode(regularProgram)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("compact", func(b *testing.B) {
		b.ReportMetric(float64(len(compact)), "bytes/image")
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ctx).LoadCompact(compact)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
	b.Run("regular", func(b *testing.B) {
		b.ReportMetric(float64(len(regular)), "bytes/image")
		b.ReportAllocs()
		for b.Loop() {
			i, err := bytecode.NewCompiler(ctx).Load(bytes.NewReader(regular), true)
			if err != nil {
				b.Fatal(err)
			}
			i.UnsafeRelease()
		}
	})
}

func BenchmarkCompactMarshal(b *testing.B) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("compact_bench.go", compactSource)
	if err != nil {
		b.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(mustMarshal(b, p))), "regular-bytes")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := bytecode.MarshalCompact(p); err != nil {
			b.Fatal(err)
		}
	}
}

func mustMarshal(b *testing.B, p *bytecode.Program) []byte {
	b.Helper()
	v, err := bytecode.MarshalBytecode(p)
	if err != nil {
		b.Fatal(err)
	}
	return v
}

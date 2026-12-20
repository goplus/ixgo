package bytecode_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	bc "github.com/goplus/ixgo/internal/bytecode"
)

const compactSource = `package main
func add(a, b int) int { return a+b }
func Run() int { return add(20, 22) }
func main() { _ = Run() }`

func compactProgram(t testing.TB, source string) (*ixgo.Context, *bytecode.Program, []byte) {
	t.Helper()
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("compact.go", source)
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
	_, p, data := compactProgram(t, compactSource)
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
	ctx, _, data := compactProgram(t, compactSource)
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
	_, p, compact := compactProgram(t, compactSource)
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

func TestCompactDeclaredSize(t *testing.T) {
	_, _, image := compactProgram(t, compactSource)
	size := binary.LittleEndian.Uint32(image[6:10])
	for _, tc := range []struct {
		size    uint32
		message string
	}{
		{bc.HeaderSize - 1, "invalid compact uncompressed size"},
		{bc.HeaderSize + bc.MaxSize + 1, "invalid compact uncompressed size"},
		{bc.HeaderSize + bc.MaxSize, "compact size mismatch"},
		{size - 1, "compact size mismatch"},
		{size + 1, "compact size mismatch"},
	} {
		binary.LittleEndian.PutUint32(image[6:10], tc.size)
		var p bytecode.Program
		if err := bytecode.UnmarshalCompact(image, &p); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("size %d: got %v, want %q", tc.size, err, tc.message)
		}
	}
}

func mediumCompactSource() string {
	var s strings.Builder
	s.WriteString(`package main
 type counter struct { value int }
 func (c counter) Add(x int) int { return c.value+x }
 `)
	for j := 0; j < 64; j++ {
		fmt.Fprintf(&s, "func step%d(c counter) int {\n return c.Add(%d)\n}\n", j, j)
	}
	s.WriteString("func main() {}")
	return s.String()
}

func BenchmarkCompactLoad(b *testing.B) {
	for _, tc := range []struct{ name, source string }{{"small", compactSource}, {"medium", mediumCompactSource()}} {
		b.Run(tc.name, func(b *testing.B) {
			ctx, p, compact := compactProgram(b, tc.source)
			regular := mustMarshal(b, p)
			c := bytecode.NewCompiler(ctx)
			b.Run("compact", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					i, err := c.LoadCompact(compact)
					if err != nil {
						b.Fatal(err)
					}
					i.UnsafeRelease()
				}
				b.ReportMetric(float64(len(compact)), "bytes/image")
			})
			b.Run("regular", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					i, err := c.Load(bytes.NewReader(regular), true)
					if err != nil {
						b.Fatal(err)
					}
					i.UnsafeRelease()
				}
				b.ReportMetric(float64(len(regular)), "bytes/image")
			})
		})
	}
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
	regularSize := len(mustMarshal(b, p))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := bytecode.MarshalCompact(p); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(regularSize), "regular-bytes")
}

func mustMarshal(b *testing.B, p *bytecode.Program) []byte {
	b.Helper()
	v, err := bytecode.MarshalBytecode(p)
	if err != nil {
		b.Fatal(err)
	}
	return v
}

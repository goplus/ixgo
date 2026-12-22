package bytecode_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	bytecodecmd "github.com/goplus/ixgo/cmd/internal/bytecode"
)

func TestMainTraceOutput(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("trace.go", `package main
func helper(n int) int { return n + 1 }
func main() { println(helper(41)) }
`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "trace.ixbc")
	if err := bytecodecmd.Write(path, program, false); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := bytecodecmd.Main([]string{"run", "-ssa-trace", path}, &stdout, &stderr)
	if code != 0 || strings.TrimSpace(stdout.String()) != "42" {
		t.Fatalf("run = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
	}
	if !strings.Contains(stderr.String(), "Entering main.helper") {
		t.Fatalf("trace output not routed to stderr: %q", stderr.String())
	}
}

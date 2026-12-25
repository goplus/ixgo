package runner_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/bytecode/file"
	"github.com/goplus/ixgo/backend/bytecode/runner"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/os"
	_ "github.com/goplus/ixgo/pkg/strings"
	_ "github.com/goplus/ixgo/pkg/sync/atomic"
	"github.com/goplus/ixgo/reg"
)

func TestRunArtifact(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "os"
var initialized bool
func init() { initialized = true }
func main() {
	if !initialized || len(os.Args) != 2 || os.Args[0] != "test.ixbc" || os.Args[1] != "-arg" { panic("unexpected command state") }
	os.Exit(7)
}`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	// A process-wide binding chosen by the embedding application takes precedence.
	previous, ok := reg.LookupExternal("os.Exit")
	t.Cleanup(func() {
		if ok {
			reg.RegisterExternal("os.Exit", previous.Interface())
		} else {
			reg.RegisterExternal("os.Exit", nil)
		}
	})
	var exitCode int
	reg.RegisterExternal("os.Exit", func(code int) { exitCode = code })
	for _, format := range []struct {
		name  string
		write func(io.Writer, *file.Program) error
	}{
		{"standard", file.Write},
		{"compact", file.WriteCompact},
	} {
		t.Run(format.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := format.write(&b, p); err != nil {
				t.Fatal(err)
			}
			artifact, err := file.Read(&b)
			if err != nil {
				t.Fatal(err)
			}
			exitCode = 0
			old := slices.Clone(os.Args)
			code, err := runner.Run(context.Background(), artifact, "test.ixbc", []string{"-arg"}, nil)
			if err != nil || code != 0 || exitCode != 7 {
				t.Fatalf("Run = %d, %v; registered os.Exit received %d", code, err, exitCode)
			}
			if !slices.Equal(os.Args, old) {
				t.Fatalf("os.Args = %v, want %v", os.Args, old)
			}
		})
	}
}

func TestLinkArtifact(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
var initialized bool
func init() { initialized = true; println("init") }
func Ready() bool { return initialized }
func main() { println("main") }
`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	vm, err := runner.Link(p, runner.Config{Output: &output})
	if err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("Link ran package code: %q", output.String())
	}
	if err := vm.RunInit(); err != nil {
		t.Fatal(err)
	}
	if ready, err := vm.RunFunc("Ready"); err != nil || ready != true {
		t.Fatalf("RunFunc(Ready) = %v, %v", ready, err)
	}
	if code, err := vm.RunMain(); err != nil || code != 0 {
		t.Fatalf("RunMain = %d, %v", code, err)
	}
	if got := output.String(); got != "init\nmain\n" {
		t.Fatalf("output = %q", got)
	}
	if vm, err := runner.Link(nil, runner.Config{}); err == nil || vm != nil {
		t.Fatalf("Link(nil) = %v, %v", vm, err)
	}
	if code, err := runner.Run(context.Background(), nil, "test.ixbc", nil, nil); code != 2 || err == nil {
		t.Fatalf("Run(nil) = %d, %v", code, err)
	}
	if vm, err := runner.LinkWithTypes(p, runner.Config{}, nil); err == nil || vm != nil {
		t.Fatalf("LinkWithTypes(nil decoder) = %v, %v", vm, err)
	}
	dec := func() *file.Decoder {
		var b bytes.Buffer
		if err := file.Write(&b, p); err != nil {
			t.Fatal(err)
		}
		_, dec, err := file.ReadWithTypes(&b)
		if err != nil {
			t.Fatal(err)
		}
		return dec
	}()
	// The decoder contains only type information, so changing the artifact mode
	// after decoding is safe for this structural-mode mismatch check.
	p.Mode = file.ModeDisableRecover
	if vm, err := runner.LinkWithTypes(p, runner.Config{DisableRecover: false}, dec); err == nil || vm != nil {
		t.Fatalf("LinkWithTypes(mode mismatch) = %v, %v", vm, err)
	}
}

func TestLinkInterfaceMethodOverride(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "strings"
type sized interface { Len() int }
func invoke(v sized) int { return v.Len() }
func main() { if invoke(strings.NewReader("abc")) != 99 { panic("override not used") } }
`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	const key = "(*strings.Reader).Len"
	previous, ok := reg.LookupExternal(key)
	t.Cleanup(func() {
		if ok {
			reg.RegisterExternal(key, previous.Interface())
		} else {
			reg.RegisterExternal(key, nil)
		}
	})
	reg.RegisterExternal(key, func(*strings.Reader) int { return 99 })
	if code, err := runner.Run(context.Background(), p, "test.ixbc", nil, io.Discard); code != 0 || err != nil {
		t.Fatalf("Run = %d, %v", code, err)
	}
}

func TestLinkHostReferences(t *testing.T) {
	const unused = "example.com/unregistered-host"
	if reg.HasPackage(unused) {
		t.Fatalf("test requires %q to be unregistered", unused)
	}
	for _, missing := range []bool{false, true} {
		name, source := "unused host package", `package main
import "fmt"
func Message() string { return fmt.Sprint("hello world") }
func main() { println(Message()) }
`
		if missing {
			name, source = "missing host symbol", `package main
func missingHostFunc()
func main() { missingHostFunc() }
`
		}
		t.Run(name, func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			pkg, err := ctx.LoadFile("main.go", source)
			if err != nil {
				t.Fatal(err)
			}
			p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
			if err != nil {
				t.Fatal(err)
			}
			p.Packages = append(p.Packages, file.Package{Path: unused, Name: "unused", Host: true})
			var output bytes.Buffer
			code, err := runner.Run(context.Background(), p, "test.ixbc", nil, &output)
			if missing {
				if code != 2 || err == nil || !strings.Contains(err.Error(), `unresolved host symbol "main.missingHostFunc"`) {
					t.Fatalf("Run = %d, %v; want a missing-symbol link error", code, err)
				}
				return
			}
			if code != 0 || err != nil || output.String() != "hello world\n" {
				t.Fatalf("Run = %d, %v; output = %q", code, err, output.String())
			}
		})
	}
}

func TestRunExportedAtomicPointerArtifact(t *testing.T) {
	const source = `package main
import (
	"fmt"
	"log"
	"os"
	"sync/atomic"
)
func main() {
	fmt.Println(os.Args)
	log.Println("hello world")
	var a atomic.Pointer[int]
	a.Store(new(100))
	println(*a.Load())
}
`
	const maxArtifactSize = 256 << 10
	ctx := ixgo.NewContext(0)
	ctx.Backend = "stack"
	pkg, err := ctx.LoadFile("main.go", source)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []struct {
		name    string
		write   func(io.Writer, *file.Program) error
		compact bool
	}{
		{"standard", file.Write, false},
		{"compact", file.WriteCompact, true},
	} {
		t.Run(format.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := format.write(&b, p); err != nil {
				t.Fatal(err)
			}
			data := b.Bytes()
			magic := []byte{'I', 'X', 'G', 'O', 'B', 'C', 0, file.Version}
			if !format.compact && !bytes.HasPrefix(data, magic) {
				t.Fatalf("artifact magic = % x, want % x", data[:min(len(data), len(magic))], magic)
			}
			if len(data) > maxArtifactSize {
				t.Fatalf("artifact size = %d bytes, want <= %d", len(data), maxArtifactSize)
			}
			artifact, err := file.Read(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			code, err := runner.Run(context.Background(), artifact, "main.ixbc", []string{"arg"}, &output)
			if err != nil || code != 0 {
				t.Fatalf("Run = %d, %v", code, err)
			}
			got := output.String()
			if !strings.Contains(got, "100") {
				t.Fatalf("output = %q", got)
			}
		})
	}
}

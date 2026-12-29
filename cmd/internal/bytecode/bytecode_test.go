package bytecode

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/bytecode/file"
	"github.com/goplus/ixgo/reg"
)

func TestInfoControlStatus(t *testing.T) {
	p := &file.Program{
		Version: file.Version,
		Main:    "example.com/hello",
		GOOS:    "linux",
		GOARCH:  "arm64",
		Mode:    file.ModeDisableRecover,
		GC:      true,
		Packages: []file.Package{
			{Path: "example.com/hello", Name: "main"},
		},
	}
	path := filepath.Join(t.TempDir(), "control.ixbc")
	if err := Write(path, p, false); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Main([]string{path}, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		!strings.Contains(stdout.String(), "\nRecover: disabled\nGC: enabled\n") {
		t.Fatalf("info = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
	}
}

func TestInfoImportsIndirectHostMethod(t *testing.T) {
	reg.RegisterPackage(&reg.Package{
		Name: "factory",
		Path: "example.org/bytecode/infofactory",
		Funcs: map[string]reflect.Value{
			"NewReader": reflect.ValueOf(strings.NewReader),
		},
	})
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "example.org/bytecode/infofactory"
func main() { println(factory.NewReader("abc").Len()) }
`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range p.Packages {
		if pkg.Path == "strings" {
			t.Fatal("strings unexpectedly recorded in Program.Packages")
		}
	}
	path := filepath.Join(t.TempDir(), "indirect.ixbc")
	if err := Write(path, p, false); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	const want = "\nImports: 2\n" +
		"  \"github.com/goplus/ixgo/pkg/example.org/bytecode/infofactory\"\n" +
		"  \"github.com/goplus/ixgo/pkg/strings\"\n"
	if code := Main([]string{path}, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		!strings.Contains(stdout.String(), want) {
		t.Fatalf("info = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
	}
}

func TestQuoteControl(t *testing.T) {

	got := quoteControl("name\x00\x1b\a\x7f")
	if got != `name\x00\x1b\a\x7f` {
		t.Fatalf("quoteControl = %q", got)
	}
}

func TestRun(t *testing.T) {
	p := &file.Program{
		Version: file.Version,
		Main:    "example.com/hello",
		GOOS:    "linux",
		GOARCH:  "arm64",
		Packages: []file.Package{
			{Path: "example.com/hello", Name: "main"},
		},
	}
	dir := t.TempDir()
	for _, format := range []struct {
		name    string
		compact bool
	}{
		{"standard", false},
		{"compact", true},
	} {
		t.Run(format.name, func(t *testing.T) {
			path := filepath.Join(dir, format.name+".ixbc")
			if err := Write(path, p, format.compact); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := Main([]string{path}, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
				!strings.Contains(stdout.String(), "Main package: \"example.com/hello\"\nTarget: \"linux\"/\"arm64\"\n") ||
				!strings.Contains(stdout.String(), "\nEmbedded SSA trace: no\nRecover: enabled\nGC: disabled\n") ||
				!strings.Contains(stdout.String(), "\nImports: 0\n") {
				t.Fatalf("run = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
			}
			if err := os.WriteFile(path, data[:len(data)-1], 0600); err != nil {
				t.Fatal(err)
			}
			stdout.Reset()
			if code := Main([]string{path}, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), path) {
				t.Fatalf("run on truncated file = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
			}
		})
	}
	for _, tt := range []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"-help"}, 0, "Usage:"},
		{nil, 2, "Usage:"},
		{[]string{"one", "two"}, 2, "Usage:"},
		{[]string{"run"}, 2, "Usage:"},
		{[]string{"run", "-h"}, 0, "Usage:"},
		{[]string{"run", "-ssa-trace"}, 2, "Usage:"},
		{[]string{"run", "-ssa-trace", filepath.Join(dir, "missing")}, 1, "missing"},
		{[]string{filepath.Join(dir, "missing")}, 1, "missing"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Main(tt.args, &stdout, &stderr); code != tt.code || stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.msg) {
			t.Errorf("run(%v) = %d, stdout = %q, stderr = %q", tt.args, code, &stdout, &stderr)
		}
	}
}

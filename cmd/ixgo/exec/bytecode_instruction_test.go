//go:build instruction

package exec

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBytecodeBuildRun(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "hello.go")
	marker := filepath.Join(dir, "initialized")
	text := `package main
import ("fmt"; "os")
var count int
func init() { count++; if err := os.WriteFile(` + "`" + marker + "`" + `, []byte("init"), 0600); err != nil { panic(err) } }
func main() { fmt.Printf("hello %d %s\n", count, os.Args[1]); os.Exit(7) }
`
	if err := os.WriteFile(source, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "hello.ixbc")
	if out, err := bytecodeCLI(t, "bytecode", "build", source); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("build executed init: %v", err)
	}
	original, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{output, source} {
		out, err := bytecodeCLI(t, "bytecode", "build", "-o", target, source)
		if err == nil || !strings.Contains(out, "never overwritten") {
			t.Fatalf("overwrite: %v\n%s", err, out)
		}
	}
	if data, _ := os.ReadFile(source); string(data) != text {
		t.Fatal("source was overwritten")
	}
	if data, _ := os.ReadFile(output); string(data) != string(original) {
		t.Fatal("bytecode was overwritten")
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 2; n++ {
		out, err := bytecodeCLI(t, "bytecode", "run", output, "world")
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 7 || !strings.Contains(out, "hello 1 world") {
			t.Fatalf("run: %v\n%s", err, out)
		}
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("run did not execute init: %v", err)
	}
}

func TestBytecodeSingleFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	text := "package main; var count int; func init() { count++ }; func main() { if count != 1 { panic(count) }; println(42) }"
	if err := os.WriteFile(source, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "main.ixbc")
	if out, err := bytecodeCLI(t, "bytecode", "build", source); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, target := range []string{source, output} {
		if out, err := bytecodeCLI(t, "bytecode", "build", "-o", target, source); err == nil || !strings.Contains(out, "never overwritten") {
			t.Fatalf("overwrite: %v\n%s", err, out)
		}
	}
	if data, _ := os.ReadFile(source); string(data) != text {
		t.Fatal("source was overwritten")
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if out, err := bytecodeCLI(t, "bytecode", "run", output); err != nil || !strings.Contains(out, "42") {
		t.Fatalf("run: %v\n%s", err, out)
	}
}

func TestBytecodeDirectory(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"main.go":  "package main; func main() { if value() != 42 { panic(\"bad value\") } }",
		"value.go": "package main; func value() int { return 42 }",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	output := filepath.Join(t.TempDir(), "package.ixbc")
	if out, err := bytecodeCLI(t, "bytecode", "build", "-o", output, dir); err != nil {
		t.Fatalf("build directory: %v\n%s", err, out)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if out, err := bytecodeCLI(t, "bytecode", "run", output); err != nil {
		t.Fatalf("run directory bytecode: %v\n%s", err, out)
	}
}

func TestBytecodeInvalidInputs(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct{ name, text string }{
		{"bad.go", "package main; func main( {"},
		{"library.go", "package library; func F() {}"},
		{"no-main.go", "package main; func F() {}"},
	} {
		path := filepath.Join(dir, tt.name)
		if err := os.WriteFile(path, []byte(tt.text), 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := bytecodeCLI(t, "bytecode", "build", path); err == nil {
			t.Fatalf("invalid build succeeded: %s", out)
		}
	}
	bad := filepath.Join(dir, "bad.ixbc")
	if err := os.WriteFile(bad, []byte("not bytecode"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{bad, filepath.Join(dir, "missing.ixbc")} {
		if out, err := bytecodeCLI(t, "bytecode", "run", path); err == nil {
			t.Fatalf("invalid run succeeded: %s", out)
		}
	}
}

//go:build instruction

package ixgo

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBytecodeCrossProcess(t *testing.T) {
	const key = "IXGO_BYTECODE_CHILD"
	if path := os.Getenv(key); path != "" {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		i, err := NewContext(DisableMemo | EnableBytecodeDispatch).LoadBytecode(f)
		if err != nil {
			t.Fatal(err)
		}
		if err = i.RunInit(); err != nil {
			t.Fatal(err)
		}
		got, err := i.RunFunc("Run")
		if err != nil || got != 42 {
			t.Fatalf("got %v,%v", got, err)
		}
		return
	}
	const source = `package main
 type counter struct{n int}
 func(c *counter)Add(x int)int{c.n+=x;return c.n}
 var base=40
 func Run()int {c:=&counter{base};var a interface{Add(int)int}=c;f:=func()int{return a.Add(2)};return f()}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("removed_source.go", source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "program.ixbc")
	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(source)) {
		t.Fatal("file contains source program")
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestBytecodeCrossProcess$")
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, key+"=") {
			command.Env = append(command.Env, v)
		}
	}
	command.Env = append(command.Env, key+"="+path)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, output)
	}
}

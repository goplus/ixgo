package flags

import (
	"flag"
	"io"
	"testing"
)

func TestBackendFlag(t *testing.T) {
	original := Backend
	t.Cleanup(func() { Backend = original })
	if Backend != "stack" {
		t.Fatalf("default backend = %q, want stack", Backend)
	}
	global := flag.NewFlagSet("ixgo", flag.ContinueOnError)
	command := flag.NewFlagSet("run", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	command.SetOutput(io.Discard)
	AddBackendFlag(global)
	AddBackendFlag(command)
	for _, name := range backends {
		if err := global.Parse([]string{"-backend", name}); err != nil || Backend != name {
			t.Fatalf("select %q: backend = %q, err = %v", name, Backend, err)
		}
		if err := command.Parse(nil); err != nil || Backend != name {
			t.Fatalf("inherit %q: backend = %q, err = %v", name, Backend, err)
		}
	}
	if err := command.Parse([]string{"-backend=stack"}); err != nil || Backend != "stack" {
		t.Fatalf("override with stack: backend = %q, err = %v", Backend, err)
	}
	if err := command.Parse([]string{"-backend=unknown"}); err == nil {
		t.Fatal("accepted unknown backend")
	}
}

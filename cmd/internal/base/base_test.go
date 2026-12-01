package base

import "testing"

func TestCommandNames(t *testing.T) {
	for _, tt := range []struct {
		usage, long, name string
	}{
		{"ixgo", "ixgo", "ixgo"},
		{"ixgo build [flags] [package]", "build", "build"},
		{"ixgo bytecode", "bytecode", "bytecode"},
		{"ixgo bytecode build [-o file] <file.go>", "bytecode build", "build"},
		{"ixgo bytecode run <file.ixbc> [arguments...]", "bytecode run", "run"},
	} {
		cmd := &Command{UsageLine: tt.usage}
		if cmd.LongName() != tt.long || cmd.Name() != tt.name {
			t.Errorf("%q: got %q, %q; want %q, %q", tt.usage, cmd.LongName(), cmd.Name(), tt.long, tt.name)
		}
	}
}

package exec

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestBytecodeCLIHelper(t *testing.T) {
	if os.Getenv("IXGO_TEST_BYTECODE_CLI") != "1" {
		return
	}
	for n, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"ixgo"}, os.Args[n+1:]...)
			Main()
			return
		}
	}
	t.Fatal("missing CLI arguments")
}

func bytecodeCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestBytecodeCLIHelper$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "IXGO_TEST_BYTECODE_CLI=1")
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func TestBytecodeHelp(t *testing.T) {
	for _, args := range [][]string{
		{"help", "bytecode"},
		{"bytecode", "help"},
		{"bytecode", "build", "-h"},
		{"bytecode", "run", "-h"},
	} {
		output, err := bytecodeCLI(t, args...)
		if err != nil || !strings.Contains(output, "instruction") {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
	for _, sub := range []string{"build", "run"} {
		output, _ := bytecodeCLI(t, "help", "bytecode", sub)
		for _, text := range []string{"GOARCH", "host", "source", "trusted"} {
			if !strings.Contains(output, text) {
				t.Errorf("%s help missing %q: %s", sub, text, output)
			}
		}
	}
}

func TestBytecodeUsage(t *testing.T) {
	for _, args := range [][]string{
		{"bytecode"}, {"bytecode", "invalid"},
		{"bytecode", "build"}, {"bytecode", "build", "a.go", "b.go"},
		{"bytecode", "build", "-bad", "a.go"}, {"bytecode", "run"},
	} {
		if output, err := bytecodeCLI(t, args...); err == nil {
			t.Fatalf("%v unexpectedly succeeded: %s", args, output)
		}
	}
}

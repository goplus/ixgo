//go:build !instruction

package exec

import (
	"strings"
	"testing"
)

func TestBytecodeRequiresInstruction(t *testing.T) {
	for _, args := range [][]string{
		{"bytecode", "build", "missing.go"},
		{"bytecode", "run", "missing.ixbc"},
	} {
		output, err := bytecodeCLI(t, args...)
		if err == nil || !strings.Contains(output, "-tags instruction") {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
}

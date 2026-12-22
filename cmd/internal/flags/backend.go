package flags

import (
	"flag"
	"fmt"
	"slices"
	"strings"
)

var backends = []string{"stack", "bytecode"}

// Backend is the interpreter selected for the current command.
var Backend = "stack"

// AddBackendFlag adds the interpreter selector to a command's flags.
func AddBackendFlag(fs *flag.FlagSet) {
	choices := strings.Join(backends, ", ")
	fs.Func("backend", "interpreter backend: "+choices+" (default stack)", func(name string) error {
		if !slices.Contains(backends, name) {
			return fmt.Errorf("unknown interpreter backend %q; choose from %s", name, choices)
		}
		Backend = name
		return nil
	})
}

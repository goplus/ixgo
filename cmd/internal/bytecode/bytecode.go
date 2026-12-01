// Package bytecode implements the ixgo bytecode commands.
package bytecode

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goplus/ixgo/cmd/internal/base"
)

const supportHelp = `Requires an ixgo executable built with -tags instruction:
  go build -tags instruction ./cmd/ixgo

The versioned .ixbc format requires the same format version, Go runtime version,
GOOS, GOARCH and ixgo compiler, plus compatible registered host packages and
bindings in the runner. It is not a portable executable or a runtime snapshot.
Only load trusted bytecode; it executes with the privileges of the host.
Tracing, REPL evaluation and execution hooks require source compilation.`

var Cmd = &base.Command{
	UsageLine: "ixgo bytecode",
	Short:     "build and run instruction bytecode (requires -tags instruction)",
	Commands:  []*base.Command{buildCmd, runCmd},
}

var buildCmd = &base.Command{
	UsageLine: "ixgo bytecode build [-o file] <file.go|directory>",
	Short:     "compile a Go main file or directory to bytecode",
	Long: `compile a Go main file or directory to bytecode without running init or main

The default output is <source-stem>.ixbc next to a file, or <directory>.ixbc
next to a directory. Existing output files are never overwritten, even with -o.
Directories use the same Go/XGo loading as ixgo build; package import paths and
multiple file arguments are not supported. Single files use the existing source
loader. Unsupported exports are reported as errors, not source fallbacks.

` + supportHelp,
}

var runCmd = &base.Command{
	UsageLine: "ixgo bytecode run <file.ixbc> [arguments...]",
	Short:     "load bytecode, run package initialization once, then run main",
	Long: `load bytecode, run package initialization once, then run main

Loading does not compile source or run init. This command explicitly runs init
before main and passes trailing arguments to the program. Missing host bindings
and incompatible files are errors; there is no automatic source recompilation.

` + supportHelp,
	Run: commandRun,
}

func init() {
	buildCmd.Run = commandBuild
}

func commandBuild(cmd *base.Command, args []string) {
	output, input, err := parseBuild(args)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err == nil {
		err = buildBytecode(input, output)
	}
	exitError(err)
}

func parseBuild(args []string) (output, input string, err error) {
	fs := flag.NewFlagSet("ixgo bytecode build", flag.ContinueOnError)
	fs.StringVar(&output, "o", "", "output file (must not already exist)")
	fs.Usage = func() {
		detail := buildCmd.Long
		if detail == "" {
			detail = buildCmd.Short
		}
		fmt.Fprintf(fs.Output(), "%s\n\nUsage: %s\n", detail, buildCmd.UsageLine)
		fs.PrintDefaults()
	}
	if err = fs.Parse(args); err != nil {
		return
	}
	if fs.NArg() != 1 {
		err = fmt.Errorf("usage: %s", buildCmd.UsageLine)
		return
	}
	input = fs.Arg(0)
	return
}

func commandRun(cmd *base.Command, args []string) {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		detail := cmd.Long
		if detail == "" {
			detail = cmd.Short
		}
		fmt.Fprintf(os.Stderr, "%s\n\nUsage: %s\n", detail, cmd.UsageLine)
		return
	}
	if len(args) == 0 {
		exitError(fmt.Errorf("usage: %s", cmd.UsageLine))
		return
	}
	code, err := runBytecode(args[0], args[1:])
	exitError(err)
	os.Exit(code)
}

func exitError(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func defaultOutput(input string, isDir bool) string {
	if isDir {
		return filepath.Clean(input) + ".ixbc"
	}
	return strings.TrimSuffix(input, filepath.Ext(input)) + ".ixbc"
}

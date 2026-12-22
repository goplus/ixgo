// Package bytecode implements bytecode file commands shared by ixgo and ixbc.
package bytecode

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/goplus/ixgo/backend/bytecode/file"
	"github.com/goplus/ixgo/backend/bytecode/runner"
)

// Main handles the standalone ixbc command.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "run" {
		flags := flag.NewFlagSet("ixbc run", flag.ContinueOnError)
		flags.SetOutput(stderr)
		var trace bool
		flags.BoolVar(&trace, "ssa-trace", false, "trace interpreter code")
		flags.Usage = func() {
			fmt.Fprintln(stderr, "Usage: ixbc run [-ssa-trace] <bytecode-file> [args...]")
		}
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if flags.NArg() < 1 {
			flags.Usage()
			return 2
		}
		path := flags.Arg(0)
		code, err := RunWithConfig(path, flags.Args()[1:], stdout, runner.Config{EnableTracing: trace})
		if err != nil {
			fmt.Fprintf(stderr, "ixbc: %v\n", err)
		}
		return code
	}

	flags := flag.NewFlagSet("ixbc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: ixbc <bytecode-file>\n       ixbc run [-ssa-trace] <bytecode-file> [args...]")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	path := flags.Arg(0)
	if err := Info(path, stdout); err != nil {
		fmt.Fprintf(stderr, "ixbc: %v\n", err)
		return 1
	}
	return 0
}

func read(path string) (*file.Program, *file.Decoder, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	p, dec, err := file.ReadWithTypes(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, dec, nil
}

// Write encodes p and saves it in standard or compact format.
func Write(path string, p *file.Program, compact bool) error {
	marshal := file.Marshal
	if compact {
		marshal = file.MarshalCompact
	}
	data, err := marshal(p)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, data, 0666)
}

// Run reads and executes a bytecode file with the registered host bindings.
func Run(path string, args []string, output io.Writer) (int, error) {
	return RunWithConfig(path, args, output, runner.Config{})
}

// RunWithConfig reads and executes a bytecode file with interpreter settings.
func RunWithConfig(path string, args []string, output io.Writer, config runner.Config) (int, error) {
	p, dec, err := read(path)
	if err != nil {
		return 1, err
	}
	code, err := runner.RunWithTypesConfig(context.Background(), p, dec, path, args, output, config)
	if err != nil {
		err = fmt.Errorf("%s: %w", path, err)
	}
	return code, err
}

// Info prints the metadata of a bytecode file.
func Info(path string, stdout io.Writer) error {
	p, dec, err := read(path)
	if err != nil {
		return err
	}
	return printInfo(stdout, p, dec)
}

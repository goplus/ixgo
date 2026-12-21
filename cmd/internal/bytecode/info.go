package bytecode

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/goplus/ixgo/cmd/internal/base"
)

// InfoCmd is the ixgo subcommand for inspecting bytecode files.
var InfoCmd = &base.Command{
	UsageLine: "ixgo info <bytecode-file>",
	Short:     "validate a bytecode file and list its packages, types, and symbols",
	Run:       infoCmd,
}

func infoCmd(cmd *base.Command, args []string) {
	flags := flag.NewFlagSet("ixgo info", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() { fmt.Fprintln(os.Stderr, "Usage:", cmd.UsageLine) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		os.Exit(2)
	}
	if flags.NArg() != 1 {
		flags.Usage()
		os.Exit(2)
	}
	if err := Info(flags.Arg(0), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "ixgo info: %v\n", err)
		os.Exit(1)
	}
}

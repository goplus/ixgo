//go:build instruction

package bytecode

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/cmd/internal/load"
	"golang.org/x/tools/go/ssa"
)

func buildBytecode(input, output string) error {
	input, err := filepath.Abs(input)
	if err != nil {
		return err
	}
	isDir, err := load.IsDir(input)
	if err != nil {
		return err
	}
	if output == "" {
		output = defaultOutput(input, isDir)
	}
	ctx := ixgo.NewContext(ixgo.EnableBytecodeDispatch)
	var pkg *ssa.Package
	if isDir {
		if load.SupportGop && load.IsGopProject(input) {
			if err = load.BuildGopDir(ctx, input); err != nil {
				return err
			}
		}
		pkg, err = ctx.LoadDir(input, false)
	} else {
		pkg, err = ctx.LoadFile(input, nil)
	}
	if err != nil {
		return err
	}
	if pkg.Pkg.Name() != "main" || pkg.Func("main") == nil {
		return fmt.Errorf("ixgo bytecode build: input must be a main package with a main function")
	}
	i, err := ctx.NewInterp(pkg)
	if err != nil {
		return err
	}
	defer i.UnsafeRelease()
	b, err := i.ExportBytecode()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		return fmt.Errorf("ixgo bytecode build: create output (existing files are never overwritten): %w", err)
	}
	_, writeErr := b.WriteTo(f)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(output)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}

func runBytecode(input string, args []string) (int, error) {
	f, err := os.Open(input)
	if err != nil {
		return 2, err
	}
	ctx := ixgo.NewContext(ixgo.EnableBytecodeDispatch)
	i, loadErr := ctx.LoadBytecode(f)
	closeErr := f.Close()
	if loadErr != nil {
		return 2, loadErr
	}
	defer i.UnsafeRelease()
	if closeErr != nil {
		return 2, closeErr
	}
	// RunInterp sets program arguments and calls RunInit before RunMain.
	return ctx.RunInterp(i, input, args)
}

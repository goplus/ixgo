//go:build !instruction

package bytecode

import (
	"errors"

	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

// Compile requires the instruction build tag. Loading artifacts is always available.
func (c *Compiler) Compile(*ssa.Package) (*interp.Interp, error) {
	return nil, errors.New("bytecode: source compilation requires the instruction build tag")
}

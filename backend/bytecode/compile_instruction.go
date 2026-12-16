//go:build instruction

package bytecode

import (
	"bytes"
	"fmt"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

// Compile produces and links bytecode using the existing SSA artifact exporter.
func (c *Compiler) Compile(pkg *ssa.Package) (*interp.Interp, error) {
	if pkg == nil || pkg.Prog == nil || pkg.Pkg == nil {
		return nil, fmt.Errorf("bytecode: missing SSA package")
	}
	source, err := ixgo.NewCompiler(c.ctx, pkg).NewInterpWithConfig(ixgo.InterpConfig{
		Mode: c.ctx.Mode&^ixgo.EnableTracing | ixgo.EnableBytecodeDispatch | ixgo.DisableMemo | ixgo.SupportMultipleInterp,
	})
	if source != nil {
		defer source.UnsafeRelease()
	}
	if err != nil {
		return nil, err
	}
	artifact, err := ixgo.ExportBytecode(source)
	if err != nil {
		return nil, err
	}
	data, err := artifact.MarshalBinary()
	if err != nil {
		return nil, err
	}
	return c.Load(bytes.NewReader(data))
}

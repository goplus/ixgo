package bytecode

import (
	"github.com/goplus/ixgo/backend/bytecode/file"
	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

// CompactImage is the compressed transport form of a complete bytecode artifact.
type CompactImage struct{ Program Program }

// MarshalCompact encodes a complete artifact as a compressed image.
func MarshalCompact(p *Program) ([]byte, error) { return file.MarshalCompact(p) }

// UnmarshalCompact restores and validates a compressed artifact.
func UnmarshalCompact(data []byte, p *Program) error { return file.UnmarshalCompact(data, p) }

// LoadCompact restores and links a compact artifact with the current host.
func (c *Compiler) LoadCompact(data []byte) (*interp.Interp, error) {
	var p Program
	if err := UnmarshalCompact(data, &p); err != nil {
		return nil, err
	}
	return c.Link(&p)
}

// ExportCompact lowers source and returns its compact transport image.
func ExportCompact(c *Compiler, pkg *ssa.Package) ([]byte, error) {
	p, err := ExportBytecode(c, pkg)
	if err != nil {
		return nil, err
	}
	return MarshalCompact(p)
}

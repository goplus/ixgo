// Package file reads and writes portable ixgo bytecode without a compiler or runtime.
package file

import (
	"io"

	bc "github.com/goplus/ixgo/internal/bytecode"
)

const Version = bc.Version

type (
	Program   = bc.Program
	Package   = bc.Package
	Function  = bc.Function
	Global    = bc.Global
	External  = bc.External
	Member    = bc.Member
	Method    = bc.Method
	TypeTable = bc.TypeTable
)

// Read verifies and decodes a standard or compact artifact.
func Read(r io.Reader) (*Program, error) {
	p, err := bc.ReadArtifact(r)
	if err != nil {
		return nil, err
	}
	if err := bc.ValidateProgram(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Marshal encodes the standard file format.
func Marshal(p *Program) ([]byte, error) { return bc.Marshal(p) }

// MarshalCompact encodes the compressed file format.
func MarshalCompact(p *Program) ([]byte, error) { return bc.MarshalCompact(p) }

// UnmarshalCompact decodes a compact image into p.
func UnmarshalCompact(data []byte, p *Program) error { return bc.UnmarshalCompact(data, p) }

// Write writes the standard file format.
func Write(w io.Writer, p *Program) error { return write(w, p, Marshal) }

// WriteCompact writes the compressed file format.
func WriteCompact(w io.Writer, p *Program) error { return write(w, p, MarshalCompact) }

func write(w io.Writer, p *Program, marshal func(*Program) ([]byte, error)) error {
	data, err := marshal(p)
	if err != nil {
		return err
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

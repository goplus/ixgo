package bytecode

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/interp"
	"golang.org/x/tools/go/ssa"
)

const (
	compactMagic   = "IXBC"
	compactVersion = 1
	compactHeader  = 12
)

// CompactImage is the compressed transport form of a complete bytecode
// artifact. The artifact remains the single schema owner; this format adds a
// small header and compresses the complete image, so every instruction, Aux
// record, type, symbol, and debug record survives the round trip.
type CompactImage struct{ Program bc.Program }

// MarshalCompact encodes a complete artifact and compresses it as one stream.
// It is intentionally separate from MarshalBytecode while its size and load
// characteristics are being evaluated.
func MarshalCompact(p *Program) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("bytecode: nil compact program")
	}
	raw, err := bc.Marshal(p)
	if err != nil {
		return nil, err
	}
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err = zw.Write(raw); err != nil {
		return nil, err
	}
	if err = zw.Close(); err != nil {
		return nil, err
	}
	out := make([]byte, compactHeader, compactHeader+compressed.Len())
	copy(out, compactMagic)
	binary.LittleEndian.PutUint16(out[4:6], compactVersion)
	binary.LittleEndian.PutUint32(out[6:10], uint32(len(raw)))
	binary.LittleEndian.PutUint16(out[10:12], 0)
	return append(out, compressed.Bytes()...), nil
}

// UnmarshalCompact restores the complete artifact and validates its envelope.
func UnmarshalCompact(data []byte, p *Program) error {
	if p == nil || len(data) < compactHeader || string(data[:4]) != compactMagic {
		return fmt.Errorf("bytecode: invalid compact image")
	}
	if binary.LittleEndian.Uint16(data[4:6]) != compactVersion {
		return fmt.Errorf("bytecode: unsupported compact image version")
	}
	want := binary.LittleEndian.Uint32(data[6:10])
	// The compressed stream contains the entire framed artifact.
	if want < bc.HeaderSize || want > bc.HeaderSize+bc.MaxSize {
		return fmt.Errorf("bytecode: invalid compact uncompressed size %d", want)
	}
	zr, err := zlib.NewReader(bytes.NewReader(data[compactHeader:]))
	if err != nil {
		return fmt.Errorf("bytecode: invalid compact stream: %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(zr, int64(want)+1))
	closeErr := zr.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if uint64(len(raw)) != uint64(want) {
		return fmt.Errorf("bytecode: compact size mismatch")
	}
	decoded, err := bc.Read(bytes.NewReader(raw), true)
	if err != nil {
		return err
	}
	*p = decoded
	return nil
}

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

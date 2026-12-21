package bytecode

import (
	"bufio"

	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	compactMagic   = "IXBC"
	compactVersion = 1
	compactHeader  = 12
)

// MarshalCompact encodes a complete artifact and compresses it as one stream.
// It is intentionally separate from MarshalBytecode while its size and load
// characteristics are being evaluated.
func MarshalCompact(p *Program) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("bytecode: nil compact program")
	}
	raw, err := Marshal(p)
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
	if want < HeaderSize || want > HeaderSize+MaxSize {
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
	decoded, err := Read(bytes.NewReader(raw), true)
	if err != nil {
		return err
	}
	*p = decoded
	return nil
}

// ReadArtifact decodes either a framed program or a compact image.
func ReadArtifact(r io.Reader) (Program, error) {
	input := bufio.NewReader(r)
	magic, err := input.Peek(len(compactMagic))
	if err != nil || string(magic) != compactMagic {
		return Read(input, true)
	}
	// Leave room for zlib overhead on an incompressible maximum-size program.
	const maxCompactSize = 2*MaxSize + compactHeader
	data, err := io.ReadAll(io.LimitReader(input, maxCompactSize+1))
	if err != nil {
		return Program{}, err
	}
	if len(data) > maxCompactSize {
		return Program{}, fmt.Errorf("bytecode: compact image exceeds limit")
	}
	var p Program
	err = UnmarshalCompact(data, &p)
	return p, err
}

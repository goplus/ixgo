package bytecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
)

const Version = 1
const MaxSize = 64 << 20

const magicSize = 8

var Magic = [magicSize]byte{'I', 'X', 'G', 'O', 'B', 'C', 0, Version}

// HeaderSize includes the magic, payload length and checksum.
const HeaderSize = magicSize + 4 + sha256.Size

func Marshal(p *Program) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("ixgo bytecode: nil program")
	}
	payload, err := Encode(p)
	if err != nil {
		return nil, err
	}
	if len(payload) > MaxSize {
		return nil, fmt.Errorf("ixgo bytecode: program exceeds %d bytes", MaxSize)
	}
	sum := sha256.Sum256(payload)
	out := make([]byte, HeaderSize+len(payload))
	copy(out, Magic[:])
	binary.LittleEndian.PutUint32(out[8:], uint32(len(payload)))
	copy(out[12:], sum[:])
	copy(out[HeaderSize:], payload)
	return out, nil
}

// Read decodes a framed program. validate enables checksum verification.
// Framing, format version and decoding resource limits are always enforced.
func Read(r io.Reader, validate bool) (Program, error) {
	var header [HeaderSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Program{}, fmt.Errorf("ixgo bytecode: header: %w", err)
	}
	if !bytes.Equal(header[:8], Magic[:]) {
		return Program{}, fmt.Errorf("ixgo bytecode: invalid magic or format version")
	}
	size := binary.LittleEndian.Uint32(header[8:])
	if size > MaxSize {
		return Program{}, fmt.Errorf("ixgo bytecode: payload exceeds limit")
	}
	payload := make([]byte, int(size))
	if _, err := io.ReadFull(r, payload); err != nil {
		return Program{}, fmt.Errorf("ixgo bytecode: payload: %w", err)
	}
	if validate {
		sum := sha256.Sum256(payload)
		if !bytes.Equal(sum[:], header[12:]) {
			return Program{}, fmt.Errorf("ixgo bytecode: checksum mismatch")
		}
	}
	p, err := Decode(payload)
	if err != nil {
		return Program{}, fmt.Errorf("ixgo bytecode: %w", err)
	}
	if p.Version != Version {
		return Program{}, fmt.Errorf("ixgo bytecode: unsupported version %d", p.Version)
	}
	return p, nil
}

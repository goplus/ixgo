package bytecode

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"testing"
)

func TestFileEnvelopeFailures(t *testing.T) {
	if Version != 1 || Magic != [8]byte{'I', 'X', 'G', 'O', 'B', 'C', 0, 1} {
		t.Fatal("unexpected format version")
	}
	if _, err := Marshal(nil); err == nil {
		t.Fatal("nil program")
	}
	wire, err := Marshal(&Program{Version: Version})
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < len(wire); n++ {
		if _, err := Read(bytes.NewReader(wire[:n]), true); err == nil {
			t.Fatalf("accepted truncated file %d", n)
		}
	}
	for _, tc := range []struct {
		name   string
		change func([]byte) []byte
	}{
		{"magic", func(b []byte) []byte { b[0] ^= 1; return b }},
		{"oversize", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[8:12], MaxSize+1); return b }},
		{"checksum", func(b []byte) []byte { b[12] ^= 1; return b }},
		{"invalid payload", func(b []byte) []byte {
			b = b[:45]
			b[44] = 0xff
			binary.LittleEndian.PutUint32(b[8:12], 1)
			sum := sha256.Sum256(b[44:])
			copy(b[12:44], sum[:])
			return b
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := tc.change(bytes.Clone(wire))
			if _, err := Read(bytes.NewReader(bad), true); err == nil {
				t.Fatal("accepted invalid file")
			}
		})
	}

	// Read consumes one length-delimited artifact, leaving subsequent stream data.
	stream := bytes.NewReader(append(bytes.Clone(wire), 1))
	if _, err := Read(stream, true); err != nil || stream.Len() != 1 {
		t.Fatal("stream framing changed")
	}
	wrongVersion, err := Marshal(&Program{Version: Version + 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(bytes.NewReader(wrongVersion), true); err == nil {
		t.Fatal("accepted unsupported version")
	}
	if _, err := Read(io.LimitReader(bytes.NewReader(wire), 0), true); err == nil {
		t.Fatal("empty file")
	}
}

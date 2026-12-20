package bytecode

import (
	"encoding/binary"
	"fmt"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
)

const compactMagic = "IXBC"

// CompactImage stores the function instruction streams contiguously. It is an
// opt-in transport format and deliberately leaves the normal artifact format
// unchanged while the new layout is evaluated.
type CompactImage struct{ Program bc.Program }

func MarshalCompact(p *Program) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("bytecode: nil compact program")
	}
	var out []byte
	out = append(out, compactMagic...)
	var b [4]byte
	put := func(v uint32) { binary.LittleEndian.PutUint32(b[:], v); out = append(out, b[:]...) }
	put(uint32(len(p.Functions)))
	for _, f := range p.Functions {
		if len(f.Name) > 65535 {
			return nil, fmt.Errorf("bytecode: compact function name too long")
		}
		var h [2]byte
		binary.LittleEndian.PutUint16(h[:], uint16(len(f.Name)))
		out = append(out, h[:]...)
		out = append(out, f.Name...)
		put(uint32(len(f.Code)))
	}
	for _, f := range p.Functions {
		for _, in := range f.Code {
			put(uint32(in.Op))
			put(uint32(int32(in.Result)))
			put(uint32(int32(in.RuntimeResult)))
		}
	}
	return out, nil
}

func UnmarshalCompact(data []byte, p *Program) error {
	if p == nil || len(data) < 8 || string(data[:4]) != compactMagic {
		return fmt.Errorf("bytecode: invalid compact image")
	}
	pos := 4
	read := func(n int) ([]byte, error) {
		if n < 0 || pos+n > len(data) {
			return nil, fmt.Errorf("bytecode: truncated compact image")
		}
		v := data[pos : pos+n]
		pos += n
		return v, nil
	}
	u32 := func() (uint32, error) {
		v, e := read(4)
		if e != nil {
			return 0, e
		}
		return binary.LittleEndian.Uint32(v), nil
	}
	n, e := u32()
	if e != nil {
		return e
	}
	p.Functions = make([]bc.Function, n)
	lens := make([]uint32, n)
	for i := range p.Functions {
		v, e := read(2)
		if e != nil {
			return e
		}
		name, e := read(int(binary.LittleEndian.Uint16(v)))
		if e != nil {
			return e
		}
		p.Functions[i].Name = string(name)
		lens[i], e = u32()
		if e != nil {
			return e
		}
	}
	for i, n := range lens {
		p.Functions[i].Code = make([]bc.Instruction, n)
		for j := range p.Functions[i].Code {
			v, e := read(12)
			if e != nil {
				return e
			}
			p.Functions[i].Code[j].Op = obj.Opcode(binary.LittleEndian.Uint32(v))
			p.Functions[i].Code[j].Result = obj.Register(int32(binary.LittleEndian.Uint32(v[4:])))
			p.Functions[i].Code[j].RuntimeResult = obj.Register(int32(binary.LittleEndian.Uint32(v[8:])))
		}
	}
	if pos != len(data) {
		return fmt.Errorf("bytecode: trailing compact image")
	}
	return nil
}

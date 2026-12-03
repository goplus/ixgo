package bytecode

import (
	"fmt"
	"go/token"
	"reflect"
)

// EncodeFileSet preserves complete physical lines and alternative positions.
// FileSet.Write is the only API that exposes //line mappings. Its exported
// snapshot fields are read reflectively, without accessing private memory.
func EncodeFileSet(fs *token.FileSet) ([]byte, error) {
	if fs == nil {
		return nil, fmt.Errorf("bytecode positions: nil FileSet")
	}
	e := bytecodeDataEncoder{budget: bytecodeCodecBudget}
	err := fs.Write(func(snapshot any) error {
		s := reflect.ValueOf(snapshot)
		if s.Kind() != reflect.Struct {
			return fmt.Errorf("bytecode positions: unsupported FileSet snapshot")
		}
		base, files := s.FieldByName("Base"), s.FieldByName("Files")
		if !base.IsValid() || base.Kind() != reflect.Int || !files.IsValid() || files.Kind() != reflect.Slice {
			return fmt.Errorf("bytecode positions: unsupported FileSet fields")
		}
		e.u(uint64(base.Int()))
		e.u(uint64(files.Len()))
		for i := 0; i < files.Len(); i++ {
			f := files.Index(i)
			if f.Kind() != reflect.Struct {
				return fmt.Errorf("bytecode positions: unsupported file snapshot")
			}
			name, b, size, lines, infos := f.FieldByName("Name"), f.FieldByName("Base"), f.FieldByName("Size"), f.FieldByName("Lines"), f.FieldByName("Infos")
			if !name.IsValid() || name.Kind() != reflect.String || !b.IsValid() || b.Kind() != reflect.Int || !size.IsValid() || size.Kind() != reflect.Int || !lines.IsValid() || lines.Type() != reflect.TypeFor[[]int]() || !infos.IsValid() || infos.Kind() != reflect.Slice {
				return fmt.Errorf("bytecode positions: unsupported file fields")
			}
			e.text(name.String())
			e.u(uint64(b.Int()))
			e.u(uint64(size.Int()))
			if lines.IsNil() {
				e.u(0)
			} else {
				e.u(uint64(lines.Len()) + 1)
			}
			prev := int64(0)
			for j := 0; j < lines.Len(); j++ {
				off := lines.Index(j).Int()
				e.u(uint64(off - prev))
				prev = off
			}
			e.u(uint64(infos.Len()))
			prev = 0
			for j := 0; j < infos.Len(); j++ {
				info := infos.Index(j)
				if info.Kind() != reflect.Struct {
					return fmt.Errorf("bytecode positions: unsupported line mapping snapshot")
				}
				off, filename, line, col := info.FieldByName("Offset"), info.FieldByName("Filename"), info.FieldByName("Line"), info.FieldByName("Column")
				if !off.IsValid() || off.Kind() != reflect.Int || !filename.IsValid() || filename.Kind() != reflect.String || !line.IsValid() || line.Kind() != reflect.Int || !col.IsValid() || col.Kind() != reflect.Int {
					return fmt.Errorf("bytecode positions: unsupported line mapping fields")
				}
				e.u(uint64(off.Int() - prev))
				prev = off.Int()
				e.text(filename.String())
				e.u(uint64(line.Int()))
				e.u(uint64(col.Int()))
			}
		}
		return e.err
	})
	if err != nil {
		return nil, err
	}
	return e.data, nil
}

// DecodeFileSet validates all offsets before passing them to token's mutators.
func DecodeFileSet(data []byte) (*token.FileSet, error) {
	if len(data) > MaxSize {
		return nil, fmt.Errorf("bytecode positions: payload exceeds limit")
	}
	d := bytecodeDataDecoder{data: data, budget: bytecodeCodecBudget}
	integer := func() int {
		n := d.u()
		if n > uint64(int(^uint(0)>>1)) {
			d.fail("position integer overflow")
			return 0
		}
		return int(n)
	}
	count := func(size uint64) int {
		n := integer()
		if n > len(d.data)-d.off || !d.charge(uint64(n), size) {
			d.fail("position count limit")
			return 0
		}
		return n
	}
	base := integer()
	n := count(128)
	fs := token.NewFileSet()
	for i := 0; i < n && d.err == nil; i++ {
		name := string(d.text())
		b, size := integer(), integer()
		if d.err != nil {
			break
		}
		if b < fs.Base() || size > int(^uint(0)>>1)-b-1 {
			d.fail("invalid file range")
			break
		}
		f := fs.AddFile(name, b, size)
		encoded := integer()
		var lines []int
		if encoded > 0 {
			length := encoded - 1
			if length > len(d.data)-d.off || !d.charge(uint64(length), 8) {
				d.fail("line count limit")
				break
			}
			lines = make([]int, length)
			prev := 0
			for j := range lines {
				delta := integer()
				if delta > size-prev || (j > 0 && delta == 0) {
					d.fail("invalid line delta")
					break
				}
				prev += delta
				lines[j] = prev
			}
		}
		if d.err != nil {
			break
		}
		// An untouched empty token.File has one line at offset zero; SetLines
		// rejects that default because its offsets must be strictly below Size.
		if !(size == 0 && len(lines) == 1 && lines[0] == 0) && !f.SetLines(lines) {
			d.fail("invalid file lines")
			break
		}
		mappings := count(32)
		prev := 0
		for j := 0; j < mappings && d.err == nil; j++ {
			delta := integer()
			filename := string(d.text())
			line, col := integer(), integer()
			if delta > size-prev || (j > 0 && delta == 0) || prev+delta >= size || line < 1 {
				d.fail("invalid line mapping")
				break
			}
			prev += delta
			f.AddLineColumnInfo(prev, filename, line, col)
		}
	}
	if d.err != nil {
		return nil, d.err
	}
	if d.off != len(data) || base < fs.Base() {
		return nil, fmt.Errorf("bytecode positions: invalid FileSet end")
	}
	if base != fs.Base() {
		// Removing trailing files can leave a cursor beyond the last live file.
		// Read restores that cursor; public AddFile cannot set it independently.
		restored := token.NewFileSet()
		err := fs.Write(func(snapshot any) error {
			return restored.Read(func(dst any) error {
				v := reflect.ValueOf(dst).Elem()
				v.Set(reflect.ValueOf(snapshot))
				v.FieldByName("Base").SetInt(int64(base))
				return nil
			})
		})
		if err != nil {
			return nil, err
		}
		fs = restored
	}
	return fs, nil
}

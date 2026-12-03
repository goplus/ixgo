package bytecode

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"go/token"
	"testing"
)

func TestFileSetPositions(t *testing.T) {
	for _, removed := range []bool{false, true} {
		fs := token.NewFileSet()
		f := fs.AddFile("physical.go", 10, 60)
		f.SetLines([]int{0, 4, 10, 25, 44})
		f.AddLineColumnInfo(0, "first.go", 10, 1)
		f.AddLineColumnInfo(5, "mapped.go", 100, 0)
		f.AddLineColumnInfo(17, "columns.go", 200, 7)
		fs.AddFile("empty.go", -1, 0)
		nilLines := fs.AddFile("nil.go", -1, 2)
		nilLines.SetLines(nil)
		emptyLines := fs.AddFile("empty-lines.go", -1, 2)
		emptyLines.SetLines([]int{})
		if removed {
			tail := fs.AddFile("removed.go", -1, 10)
			fs.RemoveFile(tail)
		}
		wire, err := EncodeFileSet(fs)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeFileSet(wire)
		if err != nil {
			t.Fatal(err)
		}
		if got.Base() != fs.Base() {
			t.Fatal("allocation cursor changed")
		}
		for p := token.NoPos; p < token.Pos(fs.Base()+1); p++ {
			for _, adjusted := range []bool{false, true} {
				if a, b := fs.PositionFor(p, adjusted), got.PositionFor(p, adjusted); a != b {
					t.Fatalf("pos %d adjusted %v: %#v != %#v", p, adjusted, a, b)
				}
			}
		}
		snapshot := func(fs *token.FileSet) []byte {
			var b []byte
			fs.Write(func(v any) error { b, err = json.Marshal(v); return err })
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		if !bytes.Equal(snapshot(fs), snapshot(got)) {
			t.Fatal("FileSet metadata changed")
		}
		again, err := EncodeFileSet(got)
		if err != nil || !bytes.Equal(wire, again) {
			t.Fatal("nondeterministic FileSet encoding")
		}
		for i := 0; i < len(wire); i++ {
			if _, err := DecodeFileSet(wire[:i]); err == nil {
				t.Fatalf("accepted truncation %d", i)
			}
		}
	}
	for _, fs := range []*token.FileSet{token.NewFileSet(), nil} {
		b, err := EncodeFileSet(fs)
		if fs == nil {
			if err == nil {
				t.Fatal("accepted nil FileSet")
			}
			continue
		}
		if _, err = DecodeFileSet(b); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFileSetMalformed(t *testing.T) {
	encode := func(ns ...uint64) []byte {
		var b []byte
		for _, n := range ns {
			b = binary.AppendUvarint(b, n)
		}
		return b
	}
	// One unnamed file: cursor=12, base=1, size=10, lines=[0,4].
	good := encode(12, 1, 0, 1, 10, 3, 0, 4, 0)
	if _, err := DecodeFileSet(good); err != nil {
		t.Fatal(err)
	}
	cases := [][]byte{
		nil, {0x80}, {0x81, 0, 0}, encode(^uint64(0), 0), encode(1, 100),
		encode(1, 0, 0), encode(0, 0),
		encode(12, 1, 0, 0, 10, 0, 0), // base before cursor
		encode(12, 1, 0, 1, ^uint64(0), 0, 0),
		encode(12, 1, 0, 1, 10, 99, 0),      // impossible line count
		encode(12, 1, 0, 1, 10, 3, 0, 0, 0), // repeated line
		encode(12, 1, 0, 1, 10, 2, 10, 0),   // line at EOF
		encode(12, 1, 0, 1, 10, 3, 0, 11, 0),
		encode(12, 1, 0, 1, 10, 0, 99),
		encode(12, 1, 0, 1, 10, 0, 1, 10, 0, 1, 1),            // mapping at EOF
		encode(12, 1, 0, 1, 10, 0, 1, 0, 0, 0, 1),             // invalid line number
		encode(12, 1, 0, 1, 10, 0, 2, 0, 0, 1, 1, 0, 0, 2, 1), // repeated mapping
		append(append([]byte(nil), good...), 0),
	}
	for i, b := range cases {
		if _, err := DecodeFileSet(b); err == nil {
			t.Errorf("accepted case %d: %x", i, b)
		}
	}
}

func FuzzFileSetDecode(f *testing.F) {
	fs := token.NewFileSet()
	file := fs.AddFile("f.go", -1, 10)
	file.SetLines([]int{0, 4})
	file.AddLineColumnInfo(3, "m.go", 2, 0)
	b, _ := EncodeFileSet(fs)
	f.Add(b)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := DecodeFileSet(b)
		if err != nil {
			return
		}
		wire, err := EncodeFileSet(got)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := DecodeFileSet(wire); err != nil {
			t.Fatal(err)
		}
	})
}

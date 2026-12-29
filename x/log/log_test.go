package log

import (
	"bytes"
	"testing"
)

type sourceWriter struct {
	bytes.Buffer
	file string
	line int
}

func (w *sourceWriter) WriteAt(p []byte, file string, line int) (int, error) {
	w.file, w.line = file, line
	return w.Write(p)
}

func TestOutputAtResolvesSourceOnDemand(t *testing.T) {
	var out bytes.Buffer
	l := New(&out, "", 0)
	calls := 0
	resolve := func() (string, int) { calls++; return "dir/source.go", 7 }
	if err := OutputAt(l, resolve, "plain"); err != nil || calls != 0 || out.String() != "plain\n" {
		t.Fatalf("output = %q, calls = %d, error = %v", out.String(), calls, err)
	}
	l.SetFlags(Lshortfile)
	out.Reset()
	if err := OutputAt(l, resolve, "short"); err != nil || calls != 1 || out.String() != "source.go:7: short\n" {
		t.Fatalf("output = %q, calls = %d, error = %v", out.String(), calls, err)
	}
	w := new(sourceWriter)
	l.SetOutput(w)
	l.SetFlags(0)
	if err := OutputAt(l, resolve, "writer"); err != nil || calls != 2 || w.file != "dir/source.go" || w.line != 7 || w.String() != "writer\n" {
		t.Fatalf("writer = %#v, calls = %d, error = %v", w, calls, err)
	}
}

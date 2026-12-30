package slog

import (
	"context"
	"runtime"
	"testing"
)

type callerHandler struct {
	Handler
	enabled, handles int
	last             Record
}

func (h *callerHandler) Enabled(ctx context.Context, level Level) bool {
	h.enabled++
	return ctx != nil && level >= LevelInfo
}

func (h *callerHandler) Handle(_ context.Context, r Record) error {
	h.handles++
	h.last = r
	return nil
}

func TestCallerResolutionAfterEnabled(t *testing.T) {
	h := new(callerHandler)
	l := New(h)
	calls := 0
	resolve := func() (uintptr, Source) { calls++; return 0, Source{File: "source.go", Line: 7} }
	LogAt(l, nil, LevelDebug, "filtered", resolve)
	LogAttrsAt(l, nil, LevelDebug, "filtered", resolve)
	w := handlerWriter{h: h, level: LevelDebug, capturePC: true}
	if _, err := w.Write([]byte("filtered\n")); err != nil {
		t.Fatal(err)
	}
	bridgeSource := func() runtime.Frame {
		_, s := resolve()
		return runtime.Frame{Function: "caller", File: s.File, Line: s.Line}
	}
	if _, err := w.WriteWithSource([]byte("filtered\n"), bridgeSource); err != nil {
		t.Fatal(err)
	}
	if h.enabled != 4 || h.handles != 0 || calls != 0 {
		t.Fatalf("filtered calls: Enabled=%d Handle=%d source=%d", h.enabled, h.handles, calls)
	}
	LogAt(l, nil, LevelInfo, "kept", resolve)
	LogAttrsAt(l, nil, LevelInfo, "kept", resolve, Int("n", 1))
	w.level = LevelInfo
	if _, err := w.WriteWithSource([]byte("kept\n"), bridgeSource); err != nil {
		t.Fatal(err)
	}
	if h.enabled != 7 || h.handles != 3 || calls != 3 {
		t.Fatalf("enabled calls: Enabled=%d Handle=%d source=%d", h.enabled, h.handles, calls)
	}
	if got := h.last.Source(); got == nil || got.Function != "caller" || got.File != "source.go" || got.Line != 7 {
		t.Fatalf("source = %#v", got)
	}
}

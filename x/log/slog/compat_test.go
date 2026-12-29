package slog

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type testTextAppender struct{}

func (testTextAppender) AppendText(b []byte) ([]byte, error) {
	return append(b, "appended"...), nil
}

func TestCompiledHandlerCompatibility(t *testing.T) {
	t.Run("TextAppender", func(t *testing.T) {
		var out bytes.Buffer
		New(NewTextHandler(&out, nil)).Info("message", "value", testTextAppender{})
		if !strings.Contains(out.String(), " value=appended\n") {
			t.Fatalf("text output = %q", out.String())
		}
	})
	t.Run("JSONTime", func(t *testing.T) {
		var out bytes.Buffer
		New(NewJSONHandler(&out, nil)).Info("message", Time("value", time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)))
		var record map[string]any
		if err := json.Unmarshal(out.Bytes(), &record); err != nil {
			t.Fatalf("invalid JSON output %q: %v", out.String(), err)
		}
		if got, _ := record["value"].(string); !strings.Contains(got, "year outside of range") {
			t.Fatalf("JSON time value = %q", got)
		}
	})
}

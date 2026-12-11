package repl_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/goplus/ixgo/repl"
)

type terminal struct {
	bytes.Buffer
	prompt string
}

func (t *terminal) SetPrompt(prompt string) { t.prompt = prompt }
func (t *terminal) Printf(format string, args ...interface{}) {
	fmt.Fprintf(&t.Buffer, format, args...)
}

func TestREPLApplication(t *testing.T) {
	app, other := repl.NewREPL(0), repl.NewREPL(0)
	ui, otherUI := new(terminal), new(terminal)
	app.SetUI(ui)
	other.SetUI(otherUI)
	for _, step := range []struct{ line, prompt, output string }{
		{"n := 40", repl.NormalPrompt, ""},
		{"func add(n int) int {", repl.ContinuePrompt, ""},
		{"return n + 2 }", repl.NormalPrompt, ""},
		{"add(n)", repl.NormalPrompt, "42 int\n"},
		{"? n+2", repl.NormalPrompt, "42 int\n"},
	} {
		ui.Reset()
		if err := app.Run(step.line); err != nil {
			t.Fatalf("Run(%q): %v", step.line, err)
		}
		if ui.prompt != step.prompt || ui.String() != step.output {
			t.Fatalf("Run(%q): prompt %q, output %q; want %q, %q", step.line, ui.prompt, ui.String(), step.prompt, step.output)
		}
	}
	if otherUI.Len() != 0 {
		t.Fatalf("output leaked to another terminal: %q", otherUI.String())
	}
}

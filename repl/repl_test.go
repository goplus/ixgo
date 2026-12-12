package repl_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/repl"
	"github.com/goplus/ixgo/repl/session"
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

func TestREPLKeepsContinuationOnEvalConflict(t *testing.T) {
	ctx := ixgo.NewContext(0)
	app := &repl.REPL{Repl: session.New(ctx)}
	ui := new(terminal)
	app.SetUI(ui)
	if err := app.Run("func answer() int {"); err != nil || ui.prompt != repl.ContinuePrompt {
		t.Fatalf("start multiline input: %v, prompt %q", err, ui.prompt)
	}

	entered, resume := make(chan struct{}), make(chan struct{})
	var reentryErr error
	tracker := ixgo.NewExecutionTracker(func(pos ixgo.ExecutionPosition) {
		if pos.Clear {
			return
		}
		select {
		case <-entered:
			return
		default:
		}
		reentryErr = app.Run("return 42 }")
		close(entered)
		<-resume
	})
	defer tracker.Close()
	ctx.SetExecutionTracker(tracker)
	done := make(chan error, 1)
	go func() {
		_, _, err := app.Eval("n := 1")
		done <- err
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("evaluation finished before the tracker callback: %v", err)
	}
	concurrentErr := app.Run("return 42 }")
	continued := !app.IsNormal() && ui.prompt == repl.ContinuePrompt
	close(resume)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(reentryErr, session.ErrEvalReentrant) || !errors.Is(concurrentErr, session.ErrEvalInProgress) {
		t.Fatalf("reentry error = %v, concurrent error = %v", reentryErr, concurrentErr)
	}
	if !continued {
		t.Fatal("an evaluation conflict discarded multiline input")
	}
	if err := app.Run("return 42 }"); err != nil || ui.prompt != repl.NormalPrompt {
		t.Fatalf("retry multiline input: %v, prompt %q", err, ui.prompt)
	}
	if err := app.Run("answer()"); err != nil || ui.String() != "42 int\n" {
		t.Fatalf("Run(answer()) = %v, output %q", err, ui.String())
	}
}

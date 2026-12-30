package log_test

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/errors"
	_ "github.com/goplus/ixgo/pkg/log"
	xlog "github.com/goplus/ixgo/x/log"
)

var logTestMu sync.Mutex

// runLog runs the same program on both interpreter backends and requires equal output.
func runLog(t *testing.T, source string) string {
	t.Helper()
	logTestMu.Lock()
	defer logTestMu.Unlock()

	outputs := make(map[string]string, 2)
	for _, backend := range []string{"stack", "bytecode"} {
		var output bytes.Buffer
		old := xlog.Writer()
		xlog.SetOutput(&output)

		ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
		ctx.Backend = backend
		interp, err := ctx.LoadInterp("log_test.go", source)
		if err == nil {
			defer interp.UnsafeRelease()
			_, err = interp.RunFunc("Run")
		}
		xlog.SetOutput(old)
		if err != nil {
			t.Fatalf("backend %s: %v", backend, err)
		}
		outputs[backend] = output.String()
	}
	if normalizeLogOutput(outputs["stack"]) != normalizeLogOutput(outputs["bytecode"]) {
		t.Fatalf("backend output differs: stack=%q bytecode=%q", outputs["stack"], outputs["bytecode"])
	}
	return outputs["stack"]
}

func normalizeLogOutput(s string) string {
	// Timestamps are expected to differ because each backend run executes separately.
	s = regexp.MustCompile(`\d\d:\d\d:\d\d(?:\.\d{6})? `).ReplaceAllString(s, "TIME ")
	return s
}

func TestAllFlagsAndFormatting(t *testing.T) {
	source := `package main
import "log"
func Run() {
	log.SetFlags(0)
	log.SetPrefix("")
	log.Print("print", 1)
	log.Printf("printf %d", 2)
	log.Println("println", 3)
	log.SetFlags(log.Ltime | log.Lmicroseconds | log.Llongfile)
	log.SetPrefix("prefix:")
	log.Println("formatted")
	log.SetFlags(log.Ltime | log.Lshortfile | log.Lmsgprefix)
	log.Println("short")
}`
	out := runLog(t, source)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("got %q, want 5 lines", out)
	}
	if lines[0] != "print1" {
		t.Fatalf("Print output = %q", lines[0])
	}
	if lines[1] != "printf 2" || lines[2] != "println 3" {
		t.Fatalf("basic output = %q", lines[:3])
	}
	if !regexp.MustCompile(`^prefix:\d\d:\d\d:\d\d\.\d{6} log_test.go:\d+: formatted$`).MatchString(lines[3]) {
		t.Fatalf("long file output = %q", lines[3])
	}
	if !regexp.MustCompile(`^\d\d:\d\d:\d\d log_test.go:\d+: prefix:short$`).MatchString(lines[4]) {
		t.Fatalf("short file output = %q", lines[4])
	}
}

func TestLoggerAPI(t *testing.T) {
	source := `package main
import "log"
func Run() {
	l := log.New(log.Writer(), "custom:", 0)
	if l.Flags() != 0 || l.Prefix() != "custom:" { panic("initial logger state") }
	l.SetFlags(log.Lmicroseconds)
	l.SetPrefix("changed:")
	if l.Flags() != log.Lmicroseconds || l.Prefix() != "changed:" { panic("updated logger state") }
	l.Print("a")
	l.Printf("b%d", 2)
	l.Println("c", 3)
	l.Output(0, "d")
}`
	out := runLog(t, source)
	if !strings.Contains(out, "changed:") || !strings.Contains(out, "a") || !strings.Contains(out, "b2") || !strings.Contains(out, "c 3") || !strings.Contains(out, "d") {
		t.Fatalf("logger output = %q", out)
	}
	if !strings.HasSuffix(out, "\n") || strings.Count(out, "\n") != 4 {
		t.Fatalf("logger lines = %q", out)
	}
}

func TestCallerDepth(t *testing.T) {
	source := `package main
import "log"
func helper() {
	log.Output(1, "direct")
	log.Default().Output(2, "parent")
}
func Run() {
	log.SetPrefix("")
	log.SetFlags(log.Llongfile)
	helper()
}`
	if out, want := runLog(t, source), "log_test.go:4: direct\nlog_test.go:10: parent\n"; out != want {
		t.Fatalf("caller output = %q, want %q", out, want)
	}
}

func TestInterfaceLoggerCall(t *testing.T) {
	const source = `package main
import "log"
type logger interface {
	Println(...any)
	Output(int, string) error
}
func emit(l logger) {
	l.Println("interface")
	if err := l.Output(2, "parent"); err != nil { panic(err) }
}
func Run() {
	l := log.New(log.Writer(), "", log.Llongfile)
	emit(l)
}`
	const want = "log_test.go:8: interface\nlog_test.go:13: parent\n"
	if out := runLog(t, source); out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestOutputError(t *testing.T) {
	source := `package main
import ("errors"; "log")
var want = errors.New("write failed")
type failingWriter struct{}
func (failingWriter) Write([]byte) (int, error) { return 0, want }
func Run() {
	l := log.New(failingWriter{}, "", 0)
	if err := l.Output(1, "message"); err != want { panic("lost Logger.Output error") }
	log.SetOutput(failingWriter{})
	if err := log.Output(1, "message"); err != want { panic("lost log.Output error") }
}`
	runLog(t, source)
}

func TestUTCAndNewline(t *testing.T) {
	source := `package main
import "log"
func Run() {
	l := log.New(log.Writer(), "header:", log.LUTC|log.Ldate|log.Ltime)
	l.Print()
	l.Println("line")
	l.SetFlags(0)
	l.SetPrefix("\n")
	l.Output(0, "")
}`
	out := runLog(t, source)
	if strings.Count(out, "header:") != 2 || !strings.Contains(out, "\n\n") || !strings.HasSuffix(out, "\n\n") {
		t.Fatalf("UTC/newline output = %q", out)
	}
}

func TestFatalExitsInterpreter(t *testing.T) {
	const source = `package main
import "log"
func main() {
	log.SetFlags(log.Lshortfile)
	log.SetPrefix("")
	log.Fatal("fatal")
}`
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			var output bytes.Buffer
			old, flags, prefix := xlog.Writer(), xlog.Flags(), xlog.Prefix()
			t.Cleanup(func() {
				xlog.SetOutput(old)
				xlog.SetFlags(flags)
				xlog.SetPrefix(prefix)
			})
			xlog.SetOutput(&output)
			ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
			ctx.Backend = backend
			i, err := ctx.LoadInterp("log_test.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if code, err := i.RunMain(); code != 1 || err != nil {
				t.Fatalf("RunMain() = (%d, %v), want (1, nil)", code, err)
			}
			if got, want := output.String(), "log_test.go:6: fatal\n"; got != want {
				t.Fatalf("output = %q, want %q", got, want)
			}
		})
	}
}

func TestOutputWrapperDepth(t *testing.T) {
	const source = `package main
import "log"
func bound(l *log.Logger) {
	f := l.Output
	f(1, "bound direct")
	f(2, "bound parent")
}
func thunk(l *log.Logger) {
	f := (*log.Logger).Output
	f(l, 1, "thunk direct")
	f(l, 2, "thunk parent")
}
func Run() {
	l := log.New(log.Writer(), "", log.Lshortfile)
	bound(l)
	thunk(l)
	l.Output(0, "method zero")
	l.Output(-1, "method negative")
	log.SetFlags(log.Lshortfile)
	log.Output(0, "package zero")
	log.Output(-1, "package negative")
}`
	lines := strings.Split(strings.TrimSpace(runLog(t, source)), "\n")
	want := []string{"log_test.go:5: bound direct", "log_test.go:15: bound parent", "log_test.go:10: thunk direct", "log_test.go:16: thunk parent"}
	if len(lines) != 8 {
		t.Fatalf("output = %q", lines)
	}
	for n, line := range want {
		if lines[n] != line {
			t.Errorf("line %d = %q, want %q", n, lines[n], line)
		}
	}
	for n, msg := range []string{"method zero", "method negative", "package zero", "package negative"} {
		line := lines[n+4]
		if !strings.HasPrefix(line, "log.go:") || !strings.HasSuffix(line, ": "+msg) {
			t.Errorf("line %d = %q, want log package location for %q", n+4, line, msg)
		}
	}
}

func TestDiscardSkipsFormatting(t *testing.T) {
	const source = `package main
import ("io"; "log")
type counted int
func (c *counted) String() string { *c++; return "formatted" }
func Run() {
 var c counted
 log.SetOutput(io.Discard)
 log.Print(&c); log.Printf("%v", &c); log.Println(&c)
 l := log.New(io.Discard, "", log.Lshortfile)
 l.Print(&c); l.Printf("%v", &c); l.Println(&c)
 if c != 0 { panic("discard formatted argument") }
 defer func(){ if recover() != "formatted" || c != 1 { panic("wrong panic message or count") } }()
 l.Panic(&c)
}`
	runLog(t, source)
}

func TestDiscardFatal(t *testing.T) {
	const source = `package main
import ("io"; "log")
type arg struct{}
func (arg) String() string { log.Print("formatted"); return "arg" }
func main() { log.New(io.Discard, "", 0).Fatalf("%v", arg{}) }`
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			var out bytes.Buffer
			old := xlog.Writer()
			defer xlog.SetOutput(old)
			xlog.SetOutput(&out)
			ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
			ctx.Backend = backend
			i, err := ctx.LoadInterp("discard.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if code, err := i.RunMain(); code != 1 || err != nil || out.Len() != 0 {
				t.Fatalf("RunMain = (%d, %v), output = %q", code, err, out.String())
			}
		})
	}
}

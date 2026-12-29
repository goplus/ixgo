//go:build go1.26

package slog_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/context"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/log/slog"
	xlog "github.com/goplus/ixgo/x/log"
	xslog "github.com/goplus/ixgo/x/log/slog"
)

var logTime = regexp.MustCompile(`(?m)^(time=[^ ]+ |\{"time":"[^"]+",)`)

func runSlog(t *testing.T, source string, check func(*testing.T, string)) {
	t.Helper()
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			var output bytes.Buffer
			old, flags, prefix := xlog.Writer(), xlog.Flags(), xlog.Prefix()
			oldDefault := xslog.Default()
			t.Cleanup(func() {
				xslog.SetDefault(oldDefault)
				xlog.SetOutput(old)
				xlog.SetFlags(flags)
				xlog.SetPrefix(prefix)
			})
			xlog.SetOutput(&output)
			ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
			ctx.Backend = backend
			interp, err := ctx.LoadInterp("testdata/slog.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer interp.UnsafeRelease()
			if _, err := interp.RunFunc("Run"); err != nil {
				t.Fatal(err)
			}
			check(t, logTime.ReplaceAllStringFunc(output.String(), func(s string) string {
				if s[0] == '{' {
					return "{"
				}
				return ""
			}))
		})
	}
}

func TestTextHandler(t *testing.T) {
	source := `package main
import (
 "log/slog"
 "log"
)
func Run() {
 h := slog.NewTextHandler(log.Writer(), nil)
 l := slog.New(h).With("component", "test")
 l.Info("hello", "count", 2)
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if !strings.Contains(out, "level=INFO") || !strings.Contains(out, "msg=hello") || !strings.Contains(out, "component=test") || !strings.Contains(out, "count=2") {
			t.Fatalf("text output = %q", out)
		}
	})
}

func TestJSONHandler(t *testing.T) {
	source := `package main
import (
 "log/slog"
 "log"
)
func Run() {
 l := slog.New(slog.NewJSONHandler(log.Writer(), nil)).WithGroup("request")
 l.Debug("hidden")
 l.Warn("warning", slog.String("method", "GET"), slog.Int("status", 200))
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if strings.Contains(out, "hidden") || !strings.Contains(out, `"level":"WARN"`) || !strings.Contains(out, `"request":{"method":"GET","status":200}`) {
			t.Fatalf("json output = %q", out)
		}
	})
}

func TestContextAndLogAttrs(t *testing.T) {
	source := `package main
import (
 "context"
 "log/slog"
 "log"
)
func Run() {
 l := slog.New(slog.NewTextHandler(log.Writer(), nil))
 l.InfoContext(context.Background(), "context message", "key", "value")
 l.LogAttrs(context.Background(), slog.LevelError, "error message", slog.Bool("ok", false))
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if !strings.Contains(out, "msg=\"context message\"") || !strings.Contains(out, "msg=\"error message\"") || !strings.Contains(out, "ok=false") {
			t.Fatalf("context output = %q", out)
		}
	})
}

func TestSourceAndLogBridge(t *testing.T) {
	const source = `package main
import ("log"; "log/slog")
func Run() {
 log.SetFlags(log.Llongfile)
 slog.Info("default")
 h := slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{AddSource: true})
 l := slog.New(h)
 l.Info("method")
 var legacy *log.Logger = slog.NewLogLogger(h, slog.LevelWarn)
 legacy.Print("legacy")
 slog.SetDefault(l)
 log.Print("redirected")
 slog.LogAttrs(nil, slog.LevelInfo, "attrs", slog.Int("n", 1))
}`
	runSlog(t, source, func(t *testing.T, out string) {
		const want = "testdata/slog.go:5: INFO default\n" +
			"level=INFO source=testdata/slog.go:8 msg=method\n" +
			"level=WARN source=testdata/slog.go:10 msg=legacy\n" +
			"level=INFO source=testdata/slog.go:12 msg=redirected\n" +
			"level=INFO source=testdata/slog.go:13 msg=attrs n=1\n"
		if out != want {
			t.Fatalf("output = %q, want %q", out, want)
		}
	})
}

func TestInterpretedHandler(t *testing.T) {
	const source = `package main
import ("context"; "fmt"; "log"; "log/slog")
type handler struct{ slog.Handler }
func (h handler) Handle(ctx context.Context, r slog.Record) error {
 src := r.Source()
 fmt.Fprintf(log.Writer(), "%s:%d %s %d\n", src.File, src.Line, r.Message, r.NumAttrs())
 return nil
}
func Run() {
 h := handler{slog.NewTextHandler(log.Writer(), nil)}
 l := slog.New(h)
 l.Info("custom", slog.String("key", "value"))
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if out != "testdata/slog.go:12 custom 1\n" {
			t.Fatalf("output = %q", out)
		}
	})
}

func TestBoundLoggerCall(t *testing.T) {
	const source = `package main
import ("log"; "log/slog")
func Run() {
 l := slog.New(slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{AddSource: true}))
 info := l.Info
 info("bound")
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if want := "level=INFO source=testdata/slog.go:6 msg=bound\n"; out != want {
			t.Fatalf("output = %q, want %q", out, want)
		}
	})
}

func TestInterfaceLoggerCall(t *testing.T) {
	const source = `package main
import ("log"; "log/slog")
type logger interface { Info(string, ...any) }
func emit(l logger) {
 l.Info("interface")
}
func Run() {
 l := slog.New(slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{AddSource: true}))
 emit(l)
}`
	runSlog(t, source, func(t *testing.T, out string) {
		if want := "level=INFO source=testdata/slog.go:5 msg=interface\n"; out != want {
			t.Fatalf("output = %q, want %q", out, want)
		}
	})
}

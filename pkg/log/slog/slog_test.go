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
	_ "github.com/goplus/ixgo/pkg/bytes"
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

func TestInterpreterLogStateIsolation(t *testing.T) {
	const source = `package main
import (
 "bytes"
 "log"
 "log/slog"
 "log/slog/internal"
)
var out bytes.Buffer
func Configure(prefix string, custom bool) {
 log.SetOutput(&out)
 log.SetPrefix(prefix)
 log.SetFlags(log.Lshortfile)
 if custom {
  slog.SetDefault(slog.New(sourceHandler()))
  slog.SetLogLoggerLevel(slog.LevelWarn)
  internal.IgnorePC = true
 }
}
func sourceHandler() slog.Handler {
 return slog.NewTextHandler(&out, &slog.HandlerOptions{AddSource: true})
}
func Run() bool {
 log.Print("legacy")
 slog.Info("structured")
 slog.NewLogLogger(sourceHandler(), slog.LevelInfo).Print("standalone")
 return internal.IgnorePC
}
func RunBridge() {
 out.Reset()
 slog.SetDefault(slog.New(sourceHandler()))
 log.Print("bridge")
 slog.Info("structured")
}
func Output() string { return out.String() }
`
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
			ctx.Backend = backend
			pkg, err := ctx.LoadFile("state.go", source)
			if err != nil {
				t.Fatal(err)
			}
			a, err := ctx.NewInterp(pkg)
			if err != nil {
				t.Fatal(err)
			}
			defer a.UnsafeRelease()
			b, err := ctx.NewInterp(pkg)
			if err != nil {
				t.Fatal(err)
			}
			defer b.UnsafeRelease()
			for _, tc := range []struct {
				i      *ixgo.Interp
				prefix string
				custom bool
			}{{a, "A: ", true}, {b, "B: ", false}} {
				if err := tc.i.RunInit(); err != nil {
					t.Fatal(err)
				}
				if _, err := tc.i.RunFunc("Configure", tc.prefix, tc.custom); err != nil {
					t.Fatal(err)
				}
			}
			for _, tc := range []struct {
				i    *ixgo.Interp
				flag bool
				want string
			}{{a, true, "level=WARN msg=\"A: legacy\"\nlevel=INFO msg=structured\nlevel=INFO msg=standalone\n"}, {b, false, "B: state.go:23: legacy\nB: state.go:24: INFO structured\nlevel=INFO source=state.go:25 msg=standalone\n"}} {
				if got, err := tc.i.RunFunc("Run"); err != nil || got != tc.flag {
					t.Fatalf("IgnorePC = %v, %v; want %v", got, err, tc.flag)
				}
				got, err := tc.i.RunFunc("Output")
				if err != nil || logTime.ReplaceAllString(got.(string), "") != tc.want {
					t.Fatalf("Output = %q, %v; want %q", got, err, tc.want)
				}
			}
			if _, err := b.RunFunc("RunBridge"); err != nil {
				t.Fatal(err)
			}
			const want = "level=INFO source=state.go:31 msg=\"B: bridge\"\nlevel=INFO source=state.go:32 msg=structured\n"
			if got, err := b.RunFunc("Output"); err != nil || logTime.ReplaceAllString(got.(string), "") != want {
				t.Fatalf("Bridge output = %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestREPLLogState(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
			ctx.Backend = backend
			a, b := ixgo.NewRepl(ctx), ixgo.NewRepl(ctx)
			eval := func(r *ixgo.Repl, inputs ...string) {
				t.Helper()
				for _, input := range inputs {
					if _, _, err := r.Eval(input); err != nil {
						t.Fatalf("Eval(%q): %v", input, err)
					}
				}
			}
			for _, r := range []*ixgo.Repl{a, b} {
				eval(r, `import ("log"; "log/slog"; "bytes")`, `var out bytes.Buffer`, `log.SetOutput(&out)`, `log.SetFlags(0)`)
			}
			eval(a, `log.SetPrefix("A: ")`)
			eval(b, `log.SetPrefix("B: ")`)
			eval(a, `log.Print("one")`, `if out.String() != "A: one\n" { panic(out.String()) }`,
				`var logger = slog.New(slog.NewTextHandler(&out, nil))`, `slog.SetDefault(logger)`, `slog.SetLogLoggerLevel(slog.LevelWarn)`)
			eval(b, `log.Print("two")`, `if out.String() != "B: two\n" { panic(out.String()) }`,
				`if slog.SetLogLoggerLevel(slog.LevelError) != slog.LevelInfo { panic("shared level") }`)
			eval(a, `if slog.Default() != logger { panic("lost default logger") }`, `out.Reset()`, `log.Print("bridge")`)
			_, got, err := a.Eval(`out.String()`)
			if err != nil || len(got) != 1 || !strings.Contains(got[0].Value.(string), `level=WARN msg="A: bridge"`) {
				t.Fatalf("bridge output = %v, %v", got, err)
			}
		})
	}
}

func TestJSONBridgeSource(t *testing.T) {
	const source = `package main
import ("log"; "log/slog")
func emit() { log.Print("bridge") }
func Run() {
 log.SetFlags(log.Lshortfile)
 h := slog.NewJSONHandler(log.Writer(), &slog.HandlerOptions{AddSource:true})
 slog.SetDefault(slog.New(h))
 emit()
 slog.NewLogLogger(h, slog.LevelWarn).Print("legacy")
}`
	runSlog(t, source, func(t *testing.T, out string) {
		const want = `{"level":"INFO","source":{"function":"main.emit","file":"testdata/slog.go","line":3},"msg":"bridge"}` + "\n" +
			`{"level":"WARN","source":{"function":"main.Run","file":"testdata/slog.go","line":9},"msg":"legacy"}` + "\n"
		if out != want {
			t.Fatalf("bridge records:\n%s\nwant:\n%s", out, want)
		}
	})
}

func TestIgnorePCToggle(t *testing.T) {
	const source = `package main
import ("log"; "log/slog"; "log/slog/internal")
func Run() {
 h := slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{AddSource:true})
 l := slog.New(h)
 bridge := slog.NewLogLogger(h, slog.LevelInfo)
 for _, ignore := range []bool{false, true, false} {
  internal.IgnorePC = ignore
  l.Info("direct")
  bridge.Print("bridge")
 }
}`
	runSlog(t, source, func(t *testing.T, out string) {
		const withSource = "level=INFO source=testdata/slog.go:9 msg=direct\nlevel=INFO source=testdata/slog.go:10 msg=bridge\n"
		const withoutSource = "level=INFO msg=direct\nlevel=INFO msg=bridge\n"
		if want := withSource + withoutSource + withSource; out != want {
			t.Fatalf("output = %q, want %q", out, want)
		}
	})
}

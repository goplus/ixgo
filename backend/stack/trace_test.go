package stack_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/backend/stack"
)

func captureTraceLog(t *testing.T, fn func()) string {
	t.Helper()
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(old)
	fn()
	return output.String()
}

func TestTracingAcrossBackends(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			var got any
			var runErr error
			output := captureTraceLog(t, func() {
				ctx := ixgo.NewContext(ixgo.EnableTracing | ixgo.SupportMultipleInterp)
				ctx.Backend = backend
				i, err := ctx.LoadInterp("caller_trace.go", `package main
func helper(n int) int { return n + 1 }
func run(n int) int { return helper(n) }
`)
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				got, runErr = i.RunFunc("run", 41)
			})
			if got != 42 || runErr != nil {
				t.Fatalf("run = %v, %v; want 42, nil", got, runErr)
			}
			for _, want := range []string{
				"Entering main.run",
				"Entering main.helper",
				"Leaving main.helper, resuming main.run call helper(n) at caller_trace.go:3:",
				"Leaving main.run.",
			} {
				if !strings.Contains(output, want) {
					t.Fatalf("trace lacks %q:\n%s", want, output)
				}
			}
		})
	}
}

func TestTraceOutputAcrossBackends(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			var output bytes.Buffer
			var got any
			var runErr error
			logOutput := captureTraceLog(t, func() {
				ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
				ctx.Backend = backend
				pkg, err := ctx.LoadFile("config_trace.go", `package main
func helper(n int) int { return n + 1 }
func Run(n int) int { return helper(n) }
`)
				if err != nil {
					t.Fatal(err)
				}
				i, err := ixgo.NewCompiler(ctx, pkg).NewInterpWithConfig(ixgo.InterpConfig{EnableTracing: true, TraceOutput: &output})
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				got, runErr = i.RunFunc("Run", 41)
			})
			if got != 42 || runErr != nil {
				t.Fatalf("Run = %v, %v; want 42, nil", got, runErr)
			}
			if !strings.Contains(output.String(), "Entering main.helper") {
				t.Fatalf("trace output = %q", output.String())
			}
			if logOutput != "" {
				t.Fatalf("trace unexpectedly written to standard log: %q", logOutput)
			}
		})
	}
}

func TestInterpConfigTracingAcrossBackends(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			for _, tc := range []struct {
				name            string
				context, config ixgo.Mode
				want            bool
			}{
				{"enable", 0, ixgo.EnableTracing, true},
				{"disable", ixgo.EnableTracing, 0, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					var got any
					var runErr error
					output := captureTraceLog(t, func() {
						ctx := ixgo.NewContext(tc.context | ixgo.SupportMultipleInterp)
						ctx.Backend = backend
						pkg, err := ctx.LoadFile("config_trace.go", `package main
func helper(n int) int { return n + 1 }
func Run(n int) int { return helper(n) }
`)
						if err != nil {
							t.Fatal(err)
						}
						i, err := ixgo.NewCompiler(ctx, pkg).NewInterpWithConfig(ixgo.InterpConfig{EnableTracing: tc.config&ixgo.EnableTracing != 0})
						if err != nil {
							t.Fatal(err)
						}
						defer i.UnsafeRelease()
						got, runErr = i.RunFunc("Run", 41)
					})
					if got != 42 || runErr != nil {
						t.Fatalf("Run = %v, %v; want 42, nil", got, runErr)
					}
					if got := output; (tc.want && !strings.Contains(got, "Entering main.helper")) || (!tc.want && got != "") {
						t.Fatalf("trace (enabled: %t) = %q", tc.want, got)
					}
				})
			}
		})
	}
}

package ixgo_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/stack"
	"github.com/visualfc/gid"
)

func captureLog(t *testing.T, fn func()) string {
	t.Helper()
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(old)
	fn()
	return output.String()
}

func TestTracing(t *testing.T) {
	var got any
	var runErr error
	output := captureLog(t, func() {
		ctx := ixgo.NewContext(ixgo.EnableTracing | ixgo.SupportMultipleInterp)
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
}

func TestInterpConfigTracing(t *testing.T) {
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
			output := captureLog(t, func() {
				ctx := ixgo.NewContext(tc.context | ixgo.SupportMultipleInterp)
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
}

func TestGoroutineIDMatchesHost(t *testing.T) {
	if got, want := ixgo.GoroutineID(), gid.Get(); got != want {
		t.Fatalf("GoroutineID = %d, want %d", got, want)
	}
}

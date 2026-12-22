package bytecode_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/backend/bytecode/file"
	"github.com/goplus/ixgo/backend/bytecode/runner"
)

func TestCompileConfigDisablesTraceMetadata(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.EnableTracing)
	pkg, err := ctx.LoadFile("config_trace.go", `package main
func helper(n int) int { return n + 1 }
func run(n int) int { return helper(n) }
`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	c.Config.EnableTracing = false
	p, err := bytecode.ExportBytecode(c, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Functions) == 0 {
		t.Fatal("exported program has no functions")
	}
	for _, fn := range p.Functions {
		if len(fn.Trace) != 0 {
			t.Fatalf("function %s retained trace metadata with tracing disabled", fn.Name)
		}
	}
}

func TestArtifactTracing(t *testing.T) {
	for _, tc := range []struct {
		name        string
		compileMode ixgo.Mode
		want        []string
	}{
		{
			name:        "embedded trace metadata",
			compileMode: ixgo.EnableTracing,
			want:        []string{"Entering main.helper", "Leaving main.helper, resuming main.run call helper(n) at caller_trace.go:3:"},
		},
		{
			name:        "fallback bytecode trace",
			compileMode: 0,
			want:        []string{"Entering main.helper", "Leaving main.helper, resuming main.run call bytecode call at caller_trace.go:3:"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := ixgo.NewContext(tc.compileMode)
			pkg, err := ctx.LoadFile("caller_trace.go", `package main
func helper(n int) int { return n + 1 }
func run(n int) int { return helper(n) }
`)
			if err != nil {
				t.Fatal(err)
			}
			p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
			if err != nil {
				t.Fatal(err)
			}
			var encoded bytes.Buffer
			if err := file.Write(&encoded, p); err != nil {
				t.Fatal(err)
			}
			artifact, err := file.Read(&encoded)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			old := log.Writer()
			log.SetOutput(&output)
			defer log.SetOutput(old)
			vm, err := runner.Link(artifact, runner.Config{EnableTracing: true})
			if err != nil {
				t.Fatal(err)
			}
			if err := vm.RunInit(); err != nil {
				t.Fatal(err)
			}
			got, err := vm.RunFunc("run", 41)
			if got != 42 || err != nil {
				t.Fatalf("run = %v, %v; want 42, nil", got, err)
			}
			for _, want := range tc.want {
				if !strings.Contains(output.String(), want) {
					t.Fatalf("trace lacks %q:\n%s", want, output.String())
				}
			}
		})
	}
}

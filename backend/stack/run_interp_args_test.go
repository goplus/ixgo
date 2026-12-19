//go:build !ixgo_legacy_stack

package stack_test

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/flag"
	_ "github.com/goplus/ixgo/pkg/os"
)

func TestRunInterpArgs(t *testing.T) {
	for _, backend := range []string{"stack", "bytecode"} {
		t.Run(backend, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				args      []string
				initExtra string
				wantLabel string
				wantRest  []string
			}{
				{name: "flags", args: []string{"-label=hello", "two words", ""}, wantLabel: "hello", wantRest: []string{"two words", ""}},
				{name: "empty", wantLabel: "default"},
				{name: "init error", args: []string{"arg"}, initExtra: `panic("init failure")`},
			} {
				t.Run(tc.name, func(t *testing.T) {
					oldArgs, oldFlags := os.Args, flag.CommandLine
					t.Cleanup(func() { os.Args, flag.CommandLine = oldArgs, oldFlags })
					hostArgs := []string{"host", "host-arg"}
					hostFlags := flag.NewFlagSet("host", flag.ContinueOnError)
					os.Args, flag.CommandLine = hostArgs, hostFlags

					ctx := ixgo.NewContext(0)
					ctx.Backend = backend
					var initArgs, mainArgs, rest []string
					var label, flagName string
					ctx.RegisterExternal("main.observeInit", func(args []string) {
						initArgs = slices.Clone(args)
						flagName = flag.CommandLine.Name()
					})
					ctx.RegisterExternal("main.observeMain", func(args []string, value string, remaining []string) {
						mainArgs, label, rest = slices.Clone(args), value, slices.Clone(remaining)
					})
					i, err := ctx.LoadInterp("source.go", `package main
import ("flag"; "os")
func observeInit([]string)
func observeMain([]string, string, []string)
var label = flag.String("label", "default", "")
func init() { observeInit(os.Args); `+tc.initExtra+` }
func main() { flag.Parse(); observeMain(os.Args, *label, flag.Args()) }
`)
					if err != nil {
						t.Fatal(err)
					}
					defer i.UnsafeRelease()

					wantArgs := append([]string{"program"}, tc.args...)
					code, err := ctx.RunInterp(i, "program", tc.args)
					if tc.initExtra != "" {
						if code == 0 || err == nil || !strings.Contains(err.Error(), "init failure") || mainArgs != nil {
							t.Fatalf("RunInterp = %d, %v; main saw %q; want init failure", code, err, mainArgs)
						}
					} else if code != 0 || err != nil || !slices.Equal(mainArgs, wantArgs) || label != tc.wantLabel || !slices.Equal(rest, tc.wantRest) {
						t.Fatalf("RunInterp = %d, %v; main saw args %q, label %q, rest %q", code, err, mainArgs, label, rest)
					}
					if !slices.Equal(initArgs, wantArgs) || flagName != "program" {
						t.Fatalf("init saw args %q and flag set %q; want %q and program", initArgs, flagName, wantArgs)
					}
					if !slices.Equal(os.Args, hostArgs) || flag.CommandLine != hostFlags {
						t.Fatalf("host state was not restored: args %q, flag set %q", os.Args, flag.CommandLine.Name())
					}
				})
			}
		})
	}
}

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goplus/ixgo/cmd/internal/load"
)

func TestBytecodeCLI(t *testing.T) {
	if testing.Short() {
		t.Skip("builds both CLI binaries")
	}
	dir := t.TempDir()
	ixgo := filepath.Join(dir, "ixgo.exe")
	ixbc := filepath.Join(dir, "ixbc.exe")
	check := func(wantCode int, name string, args ...string) string {
		t.Helper()
		out, err := exec.Command(name, args...).CombinedOutput()
		var exit *exec.ExitError
		code := 0
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != wantCode {
			t.Fatalf("%s %v: exit %d, want %d\n%s", name, args, code, wantCode, out)
		}
		return strings.TrimSpace(string(out))
	}
	check(0, "go", "build", "-o", ixgo, ".")
	check(0, "go", "build", "-o", ixbc, "../ixbc")
	deps := check(0, "go", "list", "-deps", "../ixbc")
	for _, dep := range strings.Fields(deps) {
		if dep == "github.com/goplus/ixgo" || dep == "golang.org/x/tools/go/ssa" || strings.HasPrefix(dep, "golang.org/x/tools/go/ssa/") {
			t.Fatalf("ixbc depends on %s", dep)
		}
	}
	bins := []string{ixbc, ixgo}
	checkStreams := func(wantCode int, name string, args ...string) (string, string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		code := 0
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != wantCode {
			t.Fatalf("%s %v: exit %d, want %d\nstdout=%q\nstderr=%q", name, args, code, wantCode, stdout.String(), stderr.String())
		}
		return stdout.String(), stderr.String()
	}
	for _, source := range []struct {
		name, code string
		output     string
		exit       int
		minimal    bool
	}{
		{"minimal.go", `package main
import "fmt"
func main() { fmt.Println("hello world") }
`, "hello world", 0, true},
		{"main.go", `package main
import ("fmt"; "os")
func main() { fmt.Println(os.Args[1]); os.Exit(7) }
`, "-argument", 7, false},
		{"main.xgo", "import \"gop/tpl\"\ncl := tpl`expr = INT`!\necho cl.parseExpr(\"42\", nil)!\n", "42", 0, false},
	} {
		src := filepath.Join(dir, source.name)
		if err := os.WriteFile(src, []byte(source.code), 0600); err != nil {
			t.Fatal(err)
		}
		if source.name == "main.xgo" && !load.SupportXGo {
			for _, sub := range []string{"run", "build"} {
				for _, input := range []string{src, dir} {
					if got := check(2, ixgo, sub, input); !strings.Contains(got, "XGo source is not supported") {
						t.Fatalf("%s %s: %s", sub, input, got)
					}
				}
			}
			continue
		}
		for _, format := range [][]string{nil, {"-compact"}} {
			path := filepath.Join(dir, "program.ixbc")
			check(0, ixgo, append([]string{"build", "-o", path}, append(format, src)...)...)
			metadata := check(0, ixbc, path)
			packagesAt := strings.Index(metadata, "\nPackages: ")
			if importsAt := strings.Index(metadata, "\nImports: "); packagesAt < 0 || importsAt <= packagesAt {
				t.Fatalf("ixbc metadata should list Packages before Imports:\n%s", metadata)
			}
			_, types, _ := strings.Cut(metadata, "\nTypes: ")
			types, _, _ = strings.Cut(types, "\nFunctions: ")
			for _, label := range []string{"[signature]", "[pointer]", "[basic]", "[slice]", "[array]", "[interface]", "[error]"} {
				if strings.Contains(types, " "+label) {
					t.Fatalf("ixbc Types contains redundant label %q:\n%s", label, types)
				}
			}
			_, globals, _ := strings.Cut(metadata, "\nGlobals: ")
			globals, _, _ = strings.Cut(globals, "\nExternals: ")
			for _, label := range []string{"[host]", "[bytecode]", "[external]"} {
				if strings.Contains(globals, label) {
					t.Fatalf("ixbc Globals contains redundant label %q:\n%s", label, globals)
				}
			}
			if strings.Contains(metadata, "[host package=") {
				t.Fatalf("ixbc metadata contains redundant host labels:\n%s", metadata)
			}
			if !strings.Contains(metadata, "\nEmbedded SSA trace: no\nRecover: enabled\nGC: enabled\n") {
				t.Fatalf("ixbc metadata missing control status:\n%s", metadata)
			}
			wantEntries := []string{"Main package: \"main\"", "Packages:", "\n  \"main\" <bytecode>\n", "Types:", "Functions:", "\"main.main\":", "Globals:", "\"main.init$guard\":", "Externals:"}
			if source.minimal {
				wantEntries = append(wantEntries, "\n  \"fmt\"\n", "\n  \"errors\"\n", "\nImports: 1\n  \"fmt\"\n\nTypes:", "\"fmt.Println\":")
			}
			for _, entry := range wantEntries {
				if !strings.Contains(metadata, entry) {
					t.Fatalf("ixbc metadata missing %q:\n%s", entry, metadata)
				}
			}
			if got := check(0, ixgo, "info", path); got != metadata {
				t.Fatalf("ixgo info: got %q, want %q", got, metadata)
			}
			// The standalone CLI may be built with a minimal set of host bindings.
			runners := []string{ixgo}
			if source.minimal {
				runners = append([]string{ixbc}, runners...)
			}
			for _, bin := range runners {
				if got := check(source.exit, bin, "run", path, "-argument"); got != source.output {
					t.Fatalf("%s run %s: output %q, want %q", bin, source.name, got, source.output)
				}
			}
			if source.minimal {
				stdout, stderr := checkStreams(0, ixbc, "run", path, "-argument")
				if strings.TrimSpace(stdout) != source.output || stderr != "" {
					t.Fatalf("ixbc stream routing: stdout=%q stderr=%q", stdout, stderr)
				}
			}
		}
	}
	printSource := filepath.Join(dir, "print.go")
	if err := os.WriteFile(printSource, []byte("package main\nfunc main() { println(\"builtin output\") }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	printPath := filepath.Join(dir, "print.ixbc")
	check(0, ixgo, "build", "-o", printPath, printSource)
	for _, bin := range []string{ixbc, ixgo} {
		stdout, stderr := checkStreams(0, bin, "run", printPath)
		if strings.TrimSpace(stdout) != "builtin output" || stderr != "" {
			t.Fatalf("%s builtin print streams: stdout=%q stderr=%q", bin, stdout, stderr)
		}
	}
	traceSource := filepath.Join(dir, "trace.go")
	if err := os.WriteFile(traceSource, []byte(`package main
func helper(n int) int { return n + 1 }
func main() { println(helper(41)) }
`), 0600); err != nil {
		t.Fatal(err)
	}
	tracePath := filepath.Join(dir, "trace.ixbc")
	check(0, ixgo, "build", "-o", tracePath, traceSource)
	tracedPath := filepath.Join(dir, "traced.ixbc")
	check(0, ixgo, "build", "-ssa-trace", "-o", tracedPath, traceSource)
	if got := check(0, ixbc, tracePath); !strings.Contains(got, "\nEmbedded SSA trace: no\nRecover: enabled\nGC: enabled\n") {
		t.Fatalf("untraced artifact metadata missing trace/control status:\n%s", got)
	}
	noGCPath := filepath.Join(dir, "nogc.ixbc")
	check(0, ixgo, "build", "-exp-gc=false", "-o", noGCPath, traceSource)
	if got := check(0, ixbc, noGCPath); !strings.Contains(got, "\nRecover: enabled\nGC: disabled\n") {
		t.Fatalf("no-GC artifact metadata missing control status:\n%s", got)
	}
	tracedInfo := check(0, ixbc, tracedPath)
	if !strings.Contains(tracedInfo, "\nEmbedded SSA trace: yes") {
		t.Fatalf("traced artifact metadata missing trace status:\n%s", tracedInfo)
	}
	if got := check(0, ixgo, "info", tracedPath); got != tracedInfo {
		t.Fatalf("ixgo info traced artifact: got %q, want %q", got, tracedInfo)
	}
	for _, path := range []string{tracePath, tracedPath} {
		stdout, stderr := checkStreams(0, ixbc, "run", "-ssa-trace", path)
		if strings.TrimSpace(stdout) != "42" || !strings.Contains(stderr, "Entering main.helper") {
			t.Fatalf("ixbc -ssa-trace %s: stdout=%q stderr=%q", path, stdout, stderr)
		}
	}
	bad := filepath.Join(dir, "invalid.ixbc")
	if err := os.WriteFile(bad, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := check(1, ixgo, "info", bad); !strings.Contains(got, bad) {
		t.Fatalf("ixgo info invalid file: %q", got)
	}
	const infoUsage = "ixgo info <bytecode-file>"
	if got := check(2, ixgo, "help", "info"); !strings.Contains(got, infoUsage) {
		t.Fatalf("ixgo help info: %q", got)
	}
	if got := check(0, ixgo, "info", "-h"); !strings.Contains(got, infoUsage) {
		t.Fatalf("ixgo info -h: %q", got)
	}
	check(2, ixgo, "info")
	for _, bin := range bins {
		if got := check(1, bin, "run", bad); !strings.Contains(got, bad) {
			t.Fatalf("%s run invalid file: %q", bin, got)
		}
	}
}

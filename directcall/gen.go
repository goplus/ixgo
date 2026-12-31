//go:build ignore
// +build ignore

// Command gen generates the optional standard-library direct-call adapters.
// Run it with one of the supported Go toolchains, for example:
//
//	$ go run ./directcall/gen.go 1.25
//
// The selected toolchain is also used by qexp to inspect the standard library.
package main

import (
	"bytes"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

var versions = map[string]struct {
	goBuild  string
	buildTag string
	file     string
}{
	"1.25": {goBuild: "//go:build go1.25 && !go1.26", buildTag: "// +build go1.25,!go1.26", file: "go125_directcall"},
	"1.26": {goBuild: "//go:build go1.26 && !go1.27", buildTag: "// +build go1.26,!go1.27", file: "go126_directcall"},
	"1.27": {goBuild: "//go:build go1.27 && !go1.28", buildTag: "// +build go1.27,!go1.28", file: "go127_directcall"},
	"1.28": {goBuild: "//go:build go1.28", buildTag: "// +build go1.28", file: "go128_directcall"},
}

func skipped(pkg string) bool {
	if pkg == "log" || pkg == "log/slog" || pkg == "syscall" || pkg == "unsafe" || pkg == "plugin" {
		return true
	}
	if pkg == "runtime/cgo" || pkg == "runtime/race" {
		return true
	}
	for _, part := range strings.Split(pkg, "/") {
		if part == "internal" || strings.HasPrefix(pkg, "vendor/") {
			return true
		}
	}
	return false
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./directcall/gen.go 1.25|1.26|1.27|1.28")
		os.Exit(2)
	}
	v := os.Args[1]
	info, ok := versions[v]
	if !ok {
		fmt.Fprintf(os.Stderr, "unsupported Go version %q\n", v)
		os.Exit(2)
	}
	root, err := filepath.Abs(".")
	if err != nil {
		panic(err)
	}
	goBin := filepath.Join(os.Getenv("HOME"), "golang", "go"+v, "bin", "go")
	if version.Lang(runtime.Version()) == "go"+v {
		goBin = filepath.Join(runtime.GOROOT(), "bin", "go")
	}
	if _, err := os.Stat(goBin); err != nil {
		panic(fmt.Errorf("Go toolchain not found: %s: %w", goBin, err))
	}

	list := exec.Command(goBin, "list", "std")
	data, err := list.Output()
	if err != nil {
		panic(err)
	}
	var pkgs []string
	for _, pkg := range strings.Fields(string(data)) {
		if !skipped(pkg) {
			pkgs = append(pkgs, pkg)
		}
	}
	sort.Strings(pkgs)

	cmd := exec.Command(goBin, "run", "./cmd/qexp",
		"-outdir", "directcall",
		"-filename", info.file,
		"-addtags", info.buildTag,
		"-directcalls-only",
		"-directcalls", "all")
	if v == "1.28" {
		cmd.Args = append(cmd.Args, "-archsimd-variants")
	}
	cmd.Args = append(cmd.Args, pkgs...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(goBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	fmt.Printf("generating %s directcalls for %d packages\n", v, len(pkgs))
	if err := cmd.Run(); err != nil {
		panic(err)
	}
	pkgs = filterEmptyPackages(info, pkgs)
	writeAggregate(info, pkgs)
}

func filterEmptyPackages(info struct{ goBuild, buildTag, file string }, pkgs []string) []string {
	active := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		filename := filepath.Join("directcall", pkg, info.file+".go")
		if pkg == "simd/archsimd" && info.file == "go128_directcall" {
			filename = filepath.Join("directcall", pkg, info.file+"_other.go")
		}
		data, err := os.ReadFile(filename)
		if err != nil {
			panic(err)
		}
		if bytes.Contains(data, []byte("map[string]reg.DirectCallAdapter{}")) {
			if err := os.Remove(filename); err != nil {
				panic(err)
			}
			continue
		}
		active = append(active, pkg)
	}
	return active
}

func writeAggregate(info struct{ goBuild, buildTag, file string }, pkgs []string) {
	var imports []string
	for _, pkg := range pkgs {
		if pkg == "log/syslog" {
			continue
		} // Imported by syslog.go on supported platforms.
		imports = append(imports, fmt.Sprintf("\t_ %q", "github.com/goplus/ixgo/directcall/"+pkg))
	}
	src := info.goBuild + "\n" + info.buildTag + "\n\npackage directcall\n\nimport (\n" + strings.Join(imports, "\n") + "\n)\n"
	if err := os.WriteFile(filepath.Join("directcall", info.file+".go"), []byte(src), 0644); err != nil {
		panic(err)
	}
}

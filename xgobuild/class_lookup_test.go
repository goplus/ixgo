package xgobuild

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/mod/modfile"
	"github.com/goplus/xgo/parser"
	"github.com/goplus/xgo/parser/fsx/memfs"
)

func TestContextLookupClass(t *testing.T) {
	const filename = "main.scoped"
	const source = `onStart {
	println(words.Sprintf("%d", 42))
}
`
	config, err := modfile.Parse("gox.mod", []byte(`project main.scoped Game example.com/scoped
import words fmt
autolambda onStart(0)
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	project := config.Projects[0]

	ctx := ixgo.NewContext(StaticLoad)
	if err := ctx.AddImportFile("example.com/scoped", "scoped.go", `package scoped

type Game struct{}

func (*Game) Main() {}

func OnStart(body func()) {
	body()
}
`); err != nil {
		t.Fatal(err)
	}
	newCompiler := func(project *Project) *Context {
		compiler := NewContext(ctx)
		compiler.LookupClass = func(ext string) (*Project, bool) {
			if ext == project.Ext {
				return project, true
			}
			return nil, false
		}
		return compiler
	}
	checkSource := func(t *testing.T, source []byte) {
		t.Helper()
		generated := string(source)
		if !strings.Contains(generated, ".OnStart(func()") || !strings.Contains(generated, `.Sprintf("%d", 42)`) {
			t.Fatalf("generated source is missing the auto-lambda or auto-import:\n%s", generated)
		}
	}

	dir := t.TempDir()
	name := filepath.Join(dir, filename)
	if err := os.WriteFile(name, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	sourceFS := memfs.SingleFile(".", filename, source)
	for _, tt := range []struct {
		name  string
		parse func(*Context) (*Package, error)
	}{
		{name: "ParseDir", parse: func(c *Context) (*Package, error) {
			return c.ParseDir(dir)
		}},
		{name: "ParseFSDir", parse: func(c *Context) (*Package, error) {
			return c.ParseFSDir(sourceFS, ".")
		}},
		{name: "ParseFile", parse: func(c *Context) (*Package, error) {
			return c.ParseFile(filename, source)
		}},
		{name: "ParseFiles", parse: func(c *Context) (*Package, error) {
			return c.ParseFiles([]string{name})
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pkg, err := tt.parse(newCompiler(project))
			if err != nil {
				t.Fatal(err)
			}
			source, err := pkg.ToSource()
			if err != nil {
				t.Fatal(err)
			}
			checkSource(t, source)
		})
	}

	t.Run("IndependentBuilds", func(t *testing.T) {
		otherProject := *project
		otherProject.Import = []*Import{{Name: "text", Path: "fmt"}}
		first := newCompiler(project)
		second := newCompiler(&otherProject)
		for _, build := range []struct {
			compiler *Context
			source   string
		}{
			{compiler: first, source: source},
			{compiler: second, source: strings.ReplaceAll(source, "words.", "text.")},
			{compiler: first, source: source},
		} {
			fsys := memfs.SingleFile(".", filename, build.source)
			generated, err := build.compiler.BuildFSDir(fsys, ".")
			if err != nil {
				t.Fatalf("BuildFSDir for %q: %v", build.source, err)
			}
			checkSource(t, generated)
		}
	})

	t.Run("DoesNotRegisterProjectGlobally", func(t *testing.T) {
		if _, err := NewContext(ctx).ParseFile(filename, source); !errors.Is(err, parser.ErrUnknownFileKind) {
			t.Fatalf("ParseFile with default class lookup = %v, want %v", err, parser.ErrUnknownFileKind)
		}
	})

	t.Run("LookupDefinesAllClasses", func(t *testing.T) {
		if _, err := newCompiler(project).ParseFile("main.gsh", "echo 1"); !errors.Is(err, parser.ErrUnknownFileKind) {
			t.Fatalf("ParseFile with custom class lookup = %v, want %v", err, parser.ErrUnknownFileKind)
		}
	})

	t.Run("RecoversClassLookupPanic", func(t *testing.T) {
		compiler := newCompiler(project)
		compiler.LookupClass = func(string) (*Project, bool) { panic("lookup failed") }
		source, err := compiler.BuildFSDir(sourceFS, ".")
		if err == nil || !strings.Contains(err.Error(), "lookup failed") || source != nil {
			t.Fatalf("BuildFSDir with panicking class lookup = %q, %v", source, err)
		}
	})
}

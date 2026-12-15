/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package xgobuild

import (
	"fmt"
	"go/token"
	"go/types"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild/typesdata"
)

// registerSourceExports records all direct imports in Deps, including imports
// used only inside function bodies, just as the package exporter does.
func registerSourceExports(t *testing.T, files map[string]string, paths ...string) {
	t.Helper()
	src := ixgo.NewContext(0)
	for p, code := range files {
		if err := src.AddImportFile(p, "src.go", code); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		pkg := src.SourcePackage(path)
		if err := pkg.Load(); err != nil {
			t.Fatal(err)
		}
		deps := make(map[string]string)
		for _, dep := range pkg.Package.Imports() {
			deps[dep.Path()] = dep.Name()
		}
		registerExportData(t, pkg.Package, deps)
	}
}

func TestImportNestedDependencyAcrossParses(t *testing.T) {
	const (
		base       = "ixgo.test/nested/"
		leafSource = "package leaf\ntype ID int\nfunc NewID() ID { return 1 }"
	)
	// Top's export data contains mid.Box, while viaalias refers only to
	// mid.Alias and mid.Key. Neither export includes mid.NewBox or leaf.NewID.
	registerSourceExports(t, map[string]string{
		base + "leaf": leafSource,
		base + "mid": `package mid
import "ixgo.test/nested/leaf"
type Key int
type Box struct { ID leaf.ID }
type Alias = leaf.ID
func NewBox() Box { return Box{} }`,
		base + "top": `package top
import "ixgo.test/nested/mid"
var Item mid.Box
var Key mid.Key`,
		base + "viaalias": `package viaalias
import "ixgo.test/nested/mid"
var Item mid.Alias
var Key mid.Key`,
	}, base+"mid", base+"top", base+"viaalias")

	for _, tc := range []struct {
		name  string
		mode  ixgo.Mode
		first string
	}{
		{"transitive", 0, "import \"ixgo.test/nested/top\"\nvar K = top.Key"},
		{"alias", 0, "import \"ixgo.test/nested/viaalias\"\nvar K = viaalias.Key"},
		{"static", StaticLoad, "import \"ixgo.test/nested/mid\"\nvar K mid.Key"},
	} {
		for _, order := range [][2]string{{"mid", "leaf"}, {"leaf", "mid"}} {
			t.Run(tc.name+"/"+order[0]+"-first", func(t *testing.T) {
				ctx := ixgo.NewContext(tc.mode)
				c := NewContext(ctx)
				first, err := c.ParseFile("first.xgo", tc.first)
				if err != nil {
					t.Fatal(err)
				}
				if tc.mode == StaticLoad {
					// A failed explicit import must leave the cache ready for a retry.
					if _, err := c.ParseFile("missing.xgo", `import "ixgo.test/nested/leaf"
var _ leaf.ID`); err == nil {
						t.Fatal("a stub satisfied the missing import")
					}
				}
				if err := ctx.AddImportFile(base+"leaf", "leaf.go", leafSource); err != nil {
					t.Fatal(err)
				}
				program := fmt.Sprintf(`import %q
import %q
var K mid.Key
var a mid.Alias
var _ leaf.ID = a
var _ leaf.ID = mid.Box{}.ID
var _ leaf.ID = mid.NewBox().ID
var _ leaf.ID = leaf.NewID()
`, base+order[0], base+order[1])
				second, err := c.ParseFile("second.xgo", program)
				if err != nil {
					t.Fatal(err)
				}
				key := func(p *Package) types.Type { return p.MainPkg().Types.Scope().Lookup("K").Type() }
				if !types.Identical(key(first), key(second)) {
					t.Error("resolving leaf changed the unrelated type mid.Key")
				}
			})
		}
	}
}

func TestImportFallbackDependency(t *testing.T) {
	const depSrc = `package dep
type ID int
func NewID() ID { return 1 }
`
	for _, result := range []string{"incomplete", "error"} {
		base := "ixgo.test/fallback/" + result
		dep, helper := base+"/dep", base+"/helper"
		registerSourceExports(t, map[string]string{
			dep:    depSrc,
			helper: fmt.Sprintf("package helper\nimport %q\nvar Value dep.ID", dep),
		}, helper)
		read := typesdata.ImportFunc(dep, nil) // empty export data returns an error
		if result == "incomplete" {
			read = func(*token.FileSet, map[string]*types.Package) (*types.Package, error) {
				return types.NewPackage(dep, "dep"), nil
			}
		}
		ixgo.RegisterPackage(&ixgo.Package{Path: dep, Name: "dep", Import: read})

		for _, tc := range []struct {
			name, first, second string
			cached              bool
		}{
			{"helper-first", helper, dep, false},
			{"dep-first", dep, helper, false},
			{"cached-helper", helper, dep, true},
		} {
			t.Run(result+"/"+tc.name, func(t *testing.T) {
				ctx := ixgo.NewContext(0)
				c := NewContext(ctx)
				if tc.cached {
					if _, err := c.ParseFile("first.xgo", fmt.Sprintf("import %q\nvar _ = helper.Value", helper)); err != nil {
						t.Fatal(err)
					}
				}
				if err := ctx.AddImportFile(dep, "dep.go", depSrc); err != nil {
					t.Fatal(err)
				}
				src := fmt.Sprintf(`import %q
import %q
var _ dep.ID = helper.Value
var _ dep.ID = dep.NewID()
`, tc.first, tc.second)
				if _, err := c.ParseFile("main.xgo", src); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestImportImplementationOnlyDependency(t *testing.T) {
	const (
		leaf      = "ixgo.test/impl/leaf"
		middle    = "ixgo.test/impl/middle"
		helper    = "ixgo.test/impl/helper"
		leafSrc   = "package leaf\ntype ID int\nconst X ID = 1"
		middleSrc = `package middle
import "ixgo.test/impl/leaf"
var X = leaf.X`
	)
	registerSourceExports(t, map[string]string{
		leaf:   leafSrc,
		middle: middleSrc,
		helper: `package helper
import "ixgo.test/impl/middle"
func Value() int { return int(middle.X) }`,
	}, helper)

	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile(middle, "middle.go", middleSrc); err != nil {
		t.Fatal(err)
	}
	ctx.Lookup = func(_, path string) (string, bool) {
		if path == leaf {
			t.Errorf("unexpected lookup for %s", path)
		}
		return "", false
	}
	if _, err := BuildFile(ctx, "first.xgo", `import "ixgo.test/impl/helper"
var _ int = helper.Value()`); err != nil {
		t.Fatal(err)
	}
	// An early load would leave middle.X with an invalid type.
	if err := ctx.AddImportFile(leaf, "leaf.go", leafSrc); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildFile(ctx, "second.xgo", `import "ixgo.test/impl/middle"
import "ixgo.test/impl/leaf"
var _ leaf.ID = middle.X`); err != nil {
		t.Fatal(err)
	}
}

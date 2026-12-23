/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

package ixgo

import (
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"

	"github.com/goplus/ixgo/internal/unsaferewrite"
	"golang.org/x/tools/go/ssa"
)

// SSABuilder builds SSA (Static Single Assignment) form packages incrementally.
// It maintains a program and tracks which packages have already been created
// to avoid duplicate builds.
type SSABuilder struct {
	ctx     *Context
	prog    *ssa.Program
	created map[*types.Package]bool
}

func NewSSABuilder(ctx *Context) *SSABuilder {
	return &SSABuilder{
		ctx:     ctx,
		prog:    ssa.NewProgram(ctx.FileSet, ctx.BuilderMode|ssa.InstantiateGenerics),
		created: make(map[*types.Package]bool),
	}
}

func (b *SSABuilder) Reset() {
	ctx := b.ctx
	b.prog = ssa.NewProgram(ctx.FileSet, ctx.BuilderMode|ssa.InstantiateGenerics)
	b.created = make(map[*types.Package]bool)
}

func (b *SSABuilder) PrebuildSSA(packages ...string) error {
	ctx := b.ctx
	var pkgs []*types.Package
	for _, path := range packages {
		pkg, err := ctx.Importer.Import(path)
		if err != nil {
			return err
		}
		pkgs = append(pkgs, pkg)
	}
	b.BuildPackages(pkgs)
	return nil
}

func (b *SSABuilder) BuildImports(pkg *types.Package, src bool) {
	if src {
		b.applyImportPatches(pkg)
	}
	b.BuildPackages(pkg.Imports())
}

func (b *SSABuilder) applyImportPatches(p *types.Package) {
	ctx := b.ctx
	var addin []*types.Package
	seen := make(map[*types.Package]bool)
	for _, im := range p.Imports() {
		if strings.HasSuffix(im.Path(), "@patch") {
			seen[im] = true
		}
		patch := im.Path() + "@patch"
		if p.Path() == patch {
			// skip p.path is pkg@patch
			continue
		}
		if pkg := ctx.SourcePackage(patch); pkg != nil && pkg.Loaded() {
			addin = append(addin, pkg.Package)
		}
	}
	if len(addin) > 0 {
		var newAddin []*types.Package
		for _, patch := range addin {
			if !seen[patch] {
				newAddin = append(newAddin, patch)
			}
		}
		if len(newAddin) > 0 {
			p.SetImports(append(p.Imports(), newAddin...))
		}
	}
}

func (b *SSABuilder) BuildPackages(pkgs []*types.Package) {
	ctx := b.ctx
	for _, p := range pkgs {
		if !b.created[p] {
			b.created[p] = true
			if pkg := ctx.SourcePackage(p.Path()); pkg != nil {
				if !pkg.Loaded() {
					continue
				}
				b.created[pkg.Package] = true
				b.BuildImports(pkg.Package, true)
				if ctx.Mode&EnableDumpImports != 0 {
					if pkg.Dir != "" {
						fmt.Println("# source", p.Path(), "<"+pkg.Dir+">")
					} else if pkg.Register {
						fmt.Println("# package", p.Path(), "<source>")
					} else if strings.HasSuffix(p.Path(), "@patch") {
						fmt.Println("# package", p.Path(), "<source>")
					} else {
						fmt.Println("# source", p.Path(), "<memory>")
					}
				}
				unsaferewrite.Rewrite(pkg.Files, pkg.Info)
				b.prog.CreatePackage(pkg.Package, pkg.Files, pkg.Info, true).Build()
			} else {
				b.BuildImports(p, false)
				var indirect bool
				if !p.Complete() {
					indirect = true
					p.MarkComplete()
				}
				if ctx.Mode&EnableDumpImports != 0 {
					if indirect {
						fmt.Println("# virtual", p.Path())
					} else {
						fmt.Println("# package", p.Path())
					}
				}
				b.prog.CreatePackage(p, nil, nil, true).Build()
			}
		}
	}
}

// BuildMain builds SSA for sp and its imports. It rewrites sp.Files and sp.Info
// in place for generic unsafe layout operations. Callers supplying a SourcePackage
// must give the builder exclusive ownership of its syntax and type information;
// generic instances may continue to use them after this method returns.
func (b *SSABuilder) BuildMain(sp *SourcePackage) (pkg *ssa.Package, err error) {
	b.BuildImports(sp.Package, true)
	ctx := b.ctx
	if ctx.Mode&EnableDumpImports != 0 {
		if sp.Dir != "" {
			fmt.Println("# package", sp.Package.Path(), sp.Dir)
		} else {
			fmt.Println("# package", sp.Package.Path(), "<source>")
		}
	}
	// Create and build the primary package.
	unsaferewrite.Rewrite(sp.Files, sp.Info)
	pkg = b.prog.CreatePackage(sp.Package, sp.Files, sp.Info, false)
	pkg.Build()
	return
}

func (b *SSABuilder) Program() *ssa.Program {
	return b.prog
}

func (ctx *Context) PrebuildSSA(pkgs ...string) (err error) {
	if ctx.Mode&DisableRecover == 0 {
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("prebuild SSA error: %v", e)
			}
		}()
	}
	return ctx.Builder.PrebuildSSA(pkgs...)
}

func (ctx *Context) buildMain(sp *SourcePackage) (pkg *ssa.Package, err error) {
	if ctx.Mode&DisableRecover == 0 {
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("build SSA package error: %v", e)
			}
		}()
	}
	defer ctx.Builder.Reset()
	return ctx.Builder.BuildMain(sp)
}

func (ctx *Context) checkNested(pkg *types.Package, info *types.Info) {
	var nestedList []*types.Named
	for k, v := range info.Scopes {
		switch k.(type) {
		case *ast.BlockStmt, *ast.FuncType:
			for _, name := range v.Names() {
				tn, ok := v.Lookup(name).(*types.TypeName)
				if !ok {
					continue
				}
				named, ok := tn.Type().(*types.Named)
				// Skip package-scope TypeNames. Lookup used to take any object's
				// type, so a function-local var of a package-level named type
				// (var v _Nil[int, N]) was recorded and leaked ·N onto that type.
				if !ok || named.Obj().Pkg() != pkg || tn.Parent() == pkg.Scope() {
					continue
				}
				nestedList = append(nestedList, named)
			}
		}
	}
	if len(nestedList) == 0 {
		return
	}
	sort.Slice(nestedList, func(i, j int) bool {
		return nestedList[i].Obj().Pos() < nestedList[j].Obj().Pos()
	})
	for i, named := range nestedList {
		ctx.nestedMap[named] = i + 1
	}
}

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

package export

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/goplus/ixgo/cmd/internal/base"
)

var (
	flagExportDir       string
	flagCustomPkg       string
	flagDepMap          string
	flagBuildContext    string
	flagArchSIMD        bool
	flagCustomTags      string
	flagBuildTags       string
	flagExportFileName  string
	flagExportSource    bool
	flagExportCode      bool
	flagExportTypes     bool
	flagExportAlias     bool
	flagExportLazy      bool
	flagAliasTypes      string
	flagDirectCalls     string
	flagDirectCallsOnly bool
	flagSkip            string
)

var (
	filterAliasTypesMap map[string]struct{}
	skipSymbolsMap      map[string]struct{}
)

func setSkipSymbols(spec string) {
	skipSymbolsMap = nil
	for _, name := range strings.FieldsFunc(spec, func(r rune) bool { return r == ',' || r == ';' }) {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if skipSymbolsMap == nil {
			skipSymbolsMap = make(map[string]struct{})
		}
		skipSymbolsMap[name] = struct{}{}
	}
}

func skipSymbol(pkgPath, name string) bool {
	if _, ok := skipSymbolsMap[pkgPath+"."+name]; ok {
		return true
	}
	_, ok := skipSymbolsMap[name]
	return ok
}

func init() {
	flag.StringVar(&flagExportDir, "outdir", "", "set export out dir")
	flag.StringVar(&flagCustomPkg, "pkgpath", "", "set custom pkg path")
	flag.StringVar(&flagDepMap, "depmap", "", "map registered dependency paths (host=target pairs separated by semicolons)")
	flag.BoolVar(&flagArchSIMD, "archsimd-variants", false, "generate simd/archsimd bindings for each architecture API")
	flag.StringVar(&flagBuildContext, "contexts", "", "set custom build contexts goos_goarch list. eg \"drawin_amd64 darwin_arm64\"")
	flag.StringVar(&flagCustomTags, "addtags", "", "add custom tags, split by ;")
	flag.StringVar(&flagBuildTags, "tags", "", "a comma-separated list of build tags")
	flag.StringVar(&flagExportFileName, "filename", "export", "set export file name")
	flag.BoolVar(&flagExportSource, "src", false, "export generic source mode")
	flag.BoolVar(&flagExportCode, "code", false, "export full source code mode")
	flag.BoolVar(&flagExportTypes, "types", false, "export types data for XGo")
	flag.BoolVar(&flagExportAlias, "alias", false, "export types alias data")
	flag.BoolVar(&flagExportLazy, "lazy", false, "deferred initialization of registered packages to first use")
	flag.StringVar(&flagAliasTypes, "alias_types", "", "set export types alias list, split by ;")
	flag.StringVar(&flagDirectCalls, "directcalls", "", "generate direct adapters for Func, Type.Method, *, Type.*, *.*, or all selectors (separate selectors with , or ;)")
	flag.BoolVar(&flagDirectCallsOnly, "directcalls-only", false, "generate only direct-call adapters without registering the package")
	flag.StringVar(&flagSkip, "skip", "", "skip exported package symbols (separate pkg.Symbol or Symbol selectors with ',' or ';' bare Symbol matches all packages)")
}

// Cmd - ixgo build
var Cmd = &base.Command{
	UsageLine: "ixgo export [flags] [package]",
	Short:     "export Go package to ixgo builtin package",
}

var (
	flag = &Cmd.Flag
)

func init() {
	Cmd.Run = exportCmd
}

func exportCmd(cmd *base.Command, args []string) {
	err := flag.Parse(args)
	if err != nil {
		os.Exit(2)
	}
	args = flag.Args()
	if len(args) == 0 {
		cmd.Usage(os.Stderr)
	}
	if len(args) == 1 {
		pkgs, err := parserPkgs(args[0])
		if err != nil {
			log.Panicln(err)
		}
		if len(pkgs) == 0 {
			log.Panicln("not found packages")
		}
		args = pkgs
	}
	if flagExportFileName == "" {
		flagExportFileName = "export"
	}
	if flagAliasTypes != "" {
		for _, typ := range strings.Split(flagAliasTypes, ";") {
			typ = strings.TrimSpace(typ)
			if typ == "" {
				continue
			}
			if filterAliasTypesMap == nil {
				filterAliasTypesMap = make(map[string]struct{})
				flagExportAlias = true
			}
			filterAliasTypesMap[typ] = struct{}{}
		}
	}
	setSkipSymbols(flagSkip)

	ctxList := parserContextList(flagBuildContext)
	if err := Export(args, ctxList); err != nil {
		log.Panicln(err)
	}
}

// pkg/...
func parserPkgs(expr string) ([]string, error) {
	cmds := []string{"list", "-f={{.ImportPath}}={{.Name}}", expr}
	if flagBuildTags != "" {
		cmds = []string{"list", "-tags", flagBuildTags, "-f={{.ImportPath}}={{.Name}}", expr}
	}
	data, err := runGoCommand(cmds...)
	if err != nil {
		return nil, err
	}
	var pkgs []string
	for _, line := range strings.Split(string(data), "\n") {
		pos := strings.Index(line, "=")
		if pos != -1 {
			pkg, name := line[:pos], line[pos+1:]
			if name == "main" {
				continue
			}
			pkgs = append(pkgs, pkg)
		}
	}
	if len(pkgs) <= 1 {
		return pkgs, nil
	}
	var rets []string
	for _, pkg := range pkgs {
		if isSkipPkg(pkg) {
			continue
		}
		rets = append(rets, pkg)
	}
	return rets, nil
}

func runGoCommand(args ...string) (ret []byte, err error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err == nil {
		ret = stdout.Bytes()
	} else if stderr.Len() > 0 {
		err = errors.New(stderr.String())
	}
	return
}

func isSkipPkg(pkg string) bool {
	switch pkg {
	case "unsafe":
		return true
	default:
		if strings.HasPrefix(pkg, "vendor/") {
			return true
		}
		for _, v := range strings.Split(pkg, "/") {
			if v == "internal" {
				return true
			}
		}
	}
	return false
}

func Export(pkgs []string, ctxList []*build.Context) error {
	log.Println("process", pkgs)
	if flagArchSIMD {
		var common []string
		for _, pkg := range pkgs {
			if pkg != "simd/archsimd" {
				common = append(common, pkg)
				continue
			}
			for _, target := range []struct{ os, arch, suffix, tags string }{
				{"linux", "amd64", "amd64", "amd64"},
				{"linux", "arm64", "arm64", "arm64"},
				{"js", "wasm", "wasmx", "wasm wasm32"},
				{"linux", "386", "other", "!amd64,!arm64,!wasm,!wasm32"},
			} {
				ctx := build.Default
				ctx.GOOS, ctx.GOARCH = target.os, target.arch
				ctx.BuildTags = strings.Split(flagBuildTags, ",")
				prog := NewProgram(&ctx)
				if err := prog.Load([]string{pkg}); err != nil {
					return err
				}
				_, err := exportNamed(prog, pkg, flagExportFileName+"_"+target.suffix, append(customTags(), "// +build "+target.tags))
				if err != nil {
					return err
				}
			}
		}
		pkgs = common
		if len(pkgs) == 0 {
			return nil
		}
	}
	if len(ctxList) == 0 {
		return ExportPkgs(pkgs, nil)
	}
	var errs []error
	for _, ctx := range ctxList {
		if err := ExportPkgs(pkgs, ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func ExportPkgs(pkgs []string, ctx *build.Context) error {
	prog := NewProgram(ctx)
	if err := prog.Load(pkgs); err != nil {
		return err
	}
	if !flagExportAlias && len(filterAliasTypesMap) == 0 {
		for pkg := range prog.prog.AllPackages {
			prog.checkXGoUnitAlias(pkg)
		}
		if len(filterAliasTypesMap) != 0 {
			flagExportAlias = true
		}
	}
	var errs []error
	for _, pkg := range pkgs {
		if pkg == "unsafe" {
			continue
		}
		fpath, err := ExportPkg(prog, pkg, ctx)
		if err != nil {
			log.Printf("export %v failed: %v\n", pkg, err)
			errs = append(errs, fmt.Errorf("export %s: %w", pkg, err))
		} else {
			log.Printf("export %v: %v\n", pkg, fpath)
		}
	}
	return errors.Join(errs...)
}

func ExportPkg(prog *Program, pkg string, ctx *build.Context) (string, error) {
	var fname string
	if ctx != nil {
		fname = flagExportFileName + "_" + ctx.GOOS + "_" + ctx.GOARCH
	} else {
		fname = flagExportFileName
	}
	return exportNamed(prog, pkg, fname, customTags())
}

func customTags() []string {
	if flagCustomTags == "" {
		return nil
	}
	return strings.Split(flagCustomTags, ";")
}

func exportNamed(prog *Program, pkg, fname string, tags []string) (string, error) {
	if flagDirectCallsOnly && flagDirectCalls == "" {
		return "", errors.New("-directcalls-only requires -directcalls")
	}
	if flagDirectCalls != "" && flagCustomPkg != "" {
		return "", errors.New("-directcalls cannot be combined with -pkgpath")
	}
	if flagDirectCalls != "" && flagExportCode {
		return "", errors.New("-directcalls cannot be combined with -code")
	}
	e, err := prog.ExportPkg(pkg, "q")
	if err != nil {
		return "", err
	}
	data, err := exportPkg(e, "q", "", tags, fname)
	if err != nil {
		return "", err
	}
	if flagExportDir == "" {
		fmt.Println(string(data))
		return "stdout", nil
	}
	if flagCustomPkg != "" {
		pkg = flagCustomPkg
	}
	fpath := filepath.Join(flagExportDir, pkg)
	if len(e.TypesData) != 0 {
		err = writeFile(fpath, fname+".types", e.TypesData)
	}
	err = writeFile(fpath, fname+".go", data)
	return filepath.Join(fpath, fname+".go"), err
}

func parserContextList(list string) (ctxs []*build.Context) {
	for _, info := range strings.Split(list, " ") {
		info = strings.TrimSpace(info)
		ar := strings.Split(info, "_")
		if len(ar) != 2 {
			continue
		}
		ctx := build.Default
		ctx.GOOS = ar[0]
		ctx.GOARCH = ar[1]
		ctx.BuildTags = strings.Split(flagBuildTags, ",")
		ctxs = append(ctxs, &ctx)
	}
	return
}

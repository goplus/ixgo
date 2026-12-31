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
	"errors"
	"fmt"
	"go/format"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

func writeFile(dir string, file string, data []byte) error {
	err := os.MkdirAll(dir, 0777)
	if err != nil {
		return fmt.Errorf("make dir %v error: %v", dir, err)
	}
	filename := filepath.Join(dir, file)
	err = ioutil.WriteFile(filename, data, 0777)
	if err != nil {
		return fmt.Errorf("write file %v error: %v", filename, err)
	}
	return nil
}

func joinList(list []string) string {
	if len(list) == 0 {
		return ""
	}
	sort.Strings(list)
	return "\n\t" + strings.Join(list, ",\n\t") + ",\n"
}

const EmptyPackage = "empty package"

var (
	errEmptyPackage = errors.New(EmptyPackage)
)

func exportPkg(pkg *Package, sname string, id string, tagList []string, fname string) ([]byte, error) {
	var imports []string
	importAliases := make(map[string]string)
	if flagDirectCallsOnly {
		if !pkg.directCalls.isEmpty() {
			imports = append(imports, fmt.Sprintf("%s %q", sname, pkg.Path))
			importAliases[pkg.Path] = sname
		}
		imports = append(imports, "")
	} else if pkg.usedPkg || !pkg.directCalls.isEmpty() {
		imports = append(imports, fmt.Sprintf("%s %q", sname, pkg.Path))
		importAliases[pkg.Path] = sname
		imports = append(imports, "")
	} else if !flagExportCode {
		imports = append(imports, fmt.Sprintf("_ %q", pkg.Path))
	}
	if !flagDirectCallsOnly && (len(pkg.UntypedConsts) > 0 || len(pkg.TypedConsts) > 0) {
		imports = append(imports, `"go/constant"`)
		importAliases["go/constant"] = "constant"
		var hasToken bool
		for _, constant := range pkg.UntypedConsts {
			if strings.Contains(constant, "token.") {
				hasToken = true
				break
			}
		}
		if !hasToken {
			for _, constant := range pkg.TypedConsts {
				if strings.Contains(constant, "token.") {
					hasToken = true
					break
				}
			}
		}
		if hasToken {
			imports = append(imports, `"go/token"`)
			importAliases["go/token"] = "token"
		}
	}
	if !pkg.IsEmpty() && !flagDirectCallsOnly {
		imports = append(imports, `"reflect"`)
		importAliases["reflect"] = "reflect"
	}
	tmpl := template_pkg
	if pkg.IsEmpty() {
		tmpl = template_empty_pkg
	} else if pkg.TypesData != nil {
		tmpl = template_pkg_types
	}
	if len(pkg.Source) > 0 {
		tmpl = template_link_pkg
		if pkg.IsEmpty() {
			tmpl = template_emtpy_link_pkg
		}
		if len(pkg.Links) > 0 {
			imports = append(imports, `_ "unsafe"`)
		}
	}
	if flagDirectCallsOnly {
		tmpl = template_directcall
	}
	var hostPath string
	if flagCustomPkg != "" {
		customPath := path.Clean(flagCustomPkg)
		if customPath != pkg.Path && len(pkg.Source) == 0 {
			hostPath = fmt.Sprintf("\n\t\tHostPath: %q,", pkg.Path)
		}
		pkg.Path = customPath
		pkg.Name = path.Base(pkg.Path)
	}
	if flagExportLazy && !flagDirectCallsOnly {
		tmpl = strings.Replace(tmpl, "$INIT", "", 1)
		tmpl = strings.Replace(tmpl, "reg.RegisterPackage(",
			`reg.RegisterPackageLazy("$PKGPATH",func() *reg.Package {$INIT
	return `, 1)
		tmpl = strings.Replace(tmpl, "})", "}\n\t})", 1)
	}

	if flagArchSIMD && flagDirectCallsOnly && pkg.Path == "simd" {
		tmpl = strings.Replace(tmpl, "func init() {", "func init() {\n defer registerBridgeMethods()", 1)
	}

	var ext string
	if !flagDirectCallsOnly && len(pkg.Alias) != 0 && flagExportAlias {
		imports = append(imports, `"github.com/goplus/ixgo/alias"`)
		importAliases["github.com/goplus/ixgo/alias"] = "alias"
		ext = "\nAlias: map[string]alias.Type{" + joinList(pkg.Alias) + "},"
	}
	imports = append(imports, "", `"github.com/goplus/ixgo/reg"`)
	importAliases["github.com/goplus/ixgo/reg"] = "reg"
	if !flagDirectCallsOnly && pkg.TypesData != nil && !pkg.IsEmpty() && len(pkg.Source) == 0 {
		imports = append(imports, `"github.com/goplus/ixgo/xgobuild/typesdata"`, `_ "embed"`)
		importAliases["github.com/goplus/ixgo/xgobuild/typesdata"] = "typesdata"
	}
	usedAliases := map[string]bool{sname: true}
	for _, alias := range importAliases {
		usedAliases[alias] = true
	}
	entries, adapters := pkg.directCalls.render(sname, func(importPath, packageName string) string {
		if alias, ok := importAliases[importPath]; ok {
			return alias
		}
		alias := packageName
		for n := 2; usedAliases[alias]; n++ {
			alias = fmt.Sprintf("%s%d", packageName, n)
		}
		usedAliases[alias] = true
		importAliases[importPath] = alias
		imports = append(imports, fmt.Sprintf("%s %q", alias, importPath))
		return alias
	})
	var directCalls string
	var directCallsOnly string
	if len(entries) != 0 {
		directCalls = fmt.Sprintf("\n\treg.RegisterDirectCalls(%q, map[string]reg.DirectCallAdapter{%s})", pkg.Path, joinList(entries))
		directCallsOnly = joinList(entries)
	}
	directCallAdapters := strings.Join(adapters, "\n\n")
	r := strings.NewReplacer("$PKGNAME", pkg.Name,
		"$IMPORTS", strings.Join(imports, "\n"),
		"$PKGPATH", pkg.Path,
		"$HOSTPATH", hostPath,
		"$DEPS", joinList(pkg.Deps),
		"$NAMEDTYPES", joinList(pkg.NamedTypes),
		"$INTERFACES", joinList(pkg.Interfaces),
		"$ALIASTYPES", joinList(pkg.AliasTypes),
		"$VARS", joinList(pkg.Vars),
		"$FUNCS", joinList(pkg.Funcs),
		"$DIRECTCALLS", directCalls,
		"$D_CALLS_ONLY", directCallsOnly,
		"$DIRECTCALLADAPTERS", directCallAdapters,
		"$TYPEDCONSTS", joinList(pkg.TypedConsts),
		"$UNTYPEDCONSTS", joinList(pkg.UntypedConsts),
		"$TAGS", strings.Join(tagList, "\n"),
		"$SOURCE", pkg.Source,
		"$LINKS", strings.Join(pkg.Links, "\n"),
		"$ID", id,
		"$TYPESNAME", fname+"TypesData",
		"$TYPESFILE", fname+".types",
		"$EXT", ext,
		"$INIT", pkg.AliasInit)
	src := r.Replace(tmpl)
	data, err := format.Source([]byte(src))
	if err != nil {
		return nil, fmt.Errorf("format pkg %v error: %v", src, err)
	}
	return data, nil
}

var template_pkg = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

func init() {$INIT
	reg.RegisterPackage(&reg.Package {
		Name: "$PKGNAME",
		Path: "$PKGPATH",$HOSTPATH
		Deps: map[string]string{$DEPS},
		Interfaces: map[string]reflect.Type{$INTERFACES},
		NamedTypes: map[string]reflect.Type{$NAMEDTYPES},
		AliasTypes: map[string]reflect.Type{$ALIASTYPES},
		Vars: map[string]reflect.Value{$VARS},
		Funcs: map[string]reflect.Value{$FUNCS},
		TypedConsts: map[string]reg.TypedConst{$TYPEDCONSTS},
		UntypedConsts: map[string]reg.UntypedConst{$UNTYPEDCONSTS},$EXT
	})$DIRECTCALLS
}

$DIRECTCALLADAPTERS
`

var template_directcall = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

func init() {
	reg.RegisterDirectCalls("$PKGPATH", map[string]reg.DirectCallAdapter{$D_CALLS_ONLY})
}

$DIRECTCALLADAPTERS
`

var template_pkg_types = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

//go:embed $TYPESFILE
var $TYPESNAME []byte

func init() {$INIT
	reg.RegisterPackage(&reg.Package {
		Name: "$PKGNAME",
		Path: "$PKGPATH",$HOSTPATH
		Deps: map[string]string{$DEPS},
		Interfaces: map[string]reflect.Type{$INTERFACES},
		NamedTypes: map[string]reflect.Type{$NAMEDTYPES},
		AliasTypes: map[string]reflect.Type{$ALIASTYPES},
		Vars: map[string]reflect.Value{$VARS},
		Funcs: map[string]reflect.Value{$FUNCS},
		TypedConsts: map[string]reg.TypedConst{$TYPEDCONSTS},
		UntypedConsts: map[string]reg.UntypedConst{$UNTYPEDCONSTS},
		Import: typesdata.ImportFunc("$PKGPATH", $TYPESNAME),$EXT
	})$DIRECTCALLS
}

$DIRECTCALLADAPTERS
`

var template_empty_pkg = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

func init() {$INIT
	reg.RegisterPackage(&reg.Package {
		Name: "$PKGNAME",
		Path: "$PKGPATH",$HOSTPATH
		Deps: map[string]string{$DEPS},$EXT
	})$DIRECTCALLS
}

$DIRECTCALLADAPTERS
`

var template_link_pkg = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

func init() {$INIT
	reg.RegisterPackage(&reg.Package {
		Name: "$PKGNAME",
		Path: "$PKGPATH",$HOSTPATH
		Deps: map[string]string{$DEPS},
		Interfaces: map[string]reflect.Type{$INTERFACES},
		NamedTypes: map[string]reflect.Type{$NAMEDTYPES},
		AliasTypes: map[string]reflect.Type{$ALIASTYPES},
		Vars: map[string]reflect.Value{$VARS},
		Funcs: map[string]reflect.Value{$FUNCS},
		TypedConsts: map[string]reg.TypedConst{$TYPEDCONSTS},
		UntypedConsts: map[string]reg.UntypedConst{$UNTYPEDCONSTS},
		Source: source,$EXT
	})$DIRECTCALLS
}
$LINKS
var source = $SOURCE

$DIRECTCALLADAPTERS
`

var template_emtpy_link_pkg = `// export by github.com/goplus/ixgo/cmd/qexp

$TAGS

package $PKGNAME

import (
	$IMPORTS
)

func init() {$INIT
	reg.RegisterPackage(&reg.Package {
		Name: "$PKGNAME",
		Path: "$PKGPATH",$HOSTPATH
		Deps: map[string]string{$DEPS},
		Source: source,$EXT
	})$DIRECTCALLS
}
$LINKS
var source = $SOURCE

$DIRECTCALLADAPTERS
`

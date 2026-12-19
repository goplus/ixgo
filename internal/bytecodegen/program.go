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

// Package bytecodegen lowers SSA descriptions and assembles cache artifacts.
// The source compiler supplies frame layout, runtime types and host symbols.
// Linking and execution consume the resulting bytecode.Program independently.
package bytecodegen

import (
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
)

// Input contains compile-time metadata and relocation inputs. K identifies a
// function within this compilation and never appears in the artifact.
type Input[K comparable] struct {
	Main            string
	Mode            bc.Mode
	GC              bool
	FileSet         *token.FileSet
	Packages        []bc.Package
	Members         []Member
	Functions       []Function[K]
	Globals         map[string]any
	Methods         map[reflect.Type]map[string]K
	HostGlobals     map[GlobalKey]string
	HostGlobalTypes map[string]reflect.Type
	GlobalBindings  map[string]string
}

type Member struct {
	Package, Name string
	Kind          bc.MemberKind
	Type          types.Type
	Value         string
}

type Function[K comparable] struct {
	Key  K
	Name string
	Base int
}

// GlobalKey identifies storage during export. The cache records its symbol.
type GlobalKey struct {
	pointer uintptr
	typ     reflect.Type
}

func GlobalStorage(v reflect.Value) GlobalKey { return GlobalKey{v.Pointer(), v.Type()} }

// References are assigned before encoding. The adapter marks any host globals
// referenced by its encoded operands in UsedGlobals.
type References[K comparable] struct {
	Functions   map[K]uint32
	Globals     map[GlobalKey]string
	UsedGlobals map[string]bool
}

// Encoder adapts compiler-specific operand and frame metadata. Generate calls
// Function in ID order; the adapter may record symbols and runtime type names
// while encoding. All types share the same type table.
type Encoder[K comparable] struct {
	Types        *bc.TypeEncoder
	ReflectType  func(reflect.Type) bc.TypeID
	Function     func(K) (bc.Function, error)
	Externals    map[string]bc.External
	RuntimeNames map[bc.TypeID]bc.RuntimeName
	Err          func() error
}

// Generate assembles a program from source compilation metadata and relocation
// recipes. prepare receives the function IDs and storage symbol table.
func Generate[K comparable](in Input[K], prepare func(References[K]) Encoder[K]) (bc.Program, error) {
	p := bc.Program{Version: bc.Version, GoVersion: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Compiler: runtime.Compiler, Mode: in.Mode, Main: in.Main, GC: in.GC}
	functions := slices.Clone(in.Functions)
	sort.Slice(functions, func(a, b int) bool {
		if functions[a].Name == functions[b].Name {
			return functions[a].Base < functions[b].Base
		}
		return functions[a].Name < functions[b].Name
	})
	refs := References[K]{Functions: make(map[K]uint32, len(functions)), Globals: make(map[GlobalKey]string), UsedGlobals: make(map[string]bool)}
	for n, f := range functions {
		refs.Functions[f.Key] = uint32(n + 1)
	}

	globals := slices.Sorted(maps.Keys(in.Globals))
	// Host variables are relocated to the runner's registered storage.
	maps.Copy(refs.Globals, in.HostGlobals)
	for _, name := range globals {
		v := reflect.ValueOf(in.Globals[name])
		if v.Kind() != reflect.Ptr {
			return bc.Program{}, fmt.Errorf("ixgo bytecode: global %s has invalid storage", name)
		}
		key := GlobalStorage(v)
		if _, ok := refs.Globals[key]; !ok {
			refs.Globals[key] = name
		}
	}
	e := prepare(refs)
	for _, name := range globals {
		v := reflect.ValueOf(in.Globals[name])
		g := bc.Global{Name: name, Type: e.ReflectType(v.Type().Elem())}
		if binding, ok := in.GlobalBindings[name]; ok {
			g.External, g.Binding = true, binding
		}
		if canonical := refs.Globals[GlobalStorage(v)]; !g.External && v.Type().Elem().Size() != 0 && canonical != name {
			g.Alias = canonical
			refs.UsedGlobals[canonical] = true
		}
		p.Globals = append(p.Globals, g)
	}
	p.Packages = slices.Clone(in.Packages)
	for _, m := range in.Members {
		p.Members = append(p.Members, bc.Member{Package: m.Package, Name: m.Name, Kind: m.Kind, Type: e.Types.Add(m.Type), Value: m.Value})
	}
	sort.Slice(p.Members, func(a, b int) bool {
		if p.Members[a].Package == p.Members[b].Package {
			return p.Members[a].Name < p.Members[b].Name
		}
		return p.Members[a].Package < p.Members[b].Package
	})
	sort.Slice(p.Packages, func(a, b int) bool { return p.Packages[a].Path < p.Packages[b].Path })
	for _, f := range functions {
		desc, err := e.Function(f.Key)
		if err != nil {
			return bc.Program{}, err
		}
		p.Functions = append(p.Functions, desc)
	}
	for typ, methods := range in.Methods {
		for name, f := range methods {
			id := refs.Functions[f]
			if id == 0 {
				return bc.Program{}, fmt.Errorf("ixgo bytecode: missing method body %s.%s", typ, name)
			}
			p.Methods = append(p.Methods, bc.Method{Type: e.ReflectType(typ), Name: name, Function: id})
		}
	}
	sort.Slice(p.Methods, func(a, b int) bool {
		if p.Methods[a].Type == p.Methods[b].Type {
			return p.Methods[a].Name < p.Methods[b].Name
		}
		return p.Methods[a].Type < p.Methods[b].Type
	})
	var err error
	if p.FileSet, err = bc.EncodeFileSet(in.FileSet); err != nil {
		return bc.Program{}, err
	}
	for name := range refs.UsedGlobals {
		if t := in.HostGlobalTypes[name]; t != nil {
			if _, local := in.Globals[name]; !local {
				p.Globals = append(p.Globals, bc.Global{Name: name, Type: e.ReflectType(t), External: true, Host: true})
			}
		}
	}
	sort.Slice(p.Globals, func(a, b int) bool { return p.Globals[a].Name < p.Globals[b].Name })
	p.Externals = slices.SortedFunc(maps.Values(e.Externals), func(a, b bc.External) int { return strings.Compare(a.Symbol, b.Symbol) })
	for _, n := range e.RuntimeNames {
		p.RuntimeTypeNames = append(p.RuntimeTypeNames, n)
	}
	sort.Slice(p.RuntimeTypeNames, func(a, b int) bool { return p.RuntimeTypeNames[a].Type < p.RuntimeTypeNames[b].Type })
	if err := e.Err(); err != nil {
		return bc.Program{}, err
	}
	if err := e.Types.Err(); err != nil {
		return bc.Program{}, err
	}
	p.Types = e.Types.Table()
	return p, nil
}

// PackInstruction copies the logical and runtime operands into the artifact.
func PackInstruction(d Instruction, aux bc.Aux, result obj.Register, args []obj.Register, bound bool) bc.Instruction {
	return bc.Instruction{
		Source: d.Source, Op: d.Op, Result: d.Result,
		Args: slices.Clone(d.Args), ArgKinds: slices.Clone(d.ArgKinds), Aux: bc.PackAux(aux),
		RuntimeResult: result, RuntimeArgs: slices.Clone(args), RuntimeBound: bound,
	}
}

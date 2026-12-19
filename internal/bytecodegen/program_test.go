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

package bytecodegen

import (
	"go/token"
	"go/types"
	"reflect"
	"testing"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
)

func TestGenerateReferences(t *testing.T) {
	local, host, unused := new(int), new(int), new(int)
	typ := reflect.TypeFor[int]()
	in := Input[int]{
		Main: "main", FileSet: token.NewFileSet(),
		Packages:        []bc.Package{{Path: "other"}, {Path: "main"}},
		Functions:       []Function[int]{{Key: 3, Name: "b"}, {Key: 2, Name: "a", Base: 2}, {Key: 1, Name: "a", Base: 1}},
		Globals:         map[string]any{"alias": local, "first": local, "hostAlias": host},
		Methods:         map[reflect.Type]map[string]int{typ: {"M": 2}},
		HostGlobals:     map[GlobalKey]string{GlobalStorage(reflect.ValueOf(host)): "pkg.host", GlobalStorage(reflect.ValueOf(unused)): "pkg.unused"},
		HostGlobalTypes: map[string]reflect.Type{"pkg.host": typ, "pkg.unused": typ},
	}
	table := bc.NewTypeEncoder()
	p, err := Generate(in, func(refs References[int]) Encoder[int] {
		for key := 1; key <= 3; key++ {
			if got := refs.Functions[key]; got != uint32(key) {
				t.Fatalf("function %d: ID = %d", key, got)
			}
		}
		return Encoder[int]{Types: table, ReflectType: func(reflect.Type) bc.TypeID { return table.Add(types.Typ[types.Int]) },
			Function: func(key int) (bc.Function, error) {
				return bc.Function{Args: key}, nil
			}, Err: func() error { return nil },
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != bc.Version || p.Main != "main" || len(p.Packages) != 2 || p.Packages[0].Path != "main" || in.Packages[0].Path != "other" {
		t.Fatalf("program header or packages: %+v", p)
	}
	for idx, f := range p.Functions {
		if f.Args != idx+1 {
			t.Fatalf("function order: %+v", p.Functions)
		}
	}
	if len(p.Methods) != 1 || p.Methods[0].Function != 2 {
		t.Fatalf("method references: %+v", p.Methods)
	}
	if len(p.Globals) != 4 || p.Globals[0].Name != "alias" || p.Globals[1].Alias != "alias" || p.Globals[2].Alias != "pkg.host" || !p.Globals[3].Host || p.Globals[3].Name != "pkg.host" {
		t.Fatalf("global references: %+v", p.Globals)
	}
}

func TestPackInstructionOwnsOperands(t *testing.T) {
	args := []obj.Register{1}
	kinds := []obj.OperandKind{obj.OperandRegister}
	runtime := []obj.Register{2}
	p := PackInstruction(Instruction{Op: obj.OpReturn, Args: args, ArgKinds: kinds}, bc.Aux{}, -1, runtime, true)
	args[0], kinds[0], runtime[0] = 0, obj.OperandAbsent, 0
	if p.Args[0] != 1 || p.ArgKinds[0] != obj.OperandRegister || p.RuntimeArgs[0] != 2 {
		t.Fatalf("shared operands: %+v", p)
	}
}

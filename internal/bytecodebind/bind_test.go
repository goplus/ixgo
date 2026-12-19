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

package bytecodebind

import (
	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/obj"
	"strings"
	"testing"
)

func TestBindRejectsInvalidAlloc(t *testing.T) {
	p := bc.Program{Version: bc.Version, Main: "main", Packages: []bc.Package{{Name: "main", Path: "main"}}, Functions: []bc.Function{{
		Name: "main", Package: "main", Member: "main", ChildFrame: -1, Blocks: []int{0},
		Code: []bc.Instruction{{Op: obj.OpAlloc, Result: -1, RuntimeResult: -1, RuntimeBound: true, Aux: bc.PackAux(bc.Aux{Kind: bc.AuxCreation})}},
	}}}
	i, err := Bind(&p, Options{})
	if i != nil || err == nil || !strings.Contains(err.Error(), "invalid operands") {
		t.Fatalf("Bind = %v, %v", i, err)
	}
}

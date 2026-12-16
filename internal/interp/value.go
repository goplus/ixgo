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

package interp

import "github.com/goplus/ixgo/internal/obj"

// Kind identifies how a compiled operand is represented in a frame register.
type Kind int

const (
	KindInvalid Kind = iota
	KindConst
	KindGlobal
	KindFunction
)

func (k Kind) IsStatic() bool {
	return k == KindConst || k == KindGlobal || k == KindFunction
}

// PC identifies an instruction within a function.
type PC = obj.PC

// Register identifies a frame register.
type Register = obj.Register

// Value is a value stored in a frame register.
type Value = interface{}

// Tuple stores multiple SSA results in one frame register.
type Tuple []Value

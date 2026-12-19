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

package main

import (
	"bytes"
	"strings"
)

func unop(buf *bytes.Buffer) {

	makeUnary(buf, "bindUnOpSUB", "-", "Neg", kinds(ints, floats, comps))
	makeUnary(buf, "bindUnOpXOR", "^", "Xor", kinds(ints))

}

func makeUnary(buf *bytes.Buffer, fnname string, op string, neg string, kinds []string) {
	buf.WriteString(strings.Replace(unaryHead, "$NAME", fnname, 1))
	buf.WriteString(`if typ.PkgPath() == "" {
		switch typ.Kind() {
`)
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"int", kind,
			"-", op,
			"Neg", neg)
		r.WriteString(buf, unaryBasic)
	}
	buf.WriteString(`}
	} else {
	switch typ.Kind() {
`)
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"-", op,
			"Neg", neg)
		r.WriteString(buf, unaryNamed)
	}
	buf.WriteString(`}
	}
	panic("unreachable")
}`)
}

var unaryHead = `
func $NAME(ir, ix register, kx kind, vx value, typ reflect.Type) func(fr *frame) {
`

var unaryBasic = `case reflect.Int:
if kx == kindConst {
	v := -vx.(int)
	return func(fr *frame) { fr.Set(ir, v) }
} else {
	return func(fr *frame) {
		v := -fr.Get(ix).(int)
		fr.Set(ir, v)
	}
}
`

var unaryNamed = `case reflect.Int:
if kx == kindConst {
	v := xtype.NegInt(vx)
	return func(fr *frame) { fr.Set(ir, v) }
} else {
	return func(fr *frame) {
		v := xtype.NegInt(fr.Get(ix))
		fr.Set(ir, v)
	}
}
`

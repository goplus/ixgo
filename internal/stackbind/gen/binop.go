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

func binop(buf *bytes.Buffer) {

	makeFuncOp(buf, "bindBinOpADD", "+", kinds(ints, floats, comps, str))
	makeFuncOp(buf, "bindBinOpSUB", "-", kinds(ints, floats, comps))
	makeFuncOp(buf, "bindBinOpMUL", "*", kinds(ints, floats, comps))
	makeFuncOp(buf, "bindBinOpQUO", "/", kinds(ints, floats, comps))

	makeFuncOp(buf, "bindBinOpREM", "%", kinds(ints))
	makeFuncOp(buf, "bindBinOpAND", "&", kinds(ints))
	makeFuncOp(buf, "bindBinOpOR", "|", kinds(ints))
	makeFuncOp(buf, "bindBinOpXOR", "^", kinds(ints))
	makeFuncOp(buf, "bindBinOpANDNOT", "&^", kinds(ints))

	makeFuncCmp(buf, "bindBinOpLSS", "<", kinds(ints, floats, str))
	makeFuncCmp(buf, "bindBinOpLEQ", "<=", kinds(ints, floats, str))
	makeFuncCmp(buf, "bindBinOpGTR", ">", kinds(ints, floats, str))
	makeFuncCmp(buf, "bindBinOpGEQ", ">=", kinds(ints, floats, str))

}

func makeFuncOp(buf *bytes.Buffer, fnname string, op string, kinds []string) {
	buf.WriteString(strings.Replace(func_head_op, "$NAME", fnname, 1))
	buf.WriteString(`if typ.PkgPath() == "" {
		switch typ.Kind() {
`)
	var div_case1 string
	var div_case2 string
	if op == "/" {
		div_case1 = get_func_case1_div()
		div_case2 = get_func_case2_div()
	}
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"int", kind,
			"+", op)
		if op == "/" && strings.Contains(kind, "int") {
			r.WriteString(buf, div_case1)
		} else {
			r.WriteString(buf, func_case1)
		}
	}
	buf.WriteString(`}
	} else {
	t := xtype.TypeOfType(typ)
	switch typ.Kind() {
`)
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"int", kind,
			"+", op)
		if op == "/" && strings.Contains(kind, "int") {
			r.WriteString(buf, div_case2)
		} else {
			r.WriteString(buf, func_case2)
		}
	}
	buf.WriteString(`}
	}
	panic("unreachable")
}`)
}

func makeFuncCmp(buf *bytes.Buffer, fnname string, op string, kinds []string) {
	buf.WriteString(strings.Replace(func_head_cmp, "$NAME", fnname, 1))
	buf.WriteString(`if typ.PkgPath() == "" {
		switch typ.Kind() {
`)
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"int", kind,
			"+", op)
		r.WriteString(buf, func_case1)
	}
	buf.WriteString(`}
	} else {
	switch typ.Kind() {
`)
	for _, kind := range kinds {
		r := strings.NewReplacer(
			"Int", strings.Title(kind),
			"int", kind,
			"<", op)
		r.WriteString(buf, func_case2_cmp)
	}
	buf.WriteString(`}
	}
	panic("unreachable")
}`)
}

var func_head_op = `
func $NAME(ir, ix, iy register, kx, ky kind, vx, vy value, typ reflect.Type) func(fr *frame) {
`

var func_head_cmp = `
func $NAME(ir, ix, iy register, kx, ky kind, vx, vy value, typ reflect.Type) func(fr *frame) {
`

func get_func_case1_div() string {
	return strings.Replace(func_case1,
		"v := vx.(int)+vy.(int)",
		`x := vx.(int)
	y := vy.(int)
	if y == 0 {
		return func(fr *frame) { fr.Set(ir, x/y) }
	}
	v := x/y`, 1)
}

var func_case1 = `case reflect.Int:
if kx == kindConst && ky == kindConst {
	v := vx.(int)+vy.(int)
	return func(fr *frame) { fr.Set(ir, v) }
} else if kx == kindConst {
	x := vx.(int)
	return func(fr *frame) { fr.Set(ir, x+fr.Get(iy).(int)) }
} else if ky == kindConst {
	y := vy.(int)
	return func(fr *frame) { fr.Set(ir, fr.Get(ix).(int)+y) }
} else {
	return func(fr *frame) { fr.Set(ir, fr.Get(ix).(int)+fr.Get(iy).(int)) }
}
`

func get_func_case2_div() string {
	return strings.Replace(func_case2,
		"v := xtype.Make(t,xtype.Int(vx)+xtype.Int(vy))",
		`x := xtype.Int(vx)
		y := xtype.Int(vy)
		if y == 0 {
		return func(fr *frame) { fr.Set(ir, xtype.Make(t,x/y)) }
	}
	v := xtype.Make(t,x/y)`, 1)
}

var func_case2 = `case reflect.Int:
if kx == kindConst && ky == kindConst {
	v := xtype.Make(t,xtype.Int(vx)+xtype.Int(vy))
	return func(fr *frame) { fr.Set(ir, v) }
} else if kx == kindConst {
	x := xtype.Int(vx)
	return func(fr *frame) { fr.Set(ir, xtype.Make(t,x+xtype.Int(fr.Get(iy)))) }
} else if ky == kindConst {
	y := xtype.Int(vy)
	return func(fr *frame) { fr.Set(ir, xtype.Make(t,xtype.Int(fr.Get(ix))+y)) }
} else {
	return func(fr *frame) { fr.Set(ir, xtype.Make(t,xtype.Int(fr.Get(ix))+xtype.Int(fr.Get(iy)))) }
}
`

var func_case2_cmp = `case reflect.Int:
if kx == kindConst && ky == kindConst {
	v := xtype.Int(vx)<xtype.Int(vy)
	return func(fr *frame) { fr.Set(ir, v) }
} else if kx == kindConst {
	x := xtype.Int(vx)
	return func(fr *frame) { fr.Set(ir, x<xtype.Int(fr.Get(iy))) }
} else if ky == kindConst {
	y := xtype.Int(vy)
	return func(fr *frame) { fr.Set(ir, xtype.Int(fr.Get(ix))<y) }
} else {
	return func(fr *frame) { fr.Set(ir, xtype.Int(fr.Get(ix))<xtype.Int(fr.Get(iy))) }
}
`

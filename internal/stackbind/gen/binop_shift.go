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
	"fmt"
	"strings"
)

type shiftKind struct {
	typ  string
	kind string
}

func binopShift(buf *bytes.Buffer) {
	var kinds []shiftKind
	for _, v := range ints {
		kinds = append(kinds, shiftKind{v, strings.Title(v)})
	}

	var lbuf bytes.Buffer
	makeFuncSHL(&lbuf, kinds)
	buf.Write(lbuf.Bytes())
	r := strings.NewReplacer("bindBinOpSHL", "bindBinOpSHR", "<<", ">>")
	r.WriteString(buf, lbuf.String())

}

func makeFuncSHL(buf *bytes.Buffer, kinds []shiftKind) {
	buf.WriteString(shiftHead)
	// check x const && y const
	buf.WriteString(`if kx == kindConst && ky == kindConst {
	t := xtype.TypeOfType(xtyp)
	switch xkind {
`)
	for _, kx := range kinds {
		buf.WriteString(fmt.Sprintf(`	case reflect.%v:
		x := xtype.%v(vx)
		switch ykind {
`, kx.kind, kx.kind))
		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
			v := xtype.Make(t, x << xtype.%v(vy))
			return func(fr *frame) { fr.Set(ir,v) }
`, ky.kind, ky.kind))
		}
		// end switch ykind
		buf.WriteString("}\n")
	}

	// end switch xkind
	buf.WriteString("}\n")
	// end x const && y const
	buf.WriteString("}\n")

	buf.WriteString(`if xtyp.PkgPath() == "" {
	switch xkind {
`)
	for _, kx := range kinds {
		buf.WriteString(fmt.Sprintf(`	case reflect.%v:
`, kx.kind))
		// if x const
		buf.WriteString(fmt.Sprintf(`	if kx == kindConst {
		x := vx.(%v)
`, kx.typ))
		buf.WriteString("\t\t\tswitch ykind {\n")
		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
			return func(fr *frame) { fr.Set(ir,x<<xtype.%v(fr.Get(iy))) }
`, ky.kind, ky.kind))
		}

		buf.WriteString("\t\t\t}\n")

		// else if y const
		buf.WriteString("\t\t} else if ky == kindConst {\n")
		buf.WriteString("\t\t\tswitch ykind {\n")
		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
			y := xtype.%v(vy)
			return func(fr *frame) { fr.Set(ir,fr.Get(ix).(%v)<<y) }
`, ky.kind, ky.kind, kx.typ))
		}
		buf.WriteString("\t\t\t}\n")

		// else x no const and y no const
		buf.WriteString("\t} else {\n")
		buf.WriteString("switch ykind {\n")

		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
			return func(fr *frame) { fr.Set(ir,fr.Get(ix).(%v)<<xtype.%v(fr.Get(iy))) }
`, ky.kind, kx.typ, ky.kind))
		}
		buf.WriteString("}\n") // end swith ykind
		buf.WriteString("}\n")
	}
	buf.WriteString("\t\t};") // end xkind

	buf.WriteString("} else {") //end xtypIsBasic

	// begin not xtype
	buf.WriteString(`
		t := xtype.TypeOfType(xtyp)
		switch xkind {
	`)
	for _, kx := range kinds {
		buf.WriteString(fmt.Sprintf(`	case reflect.%v:
`, kx.kind))
		// if x const
		buf.WriteString(fmt.Sprintf(`	if kx == kindConst {
			x := xtype.%v(vx)
	`, kx.kind))
		buf.WriteString("\t\t\tswitch ykind {\n")
		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
				return func(fr *frame) { fr.Set(ir,xtype.Make(t,x<<xtype.%v(fr.Get(iy)))) }
`, ky.kind, ky.kind))
		}

		buf.WriteString("\t\t\t}\n")

		// else if y const
		buf.WriteString("\t\t} else if ky == kindConst {\n")
		buf.WriteString("\t\t\tswitch ykind {\n")
		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
				y := xtype.%v(vy)
				return func(fr *frame) { fr.Set(ir,xtype.Make(t,xtype.%v(fr.Get(ix))<<y)) }
`, ky.kind, ky.kind, kx.kind))
		}
		buf.WriteString("\t\t\t}\n")

		// else x no const and y no const
		buf.WriteString("\t} else {\n")
		buf.WriteString("switch ykind {\n")

		for _, ky := range kinds {
			buf.WriteString(fmt.Sprintf(`case reflect.%v:
				return func(fr *frame) { fr.Set(ir,xtype.Make(t,xtype.%v(fr.Get(ix))<<xtype.%v(fr.Get(iy)))) }
`, ky.kind, kx.kind, ky.kind))
		}
		buf.WriteString("}\n") // end swith ykind
		buf.WriteString("}\n")
	}
	buf.WriteString("\t\t};") // end xkind

	buf.WriteString("};") // end not xtype

	buf.WriteString("\tpanic(\"unreachable\")\n}\n")
}

var shiftHead = `
func bindBinOpSHL(ir, ix, iy register, kx, ky kind, vx, vy value, xtyp, ytyp reflect.Type) func(fr *frame) {
	xkind := xtyp.Kind()
	ykind := ytyp.Kind()
`

//go:build ixgo_legacy_stack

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
	"reflect"

	"github.com/visualfc/xtype"
)

func bindUnOpNOT(ir, ix register, kx kind, vx value, typ reflect.Type) func(fr *frame) {
	if typ.PkgPath() == "" {
		if kx == kindConst {
			v := !vx.(bool)
			return func(fr *frame) {
				fr.setReg(ir, v)
			}
		}
		return func(fr *frame) {
			v := !fr.reg(ix).(bool)
			fr.setReg(ir, v)
		}
	} else {
		if kx == kindConst {
			v := xtype.Not(vx)
			return func(fr *frame) {
				fr.setReg(ir, v)
			}
		}
		return func(fr *frame) {
			v := xtype.Not(fr.reg(ix))
			fr.setReg(ir, v)
		}
	}
}

func bindUnOpMUL(ir, ix register, kx kind, vx value, source funcInstr) func(fr *frame) {
	if kx == kindGlobal {
		v := reflect.ValueOf(vx)
		return func(fr *frame) {
			elem := v.Elem()
			if !elem.IsValid() {
				panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
			}
			fr.setReg(ir, elem.Interface())
		}
	}
	return func(fr *frame) {
		elem := reflect.ValueOf(fr.reg(ix)).Elem()
		if !elem.IsValid() {
			panic(fr.runtimeError(source, "invalid memory address or nil pointer dereference"))
		}
		fr.setReg(ir, elem.Interface())
	}
}

func bindUnOpARROW(ir, ix register, kx kind, vx value, typ reflect.Type, commaOK bool) func(fr *frame) {
	if kx == kindGlobal {
		x := reflect.ValueOf(vx)
		if commaOK {
			return func(fr *frame) {
				if fr.pfn.Interp.gcEnabled {
					fr.gcFrames()
				}
				v, ok := x.Recv()
				if !ok {
					v = reflect.New(typ).Elem()
				}
				fr.setReg(ir, tuple{v.Interface(), ok})
			}
		}
		return func(fr *frame) {
			if fr.pfn.Interp.gcEnabled {
				fr.gcFrames()
			}
			v, ok := x.Recv()
			if !ok {
				v = reflect.New(typ).Elem()
			}
			fr.setReg(ir, v.Interface())
		}
	}
	if commaOK {
		return func(fr *frame) {
			x := reflect.ValueOf(fr.reg(ix))
			if fr.pfn.Interp.gcEnabled {
				fr.gcFrames()
			}
			v, ok := x.Recv()
			if !ok {
				v = reflect.New(typ).Elem()
			}
			fr.setReg(ir, tuple{v.Interface(), ok})
		}
	}
	return func(fr *frame) {
		x := reflect.ValueOf(fr.reg(ix))
		if fr.pfn.Interp.gcEnabled {
			fr.gcFrames()
		}
		v, ok := x.Recv()
		if !ok {
			v = reflect.New(typ).Elem()
		}
		fr.setReg(ir, v.Interface())
	}
}

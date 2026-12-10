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
	"golang.org/x/tools/go/ssa"
)

func makeUnOpSUB(pfn *compileFunction, instr *ssa.UnOp) func(fr *frame) {
	ir := pfn.regIndex(instr)
	ix, kx, vx := pfn.regIndex3(instr.X)
	typ := pfn.fn.Interp.preToType(instr.Type())
	if typ.PkgPath() == "" {
		switch typ.Kind() {
		case reflect.Int:
			if kx == kindConst {
				v := -vx.(int)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(int)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int8:
			if kx == kindConst {
				v := -vx.(int8)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(int8)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int16:
			if kx == kindConst {
				v := -vx.(int16)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(int16)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int32:
			if kx == kindConst {
				v := -vx.(int32)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(int32)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int64:
			if kx == kindConst {
				v := -vx.(int64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(int64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint:
			if kx == kindConst {
				v := -vx.(uint)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uint)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint8:
			if kx == kindConst {
				v := -vx.(uint8)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uint8)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint16:
			if kx == kindConst {
				v := -vx.(uint16)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uint16)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint32:
			if kx == kindConst {
				v := -vx.(uint32)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uint32)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint64:
			if kx == kindConst {
				v := -vx.(uint64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uint64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uintptr:
			if kx == kindConst {
				v := -vx.(uintptr)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(uintptr)
					fr.setReg(ir, v)
				}
			}
		case reflect.Float32:
			if kx == kindConst {
				v := -vx.(float32)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(float32)
					fr.setReg(ir, v)
				}
			}
		case reflect.Float64:
			if kx == kindConst {
				v := -vx.(float64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(float64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Complex64:
			if kx == kindConst {
				v := -vx.(complex64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(complex64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Complex128:
			if kx == kindConst {
				v := -vx.(complex128)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := -fr.reg(ix).(complex128)
					fr.setReg(ir, v)
				}
			}
		}
	} else {
		switch typ.Kind() {
		case reflect.Int:
			if kx == kindConst {
				v := xtype.NegInt(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegInt(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int8:
			if kx == kindConst {
				v := xtype.NegInt8(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegInt8(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int16:
			if kx == kindConst {
				v := xtype.NegInt16(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegInt16(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int32:
			if kx == kindConst {
				v := xtype.NegInt32(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegInt32(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int64:
			if kx == kindConst {
				v := xtype.NegInt64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegInt64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint:
			if kx == kindConst {
				v := xtype.NegUint(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUint(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint8:
			if kx == kindConst {
				v := xtype.NegUint8(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUint8(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint16:
			if kx == kindConst {
				v := xtype.NegUint16(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUint16(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint32:
			if kx == kindConst {
				v := xtype.NegUint32(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUint32(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint64:
			if kx == kindConst {
				v := xtype.NegUint64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUint64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uintptr:
			if kx == kindConst {
				v := xtype.NegUintptr(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegUintptr(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Float32:
			if kx == kindConst {
				v := xtype.NegFloat32(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegFloat32(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Float64:
			if kx == kindConst {
				v := xtype.NegFloat64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegFloat64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Complex64:
			if kx == kindConst {
				v := xtype.NegComplex64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegComplex64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Complex128:
			if kx == kindConst {
				v := xtype.NegComplex128(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.NegComplex128(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		}
	}
	panic("unreachable")
}
func makeUnOpXOR(pfn *compileFunction, instr *ssa.UnOp) func(fr *frame) {
	ir := pfn.regIndex(instr)
	ix, kx, vx := pfn.regIndex3(instr.X)
	typ := pfn.fn.Interp.preToType(instr.Type())
	if typ.PkgPath() == "" {
		switch typ.Kind() {
		case reflect.Int:
			if kx == kindConst {
				v := ^vx.(int)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(int)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int8:
			if kx == kindConst {
				v := ^vx.(int8)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(int8)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int16:
			if kx == kindConst {
				v := ^vx.(int16)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(int16)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int32:
			if kx == kindConst {
				v := ^vx.(int32)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(int32)
					fr.setReg(ir, v)
				}
			}
		case reflect.Int64:
			if kx == kindConst {
				v := ^vx.(int64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(int64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint:
			if kx == kindConst {
				v := ^vx.(uint)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uint)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint8:
			if kx == kindConst {
				v := ^vx.(uint8)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uint8)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint16:
			if kx == kindConst {
				v := ^vx.(uint16)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uint16)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint32:
			if kx == kindConst {
				v := ^vx.(uint32)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uint32)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint64:
			if kx == kindConst {
				v := ^vx.(uint64)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uint64)
					fr.setReg(ir, v)
				}
			}
		case reflect.Uintptr:
			if kx == kindConst {
				v := ^vx.(uintptr)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := ^fr.reg(ix).(uintptr)
					fr.setReg(ir, v)
				}
			}
		}
	} else {
		switch typ.Kind() {
		case reflect.Int:
			if kx == kindConst {
				v := xtype.XorInt(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorInt(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int8:
			if kx == kindConst {
				v := xtype.XorInt8(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorInt8(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int16:
			if kx == kindConst {
				v := xtype.XorInt16(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorInt16(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int32:
			if kx == kindConst {
				v := xtype.XorInt32(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorInt32(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Int64:
			if kx == kindConst {
				v := xtype.XorInt64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorInt64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint:
			if kx == kindConst {
				v := xtype.XorUint(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUint(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint8:
			if kx == kindConst {
				v := xtype.XorUint8(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUint8(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint16:
			if kx == kindConst {
				v := xtype.XorUint16(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUint16(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint32:
			if kx == kindConst {
				v := xtype.XorUint32(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUint32(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uint64:
			if kx == kindConst {
				v := xtype.XorUint64(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUint64(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		case reflect.Uintptr:
			if kx == kindConst {
				v := xtype.XorUintptr(vx)
				return func(fr *frame) { fr.setReg(ir, v) }
			} else {
				return func(fr *frame) {
					v := xtype.XorUintptr(fr.reg(ix))
					fr.setReg(ir, v)
				}
			}
		}
	}
	panic("unreachable")
}

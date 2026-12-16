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

package stackbind

import (
	"reflect"

	"github.com/visualfc/xtype"
)

func bindUnOpNOT(ir, ix register, kx kind, vx value, typ reflect.Type) func(fr *frame) {
	if typ.PkgPath() == "" {
		if kx == kindConst {
			v := !vx.(bool)
			return func(fr *frame) {
				fr.Set(ir, v)
			}
		}
		return func(fr *frame) {
			v := !fr.Get(ix).(bool)
			fr.Set(ir, v)
		}
	} else {
		if kx == kindConst {
			v := xtype.Not(vx)
			return func(fr *frame) {
				fr.Set(ir, v)
			}
		}
		return func(fr *frame) {
			v := xtype.Not(fr.Get(ix))
			fr.Set(ir, v)
		}
	}
}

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

package interp

import (
	"bytes"
	"io"
	"os"

	"github.com/goplus/ixgo/internal/printany"
)

// PrintBuiltin writes a builtin print or println using captured arguments or frame registers.
// A nil register list denotes captured arguments.
func PrintBuiltin(out io.Writer, enableAny, newline bool, interfaceArgs []bool, args []Value, regs []Register) {
	n := len(args)
	if regs != nil {
		n = len(regs)
	}
	var buf bytes.Buffer
	for j := 0; j < n; j++ {
		var arg Value
		if regs != nil {
			arg = args[regs[j]]
		} else {
			arg = args[j]
		}
		if newline && j > 0 {
			buf.WriteByte(' ')
		}
		if j < len(interfaceArgs) && interfaceArgs[j] {
			printany.WriteInterface(&buf, arg)
		} else {
			printany.WriteValue(&buf, arg, enableAny)
		}
	}
	if newline {
		buf.WriteByte('\n')
	}
	if out == nil {
		out = os.Stdout
	}
	_, _ = out.Write(buf.Bytes())
}

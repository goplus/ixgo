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
	"flag"
	"os"
	"sync"
)

var (
	commandMu sync.Mutex
	testInit  bool // Only the first test package receives testing flags.
)

type commandState struct {
	args  []string
	flags *flag.FlagSet
}

func installCommandState(input string, args []string, testPackage bool) commandState {
	commandMu.Lock()
	old := commandState{args: os.Args, flags: flag.CommandLine}
	if testPackage {
		if testInit {
			args = nil
		}
		testInit = true
	}
	os.Args = append([]string{input}, args...)
	if !flag.Parsed() {
		flag.CommandLine = flag.NewFlagSet(input, flag.ExitOnError)
	}
	commandMu.Unlock()
	return old
}

func (old commandState) restore() {
	commandMu.Lock()
	os.Args = old.args
	flag.CommandLine = old.flags
	commandMu.Unlock()
}

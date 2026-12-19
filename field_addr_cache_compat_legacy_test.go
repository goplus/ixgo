//go:build ixgo_legacy_stack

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

package ixgo_test

import (
	"testing"

	"github.com/goplus/ixgo"
)

func TestFieldAddrCacheReleasesReceiver(t *testing.T) {
	if ixgo.IsLLGo {
		t.Skip("skip llgo")
	}
	const source = `package main

import "runtime"

type record struct { value [8]int64 }

var finalized = make(chan struct{}, 1)
var sink *[8]int64

func main() {
	receiver := new(record)
	runtime.SetFinalizer(receiver, func(*record) { finalized <- struct{}{} })
	sink = &receiver.value
	sink = nil
	for i := 0; i < 5; i++ { runtime.GC() }
	select {
	case <-finalized:
	default:
		panic("cached receiver kept object alive")
	}
}
`
	mode := ixgo.ExperimentalSupportGC | ixgo.EnableCachedReg
	if _, err := ixgo.NewContext(mode).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

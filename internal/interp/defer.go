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

import (
	"errors"
	"reflect"
	"sync/atomic"
	"unsafe"
)

var ErrGoexitDeadlock = errors.New("fatal error: no goroutines (main called runtime.Goexit) - deadlock!")

type goexitSignal struct{}
type exitPanic int

// Defer records values evaluated when a call is deferred.
type Defer struct {
	Fn    Value
	Tail  *Defer
	Args  []Value
	Roots []Value // pointers behind converted uintptr arguments
}

// Panic carries the current panic and the chain of replaced panics.
type Panic struct {
	Value     Value
	Parent    *Panic
	PCS       []uintptr
	recovered bool
}

func (p *Panic) active() bool { return p != nil && !p.recovered }

func deferHead(p **Defer) *atomic.Pointer[Defer] {
	// Lowered defer-stack tokens address the same pointer register.
	return (*atomic.Pointer[Defer])(unsafe.Pointer(p))
}

func pushDefer(head **Defer, d *Defer) {
	p := deferHead(head)
	for {
		d.Tail = p.Load()
		if p.CompareAndSwap(d.Tail, d) {
			return
		}
	}
}

// RunDefers executes the detached defer list in LIFO order.
func RunDefers(fr *Frame) {
	d := deferHead(&fr.Defers).Swap(nil)
	if d == nil {
		return
	}
	defer fr.Function.Interp.enterDefer(fr)()
	fr.runDeferList(d)
}

// DeferredBuiltin is executable code with arguments captured by a binder.
type DeferredBuiltin func(*Frame, []Value)

// BindFuncEntry prepares a prologue that schedules leave after user defers.
func BindFuncEntry(enter, leave Instruction) Instruction {
	if leave == nil {
		return enter
	}
	deferred := DeferredBuiltin(func(fr *Frame, _ []Value) { leave(fr) })
	return func(fr *Frame) {
		fr.PushDefer(&Defer{Fn: deferred})
		if enter != nil {
			enter(fr)
		}
	}
}

func PushOuterDefer(owner Value, d *Defer) {
	head, ok := owner.(**Defer)
	if !ok {
		if v := reflect.ValueOf(owner); v.Kind() == reflect.UnsafePointer {
			head = (**Defer)(v.UnsafePointer())
		}
	}
	if head == nil {
		panic("range-over-func defer: missing deferstack token")
	}
	pushDefer(head, d)
}

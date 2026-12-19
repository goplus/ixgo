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
	"context"
	"errors"
	"reflect"
)

type programRun struct {
	done Cancellation
}

// Cancellation is the context's done channel shared by a program's frames.
type Cancellation <-chan struct{}

func (done Cancellation) Canceled() bool {
	if done != nil {
		select {
		case <-done:
			return true
		default:
		}
	}
	return false
}

// RunProgram initializes and runs main in the calling goroutine. Setup installs
// host command state and returns its restoration callback.
func (i *Interp) RunProgram(ctx context.Context, setup func() func()) (int, error) {
	run := new(programRun)
	if ctx != nil {
		run.done = ctx.Done()
	}
	if !i.programRun.CompareAndSwap(nil, run) {
		return 2, errors.New("ixgo: interpreter is already running")
	}
	defer i.programRun.Store(nil)
	if run.done.Canceled() {
		return 2, ctx.Err()
	}
	defer setup()()
	defer i.EnterMain()()

	err := i.RunInit()
	if run.done.Canceled() {
		return 2, ctx.Err()
	}
	if err != nil {
		return 2, err
	}
	code, err := i.RunMain()
	if run.done.Canceled() {
		return 2, ctx.Err()
	}
	return code, err
}

func (i *Interp) frameCancellation(caller *Frame) Cancellation {
	if caller == nil {
		return nil
	}
	if caller.Function != nil {
		return caller.cancel
	}
	if run := i.programRun.Load(); run != nil {
		return run.done
	}
	return nil
}

func (fr *Frame) Cancellation() Cancellation { return fr.cancel }

// ChanRecv returns an invalid value only when cancellation interrupts the receive.
func (fr *Frame) ChanRecv(ch reflect.Value) (reflect.Value, bool) {
	if fr.cancel == nil {
		return ch.Recv()
	}
	cases := [2]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: ch}, fr.cancelCase()}
	chosen, value, ok := reflect.Select(cases[:])
	if chosen == 1 {
		return reflect.Value{}, false
	}
	return value, ok
}

func (fr *Frame) ChanSend(ch, value reflect.Value) {
	if fr.cancel == nil {
		ch.Send(value)
		return
	}
	cases := [2]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: ch, Send: value}, fr.cancelCase()}
	reflect.Select(cases[:])
}

// ChanSelect returns a negative index when cancellation interrupts a blocking select.
func (fr *Frame) ChanSelect(cases []reflect.SelectCase, blocking bool) (int, reflect.Value, bool) {
	if fr.cancel == nil || !blocking {
		return reflect.Select(cases)
	}
	chosen, value, ok := reflect.Select(append(cases, fr.cancelCase()))
	if chosen == len(cases) {
		return -1, reflect.Value{}, false
	}
	return chosen, value, ok
}

func (fr *Frame) cancelCase() reflect.SelectCase {
	return reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(fr.cancel)}
}

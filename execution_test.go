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

package ixgo

import (
	"github.com/visualfc/gid"

	"fmt"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newExecutionRecorder(t *testing.T) *executionRecorder {
	t.Helper()
	recorder := &executionRecorder{
		active: make(map[uint64]token.Position),
		last:   make(map[uint64]uint64),
	}
	t.Cleanup(func() { recorder.check(t) })
	return recorder
}

func newExecutionTest(t *testing.T, mode Mode) (*Context, *ExecutionTracker, *executionRecorder) {
	t.Helper()
	ctx, recorder := NewContext(mode), newExecutionRecorder(t)
	tracker := NewExecutionTracker(recorder.record)
	ctx.SetExecutionTracker(tracker)
	return ctx, tracker, recorder
}

func loadExecution(t *testing.T, ctx *Context, source string) *Interp {
	t.Helper()
	interp, err := ctx.LoadInterp("execution.go", source)
	if err != nil {
		t.Fatal(err)
	}
	return interp
}

func runExecution(t *testing.T, interp *Interp, name string, want Value, args ...Value) {
	t.Helper()
	got, err := interp.RunFunc(name, args...)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = (%v, %v), want (%v, nil)", name, got, err, want)
	}
}

const executionTestSource = `package main
func Root(n int) int { return n + 1 }
`

type executionRecorder struct {
	mu            sync.Mutex
	events        []ExecutionPosition
	active        map[uint64]token.Position
	last          map[uint64]uint64
	errors        []string
	allowRepeated bool
}

func (r *executionRecorder) record(event ExecutionPosition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Keep the watermark after clear so late events cannot restore a position.
	if event.Sequence <= r.last[event.GoroutineID] {
		return
	}
	r.last[event.GoroutineID] = event.Sequence
	if event.GoroutineID == 0 {
		r.errors = append(r.errors, "event has no goroutine ID")
	}
	previous, exists := r.active[event.GoroutineID]
	if event.Clear {
		// A clear may overtake the goroutine's first position callback.
		delete(r.active, event.GoroutineID)
	} else {
		if !event.Position.IsValid() {
			r.errors = append(r.errors, "position event is invalid")
		}
		if !r.allowRepeated && exists && previous.Filename == event.Position.Filename && previous.Line == event.Position.Line {
			r.errors = append(r.errors, "consecutive notifications for the same source line")
		}
		r.active[event.GoroutineID] = event.Position
	}
	r.events = append(r.events, event)
}

func (r *executionRecorder) snapshot() ([]ExecutionPosition, map[uint64]token.Position) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events), maps.Clone(r.active)
}

func (r *executionRecorder) check(t *testing.T) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, err := range r.errors {
		t.Error(err)
	}
	if len(r.active) != 0 {
		t.Errorf("positions remain after execution: %v", r.active)
	}
}

func (r *executionRecorder) checkLines(t *testing.T, filename string, want []int) {
	t.Helper()
	events, _ := r.snapshot()
	var lines []int
	for _, event := range events {
		line := event.Position.Line
		if event.Clear {
			line = 0
		} else if filepath.Base(event.Position.Filename) != filename {
			t.Errorf("source filename = %q, want %s", event.Position.Filename, filename)
		}
		lines = append(lines, line)
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("source lines = %v, want %v", lines, want)
	}
}

func recvExecution[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for interpreted execution")
		var zero T
		return zero
	}
}

func executionGate(t *testing.T) (<-chan struct{}, func()) {
	t.Helper()
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	return release, unblock
}

func TestNewExecutionTrackerRejectsMultipleOptions(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for multiple options")
		}
	}()
	NewExecutionTracker(nil, ExecutionOptions{}, ExecutionOptions{})
}

func TestExecutionTrackerRecursiveLineAndFrameReuse(t *testing.T) {
	const source = `package main
func Recurse(n int) int { if n == 0 { return n }; return Recurse(n-1) }
`
	for _, mode := range []Mode{0, EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx, _, recorder := newExecutionTest(t, mode)
			ctx.SetLeastCallForEnablePool(0)
			interp := loadExecution(t, ctx, source)
			for run := 0; run < 8; run++ {
				runExecution(t, interp, "Recurse", 0, 10)
				events, active := recorder.snapshot()
				if len(active) != 0 || len(events) != 2*(run+1) {
					t.Fatalf("run %d: events = %v, active = %v; want one position and one clear per run", run, events, active)
				}
				first, last := events[len(events)-2], events[len(events)-1]
				if first.Clear || first.Position.Line != 2 || !last.Clear || first.GoroutineID != last.GoroutineID {
					t.Fatalf("run %d: unexpected events %v", run, events[len(events)-2:])
				}
			}
		})
	}
}

func TestExecutionTrackerRestoresAcrossHostCallback(t *testing.T) {
	const source = `package main
func Invoke(callback func())
func callback() { n := 1; _ = n }
func Root() { Invoke(callback) }
`
	ctx, _, recorder := newExecutionTest(t, 0)
	var callbackRan bool
	ctx.RegisterExternal("main.Invoke", func(callback func()) {
		id := gid.Get()
		_, before := recorder.snapshot()
		caller, ok := before[id]
		if !ok {
			t.Error("caller has no position before the host callback")
		}
		callback()
		callbackRan = true
		_, after := recorder.snapshot()
		if restored, ok := after[id]; !ok || restored.Filename != caller.Filename || restored.Line != caller.Line {
			t.Errorf("position after callback = %v, want caller %v", after, caller)
		}
	})
	interp := loadExecution(t, ctx, source)
	if _, err := interp.RunFunc("Root"); err != nil {
		t.Fatal(err)
	}
	if !callbackRan {
		t.Fatal("host did not invoke the interpreted callback")
	}
	recorder.checkLines(t, "execution.go", []int{4, 3, 4, 0})
}

func TestExecutionTrackerReentrantNotification(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		t.Run(fmt.Sprintf("repeated=%t", repeated), func(t *testing.T) {
			ctx, recorder := NewContext(0), newExecutionRecorder(t)
			recorder.allowRepeated = repeated
			var interp *Interp
			var delayed ExecutionPosition
			ctx.SetExecutionTracker(NewExecutionTracker(func(event ExecutionPosition) {
				if delayed.Sequence == 0 && !event.Clear {
					delayed = event
					runExecution(t, interp, "Nested", 42, 40)
					before, active := recorder.snapshot()
					if len(before) == 0 || active[event.GoroutineID] != event.Position {
						t.Fatalf("reentrant call did not restore %v: events=%v active=%v", event.Position, before, active)
					}
					if restored := before[len(before)-1]; restored.Clear || restored.Sequence <= event.Sequence {
						t.Fatalf("restoration did not advance the sequence: delayed=%v restored=%v", event, restored)
					}
					// The nested call restores the caller before its old notification arrives.
					recorder.record(event)
					if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
						t.Fatalf("late notification passed the sequence watermark: before=%v after=%v", before, after)
					}
					return
				}
				recorder.record(event)
			}, ExecutionOptions{ReportRepeated: repeated}))
			interp = loadExecution(t, ctx, `package main
func Root(n int) int { return n + 1 }
func Nested(n int) int { return n + 2 }
`)
			runExecution(t, interp, "Root", 42, 41)
			events, active := recorder.snapshot()
			if delayed.Sequence == 0 {
				t.Fatal("notification did not reenter the interpreter")
			}
			var lines []int
			var clears int
			sequence := delayed.Sequence
			for _, event := range events {
				if event.Sequence <= sequence || event.GoroutineID != delayed.GoroutineID {
					t.Fatalf("invalid reentrant event order or goroutine: %v", events)
				}
				sequence = event.Sequence
				line := event.Position.Line
				if event.Clear {
					line = 0
					clears++
				}
				if len(lines) == 0 || lines[len(lines)-1] != line {
					lines = append(lines, line)
				}
			}
			if !reflect.DeepEqual(lines, []int{3, 2, 0}) || clears != 1 || len(active) != 0 {
				t.Fatalf("reentrant execution did not restore and clear: events=%v active=%v", events, active)
			}
		})
	}
}

func TestExecutionTrackerGoroutinesOnSameLine(t *testing.T) {
	ctx, _, recorder := newExecutionTest(t, 0)
	interp := loadExecution(t, ctx, `package main
func Worker(id int, wait func(int)) { wait(id) }
`)
	type arrival struct {
		worker int
		id     uint64
	}
	ready := make(chan arrival, 2)
	first, releaseFirst := executionGate(t)
	second, releaseSecond := executionGate(t)
	release := []<-chan struct{}{first, second}
	done := []chan error{make(chan error, 1), make(chan error, 1)}
	wait := func(worker int) {
		ready <- arrival{worker, gid.Get()}
		<-release[worker]
	}
	for worker := 0; worker < 2; worker++ {
		go func(worker int) {
			_, err := interp.RunFunc("Worker", worker, wait)
			done[worker] <- err
		}(worker)
	}
	ids := make(map[int]uint64)
	for worker := 0; worker < 2; worker++ {
		arrived := recvExecution(t, ready)
		ids[arrived.worker] = arrived.id
	}
	_, active := recorder.snapshot()
	if len(active) != 2 || active[ids[0]].Line != 2 || active[ids[1]].Line != 2 {
		t.Errorf("both workers must own the same line independently: %v", active)
	}
	releaseFirst()
	if err := recvExecution(t, done[0]); err != nil {
		t.Error(err)
	}
	_, active = recorder.snapshot()
	if len(active) != 1 || active[ids[1]].Line != 2 {
		t.Errorf("first worker cleared the second worker's position: %v", active)
	}
	releaseSecond()
	if err := recvExecution(t, done[1]); err != nil {
		t.Error(err)
	}
}

func TestExecutionTrackerCloseIgnoresLateHostCallback(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	ready := make(chan struct{})
	release, unblock := executionGate(t)
	var callbackRan bool
	ctx.RegisterExternal("main.Block", func(callback func()) {
		close(ready)
		<-release
		callback()
		callbackRan = true
	})
	interp := loadExecution(t, ctx, `package main
func Block(callback func())
func callback() { n := 1; _ = n }
func Root() { Block(callback) }
`)
	done := make(chan error, 1)
	go func() {
		_, err := interp.RunFunc("Root")
		done <- err
	}()
	recvExecution(t, ready)
	if _, active := recorder.snapshot(); len(active) != 1 {
		t.Errorf("blocked host call has no source position: %v", active)
	}
	tracker.Close()
	stopped, active := recorder.snapshot()
	if len(active) != 0 {
		t.Errorf("Close did not immediately clear positions: %v", active)
	}
	tracker.Close() // Closing a session twice must be harmless.
	unblock()
	if err := recvExecution(t, done); err != nil {
		t.Error(err)
	}
	if !callbackRan {
		t.Error("Close interrupted the program's host callback")
	}
	finished, _ := recorder.snapshot()
	if len(finished) != len(stopped) {
		t.Errorf("late host callback emitted events after Close: before %v, after %v", stopped, finished)
	}
}

func TestExecutionTrackerRunMainKeepsSessionOpen(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	ready, finished := make(chan uint64, 1), make(chan struct{})
	release, unblock := executionGate(t)
	ctx.RegisterExternal("main.Hold", func() {
		ready <- gid.Get()
		<-release
	})
	var workerID uint64
	var callback func(int) int
	ctx.RegisterExternal("main.Await", func() { workerID = <-ready })
	ctx.RegisterExternal("main.Save", func(fn func(int) int) { callback = fn })
	ctx.RegisterExternal("main.Finished", func() { close(finished) })
	interp := loadExecution(t, ctx, `package main
func Hold()
func Await()
func Save(func(int) int)
func Finished()
func worker() { defer Finished(); Hold() }
func Callback(n int) int { return n + 1 }
func main() { Save(Callback); go worker(); Await() }
`)
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	if code, err := interp.RunMain(); code != 0 || err != nil {
		t.Fatalf("RunMain = (%d, %v), want (0, nil)", code, err)
	}
	before, active := recorder.snapshot()
	if len(active) != 1 || active[workerID].Line != 6 {
		t.Errorf("RunMain cleared the blocked worker: %v", active)
	}
	if callback == nil {
		t.Fatal("main did not export its callback")
	}
	if got := callback(41); got != 42 {
		t.Fatalf("callback after RunMain = %d, want 42", got)
	}
	after, active := recorder.snapshot()
	if len(after) != len(before)+2 || after[len(before)].Position.Line != 7 || !after[len(after)-1].Clear {
		t.Errorf("host callback after RunMain was not tracked: %v", after[len(before):])
	}
	if len(active) != 1 || active[workerID].Line != 6 {
		t.Errorf("host callback changed the blocked worker's position: %v", active)
	}
	tracker.Close()
	stopped, active := recorder.snapshot()
	if len(active) != 0 {
		t.Errorf("Close left worker positions visible: %v", active)
	}
	if got := callback(42); got != 43 {
		t.Errorf("callback after Close = %d, want 43", got)
	}
	unblock()
	recvExecution(t, finished)
	if events, _ := recorder.snapshot(); len(events) != len(stopped) {
		t.Errorf("execution emitted events after Close: %v", events[len(stopped):])
	}
}

func TestExecutionTrackerCloseOrdersInFlightNotification(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		for _, pendingClear := range []bool{false, true} {
			t.Run(fmt.Sprintf("repeated=%t/clear=%t", repeated, pendingClear), func(t *testing.T) {
				ctx, recorder := NewContext(0), newExecutionRecorder(t)
				recorder.allowRepeated = repeated
				started := make(chan ExecutionPosition, 1)
				release, unblock := executionGate(t)
				var blocked atomic.Bool
				tracker := NewExecutionTracker(func(event ExecutionPosition) {
					if event.Clear == pendingClear && blocked.CompareAndSwap(false, true) {
						started <- event
						<-release
					}
					recorder.record(event)
				}, ExecutionOptions{ReportRepeated: repeated})
				ctx.SetExecutionTracker(tracker)
				interp := loadExecution(t, ctx, executionTestSource)
				done := make(chan error, 1)
				go func() {
					_, err := interp.RunFunc("Root", 1)
					done <- err
				}()
				pending := recvExecution(t, started)
				before, _ := recorder.snapshot()
				// Close must return without waiting; its clear supersedes the blocked event.
				closed := make(chan struct{})
				go func() {
					tracker.Close()
					close(closed)
				}()
				recvExecution(t, closed)
				stopped, active := recorder.snapshot()
				if len(active) != 0 || len(stopped) != len(before)+1 {
					t.Errorf("Close did not immediately clear the pending notification: events=%v active=%v", stopped, active)
				} else if last := stopped[len(stopped)-1]; !last.Clear || last.Sequence <= pending.Sequence || last.GoroutineID != pending.GoroutineID {
					t.Errorf("Close did not supersede the pending notification: pending=%v clear=%v", pending, last)
				}
				unblock()
				if err := recvExecution(t, done); err != nil {
					t.Error(err)
				}
				events, active := recorder.snapshot()
				if !reflect.DeepEqual(events, stopped) || len(active) != 0 {
					t.Errorf("in-flight notification changed state after Close: stopped=%v events=%v active=%v", stopped, events, active)
				}
			})
		}
	}
}

func TestExecutionTrackerReentrantClear(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		for _, closeInside := range []bool{false, true} {
			t.Run(fmt.Sprintf("repeated=%t/close=%t", repeated, closeInside), func(t *testing.T) {
				ctx, recorder := NewContext(0), newExecutionRecorder(t)
				recorder.allowRepeated = repeated
				var interp *Interp
				var tracker *ExecutionTracker
				var reentered, closing bool
				tracker = NewExecutionTracker(func(event ExecutionPosition) {
					if !event.Clear {
						recorder.record(event)
						return
					}
					switch {
					case !reentered:
						reentered = true
						runExecution(t, interp, "Nested", 42, 40)
					case closeInside && !closing:
						closing = true
						tracker.Close()
					default:
						recorder.record(event)
						if closing {
							tracker.Close()
						}
						return
					}
					before, active := recorder.snapshot()
					if len(active) != 0 || len(before) == 0 || !before[len(before)-1].Clear || before[len(before)-1].Sequence <= event.Sequence {
						t.Errorf("reentrant clear did not supersede the pending clear: pending=%v events=%v active=%v", event, before, active)
					}
					recorder.record(event)
					if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
						t.Errorf("older clear changed state after reentry: before=%v after=%v", before, after)
					}
				}, ExecutionOptions{ReportRepeated: repeated})
				ctx.SetExecutionTracker(tracker)
				interp = loadExecution(t, ctx, `package main
func Root(n int) int { return n + 1 }
func Nested(n int) int { return n + 2 }
`)
				runExecution(t, interp, "Root", 42, 41)
				if !reentered || closing != closeInside {
					t.Fatalf("clear did not reenter as requested: reentered=%t closing=%t", reentered, closing)
				}
				before, _ := recorder.snapshot()
				tracker.Close()
				if after, _ := recorder.snapshot(); !reflect.DeepEqual(after, before) {
					t.Errorf("completed clear callbacks left positions to clear again: before=%v after=%v", before, after)
				}
			})
		}
	}
}

func TestExecutionTrackerCloseMultipleGoroutines(t *testing.T) {
	for _, repeated := range []bool{false, true} {
		t.Run(fmt.Sprintf("repeated=%t", repeated), func(t *testing.T) {
			const workers = 3
			ctx, recorder := NewContext(0), newExecutionRecorder(t)
			recorder.allowRepeated = repeated
			ready := make(chan struct{}, workers)
			release, unblock := executionGate(t)
			ctx.RegisterExternal("main.Hold", func(int) {
				ready <- struct{}{}
				<-release
			})
			clearing := make(chan struct{})
			finishClear, unblockClear := executionGate(t)
			var first sync.Once
			var mu sync.Mutex
			var raw []ExecutionPosition
			var tracker *ExecutionTracker
			tracker = NewExecutionTracker(func(event ExecutionPosition) {
				mu.Lock()
				raw = append(raw, event)
				mu.Unlock()
				recorder.record(event)
				if event.Clear {
					tracker.Close()
					first.Do(func() {
						close(clearing)
						<-finishClear
					})
				}
			}, ExecutionOptions{ReportRepeated: repeated})
			ctx.SetExecutionTracker(tracker)
			interp := loadExecution(t, ctx, `package main
func Hold(int)
func Worker(n int) int {
	Hold(n)
	return n + 1
}
`)
			done := make(chan error, workers)
			for worker := range workers {
				go func() {
					got, err := interp.RunFunc("Worker", worker)
					if err == nil && got != worker+1 {
						err = fmt.Errorf("Worker(%d) = %v, want %d", worker, got, worker+1)
					}
					done <- err
				}()
			}
			for range workers {
				recvExecution(t, ready)
			}
			before, visible := recorder.snapshot()
			if len(visible) != workers {
				t.Fatalf("workers have no distinct visible positions: %v", visible)
			}
			closed := make(chan struct{})
			go func() { tracker.Close(); close(closed) }()
			recvExecution(t, clearing)
			// Other Close calls and natural returns must finish during a clear callback.
			closedAgain := make(chan struct{})
			go func() { tracker.Close(); tracker.Close(); close(closedAgain) }()
			unblock()
			recvExecution(t, closedAgain)
			for range workers {
				if err := recvExecution(t, done); err != nil {
					t.Error(err)
				}
			}
			mu.Lock()
			during := len(raw)
			mu.Unlock()
			if during != len(before)+1 {
				t.Errorf("returns or repeated Close emitted events during the blocked clear: got %d, want %d", during, len(before)+1)
			}
			unblockClear()
			recvExecution(t, closed)
			mu.Lock()
			events := slices.Clone(raw)
			mu.Unlock()
			if len(events) != len(before)+workers {
				t.Fatalf("Close events = %v, want one clear for each worker", events)
			}
			var sequence uint64
			for _, event := range before {
				sequence = max(sequence, event.Sequence)
			}
			clears := make(map[uint64]int)
			for _, event := range events[len(before):] {
				if _, ok := visible[event.GoroutineID]; !ok || !event.Clear || event.Position != (token.Position{}) || event.Sequence <= sequence {
					t.Fatalf("invalid clear batch: %v", events[len(before):])
				}
				sequence = event.Sequence
				clears[event.GoroutineID]++
			}
			for id := range visible {
				if clears[id] != 1 {
					t.Errorf("goroutine %d has %d clears, want 1", id, clears[id])
				}
			}
			runExecution(t, interp, "Worker", 4, 3)
			mu.Lock()
			unchanged := reflect.DeepEqual(raw, events)
			mu.Unlock()
			if !unchanged {
				t.Error("execution emitted new events after Close")
			}
		})
	}
}

func TestExecutionTrackerCloseCannotBeReopened(t *testing.T) {
	ctx, tracker, recorder := newExecutionTest(t, 0)
	interp := loadExecution(t, ctx, executionTestSource)
	runExecution(t, interp, "Root", 2, 1)
	before, _ := recorder.snapshot()
	tracker.Close()
	interp.Abort()
	if err := interp.RunInit(); err != nil {
		t.Fatal(err)
	}
	runExecution(t, interp, "Root", 42, 41)
	if after, _ := recorder.snapshot(); len(before) != 2 || len(after) != len(before) {
		t.Errorf("RunInit reopened a closed tracker: before=%v after=%v", before, after)
	}

	// New sessions need a new tracker and interpreter.
	next := newExecutionRecorder(t)
	ctx.SetExecutionTracker(NewExecutionTracker(next.record, ExecutionOptions{}))
	fresh := loadExecution(t, ctx, executionTestSource)
	runExecution(t, fresh, "Root", 43, 42)
	next.checkLines(t, "execution.go", []int{2, 0})
}

func TestExecutionTrackerCapturedAtCompilation(t *testing.T) {
	ctx, _, original := newExecutionTest(t, 0)
	replacement := newExecutionRecorder(t)
	interp := loadExecution(t, ctx, executionTestSource)
	ctx.SetExecutionTracker(NewExecutionTracker(replacement.record, ExecutionOptions{}))
	runExecution(t, interp, "Root", 42, 41)
	if events, _ := original.snapshot(); len(events) != 2 {
		t.Errorf("compiled hook events = %v, want a position and clear", events)
	}
	if events, _ := replacement.snapshot(); len(events) != 0 {
		t.Errorf("replacement hook affected an already compiled interpreter: %v", events)
	}
}

func TestExecutionTrackerReplPreservesValues(t *testing.T) {
	for _, mode := range []Mode{0, EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx, tracker, recorder := newExecutionTest(t, mode)
			repl := NewRepl(ctx)
			repl.SetFileName("execution_repl.go")
			for _, step := range []struct {
				source       string
				want         string
				wantPosition bool
				disabled     bool
			}{
				{`a := 1`, `[]`, true, false},
				{`b := 2`, `[]`, true, false},
				{`a+b`, `[3 int]`, true, false},
				{`func add(n int) int { return n + 10 }`, `[]`, false, false},
				{`add(a+b)`, `[13 int]`, true, false},
				{`a += 4`, `[]`, true, false},
				{`add(a+b)`, `[17 int]`, true, false},
				{`a += 1`, `[]`, false, true},
				{`add(a+b)`, `[18 int]`, false, true},
				{`b += 1`, `[]`, true, false},
				{`add(a+b)`, `[19 int]`, true, false},
			} {
				// Eval recompiles; the tracker keeps one sequence across interpreters.
				if step.disabled {
					ctx.SetExecutionTracker(nil)
				} else {
					ctx.SetExecutionTracker(tracker)
				}
				before, _ := recorder.snapshot()
				_, values, err := repl.Eval(step.source)
				if err != nil {
					t.Fatalf("Eval(%q): %v", step.source, err)
				}
				if got := fmt.Sprint(values); got != step.want {
					t.Fatalf("Eval(%q) = %s, want %s", step.source, got, step.want)
				}
				after, _ := recorder.snapshot()
				events := after[len(before):]
				if step.disabled && len(events) != 0 {
					t.Errorf("Eval(%q) emitted events while tracking was disabled: %v", step.source, events)
				}
				if step.wantPosition && len(events) < 2 {
					t.Errorf("Eval(%q) emitted no position/clear pair: %v", step.source, events)
				}
				if len(events) > 0 && !events[len(events)-1].Clear {
					t.Errorf("Eval(%q) left its final position visible: %v", step.source, events)
				}
				recorder.check(t)
			}
		})
	}
}

func TestExecutionTrackerGoexitInHostGoroutine(t *testing.T) {
	ctx, _, recorder := newExecutionTest(t, 0)
	cleaned := make(chan int, 1)
	ctx.RegisterExternal("main.Finished", func(n int) { cleaned <- n })
	interp := loadExecution(t, ctx, `package main
import "runtime"
func Finished(n int)
func cleanup(n int) { Finished(n) }
func Worker(n int) { defer cleanup(n); runtime.Goexit() }
`)
	done := make(chan struct{})
	go func() {
		// Worker runs off the creating goroutine, exercising native Goexit.
		defer close(done)
		_, _ = interp.RunFunc("Worker", 42)
	}()
	recvExecution(t, done)
	if got := recvExecution(t, cleaned); got != 42 {
		t.Errorf("user defer received %d, want 42", got)
	}
	events, _ := recorder.snapshot()
	if len(events) < 2 || !events[len(events)-1].Clear {
		t.Errorf("Goexit did not clear its final position: %v", events)
	}
	var sawCleanup bool
	for _, event := range events {
		if !event.Clear && event.Position.Line == 4 {
			sawCleanup = true
		}
	}
	if !sawCleanup {
		t.Error("user defer did not report its source position")
	}
}

func TestExecutionTrackerRestoresAcrossInterpreters(t *testing.T) {
	outerContext, tracker, recorder := newExecutionTest(t, SupportMultipleInterp)
	innerContext := NewContext(SupportMultipleInterp)
	innerContext.SetExecutionTracker(tracker)
	inner := loadExecution(t, innerContext, `package main
//line inner.go:20
func Root(n int) int { return n + 1 }
`)
	var calls int
	outerContext.RegisterExternal("main.CallInner", func() {
		calls++
		id := gid.Get()
		_, before := recorder.snapshot()
		caller, ok := before[id]
		if !ok {
			t.Error("outer interpreter has no position before the host call")
		}
		runExecution(t, inner, "Root", 42, 41)
		_, after := recorder.snapshot()
		if restored, ok := after[id]; !ok || restored.Filename != caller.Filename || restored.Line != caller.Line {
			t.Errorf("inner interpreter did not restore its outer caller: got %v, want %v", after, caller)
		}
	})
	outer := loadExecution(t, outerContext, `package main
func CallInner()
func Root() { CallInner() }
`)
	runExecution(t, outer, "Root", nil)
	if calls != 1 {
		t.Fatalf("host calls = %d, want 1", calls)
	}
	events, _ := recorder.snapshot()
	var locations []string
	for _, event := range events {
		location := "clear"
		if !event.Clear {
			location = fmt.Sprintf("%s:%d", filepath.Base(event.Position.Filename), event.Position.Line)
		}
		locations = append(locations, location)
	}
	want := []string{"execution.go:3", "inner.go:20", "execution.go:3", "clear"}
	if !reflect.DeepEqual(locations, want) {
		t.Errorf("shared tracker locations = %v, want %v", locations, want)
	}
}

func TestExecutionTrackerInterpreterLifecycleDoesNotCloseSession(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(*testing.T, *Context, *Interp)
	}{
		{"abort", func(_ *testing.T, _ *Context, interp *Interp) { interp.Abort() }},
		{"init", func(t *testing.T, _ *Context, interp *Interp) {
			if err := interp.RunInit(); err != nil {
				t.Fatal(err)
			}
		}},
		{"main", func(t *testing.T, _ *Context, interp *Interp) {
			if code, err := interp.RunMain(); code != 0 || err != nil {
				t.Fatalf("RunMain = (%d, %v), want (0, nil)", code, err)
			}
		}},
		{"run_interp", func(t *testing.T, ctx *Context, interp *Interp) {
			if code, err := ctx.RunInterp(interp, "execution.go", nil); code != 0 || err != nil {
				t.Fatalf("RunInterp = (%d, %v), want (0, nil)", code, err)
			}
		}},
		{"release", func(_ *testing.T, _ *Context, interp *Interp) { interp.UnsafeRelease() }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, _, recorder := newExecutionTest(t, 0)
			const source = executionTestSource + "func main() {}\n"
			interp := loadExecution(t, ctx, source)
			runExecution(t, interp, "Root", 2, 1)
			test.run(t, ctx, interp)
			before, _ := recorder.snapshot()
			fresh := loadExecution(t, ctx, source)
			runExecution(t, fresh, "Root", 42, 41)
			after, _ := recorder.snapshot()
			if len(after) != len(before)+2 {
				t.Fatalf("interpreter lifecycle closed its shared tracker: before=%v after=%v", before, after)
			}
			if after[len(before)].Sequence <= before[len(before)-1].Sequence {
				t.Error("sequence was reset by an interpreter lifecycle operation")
			}
		})
	}
}

func TestExecutionStackSameLineRecursion(t *testing.T) {
	const source = `package main
func Root(n int, check func(int)) { check(n); if n > 0 { Root(n-1, check) } }
`
	ctx := NewContext(EnableCachedReg)
	ctx.SetLeastCallForEnablePool(0)
	var latest ExecutionPosition
	var snapshots []ExecutionPosition
	tracker := NewExecutionTracker(func(event ExecutionPosition) { latest = event; snapshots = append(snapshots, event) }, ExecutionOptions{TrackStack: true})
	defer tracker.Close()
	ctx.SetExecutionTracker(tracker)
	interp := loadExecution(t, ctx, source)
	for range 2 {
		runExecution(t, interp, "Root", nil, 3, func(n int) {
			if len(latest.Stack) != 4-n {
				t.Fatalf("depth at n=%d: %v", n, latest.Stack)
			}
		})
		if !latest.Clear {
			t.Fatal("root did not clear")
		}
	}
	if len(snapshots[0].Stack) != 1 {
		t.Fatal("later events mutated an earlier snapshot")
	}
}

func BenchmarkRuntimeInstructionOperands(b *testing.B) {
	const source = `package main
func slices() int { a := []int{10,20,30,40}; n:=0; for i:=0;i<100;i++ { n+=len(a[1:3:4]) }; return n }
func assertions() int { var x interface{} = 2; n:=0; for i:=0;i<100;i++ { v,ok:=x.(int);if ok { n+=v } };return n }
func selects() int { a:=make(chan int,1);n:=0;for i:=0;i<100;i++ { a<-2;select {case v:=<-a:n+=v;default:} };return n }
`
	for _, name := range []string{"slices", "assertions", "selects"} {
		b.Run(name, func(b *testing.B) {
			interp, err := NewContext(DisableMemo).LoadInterp("operand_bench.go", source)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(interp.UnsafeRelease)
			got, err := interp.RunFunc(name)
			if err != nil || got != 200 {
				b.Fatalf("got %v, %v; want 200", got, err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := interp.RunFunc(name); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestStackMinMaxCalls(t *testing.T) {
	const source = `package stackminmax

import "math"

type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~string
}
type namedInt int64
type namedFloat float64
type namedString string

func bounds[T ordered](a, b, c T) (T, T)                         { return min(c, b, a), max(a, b, c) }
func invoke[T ordered](f func(T, T, T) (T, T), a, b, c T) (T, T) { return f(a, b, c) }
func check[T ordered](a, b, c T) {
	lo, hi := bounds(a, b, c)
	if lo != a || hi != c {
		panic("direct bounds")
	}
	lo, hi = invoke(bounds[T], a, b, c)
	if lo != a || hi != c {
		panic("dynamic bounds")
	}
	if min(b) != b || max(b) != b || min(b, b) != b || max(b, b) != b {
		panic("single/repeated operands")
	}
}
func zero(a, b int) (int, int)                                  { return min(b, a), max(b, a) }
func callZero(f func(int, int) (int, int), a, b int) (int, int) { return f(a, b) }
func floating(a, b float64) (float64, float64)                  { return min(a, b), max(a, b) }
func callFloat(f func(float64, float64) (float64, float64), a, b float64) (float64, float64) {
	return f(a, b)
}
func Run() int {
	check[int](-3, 1, 5)
	check[int8](-3, 1, 5)
	check[int16](-3, 1, 5)
	check[int32](-3, 1, 5)
	check[int64](-3, 1, 5)
	check[uint](0, 1, 5)
	check[uint8](0, 1, 5)
	check[uint16](0, 1, 5)
	check[uint32](0, 1, 5)
	check[uint64](0, 1, 5)
	check[uintptr](0, 1, 5)
	check[float32](-3, 1, 5)
	check[float64](-3, 1, 5)
	check[string]("a", "b", "c")
	check[namedInt](-3, 1, 5)
	check[namedFloat](-3, 1, 5)
	check[namedString]("a", "b", "c")
	for _, a := range []int{1, 5} {
		b := 6 - a
		lo, hi := zero(a, b)
		if lo != 1 || hi != 5 {
			panic("direct register zero")
		}
		lo, hi = callZero(zero, a, b)
		if lo != 1 || hi != 5 {
			panic("dynamic register zero")
		}
	}
	for _, a := range []float64{1, math.NaN()} {
		b := math.NaN()
		if math.IsNaN(a) {
			b = 1
		}
		lo, hi := floating(a, b)
		if !math.IsNaN(lo) || !math.IsNaN(hi) {
			panic("direct NaN")
		}
		lo, hi = callFloat(floating, a, b)
		if !math.IsNaN(lo) || !math.IsNaN(hi) {
			panic("dynamic NaN")
		}
	}
	for _, a := range []float64{0, math.Copysign(0, -1)} {
		b := math.Copysign(0, -1)
		if math.Signbit(a) {
			b = 0
		}
		lo, hi := floating(a, b)
		if !math.Signbit(lo) || math.Signbit(hi) {
			panic("direct signed zero")
		}
		lo, hi = callFloat(floating, a, b)
		if !math.Signbit(lo) || math.Signbit(hi) {
			panic("dynamic signed zero")
		}
	}
	check[float64](math.Inf(-1), 0, math.Inf(1))
	return 42
}
`
	for _, mode := range []Mode{0, EnableCachedReg, ExperimentalSupportGC | EnableGCExecutionPlan, DisableDynamicFuncCallAnalysis, DisableDynamicFuncCallAnalysis | EnableCachedReg} {
		t.Run(fmt.Sprintf("mode=%v", mode), func(t *testing.T) {
			i, err := NewContext(DisableMemo|mode).LoadInterp("stack_minmax.go", source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			for n := 0; n < 3; n++ {
				if got, err := i.RunFunc("Run"); err != nil || got != 42 {
					t.Fatalf("Run=%v,%v want 42", got, err)
				}
			}
		})
	}
}

func TestDebugInfoEmptyAccessors(t *testing.T) {
	for _, info := range []*DebugInfo{nil, {}} {
		if info.Pos() != token.NoPos || info.Position() != (token.Position{}) || info.Name() != "" || info.FunctionName() != "" {
			t.Fatalf("unexpected empty metadata: %+v", info)
		}
		if _, _, ok := info.AsVar(); ok {
			t.Fatal("empty variable available")
		}
		if _, ok := info.AsFunc(); ok {
			t.Fatal("empty function available")
		}
	}
	obj := types.NewVar(token.NoPos, nil, "counter", types.Typ[types.Int])
	if got := (&DebugInfo{object: obj}).Name(); got != "counter" {
		t.Fatalf("Name=%q", got)
	}
}

func BenchmarkBackendGuard(b *testing.B) {
	const src = `package main
func add(x int)int{return x+1}
func Arithmetic(n int)int{x:=0;for j:=0;j<n;j++{x=(x+j)*3-j};return x}
func Calls(n int)int{x:=0;for j:=0;j<n;j++{x=add(x)};return x}
func branch(x int)int{if x<0{return -x};return x+1}
func General(n int)int{x:=0;for j:=0;j<n;j++{x=branch(x)};return x}
func Slice(n int)int{s:=make([]int,n);for j:=range s{s[j]=j+1};x:=0;for _,v:=range s{x+=v};return x}
type I interface{Next(int)int};type T struct{};func(T)Next(x int)int{return x+1}
func Interface(n int)int{var i I=T{};x:=0;for j:=0;j<n;j++{x=i.Next(x)};return x}
func rec(n int)int{if n==0{return 1};return n*rec(n-1)}
func Recursive(n int)int{return rec(n)}`
	modes := []struct {
		name string
		mode Mode
	}{{"stack", 0}, {"stack_no_memo", DisableMemo}}
	for _, m := range modes {
		for _, name := range []string{"Arithmetic", "Calls", "General", "Slice", "Interface", "Recursive"} {
			b.Run(name+"/"+m.name, func(b *testing.B) {
				ctx := NewContext(m.mode)
				ctx.SetLeastCallForEnablePool(0)
				i, e := ctx.LoadInterp("guard.go", src)
				if e != nil {
					b.Fatal(e)
				}
				b.Cleanup(i.UnsafeRelease)
				n := 40
				if name == "Recursive" {
					n = 10
				}
				want, e := i.RunFunc(name, n)
				if e != nil {
					b.Fatal(e)
				}
				for j := 0; j < 20; j++ {
					i.RunFunc(name, n)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					got, e := i.RunFunc(name, n)
					if e != nil || got != want {
						b.Fatal(got, e, want)
					}
				}
			})
		}
		b.Run("Load/"+m.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ctx := NewContext(m.mode)
				ctx.SetLeastCallForEnablePool(0)
				i, e := ctx.LoadInterp("guard.go", src)
				if e != nil {
					b.Fatal(e)
				}
				i.UnsafeRelease()
			}
		})
	}
}

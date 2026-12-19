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
	"go/token"
	"sync"
	"sync/atomic"

	"github.com/visualfc/gid"
)

// ExecutionPosition reports a goroutine's source location.
type ExecutionPosition struct {
	GoroutineID uint64
	Position    token.Position
	// Stack is an owned snapshot of frames with their own accepted source
	// positions, innermost first. It is populated only with TrackStack and is
	// empty on clear. With TrackStack, Stack[0] equals Position for non-clear
	// events. Unlocated frames inherit the nearest located ancestor's position
	// and are omitted from the snapshot.
	Stack []token.Position
	// Clear removes the location. Position is zero for clear events.
	Clear bool
	// Sequence increases within a tracker. Keep the latest per goroutine,
	// including clears, to ignore delayed events.
	Sequence uint64
}

// ExecutionOptions controls source-position reporting.
type ExecutionOptions struct {
	// Filter runs during compilation; nil accepts all valid positions.
	// It must return consistent results and be safe for concurrent compilation.
	Filter func(token.Position) bool
	// ReportRepeated reports every accepted DebugRef position, even on the same
	// line.
	ReportRepeated bool
	// TrackStack includes frames that have reached their own accepted source
	// position. Their first position and exit are reported even when the top
	// line is unchanged; frames with only an inherited position are omitted.
	TrackStack bool
}

// ExecutionTracker tracks each goroutine's source position, merging consecutive
// positions on the same line unless ReportRepeated is set. With TrackStack,
// a frame's first own position and exit are also reported when the top line
// is unchanged. Without TrackStack, caller restores and clears remain
// deduplicated regardless of ReportRepeated.
// Calls inherit their caller's position and restore it after user defers;
// the outermost call clears it on exit. Positions come from DebugRef metadata,
// not a callback before every statement. Share a tracker across interpreters
// to follow synchronous host callbacks between them.
//
// Create with NewExecutionTracker, do not copy, and Close when the session ends.
// Interpreter control methods, including RunMain and Abort, do not close it.
type ExecutionTracker struct {
	hook    func(ExecutionPosition)
	options ExecutionOptions

	mu      sync.Mutex
	active  map[uint64]*ExecutionFrame
	visible map[uint64]uint64 // latest sequence until its clear callback returns
	seq     uint64
	closed  atomic.Bool
}

// NewExecutionTracker creates a source-line tracking session.
// Omitting options uses defaults; passing more than one panics.
// Callbacks run synchronously and may overlap, without tracker locks held.
// They must return normally and promptly; events may be retained or queued.
// Use the event's GoroutineID and Sequence to update host state.
// Tracking adds execution overhead.
func NewExecutionTracker(hook func(ExecutionPosition), options ...ExecutionOptions) *ExecutionTracker {
	if len(options) > 1 {
		panic("ixgo: NewExecutionTracker accepts at most one ExecutionOptions")
	}
	var opts ExecutionOptions
	if len(options) == 1 {
		opts = options[0]
	}
	return &ExecutionTracker{
		hook:    hook,
		options: opts,
		active:  make(map[uint64]*ExecutionFrame),
		visible: make(map[uint64]uint64),
	}
}

// Close stops tracking and sends clears synchronously on the closing goroutine,
// including for pending notifications. Execution continues.
// Repeated calls do not wait. In-flight callbacks may still arrive;
// retain sequence watermarks after clears.
// To track again, create a new tracker and recompile.
func (t *ExecutionTracker) Close() {
	t.mu.Lock()
	if t.closed.Swap(true) {
		t.mu.Unlock()
		return
	}
	visible, seq := t.visible, t.seq
	t.seq += uint64(len(visible))
	// No further updates can reach these maps after closing.
	t.active, t.visible = nil, nil
	t.mu.Unlock()
	for goid := range visible {
		seq++
		t.notify(ExecutionPosition{GoroutineID: goid, Clear: true, Sequence: seq})
	}
}

// Accepts reports whether a position should be bound during lowering.
func (t *ExecutionTracker) Accepts(pos token.Position) bool {
	return pos.IsValid() && (t.options.Filter == nil || t.options.Filter(pos))
}

// Enter activates f for the current goroutine and reports whether Leave is needed.
func (t *ExecutionTracker) Enter(f *ExecutionFrame) bool {
	goid := gid.Get()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed.Load() {
		return false
	}
	*f = ExecutionFrame{parent: t.active[goid], gid: goid}
	if f.parent != nil {
		f.position = f.parent.position
	}
	t.active[goid] = f
	return true
}

// SetPosition publishes an accepted position for an active frame.
func (t *ExecutionTracker) SetPosition(f *ExecutionFrame, pos token.Position) {
	if f == nil || t.closed.Load() {
		return
	}
	old, hadOwnPosition := f.position, f.hasOwnPosition
	f.position, f.hasOwnPosition = pos, true
	if !t.options.ReportRepeated && sameLine(old, pos) && (!t.options.TrackStack || hadOwnPosition) {
		return
	}
	t.mu.Lock()
	event := t.updateLocked(f.gid, pos)
	t.mu.Unlock()
	t.notify(event)
}

// Leave restores the parent position and clears the state for reuse.
func (t *ExecutionTracker) Leave(f *ExecutionFrame) {
	if f == nil {
		return
	}
	parent := f.parent
	var pos token.Position
	if parent != nil {
		pos = parent.position
	}
	same := sameLine(f.position, pos)
	t.mu.Lock()
	var event ExecutionPosition
	if !t.closed.Load() {
		if parent != nil {
			t.active[f.gid] = parent
		} else {
			delete(t.active, f.gid)
		}
		if !same || (t.options.TrackStack && f.hasOwnPosition) {
			event = t.updateLocked(f.gid, pos)
		}
	}
	t.mu.Unlock()
	// Release parent links before callbacks can reenter the interpreter.
	*f = ExecutionFrame{}
	t.notify(event)
}

// updateLocked records an event under mu unless closed; callers deduplicate.
func (t *ExecutionTracker) updateLocked(goid uint64, pos token.Position) ExecutionPosition {
	if t.closed.Load() {
		return ExecutionPosition{}
	}
	t.seq++
	t.visible[goid] = t.seq
	event := ExecutionPosition{GoroutineID: goid, Position: pos, Clear: !pos.IsValid(), Sequence: t.seq}
	if t.options.TrackStack && !event.Clear {
		event.Stack = make([]token.Position, 0, 4)
		for f := t.active[goid]; f != nil; f = f.parent {
			if f.hasOwnPosition {
				event.Stack = append(event.Stack, f.position)
			}
		}
	}
	return event
}

func (t *ExecutionTracker) notify(event ExecutionPosition) {
	if event.Sequence == 0 {
		return
	}
	if t.hook != nil {
		t.hook(event)
	}
	if event.Clear {
		t.mu.Lock()
		// Callbacks may reenter; only clear the sequence they completed.
		if t.visible[event.GoroutineID] == event.Sequence {
			delete(t.visible, event.GoroutineID)
		}
		t.mu.Unlock()
	}
}

// ExecutionFrame is the tracking state owned by one executing frame.
type ExecutionFrame struct {
	parent         *ExecutionFrame
	gid            uint64
	position       token.Position
	hasOwnPosition bool
}

func sameLine(a, b token.Position) bool {
	return a.Filename == b.Filename && a.Line == b.Line
}

// IsClosed reports whether new frames can be tracked.
func (t *ExecutionTracker) IsClosed() bool { return t.closed.Load() }

// SetCurrentPosition publishes a position for the current goroutine's active frame.
func (t *ExecutionTracker) SetCurrentPosition(pos token.Position) {
	if t.closed.Load() {
		return
	}
	t.mu.Lock()
	f := t.active[gid.Get()]
	t.mu.Unlock()
	t.SetPosition(f, pos)
}

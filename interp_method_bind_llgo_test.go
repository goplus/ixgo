//go:build llgo

package ixgo_test

import (
	"testing"
	"time"
	"unsafe"
)

type zeroTime interface{ IsZero() bool }

// LLGo's non-empty interface points to an itab whose first method follows
// the interface type, concrete type, and hash fields.
func isZeroEntry(v zeroTime) unsafe.Pointer {
	type itab struct {
		inter, typ unsafe.Pointer
		hash       uint32
		fun        [1]unsafe.Pointer
	}
	return (*(**itab)(unsafe.Pointer(&v))).fun[0]
}

func TestPromotedTimeUsesNativeInterfaceEntry(t *testing.T) {
	const src = `package main
import "time"
type Wrapper struct { time.Time; Extra int }
func New() any { return Wrapper{Time: time.Unix(1, 0), Extra: 42} }
func main() {}`
	interp, obj := loadPromotedWrapper(t, src)
	defer interp.UnsafeRelease()
	got := obj.(zeroTime)
	want := isZeroEntry(time.Unix(1, 0))
	if entry := isZeroEntry(got); entry == nil || entry != want {
		t.Fatalf("promoted IsZero entry = %p, want native entry %p", entry, want)
	}
	if got.IsZero() {
		t.Fatal("promoted IsZero returned true for a nonzero time")
	}
}

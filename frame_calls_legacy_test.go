//go:build ixgo_legacy_stack

package ixgo

import "testing"

func TestLegacyFrameCallCacheSlots(t *testing.T) {
	ctx := NewContext(0)
	ctx.SetLeastCallForEnablePool(0)
	i, err := ctx.LoadInterp("frame_bench.go", frameCallsSource)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	for name, want := range map[string]bool{"singleLoop": true, "singleLoopNoCache": false} {
		if slot := testMainFunc(i, name).childFrameReg; (slot >= 0) != want {
			t.Errorf("%s: child frame slot = %d, want cache = %t", name, slot, want)
		}
	}
}

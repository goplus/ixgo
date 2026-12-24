package directfunc

import (
	"strings"
	"testing"
)

func TestValNilCallsPanicMessage(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("zero Val Call1 did not panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "directfunc") {
			t.Fatalf("zero Val panic = %#v, want descriptive directfunc error", r)
		}
	}()
	Val{}.Call1(1)
}

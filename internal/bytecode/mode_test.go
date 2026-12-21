package bytecode_test

import (
	"testing"

	"github.com/goplus/ixgo"
	bc "github.com/goplus/ixgo/internal/bytecode"
)

func TestModeDisableRecoverMatchesContext(t *testing.T) {
	if bc.ModeDisableRecover != bc.Mode(ixgo.DisableRecover) {
		t.Fatalf("ModeDisableRecover = %d, ixgo.DisableRecover = %d", bc.ModeDisableRecover, ixgo.DisableRecover)
	}
}

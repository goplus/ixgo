//go:build instruction

package ixgo_test

import (
	"testing"

	"github.com/goplus/ixgo"
)

func TestInstructionReplInitAfterDeclaration(t *testing.T) {
	t.Run("instruction", func(t *testing.T) {
		checkReplInitAfterDeclaration(t, ixgo.EnableInstructionExecution)
	})
	t.Run("dispatch", func(t *testing.T) {
		checkReplInitAfterDeclaration(t, ixgo.EnableBytecodeDispatch|ixgo.DisableMemo)
	})
}

//go:build !ixgo_legacy_stack

package exec

import (
	_ "github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/backend/stack"
)

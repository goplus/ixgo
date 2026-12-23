//go:build ixgo_test_bytecode

// Root tests use the stack backend by default. Run with -tags
// ixgo_test_bytecode to exercise the bytecode backend instead.
package ixgo_test

import _ "github.com/goplus/ixgo/backend/bytecode"

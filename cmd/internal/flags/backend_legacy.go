//go:build ixgo_legacy_stack

package flags

var backends = []string{"stack"}

// SupportsBytecodeRun reports whether ixgo uses shared-interpreter host bindings.
const SupportsBytecodeRun = false

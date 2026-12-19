//go:build !ixgo_legacy_stack

package ixgo

// External registration remains on Context while the facade migration moves
// its storage and dispatch behavior to the new interpreter.

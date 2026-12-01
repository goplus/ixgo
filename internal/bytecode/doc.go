// Package bytecode defines ixgo's process-independent instruction descriptions.
//
// Its codec reads and writes the versioned disk format and validates structural
// references without importing the interpreter. It also converts go/types graphs
// and debug declarations to and from wire descriptions. Runtime reflect-type
// mapping, host linking and executor binding remain in package ixgo.
//
// This package is available without build tags. Its exported names form a bridge
// within the module, not a public compatibility commitment.
package bytecode

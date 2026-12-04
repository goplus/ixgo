//go:build llgo && wasm && (wasip1 || (js && !llgo.wasm.reflect.libffi))

package abi

import "unsafe"

// FuncType represents a function type with wasm call bridges.
type FuncType struct {
	Type
	Types        **Type
	InCount      int
	OutCount     int
	Call_, Make_ unsafe.Pointer
}

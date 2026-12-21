//go:build ixgo_legacy_stack

package ixgo

import (
	"go/token"
	"go/types"
)

func functionInfoName(f *function) string     { return f.metadata.shortName }
func functionInfoString(f *function) string   { return f.metadata.name }
func functionInfoType(f *function) types.Type { return f.metadata.signature }
func functionInfoPos(f *function) token.Pos   { return f.metadata.entryPos }

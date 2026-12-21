//go:build !ixgo_legacy_stack

package ixgo

import (
	"go/token"
	"go/types"

	"github.com/goplus/ixgo/internal/interp"
)

func functionInfoName(f *function) string {
	if f == nil {
		return ""
	}
	return f.Metadata.ShortName
}
func functionInfoString(f *function) string {
	if f == nil {
		return ""
	}
	return f.Metadata.Name
}
func functionInfoType(f *function) types.Type {
	if f == nil || f.Metadata.Signature == nil {
		return nil
	}
	return f.Metadata.Signature
}
func functionInfoPos(f *function) token.Pos {
	if f == nil {
		return token.NoPos
	}
	return f.Metadata.Entry
}

var _ = interp.Metadata{}

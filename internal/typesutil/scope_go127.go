//go:build !go1.28
// +build !go1.28

package typesutil

import (
	"go/token"
	"go/types"
)

type Scope struct {
	parent   *Scope
	children []*Scope
	number   int
	elems    map[string]types.Object
	pos, end token.Pos
	comment  string
	isFunc   bool
}

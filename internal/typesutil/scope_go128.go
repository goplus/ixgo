//go:build go1.28
// +build go1.28

package typesutil

import (
	"go/token"
	"go/types"
	"sync/atomic"
)

type Scope struct {
	parent      *Scope
	children    []*Scope
	number      int
	objects     map[string]types.Object
	pos, end    token.Pos
	comment     string
	isFunc      bool
	sortedNames atomic.Pointer[[]string]
}

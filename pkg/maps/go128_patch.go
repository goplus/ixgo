//go:build go1.28
// +build go1.28

package maps

import (
	_ "embed"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/grow.go
var growPatch []byte

func init() { reg.RegisterPatch("maps", growPatch) }

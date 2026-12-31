//go:build go1.28
// +build go1.28

package sync

import (
	_ "embed"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/counter.go
var counterPatch []byte

func init() { reg.RegisterPatch("sync", counterPatch) }

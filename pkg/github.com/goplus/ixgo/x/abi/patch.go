package abi

import (
	_ "embed"

	"github.com/goplus/ixgo/reg"
)

//go:embed _patch/abi.go
var patch_data []byte

func init() {
	reg.RegisterPatch("github.com/goplus/ixgo/x/abi", patch_data)
}

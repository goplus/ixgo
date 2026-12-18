// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package weak

import (
	_ "weak"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "weak",
		Path: "weak",
		Deps: map[string]string{
			"internal/abi": "abi",
			"runtime":      "runtime",
			"unsafe":       "unsafe",
		},
	})
}

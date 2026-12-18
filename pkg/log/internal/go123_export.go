// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.23 && !go1.24
// +build go1.23,!go1.24

package internal

import (
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:   "internal",
		Path:   "log/internal",
		Deps:   map[string]string{},
		Source: source,
	})
}

var source = "package internal\n\nvar DefaultOutput func(pc uintptr, data []byte) error\n"

// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.21 && !go1.22
// +build go1.21,!go1.22

package internal

import (
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:   "internal",
		Path:   "log/slog/internal",
		Deps:   map[string]string{},
		Source: source,
	})
}

var source = "package internal\n\nvar IgnorePC = false\n"

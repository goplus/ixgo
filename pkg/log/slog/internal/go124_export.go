// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package internal

import (
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("log/slog/internal", func() *reg.Package {
		return &reg.Package{
			Name:   "internal",
			Path:   "log/slog/internal",
			Deps:   map[string]string{},
			Source: source,
		}
	})
}

var source = "package internal\n\nvar IgnorePC = false\n"

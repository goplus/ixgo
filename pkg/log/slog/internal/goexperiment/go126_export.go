//go:build go1.26

package goexperiment

import "github.com/goplus/ixgo/reg"

// The compiled slog package uses this dependency internally.
func init() {
	reg.RegisterPackage(&reg.Package{Name: "goexperiment", Path: "log/slog/internal/goexperiment"})
}

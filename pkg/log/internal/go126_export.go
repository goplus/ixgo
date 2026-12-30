// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26
// +build go1.26

package internal

import (
	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("log/internal", func() *reg.Package {
		return &reg.Package{
			Name:   "internal",
			Path:   "log/internal",
			Deps:   map[string]string{},
			Source: source,
		}
	})
}

var source = `// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package internal contains definitions used by both log and log/slog.
package internal

// DefaultOutput holds a function which calls the default log.Logger's
// output function.
// It allows slog.defaultHandler to call into an unexported function of
// the log package.
var DefaultOutput func(pc uintptr, data []byte) error
`

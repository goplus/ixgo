//go:build !ixgo_legacy_stack

package ixgo

import core "github.com/goplus/ixgo/internal/interp"

// InterpConfig is the configuration shared by the root facade and core Interp.
type InterpConfig = core.Config
